// Package eventtable trata os binários do FFX-2 que usam a MESMA tabela de
// strings dos eventos (stride 8 por entrada: regOff u16 + flags u8 +
// choices u8, simpOff u16 + flags u8 + choices u8; first u16 = tamanho da
// tabela; offsets relativos ao início do arquivo).
//
// Famílias cobertas (todas com um binário por localização):
//
//   - textos de batalha: battle/btl/<id>/<id>.bin (kind "battletext")
//   - cloudsave:        cloudsave/cloud.bin, cloudsave/cloudv.bin
//     (kind "cloud", ids "cloud", "cloudv")
//   - tutorial:          menu/tutorial.msb (kind "tutorial", id "tutorial")
//
// O codec (FieldString) é compartilhado com o pacote event; este pacote só
// acrescenta a resolução de caminho por família e o store. Os builders
// (backend/builders) montam o DTO, os formatters serializam — como nos
// demais formatos, este pacote desconhece JSON/.strings.
package eventtable

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"ffresources/internal/families/ffx/codecs/encoding"
	"ffresources/internal/families/ffx/codecs/event"
	"ffresources/internal/families/ffx/profile/common"
)

// Kinds servidos ao frontend (mesmos valores do DTO/entryKindsFor).
const (
	KindBattleText = "battletext"
	KindCloud      = "cloud"
	KindTutorial   = "tutorial"
	// KindMenuMain é o texto do menu principal do FFX (menu/menumain.bin,
	// FFX-only — o FFX-2 reorganizou essas telas).
	KindMenuMain = "menumain"
)

// fixedIDs são os artefatos estáticos por família (battletext é o único com
// descoberta dinâmica em diretório).
var fixedIDs = map[string][]string{
	KindCloud:    {"cloud", "cloudv"},
	KindTutorial: {"tutorial", "tuto0000"},
	KindMenuMain: {"menumain", "menumain_btl"},
}

