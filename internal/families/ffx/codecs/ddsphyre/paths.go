package ddsphyre

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/families/ffx/profile/common"
)

// RootForVersion devolve o diretório de árvore da versão: FFX usa
// ffx_data/, FFX-2 (e Last Mission, que divide a árvore) usa ffx-2_data/.
func RootForVersion(version common.GameVersion) string {
	if version == common.GameVersionFFX {
		return "ffx_data"
	}
	return "ffx-2_data"
}

// RelPath devolve o caminho do .dds.phyre relativo ao GameFilesRoot
// (data/) a partir do id da textura. O id é canônico em minúsculas: é a
// chave neutra entre Steam (gamedata/ps3data) e PS3 (GameData/PS3Data),
// resolvida no disco pela caixa real (Windows é case-insensitive; no
// fallback CI dos acessores).
func RelPath(version common.GameVersion, id string) string {
	id = strings.ToLower(strings.ReplaceAll(id, "\\", "/"))
	return filepath.Join(RootForVersion(version), filepath.FromSlash(id)+Suffix)
}

// ValidID confere se o id é um caminho de textura plausível: relativo,
// dentro de gamedata/ps3data, sem traversal nem o sufixo já embutido.
// É a trava de segurança dos bindings que recebem id da UI.
func ValidID(id string) bool {
	if id == "" {
		return false
	}
	s := strings.ReplaceAll(id, "\\", "/")
	if strings.HasPrefix(s, "/") || strings.Contains(s, "..") {
		return false
	}
	if strings.HasSuffix(s, Suffix) {
		return false
	}
	return strings.HasPrefix(strings.ToLower(s), "gamedata/ps3data/")
}

// ExportPaths devolve os caminhos dos artefatos extraídos (.dds e .png) em
// <mods>/images/<raiz>/<id> — o caminho interno do .vbf preservado sob a raiz
// de imagens (compartilhada: o DDS é o mesmo nas plataformas; exports é só de
// texto).
func ExportPaths(env *common.Env, version common.GameVersion, id string) (ddsPath, pngPath string) {
	base := filepath.Join(
		env.ModsImagesRoot(),
		RootForVersion(version), filepath.FromSlash(id),
	)
	return base + ".dds", base + ".png"
}

