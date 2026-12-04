package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
)

// sourceNeutral é a fonte sem sigla (caminho atual). Ela pode preencher os
// dois áudios, mas perde para a sigla do alvo quando esta existe.
const sourceNeutral = "neutral"

// IsNeutralSource normaliza a fonte neutra. Vazio também é neutro para
// compatibilidade com chamadas antigas.
func IsNeutralSource(v string) bool {
	v = strings.ToLower(strings.TrimSpace(v))
	return v == "" || v == sourceNeutral
}

// NormalizeSourceVariant valida uma fonte (neutral ou sigla real da part).
func NormalizeSourceVariant(part, variant string) (string, error) {
	v := strings.ToLower(strings.TrimSpace(variant))
	if IsNeutralSource(v) {
		return sourceNeutral, nil
	}
	p := parts.Get(part)
	for _, sigla := range p.Siglas() {
		if v == sigla {
			return v, nil
		}
	}
	return "", fmt.Errorf("variante de áudio inválida para %s: %q", part, variant)
}

func TargetVariantsForPath(part, path string) []string {
	return TargetVariantsForSource(part, SourceVariantForPath(part, path))
}

// targetRunVariants é o alvo de execução para um arquivo único. Fonte neutra
// mantém o comportamento legado de um plano que insere nos dois filelists
// (InsertBlobs sem variante); fonte com sigla roda só naquele alvo.
func targetRunVariants(part, path string) []string {
	source := SourceVariantForPath(part, path)
	if IsNeutralSource(source) {
		return []string{""}
	}
	return []string{source}
}

// nodeTargetVariant resolve o alvo explícito de um import por nó. Chamadas
// antigas sem variante usam a primeira sigla da part (u/a), preservando o
// comportamento dos fixtures de filelistu/filelista.
func nodeTargetVariant(part, variant string) (string, error) {
	v := strings.ToLower(strings.TrimSpace(variant))
	if v == "" {
		// Chamada antiga/sem seletor: mantém o comportamento neutro legado.
		return "", nil
	}
	if parts.Get(part).SiglaLanguage(v) == "" {
		return "", fmt.Errorf("variante de áudio inválida para o nó: %q", variant)
	}
	return v, nil
}

func ensureNodeSource(part, target, path string) error {
	if target == "" {
		return nil
	}
	src := SourceVariantForPath(part, path)
	if !IsNeutralSource(src) && !strings.EqualFold(src, target) {
		return fmt.Errorf("a fonte %s não se aplica ao filelist de áudio %s", src, target)
	}
	return nil
}

func variantRelKey(variant, rel string) string {
	return strings.ToLower(strings.TrimSpace(variant)) + "|" + strings.ToLower(filepath.ToSlash(rel))
}

// TargetVariantsForSource devolve os alvos de uma fonte. Neutro = os dois
// áudios; sigla = apenas ela mesma.
func TargetVariantsForSource(part, source string) []string {
	if IsNeutralSource(source) {
		return append([]string(nil), parts.Get(part).Siglas()...)
	}
	return []string{strings.ToLower(strings.TrimSpace(source))}
}

// ResolveTargetSources aplica a precedência por fonte inteira: a sigla do
// alvo, se selecionada, vence; senão o neutro. nil = chamada antiga (neutro).
func ResolveTargetSources(part string, sources []string) (map[string]string, error) {
	p := parts.Get(part)
	if sources == nil {
		out := map[string]string{}
		for _, target := range p.Siglas() {
			out[target] = sourceNeutral
		}
		return out, nil
	}
	selected := map[string]bool{}
	for _, source := range sources {
		v, err := NormalizeSourceVariant(part, source)
		if err != nil {
			return nil, err
		}
		selected[v] = true
	}
	if len(selected) == 0 {
		return nil, fmt.Errorf("nenhuma fonte selecionada")
	}
	out := map[string]string{}
	for _, target := range p.Siglas() {
		if selected[target] {
			out[target] = target
		} else if selected[sourceNeutral] {
			out[target] = sourceNeutral
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("nenhuma fonte se aplica aos filelists de áudio de %s", part)
	}
	return out, nil
}

// ResolveNodeSource resolve a fonte para um nó explícito. O neutro é permitido;
// uma sigla diferente do nó é recusada (nunca redirecionada).
func ResolveNodeSource(part, target string, sources []string) (string, error) {
	p := parts.Get(part)
	target = strings.ToLower(strings.TrimSpace(target))
	if p.SiglaLanguage(target) == "" {
		return "", fmt.Errorf("variante de áudio inválida para o nó: %q", target)
	}
	if sources == nil {
		return sourceNeutral, nil
	}
	selected := map[string]bool{}
	for _, source := range sources {
		v, err := NormalizeSourceVariant(part, source)
		if err != nil {
			return "", err
		}
		selected[v] = true
	}
	if selected[target] {
		return target, nil
	}
	if selected[sourceNeutral] {
		return sourceNeutral, nil
	}
	if len(selected) > 0 {
		return "", fmt.Errorf("a fonte selecionada não se aplica ao filelist de áudio %s", target)
	}
	return "", fmt.Errorf("nenhuma fonte selecionada")
}

// IndexVariant devolve a sigla real do índice de disco raiz. Índices embutidos
// herdam a variante do pai.
func IndexVariant(p parts.Part, idx *FilelistIndex) string {
	for idx != nil && idx.Level > 0 {
		idx = idx.ParentIndex
	}
	if idx == nil {
		return ""
	}
	return p.SiglaOf(filepath.Base(idx.Path))
}

// PartRootVariant devolve a raiz de uma fonte:
//   - neutro -> PartRoot(kind, part) (caminho atual);
//   - sigla  -> irmão <base>/<part>_<sigla>, criado sob demanda.
func PartRootVariant(kind, part, variant string) (string, error) {
	dir, err := partRootVariantPath(kind, part, variant)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// partRootVariantPath calcula sem criar diretório.
func partRootVariantPath(kind, part, variant string) (string, error) {
	part = config.NormalizePart(part)
	source, err := NormalizeSourceVariant(part, variant)
	if err != nil {
		return "", err
	}
	base, err := config.DataRoot(kind)
	if err != nil {
		return "", err
	}
	if source == sourceNeutral {
		return filepath.Join(base, part), nil
	}
	return filepath.Join(base, part+parts.Get(part).VariantSuffix(source)), nil
}

// TranslatedTextRootVariant devolve <mods>/translated/text/<part> para neutro
// e <mods>/translated/text/<part>_<sigla> para uma fonte com sigla.
func TranslatedTextRootVariant(part, variant string) string {
	part = config.NormalizePart(part)
	source, err := NormalizeSourceVariant(part, variant)
	if err != nil {
		return ""
	}
	base := TranslatedTextBaseRoot()
	if base == "" {
		return ""
	}
	name := part
	if source != sourceNeutral {
		name += parts.Get(part).VariantSuffix(source)
	}
	return filepath.Join(base, name)
}

// TranslatedImagesRootVariant fica preparado para a etapa de imagens.
func TranslatedImagesRootVariant(part, variant string) string {
	part = config.NormalizePart(part)
	source, err := NormalizeSourceVariant(part, variant)
	if err != nil {
		return ""
	}
	base := TranslatedImagesRoot(part)
	if source == sourceNeutral || base == "" {
		return base
	}
	return base + parts.Get(part).VariantSuffix(source)
}