// RelPath devolve o caminho do binário de strings, relativo à raiz de
// localização da versão (ex.: battle/btl/bika07_228/bika07_228.bin).
// ok=false para kind desconhecido ou id fora da família.
func RelPath(kind, id string) (string, bool) {
	switch kind {
	case KindBattleText:
		id = strings.TrimSpace(id)
		if id == "" || strings.ContainsAny(id, `/\`) {
			return "", false
		}
		if strings.EqualFold(id, "tuto0000") || strings.EqualFold(id, "menumain") {
			// tuto0000 pertence à família tutorial; menumain pertence a KindMenuMain.
			return "", false
		}
		return filepath.ToSlash(filepath.Join("battle", "btl", id, id+".bin")), true
	case KindCloud:
		// cloud.bin e cloudv.bin são dois artefatos separados do mesmo kind;
		// o dedup por hash ($hash) entre eles acontece no GetEntry, como
		// menumain/tutorial — nenhum fundimento de linhas no load.
		switch strings.ToLower(strings.TrimSpace(id)) {
		case "cloud", "cloudsave":
			return "cloudsave/cloud.bin", true
		case "cloudv":
			return "cloudsave/cloudv.bin", true
		}
		return "", false
	case KindTutorial:
		switch strings.ToLower(strings.TrimSpace(id)) {
		case "tutorial":
			return "menu/tutorial.msb", true
		case "tuto0000", "tuto":
			return "battle/btl/tuto0000/tuto0000.bin", true
		}
		return "", false
	case KindMenuMain:
		switch strings.ToLower(strings.TrimSpace(id)) {
		case "menumain":
			return filepath.ToSlash("menu/menumain.bin"), true
		case "menumain_btl":
			return filepath.ToSlash("battle/btl/menumain/menumain.bin"), true
		}
		return "", false
	}
	return "", false
}

// RelPaths lista todos os bins físicos de um artefato (cloud = par cloud+cloudv).
func RelPaths(kind, id string) []string {
	if kind == KindCloud {
		switch id {
		case "cloud", "cloudsave":
			return []string{"cloudsave/cloud.bin"}
		case "cloudv":
			return []string{"cloudsave/cloudv.bin"}
		}
		return nil
	}
	if kind == KindTutorial && (id == "tuto0000" || id == "tuto") {
		// tuto0000.bin e tutorial.msb (em battle/btl/tuto0000/) são o MESMO
		// arquivo (byte-idênticos): lê uma vez, Save grava os dois.
		return []string{"battle/btl/tuto0000/tuto0000.bin", "battle/btl/tuto0000/tutorial.msb"}
	}
	if rel, ok := RelPath(kind, id); ok {
		return []string{rel}
	}
	return nil
}

// Key devolve a chave canônica da metadata (<version>/<pattern>).
func Key(version common.GameVersion, kind, id string) (string, bool) {
	rel, ok := RelPath(kind, id)
	if !ok {
		return "", false
	}
	return common.VersionPathName(version) + "/" + rel, true
}

// RelPathLoc devolve o caminho relativo ao GameFilesRoot para um idioma:
// <raiz de localização da versão>/<pattern>.
func RelPathLoc(version common.GameVersion, loc, kind, id string) (string, bool) {
	rel, ok := RelPath(kind, id)
	if !ok {
		return "", false
	}
	return filepath.ToSlash(filepath.Join(common.GetLocalizationRootForVersion(version, loc), rel)), true
}

// IDs descobre os ids disponíveis da família na árvore original (data/).
// Cloud/tutorial têm lista estática; battletext varre battle/btl/<dir>/<dir>.bin
// na localização padrão da versão (existe em FFX e FFX-2).
func IDs(env *common.Env, kind string, version common.GameVersion) []string {
	if ids, ok := fixedIDs[kind]; ok {
		return append([]string(nil), ids...)
	}
	if kind != KindBattleText {
		return nil
	}
	scanDir := filepath.Join(env.Root(),
		common.GetLocalizationRootForVersion(version, common.DefaultLocalization),
		"battle", "btl")
	entries, err := env.ReadDirMerged(scanDir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		bin := filepath.Join(scanDir, e.Name(), e.Name()+".bin")
		if _, err := env.StatMerged(bin); err == nil {
			if common.IsSkippedFilePath(filepath.ToSlash(filepath.Join("battle", "btl", e.Name(), e.Name()+".bin")), version) {
				continue
			}
			if strings.EqualFold(e.Name(), "tuto0000") || strings.EqualFold(e.Name(), "menumain") {
				continue // tuto0000 → tutorial; menumain → KindMenuMain
			}
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out
}

// BinSpec descreve um dos binários físicos de um artefato: quais strings (por
// faixa de File.Strings) pertencem a ele. Cloud funde cloud.bin+cloudv.bin
// para dedupe crescer junto; o Save reescreve um por BinSpec.
type BinSpec struct {
	Name  string // "cloud", "cloudv" ou o Nome do artefato
	Rel   string // caminho relativo à raiz de localização
	Start int
	Len   int
}

// File é um artefato carregado: as strings por posição, com conteúdo por
// localização (como os eventos).
type File struct {
	Env     *common.Env
	Kind    string
	ID      string
	Version common.GameVersion
	Strings []*event.LocalizedFieldStringObject
	Bins    []BinSpec
}

// Load lê todos os idiomas disponíveis do artefato (resolução mods-first)
// e devolve o File lógico. Não registra no store.
func Load(env *common.Env, kind string, version common.GameVersion, id string) (*File, error) {
	rel, ok := RelPath(kind, id)
	if !ok {
		return nil, fmt.Errorf("%s: id desconhecido %q", kind, id)
	}
	if common.IsSkippedFilePath(rel, version) {
		// Silencioso: a lista estática evita decode sem log/erro.
		return &File{Env: env, Kind: kind, ID: id, Version: version, Strings: nil, Bins: []BinSpec{{Name: id, Rel: rel}}}, nil
	}
	strings_ := event.ReadLocalizedStringFilesFrom(env, rel, version, common.SourcePreferred)
	if len(strings_) == 0 {
		return nil, fmt.Errorf("%s: %s sem localizações", kind, rel)
	}
	bins := []BinSpec{{Name: id, Rel: rel, Start: 0, Len: len(strings_)}}
	if kind == KindTutorial && (strings.EqualFold(id, "tuto0000") || strings.EqualFold(id, "tuto")) {
		bins = []BinSpec{
			{Name: "tuto0000", Rel: "battle/btl/tuto0000/tuto0000.bin", Start: 0, Len: len(strings_)},
			{Name: "tutorial.msb", Rel: "battle/btl/tuto0000/tutorial.msb", Start: 0, Len: len(strings_)},
		}
	}
	return &File{Env: env, Kind: kind, ID: id, Version: version, Strings: strings_, Bins: bins}, nil
}

// ReadLocalizedStringsFrom lê as strings direto da árvore indicada, sem
// tocar no store (é o caminho do ORIGINAL / .vbf).
func ReadLocalizedStringsFrom(env *common.Env, kind string, id string, version common.GameVersion, src common.FileSource, langs ...string) ([]*event.LocalizedFieldStringObject, error) {
	rel, ok := RelPath(kind, id)
	if !ok {
		return nil, fmt.Errorf("%s: id desconhecido %q", kind, id)
	}
	if common.IsSkippedFilePath(rel, version) {
		// Silencioso: a lista estática evita decode sem log/erro.
		return nil, nil
	}
	strings_ := event.ReadLocalizedStringFilesFrom(env, rel, version, src, langs...)
	if len(strings_) == 0 {
		return nil, fmt.Errorf("%s: %s sem conteúdo para %s", kind, id, src)
	}
	return strings_, nil
}

// Save grava o binário do idioma PADRÃO (`us`) na árvore mods/ (o original
// do gamefiles fica intacto), no mesmo padrão dos eventos. O PT-BR vive no
// slot `us`; os demais idiomas são referência de leitura e não são reescritos.
// O destino segue a fonte pristine (nome/caixa reais): um binário que o jogo
// não carrega nunca é criado.
func (f *File) Save() error {
	if len(f.Strings) == 0 {
		return nil
	}
	bins := f.Bins
	if len(bins) == 0 {
		rel, ok := RelPath(f.Kind, f.ID)
		if !ok {
			return fmt.Errorf("%s: id desconhecido %q", f.Kind, f.ID)
		}
		bins = []BinSpec{{Name: f.ID, Rel: rel, Start: 0, Len: len(f.Strings)}}
	}
	for _, bin := range bins {
		if common.IsSkippedFilePath(bin.Rel, f.Version) {
			continue // silencioso
		}
		localeRel := filepath.ToSlash(filepath.Join(
			common.GetLocalizationRootForVersion(f.Version, common.DefaultLocalization), bin.Rel))
		target, ok := f.Env.ModsPathForSource(localeRel)
		if !ok {
			common.LogWarning("%s %s: binário %s/%s ausente na fonte da plataforma; nada gravado",
				f.Kind, f.ID, common.DefaultLocalization, bin.Name)
			continue
		}
		buf, err := event.EncodeLocalizedStrings(f.Env, f.Strings[bin.Start:bin.Start+bin.Len], common.DefaultLocalization, f.Version)
		if err != nil {
			return fmt.Errorf("%s: codificar %s/%s/%s: %w", f.Kind, f.ID, bin.Name, common.DefaultLocalization, err)
		}
		target = filepath.FromSlash(target)
		if err := common.EnsurePathExists(filepath.Dir(target)); err != nil {
			return fmt.Errorf("%s: %w", f.Kind, err)
		}
		if err := f.Env.WriteBytesToFile(target, buf); err != nil {
			return fmt.Errorf("%s: gravar %s: %w", f.Kind, target, err)
		}
	}
	return nil
}

// AlignModsLocalizations trunca, nas cópias JÁ EXISTENTES em mods/ dos demais
// idiomas, as rows além do tamanho pós-deleção estrutural do save — o mesmo
// alinhamento dos events (AlignModsLocalizations do pacote event): a leitura
// funde os idiomas pelo máximo, então cópia antiga mais longa ressuscita as
// órfãs deletadas. Só trunca: nunca cria binário novo nem estica idioma mais
// curto; salvamentos comuns não reescrevem os demais idiomas.
func AlignModsLocalizations(env *common.Env, kind string, version common.GameVersion, id string, kept []*event.LocalizedFieldStringObject) error {
	if len(kept) == 0 {
		return nil
	}
	for _, loc := range event.SortedSupportedLocalizations() {
		if loc == common.DefaultLocalization {
			continue
		}
		for _, rel := range RelPaths(kind, id) {
			localeRel := filepath.ToSlash(filepath.Join(common.GetLocalizationRootForVersion(version, loc), rel))
			target, ok := env.ModsPathForSource(localeRel)
			if !ok {
				continue
			}
			target = filepath.FromSlash(target)
			raw, err := os.ReadFile(target)
			if err != nil {
				continue // sem cópia em mods/ deste idioma/bin: nada a alinhar
			}
			fields, err := event.FromFieldStringData(env, raw, ffxencoding.GetCharsetForLanguage(loc), version)
			if err != nil {
				return fmt.Errorf("alinhar %s/%s/%s em mods: decodificar: %w", kind, loc, id, err)
			}
			if len(fields) <= len(kept) {
				continue
			}
			buf, err := event.EncodeLocalizedStrings(env, kept, loc, version)
			if err != nil {
				return fmt.Errorf("alinhar %s/%s/%s em mods: codificar: %w", kind, loc, id, err)
			}
			if err := env.WriteBytesToFile(target, buf); err != nil {
				return fmt.Errorf("alinhar %s/%s/%s em mods: gravar: %w", kind, loc, id, err)
			}
			common.LogVerbose("[eventtable] %s/%s (%s): cópia em mods truncada de %d para %d rows (deleção estrutural)", kind, id, loc, len(fields), len(kept))
		}
	}
	return nil
}

// ---- store por Env -----------------------------------------------------------

type storeState struct {
	mu     sync.Mutex
	files  map[string]*File
	stamps map[string]map[string]common.FileStamp
}

func storeFor(env *common.Env) *storeState {
	return common.StoreFor(env, "ffx.eventtable.store", func() *storeState {
		return &storeState{files: map[string]*File{}, stamps: map[string]map[string]common.FileStamp{}}
	})
}

func keyOf(kind string, version common.GameVersion, id string) string {
	return kind + "/" + common.VersionPathName(version) + "/" + id
}

func stampFor(env *common.Env, kind string, version common.GameVersion, id string) map[string]common.FileStamp {
	out := make(map[string]common.FileStamp, len(common.SupportedLanguageCodes()))
	for _, loc := range common.SupportedLanguageCodes() {
		for _, rel := range RelPaths(kind, id) {
			full := filepath.ToSlash(filepath.Join(common.GetLocalizationRootForVersion(version, loc), rel))
			if stamp, ok := env.StampFile(filepath.FromSlash(full)); ok {
				out[loc] = stamp
				break
			}
		}
	}
	return out
}

func stampsEqual(a, b map[string]common.FileStamp) bool {
	if len(a) != len(b) {
		return false
	}
	for k, sa := range a {
		if sb, ok := b[k]; !ok || sa != sb {
			return false
		}
	}
	return true
}

func LoadFromStore(env *common.Env, kind string, version common.GameVersion, id string) (*File, error) {
	k := keyOf(kind, version, id)
	stamp := stampFor(env, kind, version, id)
	st := storeFor(env)
	st.mu.Lock()
	f := st.files[k]
	stored := st.stamps[k]
	st.mu.Unlock()
	if f != nil && (stored == nil || stampsEqual(stored, stamp)) {
		return f, nil
	}
	if f != nil {
		common.LogVerbose("[eventtable] %s/%s: binário mudou no disco - recarregando", kind, id)
	}
	loaded, err := Load(env, kind, version, id)
	if err != nil {
		return nil, err
	}
	st.mu.Lock()
	st.files[k] = loaded
	st.stamps[k] = stamp
	st.mu.Unlock()
	return loaded, nil
}

func Get(env *common.Env, kind string, version common.GameVersion, id string) *File {
	st := storeFor(env)
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.files[keyOf(kind, version, id)]
}

func ClearStore(env *common.Env) {
	st := storeFor(env)
	st.mu.Lock()
	defer st.mu.Unlock()
	st.files = map[string]*File{}
	st.stamps = map[string]map[string]common.FileStamp{}
}

// List devolve os ids descobertos da família (ordenados).
func List(env *common.Env, kind string, version common.GameVersion) []string {
	ids := IDs(env, kind, version)
	sort.Strings(ids)
	return ids
}

// Validate garante que o kind é servido por este pacote.
func Validate(kind string) error {
	switch kind {
	case KindBattleText, KindCloud, KindTutorial, KindMenuMain:
		return nil
	}
	return fmt.Errorf("eventtable: kind desconhecido %q", kind)
}