// TwinIDs devolve o id e as variantes da pasta de plataforma (d3d11/gcm/gnm).
// O DDS é o artefato portátil e os pixels são os mesmos nas três plataformas;
// só o binário .dds.phyre muda (DX11/GCM/GNM). O id canônico continua sendo o
// da pasta corrente; as variantes servem para reaproveitar um DDS já
// traduzido quando o exato não existe em mods/images.
func TwinIDs(id string) []string {
	id = strings.ToLower(strings.ReplaceAll(id, "\\", "/"))
	parts := strings.Split(id, "/")
	idx := -1
	for i := len(parts) - 1; i >= 0 && idx < 0; i-- {
		switch parts[i] {
		case "d3d11", "gcm", "gnm", "nvn":
			idx = i
		}
	}
	if idx < 0 {
		return []string{id}
	}
	out := make([]string, 0, 3)
	seen := make(map[string]bool, 3)
	add := func(p string) {
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	add(id)
	for _, variant := range []string{"d3d11", "gcm", "gnm", "nvn"} {
		parts[idx] = variant
		add(strings.Join(parts, "/"))
	}
	return out
}

// treeRoot devolve a raiz varrida por árvore: <gamefiles> ou
// <mods>/<plataforma>/<raiz>. A raiz canônica é minúscula
// (ffx_data/ffx-2_data); o fallback CI acha a caixa real do disco (PS3 usa
// FFX_Data).
func treeRoot(env *common.Env, version common.GameVersion, mods bool) string {
	root := RootForVersion(version)
	if mods {
		dir := env.ModsDirFor()
		if p, ok := common.ResolvePathCIFrom(dir, root); ok {
			return p
		}
		return filepath.Join(dir, root)
	}
	if p, ok := env.ResolvePathCI(root); ok {
		return p
	}
	return filepath.Join(env.Root(), root)
}

// walkIDs varre uma árvore coletando ids de textura (caminho relativo sem
// o sufixo .dds.phyre, com "/"), em ordem canônica. Mescla disco + overlay
// do PSARC (a árvore do PS3 pode não estar extraída).
func walkIDs(env *common.Env, root string) []string {
	var out []string
	env.WalkFilesMerged(root, func(rel string, _ int64) {
		if !strings.HasSuffix(strings.ToLower(rel), Suffix) {
			return
		}
		out = append(out, strings.ToLower(filepath.ToSlash(strings.TrimSuffix(rel, Suffix))))
	})
	sort.Strings(out)
	return out
}

// Scan inventaria as texturas da versão.
//
//   - ids: o que a árvore PRISTINE (data/) define — é ela que monta a árvore;
//   - onlyMods: ids que só existem em mods/ (diagnóstico, como nos demais
//     kinds);
//   - fallback: data/ não tem NENHUM .dds.phyre e o scan caiu para mods/
//     (árvore não extraída do FFX_Data.vbf) — o chamador avisa no log.
func Scan(env *common.Env, version common.GameVersion) (ids, onlyMods []string, fallback bool, err error) {
	inData := walkIDs(env, treeRoot(env, version, false))
	if len(inData) == 0 {
		inMods := walkIDs(env, treeRoot(env, version, true))
		if len(inMods) == 0 {
			return nil, nil, false, nil
		}
		return inMods, nil, true, nil
	}

	inMods := walkIDs(env, treeRoot(env, version, true))
	modsSet := make(map[string]bool, len(inMods))
	for _, id := range inMods {
		modsSet[id] = true
	}
	for _, id := range inData {
		delete(modsSet, id)
	}
	onlyMods = make([]string, 0, len(modsSet))
	for id := range modsSet {
		onlyMods = append(onlyMods, id)
	}
	sort.Strings(onlyMods)
	return inData, onlyMods, false, nil
}

// Exists devolve a presença da textura nas duas árctores (data/ e mods/).
func Exists(env *common.Env, version common.GameVersion, id string) (inData, inMods bool) {
	rel := RelPath(version, id)
	if acc, err := env.NewFileAccessorFrom(rel, common.SourceData); err == nil && acc.Exists {
		inData = true
	}
	if acc, err := env.NewFileAccessorFrom(rel, common.SourceMods); err == nil && acc.Exists {
		inMods = true
	}
	return inData, inMods
}

// Resolved é a imagem escolhida para exibição, na ordem de preferência
// .dds em disco → .png em disco → decode do .dds.phyre (sem gravar nada).
type Resolved struct {
	// Source é de onde veio a imagem servida: "dds", "png" ou "phyre".
	Source string
	// Format/Width/Height/MipmapCount vêm sempre do .dds.phyre (fonte).
	Format       string
	Width        uint32
	Height       uint32
	MipmapCount  uint32
	MaxMipmapLvl uint32
	// Texture é o container parseado (nil só em erro).
	Texture *Texture
	// PNG é a pré-visualização (sempre preenchida).
	PNG []byte
	// DDS é o DDS escolhido; nil quando a fonte é um .png em disco.
	DDS []byte
	// DDSPath/PNGPath apontam para as cópias já extraídas ("" se não há).
	DDSPath string
	PNGPath string
	// AssetPath é o caminho interno embutido no container (info de
	// exibição; vem do .dds.phyre, nunca de disco).
	AssetPath string
	// InMods indica que o .dds.phyre servido veio de mods/.
	InMods bool
}

// Resolve carrega a textura e escolhe a fonte da imagem para exibição.
//
// O .dds.phyre VISÍVEL é mods-first (a mesma semântica da coluna Traduzido):
// se o translator já importou uma textura, é ela que se vê; sem import, o
// pristine da fonte original (data/ no fluxo normal, o .vbf quando pedido
// via ResolveFrom). Com o config EnableMods desligado a árvore mods/ fica
// invisível para a leitura — container e artefatos extraídos vêm da fonte
// original, como o texto volta ao inglês.
func Resolve(env *common.Env, version common.GameVersion, id string) (*Resolved, error) {
	return ResolveFrom(env, version, id, common.SourceData)
}

// ResolveFrom é Resolve com a fonte ORIGINAL explícita: SourceData lê o
// pristine de data/ (fluxo normal); SourceVbf lê o container — o caminho
// usado quando a árvore data/ não foi extraída na íntegra.
func ResolveFrom(env *common.Env, version common.GameVersion, id string, originalSrc common.FileSource) (*Resolved, error) {
	return resolveFrom(env, version, id, originalSrc, true)
}

// resolveEffectiveFrom é o resolve mods-first IMUNE ao toggle EnableMods:
// lê o container efetivo mesmo com mods desligados. É o resolve dos
// REFRESHES pós-gravação (import/replicate, via ExtractEffective): os
// artefatos de mods/images precisam espelhar o container que acabou de
// ser gravado — seguisse o toggle, um import com mods desligados gravaria
// artefato pristine e o .dds defasado serviria de máscara para a
// tradução ao religar o mods.
func resolveEffectiveFrom(env *common.Env, version common.GameVersion, id string, originalSrc common.FileSource) (*Resolved, error) {
	return resolveFrom(env, version, id, originalSrc, false)
}

// resolveFrom é o núcleo das variantes: honorToggle=true é a leitura que
// segue o config EnableMods (container e artefatos consultam o toggle);
// false é o resolve efetivo dos refreshes — container mods-first e
// NENHUM artefato: quem alimenta os artefatos é o container em si,
// nunca um artefato velho que se auto-serviria.
func resolveFrom(env *common.Env, version common.GameVersion, id string, originalSrc common.FileSource, honorToggle bool) (*Resolved, error) {
	rel := RelPath(version, id)

	// modsHidden: a árvore mods/ está invisível para ESTA leitura — o config
	// tem EnableMods desligado E o chamador segue o toggle. Vale para o
	// container E para os artefatos de mods/images.
	modsHidden := honorToggle && !env.ModsEnabled()

	acc, err := env.NewFileAccessorFrom(rel, common.SourceMods)
	if err != nil {
		return nil, err
	}
	inMods := false
	if modsHidden {
		acc, err = env.NewFileAccessorFrom(rel, originalSrc)
		if err != nil {
			return nil, err
		}
	} else if acc.Exists {
		inMods = true
	} else {
		acc, err = env.NewFileAccessorFrom(rel, originalSrc)
		if err != nil {
			return nil, err
		}
	}
	if !acc.Exists {
		if modsHidden {
			return nil, fmt.Errorf("textura %s não encontrada em %s (mods desligados)", id, originalSrc)
		}
		return nil, fmt.Errorf("textura %s não encontrada em %s nem em mods/", id, originalSrc)
	}
	raw, err := acc.ReadBytes()
	if err != nil {
		return nil, fmt.Errorf("lendo %s: %w", id, err)
	}
	t, err := Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", id, err)
	}

	ddsPath, pngPath := ExportPaths(env, version, id)
	// O DDS é o artefato portátil: se a plataforma corrente (gnm/gcm/d3d11)
	// não tem cópia, reaproveita a gêmea já traduzida. O binário .dds.phyre
	// continua sendo o da plataforma corrente.
	if honorToggle && !fileExists(ddsPath) && !fileExists(pngPath) {
		for _, twin := range TwinIDs(id)[1:] {
			twinDDS, twinPNG := ExportPaths(env, version, twin)
			if fileExists(twinDDS) || fileExists(twinPNG) {
				ddsPath, pngPath = twinDDS, twinPNG
				break
			}
		}
	}
	out := &Resolved{
		Source:       "phyre",
		Format:       t.Format,
		Width:        t.Width,
		Height:       t.Height,
		MipmapCount:  t.MipmapCount,
		MaxMipmapLvl: t.MaxMipmapLevel,
		AssetPath:    t.AssetPath,
		Texture:      t,
		InMods:       inMods,
	}

	// Artefatos extraídos (mods/images): preferência só da LEITURA com mods
	// ligado. Desligados, eles são conteúdo da árvore invisível — podem ser
	// o export de uma tradução anterior — e o preview decodifica o próprio
	// container escolhido acima. O refresh efetivo (honorToggle=false)
	// também os ignora: a extração que REGRAVA os artefatos tem de sair do
	// container, senão um artefato defasado se auto-serviria para sempre.
	if honorToggle && !modsHidden {
		switch {
		case fileExists(ddsPath):
			dds, rerr := os.ReadFile(ddsPath)
			if rerr == nil {
				if png, perr := DDSToPNG(dds); perr == nil {
					out.Source = "dds"
					out.DDS = dds
					out.PNG = png
					out.DDSPath = ddsPath
					out.PNGPath = existingOrEmpty(pngPath)
				}
			}
		case fileExists(pngPath):
			png, rerr := os.ReadFile(pngPath)
			if rerr == nil {
				out.Source = "png"
				out.PNG = png
				out.PNGPath = pngPath
				out.DDSPath = existingOrEmpty(ddsPath)
			}
		}
	}

	if out.PNG == nil {
		// Nada em disco (ou falha ao ler): decodifica o próprio .phyre sem
		// gravar arquivo algum.
		dds, rerr := t.ExtractToDDS()
		if rerr != nil {
			return nil, fmt.Errorf("%s: %w", id, rerr)
		}
		png, rerr := DDSToPNG(dds)
		if rerr != nil {
			return nil, fmt.Errorf("%s: %w", id, rerr)
		}
		out.Source = "phyre"
		out.DDS = dds
		out.PNG = png
	}
	return out, nil
}

