package services

// NAVEGADOR DE .vbf — SOMENTE LEITURA.
//
// O container (~20 GB) nunca é lido inteiro nem pré-extraído: a árvore da
// sidebar sai do ÍNDICE (cabeçalho, ~10-18 MB) e só o arquivo clicado é
// decodificado, sob demanda, em memória. Nada aqui escreve no .vbf — nem o
// export, que lê do container (ou de um temp no dir de execução) e grava
// sempre em mods/.
//
// Fluxo por clique:
//
//	ListVbfRoots   → descobre os .vbf perto do executável do jogo;
//	ListVbfDir     → filhos imediatos de um diretório (só paths/contagens);
//	ListVbfMacroChunks → filhos virtuais de macrodic.dcp (chunk_XX);
//	GetVbfTextEntry    → decodifica o arquivo e devolve a tabela;
//	GetVbfImageEntry   → decodifica a textura e devolve a pré-visualização.
//
// Os dois Get* rodam DENTRO de common.WithVbfSourceReader: o overlay fica
// vivo só durante a chamada (escopo por chamada, serializado) e some no fim,
// quaisquer que sejam retorno ou pânico.

import (
	ffxmetadata "ffresources/internal/families/ffx/profile/metadata"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/families/ffx/builders"
	"ffresources/internal/families/ffx/codecs/ddsphyre"
	"ffresources/internal/families/ffx/codecs/event"
	"ffresources/internal/families/ffx/codecs/eventtable"
	"ffresources/internal/families/ffx/codecs/helpfile"
	"ffresources/internal/families/ffx/codecs/lockit"
	"ffresources/internal/families/ffx/codecs/objectsfile"
	"ffresources/internal/families/ffx/codecs/objectsfile/chunkmap"
	"ffresources/internal/families/ffx/codecs/vbf"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/platform/uilog"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/logging"
)

// ---------------------------------------------------------------------------
// descoberta das raízes
// ---------------------------------------------------------------------------

// gameExePath devolve o executável do jogo configurado no contexto ("" quando ausente).
func gameExePath(env *common.Env) string {
	return strings.TrimSpace(env.GameExeLocation())
}

// nswRomfsPath devolve a pasta romfs do dump do Switch. No NSW o campo
// "executável" guarda essa PASTA (o romfs não tem executável) - é dela que
// saem os .vbf de romfs/data.
func nswRomfsPath(env *common.Env) string {
	exe := gameExePath(env)
	if exe == "" {
		return ""
	}
	if st, err := os.Stat(exe); err == nil && !st.IsDir() {
		return filepath.Dir(exe)
	}
	return exe
}

// vbfSearchDirs devolve os diretórios varridos por *.vbf: a pasta do
// executável e a pasta data/ ao lado dele. No NSW (que também é .vbf) a
// busca é o romfs e o data/ dentro dele (nswContainerDirs cobre também o
// romfs/ de quem aponta a pasta do título, 0100FE500D0CA000).
func vbfSearchDirs(env *common.Env) []string {
	switch env.Platform() {
	case common.PlatformNSW:
		romfs := nswRomfsPath(env)
		if romfs == "" {
			return nil
		}
		return nswContainerDirs(romfs)
	case common.PlatformSteam:
		exe := gameExePath(env)
		if exe == "" {
			return nil
		}
		dir := filepath.Dir(exe)
		return []string{dir, filepath.Join(dir, common.DirData)}
	default:
		return nil
	}
}

// discoverVbfRoots varre os diretórios de busca e devolve TODOS os *.vbf que
// existem lá — no dump do Switch são quatro (FFX_Data.vbf, FFX2_Data.vbf,
// Common_Data.vbf, metamenu.vbf) e a pasta do jogo do Steam também pode ter
// mais de dois. Sem executável/pasta configurada devolve vazio (não é erro:
// ainda não há o que navegar).
func discoverVbfRoots(env *common.Env) []common.VbfRoot {
	seen := map[string]bool{}
	roots := make([]common.VbfRoot, 0, 2)

	for _, dir := range vbfSearchDirs(env) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue // diretório inexistente/ilegível: segue
		}
		for _, e := range entries {
			if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".vbf") {
				continue
			}
			abs, aerr := filepath.Abs(filepath.Join(dir, e.Name()))
			if aerr != nil {
				continue
			}
			key := strings.ToLower(abs)
			if seen[key] {
				continue
			}
			info, ierr := e.Info()
			if ierr != nil {
				continue
			}
			seen[key] = true
			roots = append(roots, common.VbfRoot{
				Name:    e.Name(),
				Path:    abs,
				Version: vbfVersionOf(e.Name(), "").String(),
				Size:    info.Size(),
			})
		}
	}

	sort.Slice(roots, func(i, j int) bool { return roots[i].Name < roots[j].Name })
	return roots
}

// ---------------------------------------------------------------------------
// registro de containers abertos
// ---------------------------------------------------------------------------

// vbfArchiveFor abre (uma única vez) e devolve o .vbf pedido. Só aceita
// caminhos que a descoberta encontrou perto do executável: o argumento vem
// da UI e não pode virar leitura arbitrária de qualquer arquivo do disco.
//
// Manter o handle aberto evita reler o cabeçalho (10-18 MB) a cada clique;
// a descoberta é barata, então é refeita a cada chamada — o exe pode ter
// mudado de lugar.
func vbfArchiveFor(env *common.Env, p string) (*vbf.Archive, error) {
	if platform := env.Platform(); platform != common.PlatformSteam && platform != common.PlatformNSW {
		return nil, fmt.Errorf("plataforma %s usa PSARC, não .vbf", platform)
	}
	abs, err := filepath.Abs(strings.TrimSpace(p))
	if err != nil {
		return nil, err
	}
	key := strings.ToLower(abs)

	st := stateFor(env)
	st.vbfArchMu.Lock()
	defer st.vbfArchMu.Unlock()

	if a, ok := st.vbfArchives[key]; ok {
		return a, nil
	}
	known := false
	for _, r := range discoverVbfRoots(env) {
		if strings.EqualFold(r.Path, abs) {
			known = true
			break
		}
	}
	if !known {
		return nil, fmt.Errorf(".vbf não está na pasta do jogo: %s", filepath.Base(abs))
	}
	a, err := vbf.Open(abs)
	if err != nil {
		return nil, fmt.Errorf("abrindo %s: %w", filepath.Base(abs), err)
	}
	st.vbfArchives[key] = a
	return a, nil
}

// CloseVbfArchives fecha os containers abertos no contexto (shutdown do app).
func CloseVbfArchives(env *common.Env) {
	if env == nil {
		return
	}
	vbfSessionResetAll(env) // a sessão descreve os containers: cai junto
	st := stateFor(env)
	st.vbfArchMu.Lock()
	defer st.vbfArchMu.Unlock()
	for key, a := range st.vbfArchives {
		_ = a.Close()
		delete(st.vbfArchives, key)
	}
}

// ---------------------------------------------------------------------------
// bindings de árvore
// ---------------------------------------------------------------------------

