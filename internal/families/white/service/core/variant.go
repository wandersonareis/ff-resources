package core

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/parts"
)

// ErrNeutralReadOnly marca a raiz NEUTRA (sem sigla de áudio) como somente
// leitura de legado: nenhum fluxo novo cria nem grava nela. A leitura de
// artefatos antigos continua permitida.
var ErrNeutralReadOnly = errors.New("raiz neutra é somente leitura de legado")

// SourceNeutral é a fonte sem sigla (caminho atual). Ela pode preencher os
// dois áudios, mas perde para a sigla do alvo quando esta existe.
const SourceNeutral = "neutral"

// IsNeutralSource normaliza a fonte neutra. Vazio também é neutro para
// compatibilidade com chamadas antigas.
func IsNeutralSource(v string) bool {
	v = strings.ToLower(strings.TrimSpace(v))
	return v == "" || v == SourceNeutral
}

// UnitVariant devolve a sigla de áudio da UNIDADE (a primeira fonte que a
// declara). "" quando nenhuma fonte do filelist a informa.
func UnitVariant(unit *TextUnit) string {
	if unit == nil {
		return ""
	}
	for _, lang := range unit.Langs {
		if src, ok := unit.Sources[lang]; ok && src.Source.Variant != "" {
			return src.Source.Variant
		}
	}
	return ""
}

// VariantReadCandidates devolve as raízes de leitura em ordem: a variante
// pedida (quando real) e o neutro como LEGADO. Nunca duplica e nunca cria.
func VariantReadCandidates(env *common.Env, part, variant string) []string {
	out := []string{}
	if v, err := NormalizeSourceVariant(env, part, variant); err == nil && v != SourceNeutral {
		out = append(out, v)
	}
	return append(out, SourceNeutral)
}

// NormalizeSourceVariant valida uma fonte (neutral ou sigla real da part).
func NormalizeSourceVariant(env *common.Env, part, variant string) (string, error) {
	v := strings.ToLower(strings.TrimSpace(variant))
	if IsNeutralSource(v) {
		return SourceNeutral, nil
	}
	p := parts.Get(part)
	if slices.Contains(p.Siglas(env.Platform()), v) {
		return v, nil
	}
	return "", fmt.Errorf("variante de áudio inválida para %s: %q", part, variant)
}

// RequireSourceVariant normaliza uma fonte para GRAVAÇÃO: o neutro é
// recusado (ErrNeutralReadOnly), porque só existe como leitura de legado.
func RequireSourceVariant(env *common.Env, part, variant string) (string, error) {
	source, err := NormalizeSourceVariant(env, part, variant)
	if err != nil {
		return "", err
	}
	if IsNeutralSource(source) {
		return "", ErrNeutralReadOnly
	}
	return source, nil
}

// TargetRunVariants é o alvo de execução para um arquivo único. Fonte neutra é
// LEGADO de leitura: o plano roda uma vez por sigla alvo da part, nunca no
// neutro. Fonte com sigla roda só naquele alvo.
func TargetRunVariants(env *common.Env, part, path string) []string {
	source := SourceVariantForPath(env, part, path)
	if IsNeutralSource(source) {
		return append([]string(nil), parts.Get(part).Siglas(env.Platform())...)
	}
	return []string{source}
}

// NodeTargetVariant resolve o alvo explícito de um import por nó. A sigla é
// OBRIGATÓRIA: não existe gravação neutra (o neutro é só leitura de legado).
func NodeTargetVariant(part, variant string) (string, error) {
	v := strings.ToLower(strings.TrimSpace(variant))
	if v == "" {
		return "", fmt.Errorf("variante de áudio obrigatória para o nó: %w", ErrNeutralReadOnly)
	}
	if parts.Get(part).SiglaLanguage(v) == "" {
		return "", fmt.Errorf("variante de áudio inválida para o nó: %q", variant)
	}
	return v, nil
}

func EnsureNodeSource(env *common.Env, part, target, path string) error {
	if target == "" {
		return nil
	}
	src := SourceVariantForPath(env, part, path)
	if !IsNeutralSource(src) && !strings.EqualFold(src, target) {
		return fmt.Errorf("a fonte %s não se aplica ao filelist de áudio %s", src, target)
	}
	return nil
}

func VariantRelKey(variant, rel string) string {
	return strings.ToLower(strings.TrimSpace(variant)) + "|" + strings.ToLower(filepath.ToSlash(rel))
}

// TargetVariantsForSource devolve os alvos de uma fonte. Neutro = os dois
// áudios; sigla = apenas ela mesma.
func TargetVariantsForSource(env *common.Env, part, source string) []string {
	if IsNeutralSource(source) {
		return append([]string(nil), parts.Get(part).Siglas(env.Platform())...)
	}
	return []string{strings.ToLower(strings.TrimSpace(source))}
}

