package artifact

// DEDUPE/DUPE de artefato de texto do FF13: operações arquivo→arquivo que
// reorganizam as refs "$hash" do próprio artefato, sem tocar no domínio do
// jogo.
//
//	DEDUPE — lê o artefato (as refs são expandidas) e reescreve colapsando o
//	         texto repetido do idioma fonte em "$hash".
//	DUPE   — lê o artefato e reescreve com TODO o texto literal, expandindo as
//	         refs existentes.
//
// Aceita JSON, Strings, CSV e XLSX (os formatos com refs de hash); PO fica de
// fora. A saída é dedupe_<nome> / dupe_<nome> ao lado da entrada. O par
// source/target declarado no artefato é preservado; artefatos v1/PO antigo
// usam o par da configuração.

import (
	"ffresources/internal/families/white/profile/common"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/white/service/text"
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
)

const (
	// ArtifactPrefixDedupe prefixa a saída do dedupe.
	ArtifactPrefixDedupe = "dedupe_"
	// ArtifactPrefixDupe prefixa a saída do dupe.
	ArtifactPrefixDupe = "dupe_"
)

// ArtifactOpResult descreve o resultado de Dedupe/Dupe.
type ArtifactOpResult struct {
	Input       string `json:"input"`
	Output      string `json:"output"`
	Overwritten bool   `json:"overwritten"`
	// FromVersion/ToVersion: versões de formato da origem e da saída
	// (transparência do "v1 sobe para a atual").
	FromVersion int `json:"from_version"`
	ToVersion   int `json:"to_version"`
	// Variant é a variante de áudio carimbada na saída ("" = neutra).
	Variant string `json:"variant,omitempty"`
}

// ArtifactProbeResult é a leitura prévia do atalho: o menu usa para o
// aviso de incompatibilidade (outro app) e para a escolha de versão
// ANTES de gravar.
type ArtifactProbeResult struct {
	Format      string `json:"format"`
	FromVersion int    `json:"from_version"`
	Compatible  bool   `json:"compatible"`
	// Variant é a variante de áudio já declarada (chave ou nome do
	// arquivo); VariantResolved=false quando nem chave nem nome declaram
	// — aí o menu pergunta u/c (a/v) antes de gravar. Part é a part da
	// chave (para os rótulos das escolhas).
	Variant            string `json:"variant,omitempty"`
	VariantResolved    bool   `json:"variant_resolved"`
	NeedsVariantChoice bool   `json:"needs_variant_choice"`
	Part               string `json:"part,omitempty"`
	DefaultVariant     string `json:"default_variant,omitempty"`
}

// ArtifactPrefixedPath devolve o caminho de saída com o prefixo, na mesma
// pasta e com a mesma extensão da entrada.
func ArtifactPrefixedPath(path, prefix string) string {
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(filepath.Base(path), ext)
	return filepath.Join(filepath.Dir(path), prefix+base+ext)
}

// DedupeArtifact colapsa o texto repetido do idioma fonte em refs "$hash".
// writeVersion segue a política das ferramentas avulsas: 0 = manter a
// versão da entrada (v1 sobe para a atual); explícito nunca rebaixa.
// variant força a variante de áudio carimbada ("" = a declarada ou a
// resolvida do perfil) — o menu pergunta quando a entrada é neutra.
func (s *ArtifactService) DedupeArtifact(path string, writeVersion int, variant string) (ArtifactOpResult, error) {
	return (ArtifactService{}).artifactOp(path, ArtifactPrefixDedupe, false, writeVersion, variant)
}

// DupeArtifact resolve as refs "$hash" de volta ao texto completo.
func (s *ArtifactService) DupeArtifact(path string, writeVersion int, variant string) (ArtifactOpResult, error) {
	return (ArtifactService{}).artifactOp(path, ArtifactPrefixDupe, true, writeVersion, variant)
}

