// Package populate materializa a árvore PRISTINE do jogo a partir do
// container da plataforma — o .vbf do Steam e o PSARC do PS3/PS4 — para
// <app>/data/<plataforma>.
//
// Duas pontas de uso, núcleos distintos:
//
//   - o APP: popular data/ por COMPLEMENTO guiado pela lista congelada
//     embutida da plataforma (PopulateList/PreviewList, ver list.go) —
//     ação manual do menu nativo, plataforma ativa, todas as versões;
//   - os TESTES: quando nenhuma árvore extraída existe, a suíte extrai UM
//     container inteiro para um diretório de cache com Populate (extração
//     total de uma fonte, sem lista) em vez de falhar por arquivo ausente
//     (ver testdata/fixtures). Populate NÃO é o caminho do app.
//
// A extração copia BYTES: nenhum writer de texto é envolvido, o container
// nunca é modificado e o destino recebe exatamente a estrutura interna de
// caminhos do archive (ffx_ps2/…, ffx_data/…).
package populate

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/families/ffx/codecs/vbf"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/platform/psarc"
)

// ErrNoSource aparece quando nenhum container da plataforma foi encontrado
// nas raízes candidatas.
var ErrNoSource = errors.New("nenhum container (.vbf/PSARC) encontrado para a plataforma")

// ContainerRootEnv aponta uma pasta com containers (atalho para ambientes sem
// o executável do jogo configurado — CI e suíte de teste).
const ContainerRootEnv = "FFX_CONTAINER_ROOT"

// GameExeEnv aponta o executável do jogo (a pasta dele e o data/ ao lado são
// varridos por *.vbf).
const GameExeEnv = "FFX_GAME_EXE"

// Kind identifica o formato do container.
type Kind string

const (
	// KindVBF é o container do Steam (FFX_Data.vbf / FFX2_Data.vbf).
	KindVBF Kind = "vbf"
	// KindPSARC é o conjunto do PS3 (arquivo único) ou do PS4 (P1..PN).
	KindPSARC Kind = "psarc"
)

// Source é um container pronto para extração.
type Source struct {
	Kind     Kind
	Platform common.Platform
	// Paths são os arquivos do container: o .vbf único ou as partes do
	// PSARC na ordem natural.
	Paths []string
	// Entries é o total de arquivos indexados (0 quando não aberto).
	Entries int
	// Size é a soma dos tamanhos em disco das partes.
	Size int64
}

// Options controla a extração.
type Options struct {
	// Roots limita a busca de containers a estas pastas. Vazio = as raízes
	// candidatas da plataforma (CandidateRoots).
	Roots []string
	// Prefix restringe a extração aos caminhos internos que começam com
	// esse prefixo ("ffx_ps2/…"). Vazio = tudo.
	Prefix string
	// SkipExisting pula o arquivo cujo destino já existe e tem o mesmo
	// tamanho — reduz o custo de reextrair a mesma árvore.
	SkipExisting bool
	// OnFile é chamado por arquivo escrito (progresso do app).
	OnFile func(rel string, size int64)
}

// Result resume uma extração.
type Result struct {
	Source  Source
	Dest    string
	Files   int
	Bytes   int64
	Skipped int
	// Failed lista os caminhos que não saíram (mensagem "path: erro").
	Failed []string
}

// CandidateRoots devolve as pastas varridas atrás de containers para a
// plataforma. A raiz explícita do ambiente vem primeiro; a árvore ativa
// (GameFilesRoot) e o workspace data/<plataforma> fecham a lista.
func CandidateRoots(platform common.Platform) []string {
	var out []string
	add := func(p string) {
		if p == "" {
			return
		}
		p = filepath.Clean(p)
		for _, existing := range out {
			if strings.EqualFold(existing, p) {
				return
			}
		}
		out = append(out, p)
	}

	if r := strings.TrimSpace(os.Getenv(ContainerRootEnv)); r != "" {
		add(r)
	}
	if exe := strings.TrimSpace(os.Getenv(GameExeEnv)); exe != "" {
		dir := filepath.Dir(exe)
		add(dir)
		add(filepath.Join(dir, common.DirData))
	}
	if common.GameFilesRoot != "" {
		add(common.GameFilesRoot)
	}
	add(common.DataPlatformDir(platform))
	if root := common.GetExecDir(); root != "" {
		add(filepath.Join(root, common.DirData))
	}
	return out
}

