// Package pointedtext implementa o import de TEXTO APONTADO do appmenu
// (/w/#text-import) para o FF13: um binário .ztr/.wpd/.bin avulso + o texto
// compatível (artefato json/strings/csv/xlsx/po), gravando a cópia em
// imported/ ao lado do binário. Nada aqui lê aba/part/plataforma ativa nem a
// árvore do jogo: o pareamento é pelo caminho/unidade do binário + gtk1/
// metadata do artefato (múltiplas versões/plataformas são só informação).
package pointedtext

import (
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/textkey"
)

var textBinaryExts = map[string]bool{
	".ztr": true,
	".wpd": true,
	".bin": true,
}

// IsTextBinaryExt diz se a extensão é de binário de texto do FF13.
func isTextBinaryExt(path string) bool {
	return textBinaryExts[strings.ToLower(filepath.Ext(path))]
}

// isTextArtifactExt diz se a extensão é de artefato de texto suportado.
func isTextArtifactExt(path string) bool {
	switch strings.ToLower(strings.TrimPrefix(filepath.Ext(path), ".")) {
	case "json", "strings", "csv", "xlsx", "po":
		return true
	default:
		return false
	}
}

func artifactFormat(path string) string {
	return strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
}

// normalizePlatform unifica o vocabulário de plataforma (win32/pc → steam).
func normalizePlatform(p string) string {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "win32", "pc", "windows", "steam":
		return "steam"
	case "ps3":
		return "ps3"
	case "x360", "xbox360", "xbox 360":
		return "x360"
	case "common":
		return "common"
	default:
		return strings.ToLower(strings.TrimSpace(p))
	}
}

func parsePlatformSegment(seg string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(seg)) {
	case "win32", "pc", "windows", "steam":
		return "steam", true
	case "ps3":
		return "ps3", true
	case "x360":
		return "x360", true
	default:
		return "", false
	}
}

// parsePartSegment reconhece "partN" ou "partN_<variante>" (u/c/a/v).
func parsePartSegment(seg string) (part, variant string, ok bool) {
	s := strings.ToLower(strings.TrimSpace(seg))
	rest, found := strings.CutPrefix(s, "part")
	if !found || rest == "" {
		return "", "", false
	}
	base, v, hasVariant := rest, "", false
	if i := strings.LastIndexByte(rest, '_'); i > 0 && i == len(rest)-2 {
		cand := rest[i+1:]
		if cand == "u" || cand == "c" || cand == "a" || cand == "v" {
			base, v, hasVariant = rest[:i], cand, true
		}
	}
	if base == "" {
		return "", "", false
	}
	for i := 0; i < len(base); i++ {
		if base[i] < '0' || base[i] > '9' {
			return "", "", false
		}
	}
	if hasVariant {
		return "part" + base, v, true
	}
	return "part" + base, "", true
}

func cleanUnit(u string) string {
	u = filepath.ToSlash(strings.TrimSpace(u))
	return strings.Trim(u, "/")
}

func unitKey(u string) string {
	return strings.ToLower(cleanUnit(u))
}

// parseBinaryPath deriva part/variante/plataforma/unidade/idioma do caminho do
// binário, sem abrir o arquivo. Sem segmento de part, cai em part1 (neutro),
// como o export apontado.
func parseBinaryPath(path string) (part, variant, platform, unit, locale string) {
	part = "part1"
	slash := filepath.ToSlash(strings.TrimSpace(path))
	segs := strings.Split(slash, "/")
	partIdx := -1
	for i, seg := range segs {
		if p, v, ok := parsePartSegment(seg); ok {
			part, variant, partIdx = p, v, i
			break
		}
	}
	if partIdx >= 0 {
		for i := partIdx - 1; i >= 0; i-- {
			if pl, ok := parsePlatformSegment(segs[i]); ok {
				platform = pl
				break
			}
		}
	}
	var rel string
	if partIdx >= 0 && partIdx+1 < len(segs) {
		rel = strings.Join(segs[partIdx+1:], "/")
	} else {
		rel = segs[len(segs)-1]
	}
	dir := ""
	baseName := rel
	if i := strings.LastIndex(rel, "/"); i >= 0 {
		dir, baseName = rel[:i], rel[i+1:]
	}
	base, lang := coreParseUnitFileName(baseName)
	locale = lang
	if locale == "" {
		locale = "us"
	}
	if dir != "" {
		unit = dir + "/" + base
	} else {
		unit = base
	}
	unit = cleanUnit(unit)
	return part, variant, platform, unit, locale
}

