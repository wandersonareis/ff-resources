package populate

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
)

func TestListRoundTrip(t *testing.T) {
	entries := []ListEntry{
		{Rel: "ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp", Size: 14625, Hash: 0x0123456789abcdef},
		{Rel: "ffx_data/gamedata/ps3data/lockit/ffx_loc_kit_ps3_us.bin", Size: 20137, Hash: 0xfedcba9876543210},
		{Rel: "ffx_ps2/ffx2/master/new_jppc/event/obj_ps3/az/azit0000/azit0000.bin", Size: 0, Hash: 0},
	}
	blob, err := EncodeList(entries)
	if err != nil {
		t.Fatalf("EncodeList: %v", err)
	}
	got, err := DecodeList(blob)
	if err != nil {
		t.Fatalf("DecodeList: %v", err)
	}
	if len(got) != len(entries) {
		t.Fatalf("entradas = %d, queria %d", len(got), len(entries))
	}
	// EncodeList ordena por Rel: ffx_data < ffx_ps2/ffx/ < ffx_ps2/ffx2/.
	wantOrdem := []string{entries[1].Rel, entries[0].Rel, entries[2].Rel}
	for i, want := range wantOrdem {
		if got[i].Rel != want {
			t.Fatalf("entrada %d = %q, queria %q (ordenacao)", i, got[i].Rel, want)
		}
	}
	if got[1].Size != 14625 || got[1].Hash != 0x0123456789abcdef {
		t.Fatalf("entrada macrodic = %+v", got[1])
	}
}

func TestListDuplicadaRecusa(t *testing.T) {
	dup := []ListEntry{{Rel: "a/b.bin", Size: 1, Hash: 1}, {Rel: "a/b.bin", Size: 2, Hash: 2}}
	if _, err := EncodeList(dup); err == nil {
		t.Fatal("EncodeList devia recusar entrada duplicada")
	}
}

// Blob adulterado (byte do payload virado, recomprimido) falha no checksum:
// a lista embutida é fail-closed, nunca "quase certa".
func TestListAdulteradaFalha(t *testing.T) {
	blob, err := EncodeList([]ListEntry{{Rel: "a/b.bin", Size: 3, Hash: 42}})
	if err != nil {
		t.Fatal(err)
	}
	r, err := gzip.NewReader(bytes.NewReader(blob))
	if err != nil {
		t.Fatal(err)
	}
	plain, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	plain[len(plain)-1] ^= 0xff
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	if _, err := w.Write(plain); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeList(buf.Bytes()); err == nil {
		t.Fatal("DecodeList devia falhar com checksum divergente")
	}
}