// FindSources devolve os containers encontrados nas raízes informadas (vazio
// = CandidateRoots). A ordem é a de busca: o primeiro que abre é usado.
func FindSources(platform common.Platform, roots ...string) []Source {
	if len(roots) == 0 {
		roots = CandidateRoots(platform)
	}
	var out []Source
	seen := map[string]bool{}
	add := func(s Source) {
		key := strings.ToLower(strings.Join(s.Paths, "|"))
		if key == "" || seen[key] {
			return
		}
		seen[key] = true
		out = append(out, s)
	}

	for _, root := range roots {
		if root == "" {
			continue
		}
		for _, dir := range containerDirs(root) {
			if platform == common.PlatformSteam || platform == common.PlatformNSW {
				for _, path := range vbfFiles(dir, platform) {
					add(Source{Kind: KindVBF, Platform: platform, Paths: []string{path}})
				}
				continue
			}
			// PS3: FFX_Data.psarc único. PS4: as partes _P<N>.psarc (um
			// repack pode ter gerado o arquivo único também). Os nomes das
			// DUAS árvores são procurados: o conjunto guarda ffx e ffx2.
			for _, version := range []common.GameVersion{common.GameVersionFFX, common.GameVersionFFX2} {
				if p, ok := common.PS3PsarcPath(dir, version); ok {
					add(Source{Kind: KindPSARC, Platform: platform, Paths: []string{p}})
					continue
				}
				if parts := common.PS4PartPaths(dir, version); len(parts) > 0 {
					add(Source{Kind: KindPSARC, Platform: platform, Paths: parts})
				}
			}
		}
	}
	return out
}

// containerDirs devolve as pastas realmente varridas de uma raiz: a própria
// raiz (quando é arquivo, a pasta dela) e o data/ sob ela.
func containerDirs(root string) []string {
	if st, err := os.Stat(root); err == nil && !st.IsDir() {
		root = filepath.Dir(root)
	}
	return []string{root, filepath.Join(root, common.DirData)}
}

// vbfFiles lista os *.vbf de dir ordenados por nome. No NSW o dump tem mais
// de um container além dos dois de conteúdo (Common_Data.vbf, metamenu.vbf):
// os que carregam a árvore de texto/imagem vêm PRIMEIRO, porque a extração
// usa o primeiro que abre.
func vbfFiles(dir string, platform common.Platform) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".vbf") {
			continue
		}
		out = append(out, filepath.Join(dir, e.Name()))
	}
	sort.Slice(out, func(i, j int) bool {
		if platform == common.PlatformNSW {
			ci, cj := isNSWContentVBF(out[i]), isNSWContentVBF(out[j])
			if ci != cj {
				return ci
			}
		}
		return out[i] < out[j]
	})
	return out
}

// isNSWContentVBF é true para os containers que carregam a árvore de
// conteúdo (FFX_Data.vbf/FFX2_Data.vbf) — os demais (Common_Data, metamenu)
// vêm depois na fila da extração.
func isNSWContentVBF(path string) bool {
	switch strings.ToLower(filepath.Base(path)) {
	case "ffx_data.vbf", "ffx2_data.vbf":
		return true
	}
	return false
}

// Populate extrai a árvore do container da plataforma para dest. Tenta cada
// fonte encontrada e devolve a primeira que abre; erro só quando nenhuma
// existe ou todas falham.
func Populate(platform common.Platform, dest string, opts Options) (Result, error) {
	if strings.TrimSpace(dest) == "" {
		return Result{}, errors.New("destino vazio")
	}
	sources := FindSources(platform, opts.Roots...)
	if len(sources) == 0 {
		return Result{}, ErrNoSource
	}
	var lastErr error
	for _, src := range sources {
		res, err := extract(src, dest, opts)
		if err != nil {
			lastErr = err
			continue
		}
		return res, nil
	}
	return Result{}, lastErr
}

