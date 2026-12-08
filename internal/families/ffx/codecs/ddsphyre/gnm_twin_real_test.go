package ddsphyre

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/platform/psarc"
)

// TestGnmMatchesDX11Twin compara o payload GNM desembaralhado com a textura
// DX11 gêmea da árvore PC. É a validação cruzada do layout contra um dado que
// o app já sabe ler (o PS3/GCM usa a mesma codificação de bloco do PS4).
//
//	FFX_PS4_ROOT=... FFX_PC_ROOT="F:\ff-resources\apps\ffx\bin\data" \
//	  go test ./internal/families/ffx/codecs/ddsphyre -run TestGnmMatchesDX11Twin
func TestGnmMatchesDX11Twin(t *testing.T) {
	ps4Root := strings.TrimSpace(os.Getenv("FFX_PS4_ROOT"))
	pcRoot := strings.TrimSpace(os.Getenv("FFX_PC_ROOT"))
	if ps4Root == "" || pcRoot == "" {
		t.Skip("FFX_PS4_ROOT/FFX_PC_ROOT não definidos")
	}
	parts := common.PS4PartPaths(ps4Root, common.GameVersionFFX)
	if len(parts) == 0 {
		t.Skipf("nenhuma parte FFX em %s", ps4Root)
	}
	a, err := psarc.Open(parts[0])
	if err != nil {
		t.Fatalf("psarc.Open: %v", err)
	}
	defer a.Close()

	cases := []struct {
		name string
		rel  string
	}{
		{"worldmap ARGB8", "ffx_data/gamedata/ps3data/menu_us/gnm/worldmap.dds.phyre"},
		{"font DXT5", "ffx_data/gamedata/ps3data/menu_us/base_ftc/gnm/font_0_0.dds.phyre"},
		{"shadow DXT5", "ffx_data/gamedata/ps3data/menu_us/base_ftc/gnm/shadow_0_0.dds.phyre"},
		{"battle DXT5", "ffx_data/gamedata/ps3data/menu_us/gnm/battle.dds.phyre"},
		{"event 4660640 DXT5", "ffx_data/gamedata/ps3data/event/obj/bl/bltz0000/tex/gnm/4660640_256_8.dds.phyre"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rawGNM, err := a.Read(tc.rel)
			if err != nil {
				t.Fatalf("Read GNM: %v", err)
			}
			gnm, err := Parse(rawGNM)
			if err != nil {
				t.Fatalf("Parse GNM: %v", err)
			}
			ddsGNM, err := gnm.ExtractToDDS()
			if err != nil {
				t.Fatalf("ExtractToDDS GNM: %v", err)
			}
			pcRel := strings.Replace(tc.rel, "/gnm/", "/d3d11/", 1)
			rawPC, err := os.ReadFile(filepath.Join(pcRoot, filepath.FromSlash(pcRel)))
			if err != nil {
				t.Fatalf("Read PC: %v", err)
			}
			pc, err := Parse(rawPC)
			if err != nil {
				t.Fatalf("Parse PC: %v", err)
			}
			ddsPC, err := pc.ExtractToDDS()
			if err != nil {
				t.Fatalf("ExtractToDDS PC: %v", err)
			}
			if gnm.Width != pc.Width || gnm.Height != pc.Height || gnm.Format != pc.Format {
				t.Fatalf("metadados divergem: GNM %dx%d %s × PC %dx%d %s",
					gnm.Width, gnm.Height, gnm.Format, pc.Width, pc.Height, pc.Format)
			}
			gp, pp := ddsGNM[128:], ddsPC[128:]
			if len(gp) != len(pp) {
				t.Fatalf("payload %d × %d", len(gp), len(pp))
			}
			// ARGB8 deve bater byte-a-byte (mesma codificação de pixel).
			// DXT5 pode ter blocos recomprimidos entre PC e PS4 (o multiconjunto
			// de blocos difere); a régua do layout é: todo bloco GNM cujo
			// conteúdo existe UMA vez no PC tem de estar na MESMA posição.
			// (Blocos repetidos não identificam posição e ficam fora da conta.)
			if gnm.Format == FormatARGB8 {
				if !bytes.Equal(gp, pp) {
					for i := 0; i < len(gp); i++ {
						if gp[i] != pp[i] {
							t.Fatalf("ARGB8 divergiu no byte %d (0x%02x != 0x%02x)", i, gp[i], pp[i])
						}
					}
				}
				return
			}
			pos := make(map[string]int, len(pp)/16)
			for i := 0; i+16 <= len(pp); i += 16 {
				k := string(pp[i : i+16])
				if _, ok := pos[k]; ok {
					pos[k] = -1 // repetido: não identifica posição
					continue
				}
				pos[k] = i / 16
			}
			uniqueCommon, misplaced, diffBlocks := 0, 0, 0
			blocks := len(gp) / 16
			for i := 0; i+16 <= len(gp); i += 16 {
				k := string(gp[i : i+16])
				p, ok := pos[k]
				if !ok {
					diffBlocks++ // conteúdo só no GNM (recompressão da plataforma)
					continue
				}
				if p < 0 {
					continue
				}
				uniqueCommon++
				if p != i/16 {
					misplaced++
				}
			}
			t.Logf("blocos=%d conteúdo-diferente=%d únicos-comuns=%d fora-de-lugar=%d",
				blocks, diffBlocks, uniqueCommon, misplaced)
			if uniqueCommon < 50 {
				t.Skipf("poucos blocos únicos comuns (%d) para validar o layout", uniqueCommon)
			}
			if misplaced*100 > uniqueCommon {
				t.Fatalf("%d/%d blocos únicos comuns fora da posição (> 1%%) — layout GNM suspeito",
					misplaced, uniqueCommon)
			}
		})
	}
}