// ResolveTargetSources aplica a precedência por fonte inteira: a sigla do
// alvo, se selecionada, vence; senão o neutro. nil = chamada antiga (neutro).
func ResolveTargetSources(env *common.Env, part string, sources []string) (map[string]string, error) {
	p := parts.Get(part)
	if sources == nil {
		out := map[string]string{}
		for _, target := range p.Siglas(env.Platform()) {
			out[target] = SourceNeutral
		}
		return out, nil
	}
	selected := map[string]bool{}
	for _, source := range sources {
		v, err := NormalizeSourceVariant(env, part, source)
		if err != nil {
			return nil, err
		}
		selected[v] = true
	}
	if len(selected) == 0 {
		return nil, fmt.Errorf("nenhuma fonte selecionada")
	}
	out := map[string]string{}
	for _, target := range p.Siglas(env.Platform()) {
		if selected[target] {
			out[target] = target
		} else if selected[SourceNeutral] {
			out[target] = SourceNeutral
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("nenhuma fonte se aplica aos filelists de áudio de %s", part)
	}
	return out, nil
}

// ResolveNodeSource resolve a fonte para um nó explícito. O neutro é permitido;
// uma sigla diferente do nó é recusada (nunca redirecionada).
func ResolveNodeSource(env *common.Env, part, target string, sources []string) (string, error) {
	p := parts.Get(part)
	target = strings.ToLower(strings.TrimSpace(target))
	if p.SiglaLanguage(target) == "" {
		return "", fmt.Errorf("variante de áudio inválida para o nó: %q", target)
	}
	if sources == nil {
		return SourceNeutral, nil
	}
	selected := map[string]bool{}
	for _, source := range sources {
		v, err := NormalizeSourceVariant(env, part, source)
		if err != nil {
			return "", err
		}
		selected[v] = true
	}
	if selected[target] {
		return target, nil
	}
	if selected[SourceNeutral] {
		return SourceNeutral, nil
	}
	if len(selected) > 0 {
		return "", fmt.Errorf("a fonte selecionada não se aplica ao filelist de áudio %s", target)
	}
	return "", fmt.Errorf("nenhuma fonte selecionada")
}

// IndexVariant devolve a sigla real do índice de disco raiz. Índices embutidos
// herdam a variante do pai.
func IndexVariant(env *common.Env, p parts.Part, idx *FilelistIndex) string {
	for idx != nil && idx.Level > 0 {
		idx = idx.ParentIndex
	}
	if idx == nil {
		return ""
	}
	return p.SiglaOf(filepath.Base(idx.Path), env.Platform())
}

// PartRootVariant devolve a raiz de uma fonte para GRAVAÇÃO:
//   - sigla  -> irmão <base>/<part>_<sigla>, criado sob demanda;
//   - neutro -> ErrNeutralReadOnly (o neutro é só leitura de legado).
//
// Para LER o neutro legado use PartRootVariantPath.
func PartRootVariant(env *common.Env, kind, part, variant string) (string, error) {
	source, err := RequireSourceVariant(env, part, variant)
	if err != nil {
		return "", err
	}
	dir, err := PartRootVariantPath(env, kind, part, source)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// PartRootVariantPath calcula sem criar diretório. Aceita o neutro porque é a
// via de LEITURA do legado; quem grava usa PartRootVariant.
func PartRootVariantPath(env *common.Env, kind, part, variant string) (string, error) {
	part = common.NormalizePartID(part)
	source, err := NormalizeSourceVariant(env, part, variant)
	if err != nil {
		return "", err
	}
	base, err := env.DataRoot(kind)
	if err != nil {
		return "", err
	}
	if source == SourceNeutral {
		return filepath.Join(base, part), nil
	}
	return filepath.Join(base, part+parts.Get(part).VariantSuffix(source, env.Platform())), nil
}

// TranslatedTextRootVariant devolve <mods>/translated/text/<part> para neutro
// (LEITURA de legado) e <mods>/translated/text/<part>_<sigla> para uma fonte
// com sigla.
func TranslatedTextRootVariant(env *common.Env, part, variant string) string {
	part = common.NormalizePartID(part)
	source, err := NormalizeSourceVariant(env, part, variant)
	if err != nil {
		return ""
	}
	base := TranslatedTextBaseRoot(env)
	if base == "" {
		return ""
	}
	name := part
	if source != SourceNeutral {
		name += parts.Get(part).VariantSuffix(source, env.Platform())
	}
	return filepath.Join(base, name)
}

// TranslatedImagesRootVariant devolve a raiz de imagens de uma fonte: neutro
// é LEITURA de legado; sigla devolve <mods>/translated/images/<part>_<sigla>.
func TranslatedImagesRootVariant(env *common.Env, part, variant string) string {
	part = common.NormalizePartID(part)
	source, err := NormalizeSourceVariant(env, part, variant)
	if err != nil {
		return ""
	}
	base := TranslatedImagesRoot(env, part)
	if source == SourceNeutral || base == "" {
		return base
	}
	return base + parts.Get(part).VariantSuffix(source, env.Platform())
}