// extract materializa UMA fonte. Falha de arquivo individual não aborta:
// ela é registrada em Result.Failed e a extração segue.
func extract(src Source, dest string, opts Options) (res Result, err error) {
	res = Result{Source: src, Dest: dest}
	prefix := strings.TrimSpace(opts.Prefix)
	match := func(rel string) bool {
		if prefix == "" {
			return true
		}
		return strings.HasPrefix(strings.ToLower(rel), strings.ToLower(prefix))
	}

	switch src.Kind {
	case KindVBF:
		a, oerr := vbf.Open(src.Paths[0])
		if oerr != nil {
			return res, fmt.Errorf("abrindo %s: %w", filepath.Base(src.Paths[0]), oerr)
		}
		defer func() { _ = a.Close() }()
		res.Source.Entries = a.Len()
		res.Source.Size = a.Size()
		for _, rel := range a.Paths() {
			if !match(rel) {
				continue
			}
			if err := writeOne(rel, func() ([]byte, error) { return a.Read(rel) }, dest, opts, &res); err != nil {
				if errors.Is(err, errSkip) {
					continue
				}
				res.Failed = append(res.Failed, fmt.Sprintf("%s: %v", rel, err))
			}
		}
	case KindPSARC:
		set, oerr := psarc.OpenSet(src.Paths)
		if oerr != nil {
			return res, fmt.Errorf("abrindo PSARC %s: %w", filepath.Base(src.Paths[0]), oerr)
		}
		defer func() { _ = set.Close() }()
		res.Source.Entries = set.EntriesCount()
		res.Source.Size = set.Size()
		for _, name := range set.Names() {
			rel := strings.TrimPrefix(name, "/")
			if rel == "" || !match(rel) {
				continue
			}
			if _, isDir, ok := set.Stat(name); ok && isDir {
				continue
			}
			if err := writeOne(rel, func() ([]byte, error) { return set.Read(name) }, dest, opts, &res); err != nil {
				if errors.Is(err, errSkip) {
					continue
				}
				res.Failed = append(res.Failed, fmt.Sprintf("%s: %v", rel, err))
			}
		}
	default:
		return res, fmt.Errorf("tipo de container desconhecido: %q", src.Kind)
	}
	return res, nil
}

// errSkip marca o arquivo que o destino já tem (SkipExisting).
var errSkip = errors.New("skip")

// writeOne grava um caminho do container em dest/<rel>.
func writeOne(rel string, read func() ([]byte, error), dest string, opts Options, res *Result) error {
	target, err := safeJoin(dest, rel)
	if err != nil {
		return err
	}
	if opts.SkipExisting {
		if st, serr := os.Stat(target); serr == nil && !st.IsDir() {
			res.Skipped++
			return errSkip
		}
	}
	data, err := read()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return fmt.Errorf("criando diretório: %w", err)
	}
	if err := os.WriteFile(target, data, 0o644); err != nil {
		return fmt.Errorf("gravando: %w", err)
	}
	res.Files++
	res.Bytes += int64(len(data))
	if opts.OnFile != nil {
		opts.OnFile(rel, int64(len(data)))
	}
	return nil
}

// safeJoin monta dest/<rel> sem permitir que um caminho do container escape
// do destino (absoluto, drive ou "..").
func safeJoin(dest, rel string) (string, error) {
	rel = strings.ReplaceAll(rel, "\\", "/")
	rel = strings.TrimPrefix(rel, "/")
	if rel == "" || filepath.IsAbs(filepath.FromSlash(rel)) {
		return "", fmt.Errorf("caminho inválido no container: %q", rel)
	}
	root, err := filepath.Abs(dest)
	if err != nil {
		return "", err
	}
	target := filepath.Join(append([]string{root}, filepath.FromSlash(rel))...)
	back, err := filepath.Rel(root, target)
	if err != nil || back == ".." || strings.HasPrefix(back, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("caminho sai do destino: %q", rel)
	}
	for _, part := range strings.Split(rel, "/") {
		if part == "" || part == "." || part == ".." {
			return "", fmt.Errorf("caminho inválido no container: %q", rel)
		}
	}
	return target, nil
}