// ListVbfRoots devolve as raízes .vbf da sidebar, com o total de arquivos do
// índice (informação de cabeçalho — a árvore em si nunca é pré-extraída).
//
// Entram TODOS os .vbf descobertos: o dump do Switch tem quatro
// (FFX_Data.vbf, FFX2_Data.vbf, Common_Data.vbf, metamenu.vbf) e a pasta do
// jogo do Steam pode ter mais que os dois de conteúdo. Os containers de
// CONTEÚDO vêm primeiro (FFX_Data.vbf, FFX2_Data.vbf — os que a tradução usa)
// e o resto depois, em ordem alfabética; container ilegível é ignorado com
// aviso de diagnóstico em vez de derrubar a lista.
func (s *MetadataService) ListVbfRoots() ([]common.VbfRoot, error) {
	env := s.env()
	if gameExePath(env) == "" {
		return []common.VbfRoot{}, nil
	}
	found := discoverVbfRoots(env)
	out := make([]common.VbfRoot, 0, len(found))
	for _, r := range found {
		a, err := vbfArchiveFor(env, r.Path)
		if err != nil {
			loggingService.DiagInfo("vbf", "container ilegível ignorado", nil)
			continue
		}
		r.Entries = a.Len()
		r.Versions = vbfRootVersions(r.Name, r.Version, a.Paths())
		out = append(out, r)
	}
	sortVbfRootsContentFirst(out)
	// Uma vez com a lista completa: mods/ é compartilhado entre FFX e
	// FFX-2, então um arquivo só é órfão quando não existe em NENHUM
	// container (checar por container marcaria como erro o arquivo que só
	// existe no outro jogo).
	s.checkVbfSync(env, out)
	return out, nil
}

// ---------------------------------------------------------------------------
// sincronismo mods/ ↔ container
// ---------------------------------------------------------------------------

// sortVbfRootsContentFirst ordena as raízes para a sidebar: FFX_Data.vbf,
// FFX2_Data.vbf (o conteúdo que a tradução usa) primeiro — nessa ordem, que
// é a das abas do app —, depois os demais (Common_Data.vbf, metamenu.vbf…)
// em ordem alfabética.
func sortVbfRootsContentFirst(roots []common.VbfRoot) {
	rank := func(name string) int {
		switch strings.ToLower(strings.TrimSpace(name)) {
		case "ffx_data.vbf":
			return 0
		case "ffx2_data.vbf":
			return 1
		}
		return 2
	}
	sort.SliceStable(roots, func(i, j int) bool {
		if ri, rj := rank(roots[i].Name), rank(roots[j].Name); ri != rj {
			return ri < rj
		}
		return roots[i].Name < roots[j].Name
	})
}

// vbfRootVersions devolve as árvores que o container SERVE na sidebar. O
// nome define a principal (FFX_Data.vbf → ffx, FFX2_Data.vbf → ffx2); os
// containers de CONTEÚDO não ganham a outra versão por causa de um caminho
// solto — o FFX_Data.vbf tem o lockit do ffx2, mas não é a árvore do ffx2.
// Os containers extras (Common_Data.vbf, metamenu.vbf) são data-driven: o
// Common_Data do Switch tem `ffx_ps2/ffx` e `ffx_ps2/ffx2`, então aparece
// nas duas abas; o metamenu não tem marca do ffx2 e fica só na FFX.
func vbfRootVersions(name, primary string, paths []string) []string {
	versions := []string{primary}
	if isContentVbf(name) {
		return versions
	}
	seen := map[string]bool{primary: true}
	for _, p := range paths {
		low := strings.ToLower(p)
		var version string
		switch {
		case strings.Contains(low, "ffx_ps2/ffx2/"), strings.Contains(low, "ffx-2_data/"):
			version = "ffx2"
		case strings.Contains(low, "ffx_ps2/ffx/"), strings.Contains(low, "ffx_data/"):
			version = "ffx"
		default:
			continue
		}
		if !seen[version] {
			seen[version] = true
			versions = append(versions, version)
		}
		if len(versions) == 2 {
			break
		}
	}
	return versions
}

// isContentVbf diz se o container é um dos de CONTEÚDO do jogo: um por
// versão (FFX_Data.vbf na aba FFX, FFX2_Data.vbf na FFX-2, nenhum na Last
// Mission, que reusa a árvore do FFX-2 sem container próprio). Os nomes
// casam com vbfVersionOf, então a filtragem por versão no frontend cai
// sempre em exatamente um.
//
// NÃO é mais o filtro da sidebar — ela mostra todos os .vbf (Common_Data.vbf
// e metamenu.vbf, do dump do Switch, também). Continua valendo para ordenar
// os de conteúdo primeiro e para a validação da instalação, que exige o
// container da versão ativa.
func isContentVbf(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "ffx_data.vbf", "ffx2_data.vbf":
		return true
	default:
		return false
	}
}

// modsTreeIgnored são subdiretórios de mods/ que NÃO são arquivos do jogo:
// artefatos de export (exports/), imagens extraídas (images/) e a árvore de
// tradução reimportável (translated/). Tudo o resto em mods/ é o espelho de
// um caminho do jogo.
var modsTreeIgnored = map[string]bool{
	common.ModsExportsDirName: true,
	common.ModsImagesDir:      true,
	common.ModsTranslatedDir:  true,
	"extracted":               true,
	"reimported":              true,
}

// checkVbfSync compara o que existe em mods/ com o ÍNDICE DE TODOS os
// containers descobertos JUNTOS e com a árvore data/ da plataforma ativa:
// avisa só quando há arquivo em mods/ sem contraparte em nenhum container nem
// em data/ — o arquivo seria órfão e passaria despercebido no export/import.
//
// mods/ é compartilhado entre FFX e FFX-2, por isso a comparação é com a
// união dos índices: existir no outro container já resolve. O caminho do mods
// é canônico (relativo à raiz da árvore), mas containers como Common_Data.vbf
// guardam tudo sob um PREFIXO de container ("common_data/") — o match usa o
// mesmo splitVbfContainerPrefix do navegador, então o arquivo existe no
// container mesmo quando o índice cru tem o prefixo.
//
// Arquivo ausente em mods/ NÃO é problema (mods/ guarda só o que já foi
// tocado). E o aviso não exibe conteúdo de arquivo: só caminhos e contagens
// (toast curto no topo direito; lista completa no diagnóstico).
func (s *MetadataService) checkVbfSync(env *common.Env, roots []common.VbfRoot) {
	if len(roots) == 0 {
		return
	}
	indexes := make([]containerIndex, 0, len(roots))
	keys := make([]string, 0, len(roots))
	for _, r := range roots {
		a, err := vbfArchiveFor(env, r.Path)
		if err != nil {
			continue
		}
		indexes = append(indexes, containerIndex{
			archive:  a,
			prefixes: containerPathPrefixes(a.Paths()),
		})
		keys = append(keys, r.Path)
	}
	if len(indexes) == 0 {
		return // nenhum container legível: nada a comparar
	}
	scope := strings.Join(keys, "\n")

	modsRoot := env.ModsDirFor()
	if info, err := os.Stat(modsRoot); err != nil || !info.IsDir() {
		return // mods/ ainda não existe: nada a comparar
	}

	var missing []string
	_ = filepath.WalkDir(modsRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // um item ilegível não aborta a varredura
		}
		rel, rerr := filepath.Rel(modsRoot, p)
		if rerr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		seg := rel
		if i := strings.IndexByte(rel, '/'); i >= 0 {
			seg = rel[:i]
		}
		if d.IsDir() {
			if modsTreeIgnored[seg] {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") {
			return nil // arquivos de sistema, não do jogo
		}
		if !hasInAnyArchive(indexes, rel) && !hasInDataTree(env, rel) {
			missing = append(missing, rel)
		}
		return nil
	})
	if len(missing) > 0 {
		sort.Strings(missing)
	}
	signature := strings.Join(missing, "\n")

	st := stateFor(env)
	st.vbfSyncMu.Lock()
	changed := st.vbfSyncSeen[scope] != signature
	st.vbfSyncSeen[scope] = signature
	st.vbfSyncMu.Unlock()
	if !changed {
		return // mesmo estado já comunicado
	}

	if len(missing) == 0 {
		loggingService.DiagInfo("vbf", "mods/ em dia com os containers", nil)
		return
	}

	// Toast: contagem + poucos caminhos; o log guarda apenas a contagem.
	preview := missing
	const maxShown = 5
	if len(preview) > maxShown {
		preview = preview[:maxShown]
	}
	msg := fmt.Sprintf(
		"%d arquivo(s) em mods/ sem contraparte em nenhum .vbf (os .vbf são a fonte da verdade): %s",
		len(missing), strings.Join(preview, ", "),
	)
	if len(missing) > len(preview) {
		msg += fmt.Sprintf(" e mais %d", len(missing)-len(preview))
	}
	loggingService.DiagWarn("vbf",
		fmt.Sprintf("%d arquivo(s) em mods/ sem contraparte em nenhum .vbf", len(missing)),
		map[string]any{"contagem": len(missing)})
	if s != nil && s.notifier != nil {
		s.notifier.NotifyWarn(msg)
	}
}

