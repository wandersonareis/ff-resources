package builders_test

import (
	"fmt"
	"os"
	"testing"

	"ffresources/internal/families/ffx/builders"
	ffxencoding "ffresources/internal/families/ffx/codecs/encoding"
	"ffresources/internal/families/ffx/codecs/macrodic"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
	"ffresources/testdata/fixtures"
)

// runPruneSimplifiedCase roda o caso do dicionário traduzido (macrodic com
// ponteiros "simplified" apontando para dentro do standard): o original
// (data/ shape: só rows "name") não tem essas linhas, a poda as remove e o
// rebuild grava o ponteiro simplified = standard.
//
// fromFixture distingue a origem do DTO: no fixture real a ausência de
// simplified distinto é condição do ambiente (SKIP — a regra do repo é nunca
// falhar por fixture); no sintético o caso é montado à mão e fantasmas == 0
// é bug do teste (FATAL).
func runPruneSimplifiedCase(t *testing.T, full dto.Collection, fromFixture bool) {
	t.Helper()

	// Original no shape de data/: as mesmas entradas, só as rows "name".
	original := make(dto.Collection, len(full))
	fantasmas := 0
	for id, entry := range full {
		rows := make([]dto.TextRow, 0, len(entry.Rows))
		for _, r := range entry.Rows {
			if r.Name != "name" {
				fantasmas++
				continue
			}
			rows = append(rows, r)
		}
		original[id] = dto.FileEntry{Metadata: entry.Metadata, Rows: rows}
	}
	if fantasmas == 0 {
		if fromFixture {
			t.Skip("fixture sem simplified distinto — não reproduz o caso")
		}
		t.Fatal("contêiner sintético sem simplified distinto — caso mal montado")
	}

	pruned, report, err := builders.PruneNotInOriginal(full, original)
	if err != nil {
		t.Fatalf("poda: %v", err)
	}
	total := 0
	for _, rows := range report {
		total += len(rows)
	}
	if total != fantasmas {
		t.Fatalf("relatório devia listar todas as %d órfãs, listou %d", fantasmas, total)
	}
	for _, entry := range pruned {
		for _, r := range entry.Rows {
			if r.Name != "name" {
				t.Fatalf("linha fantasma sobreviveu: %s/%d", r.Name, r.Index)
			}
		}
	}

	// Rebuild e releitura: nenhum ponteiro simplified pode continuar distinto.
	back, err := builders.RebuildMacroContainers(testEnv(common.GameVersionFFX2), common.GameVersionFFX2, pruned)
	if err != nil {
		t.Fatalf("rebuild: %v", err)
	}
	rc, ok := back["us"]
	if !ok || len(rc.Bytes) == 0 {
		t.Fatal("rebuild sem container us")
	}
	distintos := 0
	for i := range rc.ChunkOffsets {
		f, err := rc.FileAt(i)
		if err != nil {
			t.Fatalf("FileAt(%d): %v", i, err)
		}
		for _, seg := range f.Segments {
			if seg == nil {
				continue
			}
			if seg.SimplifiedNameOffset != seg.NameOffset {
				distintos++
			}
		}
	}
	if distintos != 0 {
		t.Fatalf("rebuild manteve %d ponteiro(s) simplified distinto(s)", distintos)
	}
}

// TestPruneDicionarioEliminaSimplifiedFantasmaSintetico roda o caso com um
// contêiner MACRODIC SINTÉTICO (metade das posições com simplified distinto):
// determinístico, sem depender de fixture. É a garantia permanente da poda.
func TestPruneDicionarioEliminaSimplifiedFantasmaSintetico(t *testing.T) {
	if err := ffxencoding.PrepareVersionCharsets(common.GameVersionFFX2); err != nil {
		t.Fatalf("preparar charsets: %v", err)
	}

	var segs []*macrodic.MacroDictionaryTextSegment
	for i := range 8 {
		name := []byte(fmt.Sprintf("char_%02d", i))
		simp := name
		if i%2 == 1 {
			// Simplified distinto: vira row "name_simplified" no DTO e
			// fantasma no original de shape data/.
			simp = []byte(fmt.Sprintf("char_%02d_alt", i))
		}
		segs = append(segs, &macrodic.MacroDictionaryTextSegment{
			NameBytes:           name,
			SimplifiedNameBytes: simp,
		})
	}
	raw, err := macrodic.BuildContainerBinary([]*macrodic.MacroDictionaryTextFile{{Segments: segs}})
	if err != nil {
		t.Fatalf("montar contêiner sintético: %v", err)
	}
	container, err := macrodic.NewMacroDictionaryBinaryFileFromBytes(testEnv(common.GameVersionFFX2), raw, "us", common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("parse do contêiner sintético: %v", err)
	}
	full, err := builders.BuildMacroDTOFromContainers(
		common.GameVersionFFX2,
		map[string]*macrodic.MacroDictionaryBinaryFile{"us": container},
		nil,
	)
	if err != nil {
		t.Fatalf("DTO do sintético: %v", err)
	}
	runPruneSimplifiedCase(t, full, false)
}

// TestPruneDicionarioEliminaSimplifiedFantasma roda o caso com o dicionário
// REAL do fixture (FFX-2 us). O fixture pode não ter simplified distinto —
// nesse caso o teste SKIPA (regra do repo: nunca falhar por fixture); a
// garantia permanente é o caso sintético acima.
func TestPruneDicionarioEliminaSimplifiedFantasma(t *testing.T) {
	raw, err := os.ReadFile(fixtures.Path("FFX-2", "binary", "ffx_ps2", "ffx2", "master", "new_uspc", "menu", "macrodic.dcp"))
	if err != nil {
		t.Skipf("fixture macrodic indisponível: %v", err)
	}
	if err := ffxencoding.PrepareVersionCharsets(common.GameVersionFFX2); err != nil {
		t.Fatalf("preparar charsets: %v", err)
	}
	base, err := macrodic.NewMacroDictionaryBinaryFileFromBytes(testEnv(common.GameVersionFFX2), raw, "us", common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("parse do fixture: %v", err)
	}
	full, err := builders.BuildMacroDTOFromContainers(
		common.GameVersionFFX2,
		map[string]*macrodic.MacroDictionaryBinaryFile{"us": base},
		nil,
	)
	if err != nil {
		t.Fatalf("DTO do traduzido: %v", err)
	}
	runPruneSimplifiedCase(t, full, true)
}