// ProbeDedupe é a leitura prévia do menu (formato, versão, guarda de app
// e resolução de variante).
func (s *ArtifactService) ProbeDedupe(path string) (ArtifactProbeResult, error) {
	env := s.env()
	c, info, opts, ext, err := readDedupe(env, path)
	probe := ArtifactProbeResult{Format: ext}
	if err != nil {
		return probe, err
	}
	probe.FromVersion = dedupeFromVersion(info)
	probe.Compatible = formatters.CollectionCompatible(c, opts.ArtifactKeyPrefixes)
	// Variante declarada: chave manda; nome do arquivo é o fallback.
	for _, id := range c.SortedKeys() {
		_, part, v := dto.VariantOfKey(c[id].Metadata.Key)
		probe.Part = part
		if v != "" {
			probe.Variant = v
			probe.VariantResolved = true
			break
		}
	}
	if !probe.VariantResolved {
		if probe.Part != "" {
			if v := formatters.VariantFromFilename(path, probe.Part); v != "" {
				probe.Variant = v
				probe.VariantResolved = true
			}
		}
	}
	if probe.Part != "" && opts.VariantFor != nil {
		probe.DefaultVariant = opts.VariantFor(probe.Part)
	}
	// Só pede escolha quando a part tem variantes E nada foi resolvido:
	// o atalho nunca emite neutro num artefato variantado por natureza.
	probe.NeedsVariantChoice = !probe.VariantResolved && strings.HasPrefix(probe.Part, "part")
	return probe, nil
}

// readDedupe é a leitura comum do atalho (probe e execução).
func readDedupe(env *common.Env, path string) (dto.Collection, formatters.DocumentInfo, formatters.Options, string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, formatters.DocumentInfo{}, formatters.Options{}, "", fmt.Errorf("artefato vazio")
	}
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
	switch ext {
	case "json", "strings", "csv", "xlsx":
	case "po":
		return nil, formatters.DocumentInfo{}, formatters.Options{}, ext, fmt.Errorf("PO não usa refs de hash; Dedupe/Dupe não se aplica")
	default:
		return nil, formatters.DocumentInfo{}, formatters.Options{}, ext, fmt.Errorf("formato não suportado: .%s (use .json, .strings, .csv ou .xlsx)", ext)
	}
	f, ok := formatters.Get(ext)
	if !ok {
		return nil, formatters.DocumentInfo{}, formatters.Options{}, ext, fmt.Errorf("formatter %s não registrado", ext)
	}
	opts := text.TextArtifactOptions(env)
	// O utilitário não pertence a uma part; o par vem do documento quando ele
	// declara, senão da configuração (v1/PO antigo).
	opts.StrictSource = false
	c, info, err := formatters.ReadInfo(f, path, opts)
	if err != nil {
		return nil, formatters.DocumentInfo{}, opts, ext, err
	}
	if len(c) == 0 {
		return nil, formatters.DocumentInfo{}, opts, ext, fmt.Errorf("arquivo sem entradas")
	}
	if info.Declared {
		opts.SourceLang = info.SourceLang
		opts.TargetLang = info.TargetLang
		opts.TargetLanguageName = info.TargetLang
	}
	// v4 tabular: o metadata só traz o path do gtk1; a part/variante da
	// chave completam o prefixo que a guarda de app e o probe esperam.
	text.StampEntryScopeFromTextKey(c)
	return c, info, opts, ext, nil
}

func dedupeFromVersion(info formatters.DocumentInfo) int {
	if info.FormatVersion == 0 {
		return 1
	}
	return info.FormatVersion
}

func (ArtifactService) artifactOp(path, prefix string, disableDedup bool, writeVersion int, variant string) (ArtifactOpResult, error) {
	env := ArtifactService{}.env()
	outcome := ArtifactOpResult{Input: path}
	c, info, opts, ext, err := readDedupe(env, path)
	if err != nil {
		return outcome, err
	}
	fromVersion := dedupeFromVersion(info)
	outcome.FromVersion = fromVersion
	if !formatters.CollectionCompatible(c, opts.ArtifactKeyPrefixes) {
		return outcome, fmt.Errorf("artefato incompatível com este app")
	}
	opts.DisableDedup = disableDedup
	opts.WriteVersion = formatters.OutputVersion(fromVersion, writeVersion)
	outcome.ToVersion = opts.WriteVersion
	// Carimbo de variante: o atalho nunca emite neutro — resolve pelo
	// perfil (nome do arquivo -> VariantFor) ou força a escolha do menu.
	formatters.StampVariants(c, opts, path)
	if v := strings.ToLower(strings.TrimSpace(variant)); v != "" {
		for id, entry := range c {
			entry.Metadata.Key = dto.WithVariantPrefix(entry.Metadata.Key, v)
			c[id] = entry
		}
	}
	outcome.Variant = formatters.UniformVariant(c)

	f, _ := formatters.Get(ext)
	target := ArtifactPrefixedPath(path, prefix)
	_, statErr := os.Stat(target)
	outcome.Overwritten = statErr == nil

	if _, err := formatters.NewWriter(f, c, target, opts).Write(); err != nil {
		return outcome, err
	}
	outcome.Output = target
	return outcome, nil
}
