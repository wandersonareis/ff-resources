package core

import (
	"encoding/binary"
	"ffresources/internal/families/white"
	"ffresources/internal/families/white/codecs/whitebin"
	"ffresources/internal/families/white/codecs/wpd"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/parts"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// IsUnitLang diz se o codigo e um idioma do catalogo.
func IsUnitLang(code string) bool {
	return slices.Contains(UnitLangs, code)
}

// LangRank ordena os idiomas na ordem do catalogo (us primeiro).
func LangRank(code string) int {
	for i, l := range UnitLangs {
		if l == code {
			return i
		}
	}
	return len(UnitLangs)
}

// ParseUnitFileName separa o nome-base do idioma: "txtres_us.ztr" ->
// ("txtres", "us"); "data_backup.bin" -> ("data_backup", "").
func ParseUnitFileName(name string) (base, lang string) {
	stem := strings.TrimSuffix(name, filepath.Ext(name))
	if i := strings.LastIndex(stem, "_"); i > 0 {
		candidate := strings.ToLower(stem[i+1:])
		if IsUnitLang(candidate) {
			return stem[:i], candidate
		}
	}
	return stem, ""
}

// UnitFile e um arquivo que pertence a uma unidade.
type UnitFile struct {
	// Rel é o caminho relativo a data/partN.
	Rel string
	// Container é "ztr" (texto solto) ou "wpd" (container).
	Container string
	// Source diz de onde os bytes vêm (data/partN ou white bin).
	Source UnitSource
}

// TextUnit e a unidade de texto resolvida.
type TextUnit struct {
	ID        string            // "<dir>/<base>"
	Dir       string            // diretorio interno ("txtres/resident/book")
	Base      string            // nome-base ("txtres")
	Label     string            // rotulo (o base, sem o sufixo de idioma)
	Type      string            // categoria de conteudo (icone)
	Kind      string            // familia do texto (ac/resident/zone/event/scenario)
	Langs     []string          // idiomas presentes (o "" nao e idioma)
	Files     map[string]string // idioma -> arquivo (relativo a data/partN)
	Primary   string            // arquivo editavel (relativo a data/partN)
	Container string            // tipo do primario: "ztr" | "wpd"
	// PrimaryLang e o idioma do primario ("us"): o "_us" da unidade.
	PrimaryLang string
	// Sources guarda o container e a fonte de CADA arquivo (o primario pode
	// ser .ztr e uma referencia .bin — o mesmo base em dois containers).
	Sources map[string]UnitFile
}

// UnitID monta o id da unidade ("<dir>/<base>"; so o base na raiz).
func UnitID(dir, base string) string {
	if dir == "" {
		return base
	}
	return dir + "/" + base
}

// SplitRel separa um caminho relativo (com "/" mesmo no Windows) em
// (diretorio, arquivo); o diretorio nao tem barra final ("" na raiz).
func SplitRel(rel string) (dir, file string) {
	dir, file = path.Split(rel)
	return strings.TrimSuffix(dir, "/"), file
}

// DetectWpdZtr confere o magic WPD e devolve o PRIMEIRO registro com extensao
// "ztr" (o texto dentro do container) e os bytes dele.
func DetectWpdZtr(raw []byte) (wpd.Record, []byte, bool) {
	f, err := wpd.Read(raw)
	if err != nil {
		return wpd.Record{}, nil, false
	}
	for _, r := range f.Header.Records {
		if !strings.EqualFold(r.Extension, "ztr") {
			continue
		}
		data, ok := f.ExtractRecord(r.Name, r.Extension)
		if !ok {
			return wpd.Record{}, nil, false
		}
		return r, data, true
	}
	return wpd.Record{}, nil, false
}

// readWpdTable le o cabecalho (16 bytes) e a tabela de registros (32*n bytes)
// de um .bin WPD: DUAS leituras, nunca o arquivo inteiro. E o que permite
// varrer thousands de containers sem le-los por completo.
func readWpdTable(path string) (*wpd.Header, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var head [wpd.HeaderOffset]byte
	if _, err := io.ReadFull(f, head[:]); err != nil {
		return nil, fmt.Errorf("wpd: cabecalho curto: %w", err)
	}
	magic := binary.BigEndian.Uint32(head[0:4])
	if magic != wpd.Magic {
		return nil, fmt.Errorf("wpd: magic %#x, esperado %#x", magic, wpd.Magic)
	}
	total := binary.BigEndian.Uint32(head[4:8])
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	tableLen := int64(total) * wpd.RecordSize
	if tableLen > info.Size() {
		return nil, fmt.Errorf("wpd: tabela de %d registros excede o arquivo", total)
	}
	table := make([]byte, tableLen)
	if _, err := io.ReadFull(f, table); err != nil {
		return nil, fmt.Errorf("wpd: tabela de registros truncada: %w", err)
	}
	return wpd.ReadTable(append(head[:], table...))
}

// wpdHasZtr diz se o container tem registro de texto.
func wpdHasZtr(h *wpd.Header) bool {
	for _, r := range h.Records {
		if strings.EqualFold(r.Extension, "ztr") {
			return true
		}
	}
	return false
}

// DetectContainer diz o tipo do arquivo de texto: "ztr" (texto solto) ou
// "wpd" (container com registro .ztr). found=false quando o arquivo nao e
// texto (extensao outra, ou .bin sem container WPD).
func DetectContainer(path, rel string) (string, bool) {
	switch strings.ToLower(filepath.Ext(rel)) {
	case ".ztr":
		return "ztr", true
	case ".bin":
		h, err := readWpdTable(path)
		if err != nil || !wpdHasZtr(h) {
			return "", false
		}
		return "wpd", true
	}
	return "", false
}

// BuildUnit monta a unidade a partir dos arquivos coletados no diretorio,
// usando o idioma fonte configurado como primario. Sem arquivo do source nao
// ha primario: a unidade nao e editavel (e nao entra na arvore).
func BuildUnit(env *common.Env, dir, base string, files map[string]UnitFile, typ, kind string) *TextUnit {
	return BuildUnitSource(dir, base, files, typ, kind, env.DefaultLanguage())
}

// BuildUnitSource e o BuildUnit com o idioma fonte explicito. O filelist usa
// esta variante para continuar abrindo unidades que nao tem o source da
// config (fonte de consulta): o idioma clicado vira o primario daquela
// leitura, e o editor o trata como referencia somente-leitura.
func BuildUnitSource(dir, base string, files map[string]UnitFile, typ, kind, sourceLang string) *TextUnit {
	u := &TextUnit{
		ID:      UnitID(dir, base),
		Dir:     dir,
		Base:    base,
		Label:   base,
		Type:    typ,
		Kind:    kind,
		Files:   map[string]string{},
		Sources: files,
	}
	for lang, f := range files {
		u.Files[lang] = f.Rel
		if lang != "" {
			u.Langs = append(u.Langs, lang)
		}
	}
	sort.Slice(u.Langs, func(i, j int) bool {
		ri, rj := LangRank(u.Langs[i]), LangRank(u.Langs[j])
		if ri != rj {
			return ri < rj
		}
		return u.Langs[i] < u.Langs[j]
	})
	sourceLang = strings.ToLower(strings.TrimSpace(sourceLang))
	if sourceLang == "" {
		sourceLang = "us"
	}
	if primary, ok := files[sourceLang]; ok {
		u.Primary = primary.Rel
		u.Container = primary.Container
		u.PrimaryLang = sourceLang
	}
	return u
}

// Summary converte a unidade no sumario que vai para a UI.
func (u *TextUnit) Summary(partID string) white.TextUnitSummary {
	langs := u.Langs
	if langs == nil {
		langs = []string{}
	}
	return white.TextUnitSummary{
		ID:        u.ID,
		Key:       partID + "/" + u.ID,
		Label:     u.Label,
		Type:      u.Type,
		Kind:      u.Kind,
		Langs:     langs,
		Primary:   u.Primary,
		Files:     u.Files,
		Container: u.Container,
	}
}

// UnitScope separa o id da unidade em (diretorio, nome-base).
//
// O último segmento do id É o nome-base (o id é sempre "<dir>/<base>"): ele
// não é reprocessado, senão um nome com duas extensões ("x.win32.bin") não
// voltaria para a mesma base.
func UnitScope(id string) (dir, base string, err error) {
	id = strings.Trim(strings.TrimSpace(id), "/")
	if id == "" {
		return "", "", fmt.Errorf("id vazio")
	}
	dir, base = SplitRel(id)
	if base == "" {
		return "", "", fmt.Errorf("id vazio")
	}
	return dir, base, nil
}

// BuildResolvedUnit monta a unidade a partir dos arquivos coletados e
// valida o primario (sem "_us" a unidade não é editável).
func BuildResolvedUnit(env *common.Env, id, dir, base string, files map[string]UnitFile, p parts.Part) (*TextUnit, error) {
	return BuildResolvedUnitSource(id, dir, base, files, p, env.DefaultLanguage())
}

// BuildResolvedUnitSource é BuildResolvedUnit com o idioma fonte explícito
// (evita reler a config por unidade em varreduras em lote).
func BuildResolvedUnitSource(id, dir, base string, files map[string]UnitFile, p parts.Part, sourceLang string) (*TextUnit, error) {
	if len(files) == 0 {
		return nil, fmt.Errorf("unidade de texto não encontrada: %s", id)
	}
	u := BuildUnitSource(dir, base, files, "", p.TextKind(id), sourceLang)
	if u.Primary == "" {
		return nil, fmt.Errorf("unidade de texto sem arquivo _%s: %s", sourceLang, id)
	}
	return u, nil
}

// ReadUnitFile le o arquivo de uma unidade e devolve os BYTES DO TEXTO: o
// .ztr solto ou o registro .ztr dentro do container WPD.
func ReadUnitFile(u *TextUnit, lang string) ([]byte, error) {
	return ReadUnitFileWithCache(u, lang, nil)
}

// ReadUnitFileWithCache é ReadUnitFile usando um cache de white bins aberto
// (nil = comportamento antigo, abre/fecha o container por leitura).
func ReadUnitFileWithCache(u *TextUnit, lang string, cache *whitebin.ReaderCache) ([]byte, error) {
	f, ok := u.Sources[lang]
	if !ok {
		return nil, fmt.Errorf("arquivo ausente na unidade %s: %s", u.ID, lang)
	}
	raw, err := ReadSourceWithCache(f.Source, cache)
	if err != nil {
		return nil, err
	}
	if f.Container != "wpd" {
		return raw, nil
	}
	_, data, ok := DetectWpdZtr(raw)
	if !ok {
		return nil, fmt.Errorf("%s: container WPD sem registro .ztr", f.Rel)
	}
	return data, nil
}

// ReadSource le os bytes de um arquivo de unidade: em data/partN ou no
// white bin (quando o arquivo não foi extraído para data/).
func ReadSource(src UnitSource) ([]byte, error) {
	return ReadSourceWithCache(src, nil)
}

// ReadSourceWithCache é ReadSource com um cache de white bins opcional.
func ReadSourceWithCache(src UnitSource, cache *whitebin.ReaderCache) ([]byte, error) {
	if src.IsDisk() {
		return os.ReadFile(filepath.Join(src.Root, filepath.FromSlash(src.Rel)))
	}
	if src.Bin != "" {
		if cache != nil {
			return cache.ExtractBytes(src.Bin, src.VPath, src.Coll)
		}
		return whitebin.ExtractBytes(src.Bin, src.VPath, src.Coll)
	}
	return nil, fmt.Errorf("sem fonte para %s", src.Rel)
}
