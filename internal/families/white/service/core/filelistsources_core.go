package core

import (
	fl "ffresources/internal/families/white/codecs/filelist"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/parts"
)

// UnitSource diz de onde vêm os bytes de um arquivo de uma unidade.
type UnitSource struct {
	// Root: quando não é vazio, o arquivo está em <root>/<rel> (data/partN).
	Root string
	// Rel: caminho do arquivo relativo a data/partN — é o mesmo caminho do
	// mod em mods/partN.
	Rel string
	// Bin: quando não é vazio, o arquivo está no white bin (coll + vpath).
	Bin   string
	Coll  *fl.Collection
	VPath string
	// Variant é a sigla real do filelist de áudio (u/c/a/v).
	Variant string
}

// IsDisk diz se a fonte é um arquivo em disco (data/partN).
func (s UnitSource) IsDisk() bool { return s.Root != "" }

// SourceIndex é o mapa unidade -> idioma -> fonte, montado a partir dos
// índices da part.
type SourceIndex struct {
	// Units é a visão NEUTRA/PADRÃO (editor/busca): unidade -> idioma do texto
	// -> fonte, com a precedência histórica u antes de c.
	Units map[string]map[string]UnitSource
	// ByVariant é a visão por ÁUDIO: unidade -> sigla -> idioma do texto ->
	// fonte. Usada pelo import/insert quando a variante é explícita.
	ByVariant map[string]map[string]map[string]UnitSource
}

// UnitsOf devolve as fontes de uma unidade (idioma -> fonte).
func (s *SourceIndex) UnitsOf(id string) map[string]UnitSource {
	if s == nil {
		return nil
	}
	return s.Units[id]
}

// UnitsOfVariant devolve as fontes de uma unidade para um alvo de áudio.
// variant vazio cai na visão neutra/padrão.
func (s *SourceIndex) UnitsOfVariant(id, variant string) map[string]UnitSource {
	if s == nil {
		return nil
	}
	if variant == "" {
		return s.Units[id]
	}
	if byVar := s.ByVariant[id]; byVar != nil {
		if byLang := byVar[variant]; len(byLang) > 0 {
			return byLang
		}
	}
	return nil
}

// ZoneOfIndex devolve a zona de um índice (pelo nome do arquivo: "z000"),
// ou "" quando o índice é global.
func ZoneOfIndex(idx *FilelistIndex) string {
	if idx == nil {
		return ""
	}
	return common.ZoneIDOf(IndexNameOf(idx))
}

// IndexLanguageRank ordena os índices pela região: "u" (inglês) primeiro,
// depois "c" (japonês), depois o resto.
//
// p é a part: a convenção do par muda (part1/2 = "u"/"c", part3 = "a"/"v").
func IndexLanguageRank(env *common.Env, p parts.Part, idx *FilelistIndex) int {
	switch p.LanguageOf(IndexNameOf(idx), env.Platform()) {
	case common.LangU:
		return 0
	case common.LangC:
		return 1
	default:
		return 2
	}
}