// containerIndex é um container aberto + os prefixos de raiz que ele usa
// (vazio nos .vbf de conteúdo; "common_data/" no Common_Data do Switch).
type containerIndex struct {
	archive  *vbf.Archive
	prefixes []string
}

// containerPathPrefixes lista os prefixos de container presentes no índice
// (ex.: "common_data/" para o Common_Data.vbf do Switch), pela mesma régua
// splitVbfContainerPrefix do matcher de caminhos.
func containerPathPrefixes(paths []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, 2)
	for _, p := range paths {
		prefix, _ := splitVbfContainerPrefix(p)
		if prefix == "" || seen[prefix] {
			continue
		}
		seen[prefix] = true
		out = append(out, prefix)
	}
	sort.Strings(out)
	return out
}

// hasInAnyArchive reporta se o caminho canônico (relativo a um container)
// existe no índice de algum dos containers carregados — aceitando o prefixo
// próprio do container (common_data/, metamenu/…).
func hasInAnyArchive(indexes []containerIndex, rel string) bool {
	for _, ix := range indexes {
		if ix.archive.Has(rel) {
			return true
		}
		for _, prefix := range ix.prefixes {
			if ix.archive.Has(prefix + rel) {
				return true
			}
		}
	}
	return false
}

// hasInDataTree reporta se o caminho existe na árvore data/ da plataforma
// ativa (ou no complemento data/common). Um arquivo de mods com contraparte
// em data/ não é órfão mesmo sem existir em container.
func hasInDataTree(env *common.Env, rel string) bool {
	if env == nil {
		return false
	}
	for _, root := range []string{env.Root(), env.DataCommonDir()} {
		root = strings.TrimSpace(root)
		if root == "" {
			continue
		}
		exact := filepath.Join(root, filepath.FromSlash(rel))
		if info, err := os.Stat(exact); err == nil && !info.IsDir() {
			return true
		}
		if resolved, ok := common.ResolvePathCIFrom(root, rel); ok {
			if info, err := os.Stat(resolved); err == nil && !info.IsDir() {
				return true
			}
		}
	}
	return false
}

// ListVbfDir devolve os filhos IMEDIATOS de um diretório do .vbf.
//
// Diretórios vêm primeiro, depois arquivos, ambos em ordem alfabética — e
// cada arquivo carrega kind/id/versão QUANDO o app sabe servi-lo (o caminho
// bate com o que o próprio app resolveria em data/). Vazio = formato fora do
// escopo (áudio, vídeo, executável…): o nó continua na árvore, mas abrir avisa.
func (s *MetadataService) ListVbfDir(vbfPath, dir string) ([]common.VbfNode, error) {
	a, err := vbfArchiveFor(s.env(), vbfPath)
	if err != nil {
		return nil, err
	}
	base := filepath.Base(vbfPath)

	nodes := a.List(dir)
	out := make([]common.VbfNode, 0, len(nodes))
	for _, n := range nodes {
		dn := common.VbfNode{Name: n.Name, Path: n.Path, IsDir: n.IsDir, Size: n.Size}
		if !n.IsDir {
			if t, ok := matchVbfPath(base, n.Path); ok {
				dn.Kind = t.Kind
				dn.ID = t.ID
				dn.Version = t.Version.String()
				dn.Macro = t.Kind == KindMacro
				dn.Image = t.Kind == KindImages
			}
		}
		out = append(out, dn)
	}
	return out, nil
}