func existingOrEmpty(path string) string {
	if fileExists(path) {
		return path
	}
	return ""
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

// Extract grava .dds e .png em mods/images e devolve os caminhos.
//
// Extrai o que se VÊ: Resolve segue o config EnableMods — desligado, o
// export sai pristine (igual ao export de texto, que sai em inglês);
// ligado, a textura efetiva.
func Extract(env *common.Env, version common.GameVersion, id string) ([]string, error) {
	r, err := Resolve(env, version, id)
	if err != nil {
		return nil, err
	}
	return extractFrom(env, r, version, id)
}

// ExtractEffective grava .dds e .png do container EFETIVO (mods-first),
// imune ao config EnableMods. É o refresh dos fluxos de escrita (import e
// replicate): os artefatos precisam espelhar o container recém-gravado em
// mods/ — um Extract comum, com mods desligados, gravaria artefato
// pristine sobre uma tradução recém-importada, e o .dds defasado
// serviria de máscara ao religar o mods.
func ExtractEffective(env *common.Env, version common.GameVersion, id string) ([]string, error) {
	r, err := resolveEffectiveFrom(env, version, id, common.SourceData)
	if err != nil {
		return nil, err
	}
	return extractFrom(env, r, version, id)
}

// extractFrom grava os artefatos (.dds e .png em mods/images) da textura
// já resolvida — o corpo comum de Extract e ExtractEffective.
func extractFrom(env *common.Env, r *Resolved, version common.GameVersion, id string) ([]string, error) {
	ddsPath, pngPath := ExportPaths(env, version, id)
	dds := r.DDS
	if dds == nil {
		// Fonte .png em disco: extrai o DDS do próprio phyre.
		if r.Texture == nil {
			return nil, fmt.Errorf("%s: container indisponível", id)
		}
		var err error
		if dds, err = r.Texture.ExtractToDDS(); err != nil {
			return nil, fmt.Errorf("%s: %w", id, err)
		}
	}
	png := r.PNG
	if png == nil {
		var err error
		if png, err = DDSToPNG(dds); err != nil {
			return nil, fmt.Errorf("%s: %w", id, err)
		}
	}
	if err := writeFile(env, ddsPath, dds); err != nil {
		return nil, err
	}
	if err := writeFile(env, pngPath, png); err != nil {
		return nil, err
	}
	return []string{ddsPath, pngPath}, nil
}

// Save grava um dos formatos (dds|png) no caminho escolhido pelo usuário,
// sem obrigar a ter extraído antes.
func Save(env *common.Env, version common.GameVersion, id, format, destPath string) error {
	r, err := Resolve(env, version, id)
	if err != nil {
		return err
	}
	var payload []byte
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "dds":
		if payload = r.DDS; payload == nil {
			if r.Texture == nil {
				return fmt.Errorf("%s: container indisponível", id)
			}
			if payload, err = r.Texture.ExtractToDDS(); err != nil {
				return fmt.Errorf("%s: %w", id, err)
			}
		}
	case "png":
		if payload = r.PNG; payload == nil {
			return fmt.Errorf("%s: png indisponível", id)
		}
	default:
		return fmt.Errorf("formato %q inválido (esperado dds ou png)", format)
	}
	return writeFile(env, destPath, payload)
}