// coreParseUnitFileName replica core.ParseUnitFileName sem importar core aqui
// na camada de parse puro (a mesma regra: remove extensão e sufixo _lang).
func coreParseUnitFileName(name string) (base, lang string) {
	stem := strings.TrimSuffix(name, filepath.Ext(name))
	if i := strings.LastIndex(stem, "_"); i > 0 {
		cand := strings.ToLower(stem[i+1:])
		if isUnitLang(cand) {
			return stem[:i], cand
		}
	}
	return stem, ""
}

var unitLangs = map[string]bool{
	"us": true, "jp": true, "fr": true, "gr": true, "it": true, "sp": true,
	"uk": true, "kr": true, "ck": true, "ch": true, "cn": true, "de": true,
	"es": true, "br": true, "en": true, "ja": true,
}

func isUnitLang(code string) bool {
	return unitLangs[strings.ToLower(strings.TrimSpace(code))]
}

func fileSize(path string) int64 {
	if st, err := os.Stat(path); err == nil && !st.IsDir() {
		return st.Size()
	}
	return 0
}

// gtkInfoFromKey monta a info (somente leitura) do escopo de uma chave gtk1.
func gtkInfoFromKey(k textkey.Key) dto.PointedTextGtkInfo {
	info := dto.PointedTextGtkInfo{
		Title:    k.Title,
		Version:  k.Version,
		Platform: normalizePlatform(k.Platform),
		Part:     k.Part,
		Variant:  k.Variant,
		Locales:  nil,
		Src:      derefString(k.Src),
		Dst:      derefString(k.Dst),
	}
	if k.Locale != "" {
		info.Locales = []string{k.Locale}
	}
	info.Label = gtkLabel(info)
	return info
}

func derefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func gtkLabel(i dto.PointedTextGtkInfo) string {
	parts := make([]string, 0, 6)
	for _, s := range []string{i.Title, i.Version, i.Platform, i.Part, i.Variant} {
		if s != "" {
			parts = append(parts, s)
		}
	}
	if i.Src != "" || i.Dst != "" {
		parts = append(parts, i.Src+"→"+i.Dst)
	}
	return strings.Join(parts, " · ")
}

// mergeGtkInfo acumula escopos de gtk (mesmo escopo = locale/pares fundidos)
// em uma lista determinística.
func mergeGtkInfo(list []dto.PointedTextGtkInfo, seen map[string]int, infos ...dto.PointedTextGtkInfo) []dto.PointedTextGtkInfo {
	for _, in := range infos {
		if in.Label == "" && in.Title == "" && in.Version == "" && in.Platform == "" && in.Part == "" && in.Variant == "" {
			continue
		}
		if in.Locales != nil {
			sortStrings(in.Locales)
		}
		key := strings.Join([]string{in.Title, in.Version, in.Platform, in.Part, in.Variant, in.Src, in.Dst}, "|")
		if idx, ok := seen[key]; ok {
			list[idx].Locales = appendUniqueStrings(list[idx].Locales, in.Locales...)
			continue
		}
		seen[key] = len(list)
		list = append(list, in)
	}
	return list
}

func appendUniqueStrings(base []string, add ...string) []string {
	seen := make(map[string]bool, len(base))
	for _, s := range base {
		seen[s] = true
	}
	for _, s := range add {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		base = append(base, s)
	}
	sortStrings(base)
	return base
}

func sortStrings(sl []string) {
	for i := 1; i < len(sl); i++ {
		for j := i; j > 0 && sl[j] < sl[j-1]; j-- {
			sl[j], sl[j-1] = sl[j-1], sl[j]
		}
	}
}

func addUnique(list *[]string, vals ...string) {
	for _, v := range vals {
		if v == "" {
			continue
		}
		found := false
		for _, x := range *list {
			if x == v {
				found = true
				break
			}
		}
		if !found {
			*list = append(*list, v)
		}
	}
}