func TestListTruncadaFalha(t *testing.T) {
	blob, err := EncodeList([]ListEntry{{Rel: "a/b.bin", Size: 3, Hash: 42}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeList(blob[:len(blob)/2]); err == nil {
		t.Fatal("DecodeList devia falhar com blob truncado")
	}
	if _, err := DecodeList(nil); err == nil {
		t.Fatal("DecodeList devia falhar com blob vazio")
	}
}

// As quatro listas geradas e commitadas decodificam, estão ordenadas e têm
// o tamanho esperado de uma árvore de tradução (dezenas de milhares).
func TestLoadListEmbutida(t *testing.T) {
	for _, p := range []common.Platform{common.PlatformSteam, common.PlatformPS3, common.PlatformPS4, common.PlatformNSW} {
		entries, err := LoadList(p)
		if err != nil {
			t.Fatalf("LoadList(%s): %v", p, err)
		}
		if len(entries) < 7000 {
			t.Fatalf("LoadList(%s) = %d entradas, esperado milhares", p, len(entries))
		}
		for i := 1; i < len(entries); i++ {
			if entries[i-1].Rel >= entries[i].Rel {
				t.Fatalf("%s: lista fora de ordem em %d (%q >= %q)", p, i, entries[i-1].Rel, entries[i].Rel)
			}
		}
		// Só formatos compatíveis com o app: nada de runtime do jogo
		// (texlist.txt, cache .ftc) na lista congelada. .swf só na pasta
		// flash/ (fontes do menu especial do remaster, editáveis no JPEXS).
		for _, e := range entries {
			lower := strings.ToLower(e.Rel)
			for _, suf := range []string{".txt", ".ftc"} {
				if strings.HasSuffix(lower, suf) {
					t.Fatalf("%s: formato não-servível %q entrou na lista", p, e.Rel)
				}
			}
			if strings.HasSuffix(lower, ".swf") && !strings.Contains(lower, "/flash/") {
				t.Fatalf("%s: .swf fora da pasta flash entrou na lista: %q", p, e.Rel)
			}
			if strings.HasSuffix(lower, "texlist.txt") {
				t.Fatalf("%s: texlist.txt (runtime) entrou na lista", p)
			}
		}
	}
	steam, err := LoadList(common.PlatformSteam)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range steam {
		if e.Rel == "ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp" {
			found = true
			if e.Size == 0 {
				t.Fatal("macrodic steam com size 0 na lista")
			}
		}
	}
	if !found {
		t.Fatal("macrodic us do ffx não está na lista steam")
	}
}

func TestSteamCandidates(t *testing.T) {
	rel := "ffx_data/gamedata/ps3data/menu_us/d3d11/tex/a.dds.phyre"
	got := SteamCandidates(common.PlatformPS3, rel)
	if len(got) != 2 || !strings.Contains(got[0], "/gcm/") || got[1] != rel {
		t.Fatalf("candidates ps3 = %v", got)
	}
	if got := SteamCandidates(common.PlatformSteam, rel); len(got) != 1 || got[0] != rel {
		t.Fatalf("candidates steam = %v", got)
	}
	// Sem segmento de twin: só o path original.
	plain := "ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp"
	if got := SteamCandidates(common.PlatformNSW, plain); len(got) != 1 || got[0] != plain {
		t.Fatalf("candidates nsw sem twin = %v", got)
	}
}

// TestStripContainerPrefix cobre o prefixo do Common_Data.vbf do NSW.
func TestStripContainerPrefix(t *testing.T) {
	cases := map[string]string{
		"ffx_ps2/ffx/master/x.bin":                "ffx_ps2/ffx/master/x.bin",
		"common_data/ffx_ps2/ffx/master/x.bin":    "ffx_ps2/ffx/master/x.bin",
		"common_data/gamedata/comdata/nvn/x.bin":  "gamedata/comdata/nvn/x.bin",
		"metamenu/gamedata/ps3data/menucredit/x":  "gamedata/ps3data/menucredit/x",
		"ffx_data/gamedata/ps3data/lockit/x.bin":  "ffx_data/gamedata/ps3data/lockit/x.bin",
		"qualquer/coisa.bin":                      "qualquer/coisa.bin",
		"/ffx_ps2/ffx/master/x.bin":               "ffx_ps2/ffx/master/x.bin",
	}
	for in, want := range cases {
		if got := stripContainerPrefix(in); got != want {
			t.Fatalf("stripContainerPrefix(%q) = %q, queria %q", in, got, want)
		}
	}
}

// Os .bin.gz commitados são artefato de build: existem e não são workspace
// editável à mão — este teste só garante que estão lá (o conteúdo é coberto
// por TestLoadListEmbutida).
func TestListFilesExist(t *testing.T) {
	for _, p := range []string{"steam", "ps3", "ps4", "nsw"} {
		st, err := os.Stat(filepath.Join("lists", p+".bin.gz"))
		if err != nil {
			t.Fatalf("lista %s ausente: %v", p, err)
		}
		if st.Size() == 0 {
			t.Fatalf("lista %s vazia (placeholder não gerado?)", p)
		}
	}
}