// Import reempacota um .dds editado sobre o container PRISTINE de data/ e
// grava o resultado em mods/ (a árvore original nunca é alterada).
func Import(env *common.Env, version common.GameVersion, id, ddsPath string) error {
	dds, err := os.ReadFile(ddsPath)
	if err != nil {
		return fmt.Errorf("lendo %s: %w", filepath.Base(ddsPath), err)
	}
	return ImportPayload(env, version, id, dds)
}

// ImportPayload é o núcleo do repack: monta container pristine de data/ +
// dds e grava em mods/. Compartilhado entre Import (arquivo escolhido pelo
// usuário) e Replicate (a imagem já ABERTA, sem arquivo externo) — os dois
// fazem exatamente o mesmo trabalho por cópia.
func ImportPayload(env *common.Env, version common.GameVersion, id string, dds []byte) error {
	rel := RelPath(version, id)
	acc, err := env.NewFileAccessorFrom(rel, common.SourceData)
	if err != nil {
		return err
	}
	if !acc.Exists {
		return fmt.Errorf("textura %s sem original em data/ (só é possível importar sobre o pristine)", id)
	}
	original, err := acc.ReadBytes()
	if err != nil {
		return fmt.Errorf("lendo %s: %w", id, err)
	}
	return ImportPayloadFrom(env, version, id, original, dds)
}

