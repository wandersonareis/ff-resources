package builders

import (
	"testing"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
)

// A chave do export é o hash do `us` + a ocorrência POR ARQUIVO (desempata
// texto repetido) e leva o name quando a row tem um (objects/macro). Row sem
// fonte não ganha chave: o import dela cai no posicional.
func TestAssignSourceKeys(t *testing.T) {
	c := dto.Collection{
		"ev001": {
			Metadata: dto.Metadata{Key: "ffx/events/ev001/ev001.bin", ID: "ev001"},
			Rows: []dto.TextRow{
				{Index: 0, Source: "Same line"},
				{Index: 1, Source: "Same line"},
				{Index: 2, Source: "Other line"},
				{Index: 3},
				{Index: 4, Name: "game", Source: "Same line"},
			},
		},
		"command": {
			Metadata: dto.Metadata{Key: "ffx/battle/kernel/command.bin", ID: "command"},
			Rows: []dto.TextRow{
				{Index: 0, Source: "Same line"},
			},
		},
	}
	got := AssignSourceKeys(c)

	same := common.SourceKeyBase("Same line")
	other := common.SourceKeyBase("Other line")
	want := map[string][]string{
		// Ocorrência por (hash, name): o name "game" abre a própria contagem.
		"ev001":   {same + "#0", same + "#1", other + "#0", "", same + "#0|game"},
		// A contagem é POR ARQUIVO: o mesmo texto em outro binário volta a #0.
		"command": {same + "#0"},
	}
	for id, keys := range want {
		entry := got[id]
		if len(entry.Rows) != len(keys) {
			t.Fatalf("%s: rows=%d, queria %d", id, len(entry.Rows), len(keys))
		}
		for i, wantKey := range keys {
			if key := entry.Rows[i].Key; key != wantKey {
				t.Errorf("%s row %d: key=%q, queria %q", id, i, key, wantKey)
			}
		}
	}

	// O `{SPACE:...}` é padding de tela: não muda a chave da frase.
	spaced := AssignSourceKeys(dto.Collection{
		"ev002": {
			Metadata: dto.Metadata{Key: "ffx/events/ev002/ev002.bin", ID: "ev002"},
			Rows:     []dto.TextRow{{Index: 0, Source: "{SPACE:04}Same line"}},
		},
	})
	if key := spaced["ev002"].Rows[0].Key; key != same+"#0" {
		t.Errorf("padding mudou a chave: %q, queria %q", key, same+"#0")
	}

	// A entrada original não é mutada (o export segue com o DTO pristine).
	if c["ev001"].Rows[0].Key != "" {
		t.Errorf("AssignSourceKeys mutou a entrada: %q", c["ev001"].Rows[0].Key)
	}
}
