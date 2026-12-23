package common

import (
	"testing"

	formatters "ffresources/internal/shared/artifact"
)

// A versão do formato sobrevive à normalização de legado: o import a usa
// para distinguir gtk1 (v4) do caminho SourceKey e um v4 nunca pode virar
// "legado" só por não declarar idiomas.
func TestLegacyArtifactInfoPreservesFormatVersion(t *testing.T) {
	got := LegacyArtifactInfo(formatters.DocumentInfo{FormatVersion: 4})
	if got.FormatVersion != 4 {
		t.Fatalf("format_version=%d, queria 4 preservada", got.FormatVersion)
	}
	if got.SourceLang != DefaultLocalization || got.TargetLang != LegacyTargetLocalization {
		t.Fatalf("par de idiomas = %s→%s, queria o legado", got.SourceLang, got.TargetLang)
	}

	declared := formatters.DocumentInfo{
		FormatVersion: 3, SourceLang: "us", TargetLang: "br", Declared: true,
	}
	if got := LegacyArtifactInfo(declared); got != declared {
		t.Fatalf("declarado = %+v, queria intacto %+v", got, declared)
	}
}