// ImportPayloadFrom reempacota um DDS sobre bytes pristine fornecidos pelo
// chamador. É usado quando a fonte original é um .vbf e ainda não existe em
// data/; a saída continua sendo exclusivamente mods/.
func ImportPayloadFrom(env *common.Env, version common.GameVersion, id string, original, dds []byte) error {
	rel := RelPath(version, id)
	packed, err := PackDDS(original, dds)
	if err != nil {
		return fmt.Errorf("%s: %w", id, err)
	}
	return writeFile(env, env.ModsPathFor(rel), packed)
}

// Escopos aceitos por Delete.
const (
	// DeleteData apaga o pristine de data/ (a textura sai da árvore: sem
	// original, a regra 4 deixa o id "só em mods/").
	DeleteData = "data"
	// DeleteMods apaga a substituição em mods/ (desfaz a importação).
	DeleteMods = "mods"
	// DeleteBoth apaga nas duas árvores.
	DeleteBoth = "both"
)

// Delete apaga o container da textura conforme scope (data|mods|both) e
// SEMPRE os artefatos derivados (.dds/.png extraídos em mods/images) —
// senão Resolve passaria a servir um .dds órfão, ou falharia no container
// apagado.
//
// Devolve removed=false, err=nil quando nada existia (o chamador conta como
// "pulado", não como falha); erro real = falha de disco/permissão.
func Delete(env *common.Env, version common.GameVersion, id, scope string) (removed bool, err error) {
	if !ValidID(id) {
		return false, fmt.Errorf("textura desconhecida: %s", id)
	}
	rel := RelPath(version, id)
	remove := func(path string) error {
		if !fileExists(path) {
			return nil
		}
		if rerr := os.Remove(path); rerr != nil {
			return fmt.Errorf("apagando %s: %w", filepath.Base(path), rerr)
		}
		removed = true
		return nil
	}

	switch scope {
	case DeleteData:
		if err := remove(filepath.Join(env.Root(), rel)); err != nil {
			return removed, err
		}
	case DeleteMods:
		if err := remove(env.ModsPathFor(rel)); err != nil {
			return removed, err
		}
	case DeleteBoth:
		if err := remove(filepath.Join(env.Root(), rel)); err != nil {
			return removed, err
		}
		if err := remove(env.ModsPathFor(rel)); err != nil {
			return removed, err
		}
	default:
		return false, fmt.Errorf("escopo %q inválido (esperado %s, %s ou %s)",
			scope, DeleteData, DeleteMods, DeleteBoth)
	}

	ddsPath, pngPath := ExportPaths(env, version, id)
	if err := remove(ddsPath); err != nil {
		return removed, err
	}
	if err := remove(pngPath); err != nil {
		return removed, err
	}

	// Poda do que ficou vazio: remove() só apaga ARQUIVOS e o ramo criado
	// pela gravação sobrava (ffx_data/…, mods/<plataforma>/… e
	// mods/images/… vazios no Explorer). Os pisos são a árvore do jogo e o
	// ModsRoot, então só as raízes são intocáveis. Roda mesmo com
	// removed=false (limpa o que um delete antigo deixou), é best-effort e
	// cobre só o ramo destes caminhos — faxina é fora do app, aqui não se
	// caminha árvore.
	//
	// Ordem importa: mods/images/ fica DENTRO do ModsRoot, então as imagens
	// saem primeiro — é o que permite o ModsRoot esvaziar de verdade numa
	// leva.
	modsPath := env.ModsPathFor(rel)
	common.PruneEmptyDirs(filepath.Dir(ddsPath), env.ModsRoot())
	if scope == DeleteMods || scope == DeleteBoth {
		common.PruneEmptyDirs(filepath.Dir(modsPath), env.ModsRoot())
	}
	if scope == DeleteData || scope == DeleteBoth {
		common.PruneEmptyDirs(
			filepath.Dir(filepath.Join(env.Root(), rel)),
			env.Root())
	}
	return removed, nil
}

func writeFile(env *common.Env, path string, payload []byte) error {
	if err := env.CheckWritablePath(path); err != nil {
		return fmt.Errorf("destino recusado para %s: %w", filepath.Base(path), err)
	}
	if err := common.EnsurePathExists(path); err != nil {
		return fmt.Errorf("criando diretório de %s: %w", filepath.Base(path), err)
	}
	if err := os.WriteFile(path, payload, 0o644); err != nil {
		return fmt.Errorf("gravando %s: %w", filepath.Base(path), err)
	}
	return nil
}

// ImportContainer grava um .dds.phyre COMPLETO sobre o container em mods/.
//
// É cópia de container, não repack: a fonte já está no formato que o .vbf
// usa, então não há o que embalar no pristine (o caminho de ImportPayloadFrom,
// que recebe um DDS e o monta sobre o original de data/).
func ImportContainer(env *common.Env, version common.GameVersion, id string, container []byte) error {
	if !ValidID(id) {
		return fmt.Errorf("textura desconhecida: %s", id)
	}
	rel := RelPath(version, id)
	return writeFile(env, env.ModsPathFor(rel), container)
}
