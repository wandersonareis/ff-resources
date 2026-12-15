package text

import (
	"strings"
	"testing"
	"time"

	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/shared/dto"
)

// A variante embutida no prefixo da chave separa as entradas no import:
// divergente do alvo da execução é ignorada com aviso; neutra (legado)
// vale para os dois alvos.
func TestAddCollectionVariantGate(t *testing.T) {
	mk := func(key string) dto.Collection {
		return dto.Collection{
			"a/txtres": {
				Metadata: dto.Metadata{Key: key, ID: "a/txtres"},
				Rows: []dto.TextRow{
					{Index: 0, Key: "k0", Name: "k0", Source: "orig", Target: "traduzido"},
				},
			},
		}
	}
	newAcc := func() *textImportAccumulator {
		return &textImportAccumulator{
			units: map[string]*textImportUnit{},
			files: map[string]bool{},
		}
	}
	p := parts.Get("part1")

	acc := newAcc()
	added := acc.addCollection("part1", p, mk("part1_c/a/txtres"), "f.json", "f.json", time.Now(), nil, "u")
	if added {
		t.Fatal("entrada da variante c não deveria entrar na execução u")
	}
	if len(acc.warnings) == 0 || !strings.Contains(strings.ToLower(acc.warnings[0]), "variante c") {
		t.Fatalf("esperado aviso de variante: %v", acc.warnings)
	}

	acc = newAcc()
	added = acc.addCollection("part1", p, mk("part1_c/a/txtres"), "f.json", "f.json", time.Now(), nil, "c")
	if !added {
		t.Fatalf("entrada da variante c deveria entrar na execução c (avisos: %v)", acc.warnings)
	}

	// Neutra (legado): entra nos dois alvos.
	acc = newAcc()
	added = acc.addCollection("part1", p, mk("part1/a/txtres"), "f.json", "f.json", time.Now(), nil, "u")
	if !added {
		t.Fatalf("entrada neutra deveria entrar na execução u (avisos: %v)", acc.warnings)
	}
}