// ListVbfMacroChunks devolve os filhos VIRTUAIS de macrodic.dcp: o
// dicionário é UM arquivo por localização e o app o trata como um grupo com
// um filho por chunk (chunk_00, chunk_01, …) — o mesmo id da árvore data/.
func (s *MetadataService) ListVbfMacroChunks(vbfPath, macroPath string) ([]common.VbfNode, error) {
	env := s.env()
	a, t, err := s.vbfTargetOf(env, vbfPath, macroPath)
	if err != nil {
		return nil, err
	}
	if t.Kind != KindMacro {
		return nil, fmt.Errorf("não é macrodic.dcp: %s", cleanVbfPath(macroPath))
	}
	if err := ensureVersionReady(env, t.Version); err != nil {
		return nil, err
	}

	keys, err := vbfRun(env, a, t, macroPath, func(vbfEnv *common.Env) ([]string, error) {
		c, cerr := builders.BuildMacroDTOFromSource(vbfEnv, t.Version, common.SourceVbf, nil)
		if cerr != nil {
			return nil, cerr
		}
		out := make([]string, 0, len(c))
		for k := range c {
			out = append(out, k)
		}
		return out, nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(keys)

	out := make([]common.VbfNode, 0, len(keys))
	for _, k := range keys {
		out = append(out, common.VbfNode{
			Name:    k,
			Path:    macroPath,
			Kind:    KindMacro,
			ID:      k,
			Version: t.Version.String(),
		})
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// bindings de conteúdo
// ---------------------------------------------------------------------------

// GetVbfTextEntry devolve a tabela (rows + coluna Original) de um arquivo de
// TEXTO aberto pelo navegador de .vbf. id é exigido só para macro (o chunk);
// nos demais kinds o id sai do próprio caminho.
//
// Diferente de GetEntry, nada aqui é data-driven: o estado ATUAL vem do
// container (mods-first) e o ORIGINAL do container puro — os dois do mesmo
// .vbf. O dedup de display é o da SESSÃO de cliques (vbfSessionStore): o
// def é a 1ª carga da sessão — com o texto linkado na UI, editar "na cópia"
// é editar a def. Divergência de estrutura continua sendo reportada
// (paths/contagens, sem conteúdo).
func (s *MetadataService) GetVbfTextEntry(vbfPath, innerPath, id string) (dto.FileEntry, error) {
	env := s.env()
	a, t, err := s.vbfTargetOf(env, vbfPath, innerPath)
	if err != nil {
		return dto.FileEntry{}, err
	}
	if t.Kind == KindMacro {
		if strings.TrimSpace(id) == "" {
			return dto.FileEntry{}, fmt.Errorf("macro: chunk não informado em %s", cleanVbfPath(innerPath))
		}
		t.ID = id
	}
	if err := ensureVersionReady(env, t.Version); err != nil {
		return dto.FileEntry{}, err
	}

	return vbfRun(env, a, t, innerPath, func(vbfEnv *common.Env) (dto.FileEntry, error) {
		s := s.forEnv(vbfEnv)
		// Sessão: arquivo já carregado e mods intocado serve do store, sem
		// re-decodificar o container. O dedupe acontece a cada inserção
		// (upsert na sessão) — clicou na cópia depois da def e ela não
		// está traduzida, sai como ref "$hash" da própria sessão.
		if out, ok := vbfSessionCached(vbfEnv, vbfPath, t); ok {
			return s.fillRefOriginals(vbfEnv, out, t.Kind, t.ID, t.Version), nil
		}
		// Todos os kinds de texto decodificam o MESMO objeto que embute o
		// DTO: é ele que o apply vai mutar e que o save persiste em mods/.
		estado, current, exists, err := s.decodeVbfEstado(vbfEnv, t, common.SourceVbfPreferred)
		if err != nil {
			return dto.FileEntry{}, err
		}
		if !exists {
			return dto.FileEntry{}, fmt.Errorf("%s/%s indisponível no .vbf e em mods/", t.Kind, t.ID)
		}
		orig, okOrig, oerr := s.loadOriginalFrom(vbfEnv, t.Kind, t.ID, t.Version, common.SourceVbf)
		if oerr != nil || !okOrig {
			common.LogWarning(
				"original de %s/%s/%s ausente no .vbf — entregando sem a coluna Original",
				t.Version, t.Kind, t.ID,
			)
			// Registra mesmo assim: sem upsert a sessão não teria o estado
			// do arquivo e o save recusaria na hora de editar.
			return s.fillRefOriginals(vbfEnv, vbfSessionUpsertEstado(vbfEnv, vbfPath, t, current, estado), t.Kind, t.ID, t.Version), nil
		}
		merged, diverged := withOriginal(vbfEnv, entryRef{kind: t.Kind, id: t.ID, version: t.Version}, current, orig)
		logDivergence(s.statusBar, diverged)
		return s.fillRefOriginals(vbfEnv, vbfSessionUpsertEstado(vbfEnv, vbfPath, t, merged, estado), t.Kind, t.ID, t.Version), nil
	})
}

// decodeVbfEstado decodifica o arquivo de texto do .vbf na fonte dada e
// devolve (estado, entry): o MESMO objeto que embute o DTO — a sessão guarda
// ele, o apply muta ele e o save grava ele em mods/. Devolve exists=false
// quando a fonte não tem o arquivo (sem erro: o chamador degrada).
func (s *MetadataService) decodeVbfEstado(env *common.Env, t vbfTarget, src common.FileSource) (*vbfEstado, dto.FileEntry, bool, error) {
	switch t.Kind {
	case KindEvents:
		strs, err := event.ReadLocalizedEventStringsFrom(env, t.ID, t.Version, src)
		if err != nil {
			return nil, dto.FileEntry{}, false, err
		}
		if len(strs) == 0 {
			return nil, dto.FileEntry{}, false, nil
		}
		entry, ok := builders.BuildEventEntryDTOFrom(t.ID, t.Version, strs)
		if !ok {
			return nil, dto.FileEntry{}, false, nil
		}
		return &vbfEstado{strings: strs}, entry, true, nil

	case KindBattleText, KindCloud, KindTutorial, KindMenuMain:
		strs, err := eventtable.ReadLocalizedStringsFrom(env, t.Kind, t.ID, t.Version, src)
		if err != nil {
			return nil, dto.FileEntry{}, false, err
		}
		if len(strs) == 0 {
			return nil, dto.FileEntry{}, false, nil
		}
		entry, ok := builders.BuildTableEntryDTOFrom(t.Kind, t.ID, t.Version, strs)
		if !ok {
			return nil, dto.FileEntry{}, false, nil
		}
		return &vbfEstado{strings: strs}, entry, true, nil

	case KindHelp:
		// O painel vem com todas as localizações que a fonte tem; o mesmo
		// objeto vira o DTO (coluna Traduzido) e o alvo do save (mods/).
		panel := helpfile.ReadHelpPanelFrom(env, t.Version, t.ID, src)
		if panel == nil {
			return nil, dto.FileEntry{}, false, nil
		}
		entry, ok := builders.BuildHelpEntryDTOFrom(t.ID, t.Version, panel)
		if !ok {
			return nil, dto.FileEntry{}, false, nil
		}
		return &vbfEstado{painel: panel}, entry, true, nil

	case KindLockit:
		for _, l := range lockit.LayoutsForVersion(t.Version) {
			if l.ID() != t.ID {
				continue
			}
			f, err := lockit.LoadFrom(env, l, src)
			if err != nil {
				return nil, dto.FileEntry{}, false, err
			}
			c, err := builders.BuildLockitDTOFrom([]*lockit.LockitFile{f}, nil)
			if err != nil {
				return nil, dto.FileEntry{}, false, err
			}
			entry, ok := c[t.ID]
			if !ok {
				return nil, dto.FileEntry{}, false, nil
			}
			return &vbfEstado{lockitFile: f}, entry, true, nil
		}
		return nil, dto.FileEntry{}, false, nil

	case KindObjects:
		// Chunkmap: o schema registrado carrega da FONTE pedida (o overlay
		// do .vbf entra via SourceVbfPreferred) com os nomes de campo do
		// fluxo novo. Sem estado de sessão: o save é o applyObjectsCollection
		// do fluxo normal (mods-first, grava em mods/).
		layouts, err := s.resolveObjectLayouts(t.Version, []string{t.ID})
		if err != nil {
			return nil, dto.FileEntry{}, false, fmt.Errorf("objects %s: %w", t.ID, err)
		}
		if len(layouts) == 0 {
			return nil, dto.FileEntry{}, false, fmt.Errorf("objects %s: layout não encontrado", t.ID)
		}
		layout := layouts[0]
		key := objectsfile.FileLayoutKey(t.Version, layout.PatternPath())
		loadFrom, ok := chunkmap.SchemaSourceLoaders[key]
		if !ok {
			return nil, dto.FileEntry{}, false, fmt.Errorf("objects %s: schema chunkmap não registrado", key)
		}
		c, err := loadFrom(env, t.Version, layout.PatternPath(), src)
		if err != nil {
			return nil, dto.FileEntry{}, false, fmt.Errorf("objects %s: %w", t.ID, err)
		}
		entry, ok := c[t.ID]
		if !ok {
			return nil, dto.FileEntry{}, false, nil
		}
		return nil, entry, true, nil

	case KindMacro:
		// O dicionário é UM artefato por localização: o estado guardado é o
		// dicionário INTEIRO (base do rebuild — os outros chunks não podem
		// sumir quando só um foi aberto).
		full, err := builders.BuildMacroDTOFromSource(env, t.Version, src, nil)
		if err != nil {
			return nil, dto.FileEntry{}, false, err
		}
		entry, ok := full[t.ID]
		if !ok {
			return nil, dto.FileEntry{}, false, nil
		}
		return &vbfEstado{macro: full}, entry, true, nil
	}
	return nil, dto.FileEntry{}, false, fmt.Errorf("kind sem fluxo de sessão: %s", t.Kind)
}

// ApplyVbfTextCollection aplica (no ESCOPO da sessão do container) os edits
// vindos das tabelas abertas no navegador de .vbf: o MESMO applier de data/,
// com a limitação imposta ao .vbf — o arquivo precisa ter sido aberto no
// clique (a propagação alcança só as cópias carregadas). Binários gravados =
// os tocados (lote ou propagação), em mods/<rel>; arquivo que só existe no
// container cria o mods/ na gravação. Qualquer escrita invalida os caches
// de view (a sessão incluída: a próxima carga re-decodifica pelo mods novo).
func (s *MetadataService) ApplyVbfTextCollection(vbfPath, kind string, version common.GameVersion, c dto.Collection) (retErr error) {
	env := s.env()
	op := loggingService.StartLongOperation("text.apply", textOperationFields(version, kind, "vbf", nil))
	rows := countCollectionRows(c)
	defer func() {
		op.Finish(retErr, loggingService.Counts{Total: len(c), Processed: len(c), ChangedTexts: rows})
	}()
	kind = strings.ToLower(strings.TrimSpace(kind))
	if _, err := vbfArchiveFor(env, vbfPath); err != nil {
		return fmt.Errorf(".vbf indisponível: %w", err)
	}
	if err := ensureVersionReady(env, version); err != nil {
		return err
	}

	// Log start (padrão export: "Kind: salvando")
	uilog.Info("Save", "%s: salvando", kind)

	// Wrap com applyRecorded para capturar gravações e narrar por binário
	// detailFormat = "salvo" (save não tem formato de artefato como import/export)
	_, err := applyRecorded(env, version, "Save", "salvo", func() error {
		return applyVbfCollectionInSession(env, vbfPath, kind, version, c)
	})
	if err != nil {
		return err
	}
	clearDedupViewCache(env) // mods mudou: cru data/, pristine e sessão de .vbf caem
	return nil
}

// applyVbfCollectionInSession roda o applier do kind com o escopo montado
// da sessão de cliques do .vbf. A fonte do estado é SEMPRE a sessão (o
// objeto decodificado no clique); a gravação de todos os appliers vai para
// mods/ — o container não tem API de escrita e o guard de escrita recusa
// qualquer alvo fora de mods/ dentro da árvore do jogo.
func applyVbfCollectionInSession(env *common.Env, vbfPath, kind string, version common.GameVersion, c dto.Collection) error {
	// O save roda fora do escopo de leitura do clique. Instala a fonte de
	// EXISTÊNCIA da sessão para os writers gravarem só caminhos que o jogo
	// carrega (o overlay não é lido; só responde Exists).
	if paths := vbfSessionSourcePaths(env, vbfPath); len(paths) > 0 {
		overlay := make(map[string][]byte, len(paths))
		for _, p := range paths {
			overlay[p] = nil
		}
		overlayEnv := env.WithVBF(overlay, nil)
		return applyVbfCollectionScoped(overlayEnv, vbfPath, kind, version, c)
	}
	return applyVbfCollectionScoped(env, vbfPath, kind, version, c)
}

// applyVbfCollectionScoped é o applier do kind com o escopo da sessão.
func applyVbfCollectionScoped(env *common.Env, vbfPath, kind string, version common.GameVersion, c dto.Collection) error {
	base := filepath.Base(vbfPath)
	switch kind {
	case KindEvents, KindBattleText, KindCloud, KindTutorial, KindMenuMain:
		scope, ok := vbfSessionApplyScope(env, vbfPath, kind)
		if !ok {
			return fmt.Errorf("nenhum arquivo %s aberto na sessão de %s", kind, base)
		}
		return builders.ApplyTextDTOWithScopeForSave(kind, c, scope)

	case KindHelp:
		scope, ok := vbfSessionHelpScope(env, vbfPath)
		if !ok {
			return fmt.Errorf("nenhum painel help aberto na sessão de %s", base)
		}
		return builders.ApplyHelpDTOWithScope(version, c, c.SortedKeys(), scope)

	case KindLockit:
		scope, ok := vbfSessionLockitScope(env, vbfPath)
		if !ok {
			return fmt.Errorf("nenhum arquivo lockit aberto na sessão de %s", base)
		}
		return builders.ApplyLockitDTOWithScope(version, c, scope)

	case KindObjects:
		// Chunkmap puro: o apply lê mods-first (o container entra como fonte
		// de leitura via o overlay de clique) e grava em mods/ — o mesmo
		// fluxo do editor normal. Sem estado de sessão para objects.
		return applyObjectsCollection(env, version, c)

	case KindMacro:
		full, ok := vbfSessionMacro(env, vbfPath)
		if !ok {
			return fmt.Errorf("nenhum chunk de macro aberto na sessão de %s", base)
		}
		// A sessão é o original do container: o payload é podado contra ela.
		return applyMacroCollection(env, version, full, c, full)

	default:
		return fmt.Errorf("unknown kind: %s", kind)
	}
}

// GetVbfImageEntry devolve a textura (.dds.phyre) pedida a partir do .vbf,
// com pré-visualização PNG em data URL. Sem índice de duplicatas: ele é
// montado varrendo data/, que pode não ter sido extraída por completo.
func (s *MetadataService) GetVbfImageEntry(vbfPath, innerPath string) (dto.ImageEntry, error) {
	env := s.env()
	a, t, err := s.vbfTargetOf(env, vbfPath, innerPath)
	if err != nil {
		return dto.ImageEntry{}, err
	}
	if t.Kind != KindImages {
		return dto.ImageEntry{}, fmt.Errorf("não é uma textura do app: %s", cleanVbfPath(innerPath))
	}

	entry, err := vbfRun(env, a, t, innerPath, func(vbfEnv *common.Env) (dto.ImageEntry, error) {
		s := s.forEnv(vbfEnv)
		if t.Loose {
			return s.getVbfLooseImage(vbfEnv, a, t, innerPath)
		}
		return s.GetImageFrom(t.Kind, t.ID, t.Version, common.SourceVbf)
	})
	if err != nil {
		return dto.ImageEntry{}, err
	}
	if raw, readErr := a.Read(cleanVbfPath(innerPath)); readErr == nil {
		effectiveRaw := raw
		if mods, modsErr := vbfImageModsAccessor(env, t, innerPath); modsErr == nil && mods.Exists {
			if bytes, bytesErr := mods.ReadBytes(); bytesErr == nil {
				effectiveRaw = bytes
			}
		}
		entry.Duplicates, entry.DupPayload = vbfImageDuplicatesFor(env, vbfPath, innerPath, t, raw, effectiveRaw)
	}
	return entry, nil
}

// vbfImageModsAccessor resolve a substituição em mods/ da textura aberta pelo
// container. A textura standard mora no caminho que o ddsphyre.RelPath
// calcula; a "solta" (common_data/gamedata/comdata, metamenu/…) é gravada em
// mods/<plataforma>/<caminho do container>, o mesmo caminho do overlay.
func vbfImageModsAccessor(env *common.Env, t vbfTarget, innerPath string) (common.FileAccessor, error) {
	if t.Loose {
		return env.NewFileAccessorFrom(cleanVbfPath(innerPath), common.SourceMods)
	}
	return env.NewFileAccessorFrom(ddsphyre.RelPath(t.Version, t.ID), common.SourceMods)
}

// vbfImagePayload devolve o DDS e o PNG da textura aberta no container, com a
// mesma preferência da leitura: standard = ResolveFrom (mods-first + artefatos
// extraídos); solta = bytes efetivos decodificados na hora.
func vbfImagePayload(env *common.Env, a *vbf.Archive, t vbfTarget, innerPath string) (dds, png []byte, err error) {
	if !t.Loose {
		resolved, rerr := vbfRun(env, a, t, innerPath, func(vbfEnv *common.Env) (*ddsphyre.Resolved, error) {
			return ddsphyre.ResolveFrom(vbfEnv, t.Version, t.ID, common.SourceVbf)
		})
		if rerr != nil {
			return nil, nil, rerr
		}
		dds = resolved.DDS
		if dds == nil && resolved.Texture != nil {
			dds, err = resolved.Texture.ExtractToDDS()
			if err != nil {
				return nil, nil, err
			}
		}
		return dds, resolved.PNG, nil
	}

	raw, _, rerr := vbfLooseImageBytes(env, a, innerPath)
	if rerr != nil {
		return nil, nil, rerr
	}
	texture, perr := ddsphyre.Parse(raw)
	if perr != nil {
		return nil, nil, fmt.Errorf("%s: %w", t.ID, perr)
	}
	dds, err = texture.ExtractToDDS()
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", t.ID, err)
	}
	png, err = ddsphyre.DDSToPNG(dds)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", t.ID, err)
	}
	return dds, png, nil
}

// vbfLooseImageBytes lê os bytes efetivos de uma textura solta: mods/
// (quando o toggle está ligado e há substituição) ou o container.
func vbfLooseImageBytes(env *common.Env, a *vbf.Archive, innerPath string) (raw []byte, source string, err error) {
	rel := cleanVbfPath(innerPath)
	if env.ModsEnabled() {
		if acc, aerr := env.NewFileAccessorFrom(rel, common.SourceMods); aerr == nil && acc.Exists {
			if bytes, berr := acc.ReadBytes(); berr == nil {
				return bytes, "mods", nil
			}
		}
	}
	data, rerr := a.Read(rel)
	if rerr != nil {
		return nil, "", fmt.Errorf("lendo %s do .vbf: %w", filepath.Base(innerPath), rerr)
	}
	return data, "phyre", nil
}

// getVbfLooseImage decodifica uma textura que vive FORA da raiz da versão
// (common_data/gamedata/comdata/nvn, metamenu/gamedata/ps3data/…). Esses
// .dds.phyre não têm caminho canônico em data/ para o ddsphyre.Resolve
// montar, mas o formato é o mesmo: lê os bytes efetivos (mods/ quando ligado,
// senão o container) e extrai DDS/PNG em memória.
func (s *MetadataService) getVbfLooseImage(env *common.Env, a *vbf.Archive, t vbfTarget, innerPath string) (dto.ImageEntry, error) {
	if err := ensureVersionReady(env, t.Version); err != nil {
		return dto.ImageEntry{}, err
	}
	raw, source, err := vbfLooseImageBytes(env, a, innerPath)
	if err != nil {
		return dto.ImageEntry{}, err
	}
	texture, err := ddsphyre.Parse(raw)
	if err != nil {
		return dto.ImageEntry{}, fmt.Errorf("%s: %w", t.ID, err)
	}
	dds, err := texture.ExtractToDDS()
	if err != nil {
		return dto.ImageEntry{}, fmt.Errorf("%s: %w", t.ID, err)
	}
	png, err := ddsphyre.DDSToPNG(dds)
	if err != nil {
		return dto.ImageEntry{}, fmt.Errorf("%s: %w", t.ID, err)
	}
	return dto.ImageEntry{
		Metadata:       ffxmetadata.NewImageMetadata(t.ID, t.Version),
		Source:         source,
		Format:         texture.Format,
		Width:          texture.Width,
		Height:         texture.Height,
		MipmapCount:    texture.MipmapCount,
		MaxMipmapLevel: texture.MaxMipmapLevel,
		AssetPath:      texture.AssetPath,
		PNGData:        dataURL("image/png", png),
		Flipped:        true,
		DDSData:        dataURL("application/octet-stream", dds),
		Modded:         source == "mods",
	}, nil
}

// ImportVbfImage lê o container original do .vbf, repacka o DDS escolhido e
// grava o resultado em mods/. O .vbf permanece somente leitura.
func (s *MetadataService) ImportVbfImage(vbfPath, innerPath, ddsPath string) (retErr error) {
	env := s.env()
	op := loggingService.StartLongOperation("image.import", loggingService.Fields{"kind": "images", "format": "vbf", "mode": "single"})
	defer func() {
		written := 0
		if retErr == nil {
			written = 1
		}
		op.Finish(retErr, loggingService.Counts{Total: 1, Processed: 1, Written: written})
	}()
	a, target, err := s.vbfTargetOf(env, vbfPath, innerPath)
	if err != nil {
		return err
	}
	if target.Kind != KindImages {
		return fmt.Errorf("não é uma textura do app: %s", cleanVbfPath(innerPath))
	}
	if !target.Loose && !ddsphyre.ValidID(target.ID) {
		return fmt.Errorf("textura desconhecida: %s", target.ID)
	}
	if err := ensureVersionReady(env, target.Version); err != nil {
		return err
	}

	uilog.Info(importAction, "%s: importando", target.ID)

	original, err := a.Read(cleanVbfPath(innerPath))
	if err != nil {
		return fmt.Errorf("lendo textura do .vbf: %w", err)
	}
	dds, err := os.ReadFile(ddsPath)
	if err != nil {
		return fmt.Errorf("lendo %s: %w", filepath.Base(ddsPath), err)
	}
	modsPath := imageModsPath(env, target.Version, target.ID)
	packed, err := ddsphyre.PackDDS(original, dds)
	if err != nil {
		uilog.File(importAction, modsPath, uilog.StatusFailed, err.Error())
		return fmt.Errorf("%s: %w", target.ID, err)
	}
	if target.Loose {
		// Textura fora da raiz da versão: a substituição tem de morar no
		// MESMO caminho interno do container para o overlay vencê-la.
		modsPath = env.ModsPathFor(cleanVbfPath(innerPath))
		if err := common.EnsurePathExists(modsPath); err != nil {
			return err
		}
		if err := os.WriteFile(modsPath, packed, 0o644); err != nil {
			uilog.File(importAction, modsPath, uilog.StatusFailed, err.Error())
			return err
		}
	} else if err := ddsphyre.ImportPayloadFrom(env, target.Version, target.ID, original, dds); err != nil {
		uilog.File(importAction, modsPath, uilog.StatusFailed, err.Error())
		return err
	}
	ddsphyre.InvalidateIndex(env, target.Version)
	// ExtractEffective: refresh imune ao toggle EnableMods — os artefatos
	// seguem o container recém-gravado, mesmo com mods desligados. A textura
	// solta não tem id de árvore: o preview re-decodifica o mods direto.
	if !target.Loose {
		if _, err := ddsphyre.ExtractEffective(env, target.Version, target.ID); err != nil {
			common.LogWarning("images %s/%s: import do .vbf ok, mas não atualizei os .dds/.png extraídos: %v", target.Version, target.ID, err)
		}
	}
	vbfSessionResetAll(env)

	uilog.File(importAction, modsPath, uilog.StatusOk, "importado de "+ddsPath)
	return nil
}

// SaveVbfImage salva DDS ou PNG da imagem atualmente servida pelo .vbf, sem
// escrever no container nem depender de a árvore data/ estar extraída.
func (s *MetadataService) SaveVbfImage(vbfPath, innerPath, format, destPath string) (retErr error) {
	env := s.env()
	op := loggingService.StartLongOperation("image.export", loggingService.Fields{"kind": "images", "format": normalizedLogValue(format), "mode": "vbf"})
	defer func() {
		written := 0
		if retErr == nil {
			written = 1
		}
		op.Finish(retErr, loggingService.Counts{Total: 1, Processed: 1, Written: written})
	}()
	a, target, err := s.vbfTargetOf(env, vbfPath, innerPath)
	if err != nil {
		return err
	}
	if target.Kind != KindImages {
		return fmt.Errorf("não é uma textura do app: %s", cleanVbfPath(innerPath))
	}
	formatLower := strings.ToLower(strings.TrimSpace(format))
	if formatLower != "dds" && formatLower != "png" {
		return fmt.Errorf("formato %q inválido (esperado dds ou png)", format)
	}
	if !target.Loose && !ddsphyre.ValidID(target.ID) {
		return fmt.Errorf("textura desconhecida: %s", target.ID)
	}
	dds, png, err := vbfImagePayload(env, a, target, innerPath)
	if err != nil {
		return err
	}

	uilog.Info("Export", "%s: exportando", target.ID)

	var payload []byte
	switch formatLower {
	case "dds":
		payload = dds
	case "png":
		payload = png
	}
	if len(payload) == 0 {
		return fmt.Errorf("imagem %s: conteúdo %s indisponível", target.ID, format)
	}
	if err := env.CheckWritablePath(destPath); err != nil {
		return err
	}
	if err := common.EnsurePathExists(destPath); err != nil {
		return err
	}
	if err := os.WriteFile(destPath, payload, 0o644); err != nil {
		return err
	}

	uilog.File("Export", destPath, uilog.StatusOk, fmt.Sprintf("exportado como %s", formatLower))
	return nil
}

// VbfImageExportPath devolve o caminho padrão de exportação (.dds ou .png) em
// mods/images/<raiz>/<id> para a textura do .vbf — usado pelo "Exportar"
// direto sem diálogo.
func (s *MetadataService) VbfImageExportPath(vbfPath, innerPath, format string) (string, error) {
	env := s.env()
	_, target, err := s.vbfTargetOf(env, vbfPath, innerPath)
	if err != nil {
		return "", err
	}
	if target.Kind != KindImages {
		return "", fmt.Errorf("não é uma textura do app: %s", cleanVbfPath(innerPath))
	}
	formatLower := strings.ToLower(strings.TrimSpace(format))
	if formatLower != "dds" && formatLower != "png" {
		return "", fmt.Errorf("formato %q inválido (esperado dds ou png)", format)
	}
	if err := ensureVersionReady(env, target.Version); err != nil {
		return "", err
	}
	if target.Loose {
		base := filepath.Join(
			env.ModsImagesRoot(),
			ddsphyre.RootForVersion(target.Version),
			filepath.FromSlash(target.ID),
		)
		if formatLower == "dds" {
			return base + ".dds", nil
		}
		return base + ".png", nil
	}
	if !ddsphyre.ValidID(target.ID) {
		return "", fmt.Errorf("textura desconhecida: %s", target.ID)
	}
	ddsPath, pngPath := ddsphyre.ExportPaths(env, target.Version, target.ID)
	if formatLower == "dds" {
		return ddsPath, nil
	}
	return pngPath, nil
}

// ReplicateVbfImage propaga o DDS visível da imagem aberta no .vbf para as
// cópias que também foram abertas e identificadas na sessão. O container é
// apenas lido; cada repack é gravado em mods/.
func (s *MetadataService) ReplicateVbfImage(vbfPath, sourcePath string, targetPaths []string) (dto.BatchResult, error) {
	env := s.env()
	st := stateFor(env)
	a, source, err := s.vbfTargetOf(env, vbfPath, sourcePath)
	if err != nil {
		return dto.BatchResult{}, err
	}
	if source.Kind != KindImages || !ddsphyre.ValidID(source.ID) {
		return dto.BatchResult{}, fmt.Errorf("não é uma textura válida do .vbf: %s", cleanVbfPath(sourcePath))
	}

	archiveKey := filepath.Clean(vbfPath)
	type vbfReplicaTarget struct {
		target vbfTarget
		path   string
	}
	selection := make([]vbfReplicaTarget, 0, len(targetPaths))
	seen := make(map[string]struct{}, len(targetPaths))
	st.vbfImageDedupMu.Lock()
	opened := st.vbfImageByArchive[archiveKey]
	sourceOpened, sourceWasOpened := opened[cleanVbfPath(sourcePath)]
	if !sourceWasOpened {
		st.vbfImageDedupMu.Unlock()
		return dto.BatchResult{}, fmt.Errorf("abra a imagem do .vbf antes de replicá-la")
	}
	for _, path := range targetPaths {
		key := cleanVbfPath(path)
		if key == cleanVbfPath(sourcePath) {
			continue
		}
		if _, exists := seen[key]; exists {
			continue
		}
		candidate, wasOpened := opened[key]
		if !wasOpened || candidate.originalHash != sourceOpened.originalHash {
			st.vbfImageDedupMu.Unlock()
			return dto.BatchResult{}, fmt.Errorf("replicação recusada: %s não é uma cópia já identificada de %s", key, source.ID)
		}
		target, ok := matchVbfPath(filepath.Base(vbfPath), key)
		if !ok || target.Kind != KindImages || target.Version != source.Version || !ddsphyre.ValidID(target.ID) {
			st.vbfImageDedupMu.Unlock()
			return dto.BatchResult{}, fmt.Errorf("alvo de replicação inválido no .vbf: %s", key)
		}
		seen[key] = struct{}{}
		selection = append(selection, vbfReplicaTarget{target: target, path: key})
	}
	st.vbfImageDedupMu.Unlock()
	if len(selection) == 0 {
		return dto.BatchResult{}, fmt.Errorf("textura %s não tem cópias abertas para replicar", source.ID)
	}

	resolved, err := vbfRun(env, a, source, sourcePath, func(vbfEnv *common.Env) (*ddsphyre.Resolved, error) {
		return ddsphyre.ResolveFrom(vbfEnv, source.Version, source.ID, common.SourceVbf)
	})
	if err != nil {
		return dto.BatchResult{}, fmt.Errorf("lendo imagem %s do .vbf: %w", source.ID, err)
	}
	dds := resolved.DDS
	if dds == nil && resolved.Texture != nil {
		dds, err = resolved.Texture.ExtractToDDS()
	}
	if err != nil || dds == nil {
		if err == nil {
			err = fmt.Errorf("DDS indisponível")
		}
		return dto.BatchResult{}, fmt.Errorf("textura %s: %w", source.ID, err)
	}

	result := dto.BatchResult{Done: []string{}, Failed: []string{}, Total: len(selection)}
	prog, step := s.progressStep(fmt.Sprintf("Replicando para %d cópia(s)", len(selection)), len(selection))
	defer prog.End()
	for _, replica := range selection {
		target := replica.target
		original, readErr := a.Read(replica.path)
		if readErr == nil {
			readErr = ddsphyre.ImportPayloadFrom(env, target.Version, target.ID, original, dds)
		}
		if readErr != nil {
			result.Failed = append(result.Failed, target.ID+": "+readErr.Error())
			step.Issue(target.ID, readErr.Error())
			continue
		}
		// ExtractEffective: refresh imune ao toggle EnableMods — os
		// artefatos seguem o container recém-gravado (ver ImportVbfImage).
		if _, extractErr := ddsphyre.ExtractEffective(env, target.Version, target.ID); extractErr != nil {
			common.LogWarning("vbf images %s/%s: replicação ok, mas falhou a atualização dos .dds/.png: %v", target.Version, target.ID, extractErr)
		}
		result.Done = append(result.Done, target.ID)
		step.Step(target.ID)
	}
	if len(result.Done) > 0 {
		ddsphyre.InvalidateIndex(env, source.Version)
		vbfSessionResetAll(env)
	}
	// O aviso é do frontend (reportBatch → "N texturas replicadas.").
	return result, nil
}

type openedVbfImage struct {
	id            string
	path          string
	originalHash  string
	effectiveHash string
}

// Dedupe do .vbf é incremental: só compara imagens que já foram abertas por
// clique nesta sessão/container. Não força uma varredura completa do arquivo.
func vbfImageDuplicatesFor(env *common.Env, vbfPath, innerPath string, target vbfTarget, raw, effectiveRaw []byte) ([]dto.ImageDuplicate, int64) {
	st := stateFor(env)
	hash, size, err := ddsphyre.PayloadHash(raw)
	if err != nil {
		common.LogWarning("vbf images %s: payload inválido para dedupe: %v", target.ID, err)
		return []dto.ImageDuplicate{}, 0
	}
	effectiveHash, _, err := ddsphyre.PayloadHash(effectiveRaw)
	if err != nil {
		common.LogWarning("vbf images %s: payload efetivo inválido para dedupe: %v", target.ID, err)
		return []dto.ImageDuplicate{}, size
	}
	archiveKey := filepath.Clean(vbfPath)
	pathKey := cleanVbfPath(innerPath)
	st.vbfImageDedupMu.Lock()
	defer st.vbfImageDedupMu.Unlock()
	opened := st.vbfImageByArchive[archiveKey]
	if opened == nil {
		opened = make(map[string]openedVbfImage)
		st.vbfImageByArchive[archiveKey] = opened
	}
	opened[pathKey] = openedVbfImage{
		id:            target.ID,
		path:          pathKey,
		originalHash:  hash,
		effectiveHash: effectiveHash,
	}

	duplicates := make([]dto.ImageDuplicate, 0)
	for path, candidate := range opened {
		if path == pathKey || candidate.originalHash != hash {
			continue
		}
		_, modded := ddsphyre.Exists(env, target.Version, candidate.id)
		duplicates = append(duplicates, dto.ImageDuplicate{
			ID:        candidate.id,
			Key:       ffxmetadata.NewImageMetadata(candidate.id, target.Version).Key,
			VbfPath:   candidate.path,
			Modded:    modded,
			Identical: candidate.effectiveHash == effectiveHash,
		})
	}
	sort.Slice(duplicates, func(i, j int) bool { return duplicates[i].ID < duplicates[j].ID })
	return duplicates, size
}

func clearVbfImageDedup(env *common.Env) {
	st := stateFor(env)
	st.vbfImageDedupMu.Lock()
	st.vbfImageByArchive = make(map[string]map[string]openedVbfImage)
	st.vbfImageDedupMu.Unlock()
}

// ---------------------------------------------------------------------------
// internos
// ---------------------------------------------------------------------------

// vbfTargetOf resolve o caminho interno para (kind, id, versão) e devolve o
// container aberto. ok=false = formato que o app não serve.
func (s *MetadataService) vbfTargetOf(env *common.Env, vbfPath, innerPath string) (*vbf.Archive, vbfTarget, error) {
	a, err := vbfArchiveFor(env, vbfPath)
	if err != nil {
		return nil, vbfTarget{}, err
	}
	t, ok := matchVbfPath(filepath.Base(vbfPath), innerPath)
	if !ok {
		return nil, vbfTarget{}, fmt.Errorf("arquivo fora do escopo do app: %s", cleanVbfPath(innerPath))
	}
	return a, t, nil
}

// vbfRun monta o overlay do alvo (todas as localizações da entrada — eventos,
// help, macro e objects têm UM ARQUIVO POR IDIOMA) e roda fn dentro do
// escopo de leitura do .vbf. O overlay cobre o conjunto candidato (decodifica
// uma vez); o decodificador de reserva atende o que faltar, sem custo.
func vbfRun[T any](env *common.Env, a *vbf.Archive, t vbfTarget, clicked string, fn func(*common.Env) (T, error)) (T, error) {
	var zero T
	// read resolve um caminho pedido pelos readers (canônico, como em data/)
	// no caminho REAL do índice. Nos containers com raiz própria (Common_Data
	// → "common_data/", metamenu → "metamenu/") o mesmo arquivo está sob o
	// prefixo; sem esse alias todo texto do Common_Data pareceria incompatível.
	read := func(p string) ([]byte, bool) {
		if data, err := a.Read(cleanVbfPath(p)); err == nil {
			return data, true
		}
		if t.Prefix != "" {
			if data, err := a.Read(t.Prefix + cleanVbfPath(p)); err == nil {
				return data, true
			}
		}
		return nil, false
	}

	overlay := make(map[string][]byte)
	for _, p := range vbfOverlayPaths(t, clicked) {
		if data, ok := read(p); ok {
			overlay[p] = data
		}
	}
	decode := read

	out, err := fn(env.WithVBF(overlay, decode))
	if err != nil {
		return zero, err
	}
	return out, nil
}
