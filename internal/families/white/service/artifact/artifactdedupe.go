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
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/white/service/text"
	formatters "ffresources/internal/shared/artifact"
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
}

// ArtifactPrefixedPath devolve o caminho de saída com o prefixo, na mesma
// pasta e com a mesma extensão da entrada.
func ArtifactPrefixedPath(path, prefix string) string {
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(filepath.Base(path), ext)
	return filepath.Join(filepath.Dir(path), prefix+base+ext)
}

// DedupeArtifact colapsa o texto repetido do idioma fonte em refs "$hash".
func (s *ArtifactService) DedupeArtifact(path string) (ArtifactOpResult, error) {
	return (ArtifactService{}).artifactOp(path, ArtifactPrefixDedupe, false)
}

// DupeArtifact resolve as refs "$hash" de volta ao texto completo.
func (s *ArtifactService) DupeArtifact(path string) (ArtifactOpResult, error) {
	return (ArtifactService{}).artifactOp(path, ArtifactPrefixDupe, true)
}

func (ArtifactService) artifactOp(path, prefix string, disableDedup bool) (ArtifactOpResult, error) {
	outcome := ArtifactOpResult{Input: path}
	path = strings.TrimSpace(path)
	if path == "" {
		return outcome, fmt.Errorf("artefato vazio")
	}

	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
	switch ext {
	case "json", "strings", "csv", "xlsx":
	case "po":
		return outcome, fmt.Errorf("PO não usa refs de hash; Dedupe/Dupe não se aplica")
	default:
		return outcome, fmt.Errorf("formato não suportado: .%s (use .json, .strings, .csv ou .xlsx)", ext)
	}

	f, ok := formatters.Get(ext)
	if !ok {
		return outcome, fmt.Errorf("formatter %s não registrado", ext)
	}

	opts := text.TextArtifactOptions()
	// O utilitário não pertence a uma part; o par vem do documento quando ele
	// declara, senão da configuração (v1/PO antigo).
	opts.StrictSource = false

	c, info, err := formatters.ReadInfo(f, path, opts)
	if err != nil {
		return outcome, err
	}
	if len(c) == 0 {
		return outcome, fmt.Errorf("arquivo sem entradas")
	}
	if info.Declared {
		opts.SourceLang = info.SourceLang
		opts.TargetLang = info.TargetLang
		opts.TargetLanguageName = info.TargetLang
	}
	opts.DisableDedup = disableDedup

	target := ArtifactPrefixedPath(path, prefix)
	_, statErr := os.Stat(target)
	outcome.Overwritten = statErr == nil

	if _, err := formatters.NewWriter(f, c, target, opts).Write(); err != nil {
		return outcome, err
	}
	outcome.Output = target
	return outcome, nil
}
