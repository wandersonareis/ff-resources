package formatters

import (
	"fmt"
	"strings"
)

func LanguagePairSuffix(source, target string) (string, error) {
	source = strings.ToLower(strings.TrimSpace(source))
	target = strings.ToLower(strings.TrimSpace(target))
	if err := validateLanguageCode(source); err != nil {
		return "", fmt.Errorf("source inválido: %w", err)
	}
	if err := validateLanguageCode(target); err != nil {
		return "", fmt.Errorf("target inválido: %w", err)
	}
	if source == target {
		return "", fmt.Errorf("source e target são o mesmo idioma (%q)", source)
	}
	return "_" + strings.ToUpper(source) + "_" + strings.ToUpper(target), nil
}

// ArtifactNameSpec é a especificação neutra do NOME canônico de um artefato
// de texto exportado — a convenção única dos apps:
//
//	[<Prefix>]<Base>[_<id>|_sel_<n>_<id1>]_all_localizations<LangSuffix>[_<Qualifier>]…[_<Platform>].<ext>
//
// O chamador (fachada do app) traduz os conceitos dele: Base física do kind
// (events/event/battletext/...), IDs do escopo pedido, LangSuffix de
// LanguagePairSuffix, Qualifiers ordenados do app (versão do jogo, part) e a
// Platform ativa. A plataforma vai SEMPRE por último, antes da extensão —
// é o que separa, dentro da pasta única exports/, artefatos que nasceram de
// fontes de plataformas diferentes. Plataforma é obrigatória no export
// canônico: sem ela, dois exports de origens distintas colidiriam no mesmo
// nome. PROIBIDO usar isto em imagens: o DDS é o artefato portátil (mesmos
// pixels nas plataformas) e o caminho dele é canônico, sem marca de
// plataforma — ver a fachada de imagens de cada app.
type ArtifactNameSpec struct {
	// Prefix marca a origem do artefato (ex.: "tree_" na seleção completa
	// da árvore); vazio no canônico.
	Prefix string
	// Base é o nome físico do artefato (já no singular/plural certo para o
	// escopo: o chamador decide "event" x "events").
	Base string
	// IDs é o escopo do pedido: vazio = tudo do Base (bulk); 1 = uma
	// entrada; >1 = subconjunto (_sel_<n>_<primeiro>).
	IDs []string
	// LangSuffix vem de LanguagePairSuffix ("_US_BR"); "" é o legado
	// sem par de idiomas (só construção de nomes de fallback de leitura).
	LangSuffix string
	// Qualifiers são os carimbos do app entre os idiomas e a plataforma,
	// na ordem dada (ex.: ["ffx2"], ["part1"]); "_" das bordas é ignorado.
	Qualifiers []string
	// Platform é a plataforma de origem ("steam", "ps3", "x360", ...);
	// "win32"/"pc" normalizam para "steam" (convenção dos dois apps).
	Platform string
}

// FileName monta o nome canônico do artefato com a extensão pedida
// ("" = ".json"; sem ponto inicial, o ponto é acrescentado).
func (s ArtifactNameSpec) FileName(ext string) (string, error) {
	base := strings.TrimSpace(s.Prefix + strings.TrimSpace(s.Base))
	if base == "" {
		return "", fmt.Errorf("nome do artefato sem base")
	}
	if strings.ContainsAny(base, "/\\ \t") {
		return "", fmt.Errorf("base do artefato inválida: %q", base)
	}
	if s.LangSuffix != "" && !strings.HasPrefix(s.LangSuffix, "_") {
		return "", fmt.Errorf("sufixo de idiomas deve começar com \"_\": %q", s.LangSuffix)
	}
	plat, err := PlatformSuffix(s.Platform)
	if err != nil {
		return "", err
	}
	scope, err := ScopeSegment(s.IDs)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString(base)
	b.WriteString(scope)
	b.WriteString("_all_localizations")
	b.WriteString(s.LangSuffix)
	for _, q := range s.Qualifiers {
		q = strings.Trim(strings.TrimSpace(q), "_")
		if q == "" {
			continue
		}
		if strings.ContainsAny(q, "/\\ \t") {
			return "", fmt.Errorf("qualificador do artefato inválido: %q", q)
		}
		b.WriteString("_" + q)
	}
	b.WriteString(plat)
	ext = strings.TrimSpace(ext)
	if ext == "" {
		ext = ".json"
	}
	if !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	b.WriteString(ext)
	return b.String(), nil
}

// ScopeSegment é o trecho de escopo do nome: "" (bulk), "_<id>" (uma
// entrada) ou "_sel_<n>_<id1>" (subconjunto). Exportado para as fachadas
// montarem nomes LEGADOS de fallback de leitura sem duplicar a regra.
func ScopeSegment(ids []string) (string, error) {
	switch len(ids) {
	case 0:
		return "", nil
	case 1:
		id := SanitizeArtifactID(ids[0])
		if id == "" {
			return "", fmt.Errorf("id vazio no escopo do artefato")
		}
		return "_" + id, nil
	default:
		first := SanitizeArtifactID(ids[0])
		if first == "" {
			return "", fmt.Errorf("id vazio no escopo do artefato")
		}
		return fmt.Sprintf("_sel_%d_%s", len(ids), first), nil
	}
}

// PlatformSegment normaliza o segmento de plataforma que entra no nome do
// artefato: minúsculas, "win32"/"pc" → "steam", e só [a-z0-9-] a partir de
// letra/dígito. É a ÚNICA normalização de plataforma do export — apps novos
// passam a string deles e herdam a convenção.
func PlatformSegment(platform string) (string, error) {
	p := strings.ToLower(strings.TrimSpace(platform))
	switch p {
	case "win32", "pc":
		return "steam", nil
	}
	if p == "" {
		return "", fmt.Errorf("plataforma vazia no nome do artefato")
	}
	for i, r := range p {
		ok := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || (r == '-' && i > 0)
		if !ok {
			return "", fmt.Errorf("segmento de plataforma inválido: %q", platform)
		}
	}
	return p, nil
}

// PlatformSuffix é PlatformSegment com o "_" inicial ("_ps3").
func PlatformSuffix(platform string) (string, error) {
	seg, err := PlatformSegment(platform)
	if err != nil {
		return "", err
	}
	return "_" + seg, nil
}

// SanitizeArtifactID troca os separadores do id do escopo por "_" — o id
// ("<dir>/<base>") nunca pode virar subpasta no nome do artefato.
func SanitizeArtifactID(id string) string {
	id = strings.TrimSpace(id)
	id = strings.ReplaceAll(id, "/", "_")
	id = strings.ReplaceAll(id, "\\", "_")
	return id
}

func validateLanguageCode(code string) error {
	if len(code) != 2 {
		return fmt.Errorf("use um código de 2 letras, recebeu %q", code)
	}
	for _, r := range code {
		if r < 'a' || r > 'z' {
			return fmt.Errorf("código %q deve conter apenas letras ASCII", code)
		}
	}
	return nil
}
