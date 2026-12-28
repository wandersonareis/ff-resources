package filelist

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	fl "ffresources/internal/families/white/codecs/filelist"
	"ffresources/internal/families/white/codecs/whitebin"
	"ffresources/internal/families/white/profile/config"
)

// TestInsertBlobEmbeddedIndexRoundTrip  o teste que faltava: um .ztr que
// vive dentro de umINDICE EMBUTIDO (filelist de zona, que mora dentro do
// white bin global) precisa ser inserido NO BIN DA ZONA e o filelist embutido
// regravado DENTRO do bin global (append + repontar a entrada do pai).
//
// O restore tem de devolver os dois bins ao pristine, byte a byte.
//
// Fixture sinttica (nada de dado de jogo):
//
//	sys/filelistu.win32.bin        -> entrada zone/filelist_z000u @white_imgu
//	sys/white_imgu.win32.bin       -> contm o filelist de zona embutido
//	zone/white_z000u_img.win32.bin -> contm o .ztr original
func TestInsertBlobEmbeddedIndexRoundTrip(t *testing.T) {
	gameRoot, _ := setupInsertEnv(t)

	globalListPath := filepath.Join(gameRoot, "white_data", "sys", "filelistu.win32.bin")
	globalBinPath := filepath.Join(gameRoot, "white_data", "sys", "white_imgu.win32.bin")
	zoneListName := "filelist_z000u.win32.bin"
	zoneBinPath := filepath.Join(gameRoot, "white_data", "zone", "white_z000u_img.win32.bin")
	// Em �ndice de ZONA o caminho leva o prefixo "zone/<zona>/" (o app
	// monta o RelPath assim: FilelistDataPath(ZoneOfIndex(idx), entryPath)).
	entryRel := "txtres/zone_a/zone_a_us.ztr"
	insertRel := "zone/z000/" + entryRel

	// 1) O filelist de zona (embutido) aponta para o .ztr no bin da zona.
	zoneList := testFilelistData(t, testEntry(entryRel, 0, 4))
	if err := os.WriteFile(zoneBinPath, make([]byte, 4096), 0o644); err != nil {
		t.Fatal(err)
	}

	// 2) O bin global carrega o filelist de zona no setor 0.
	globalBin := make([]byte, 8192)
	copy(globalBin, zoneList)
	if err := os.WriteFile(globalBinPath, globalBin, 0o644); err != nil {
		t.Fatal(err)
	}

	// 3) O filelist global aponta para o ndice embutido dentro do bin global.
	globalList := testFilelistData(t, testEntry("zone/"+zoneListName, 0, uint32(len(zoneList))))
	if err := os.WriteFile(globalListPath, globalList, 0o644); err != nil {
		t.Fatal(err)
	}

	pristineGlobal, err := os.ReadFile(globalBinPath)
	if err != nil {
		t.Fatal(err)
	}
	pristineZone, err := os.ReadFile(zoneBinPath)
	if err != nil {
		t.Fatal(err)
	}

	InvalidateAfterFilelistWrite(config.LoadEnv(), "part1")
	svc := &FilelistService{}

	// --- insert ---
	outs, err := svc.InsertBlobs("part1", []InsertItem{{
		RelPath: insertRel,
		Data:    []byte("novo"),
	}})
	if err != nil {
		t.Fatalf("InsertBlobs: %v", err)
	}
	if len(outs) != 1 || !outs[0].Inserted {
		t.Fatalf("outcome = %+v, esperado inserted", outs)
	}

	// O bin da zona cresceu (append no fim).
	st, err := os.Stat(zoneBinPath)
	if err != nil {
		t.Fatal(err)
	}
	if st.Size() != 4096+4 {
		t.Fatalf("bin da zona = %d bytes, esperado 4100 (append)", st.Size())
	}
	// O bin global tambm (o ndice embutido foi re-appendado).
	st, err = os.Stat(globalBinPath)
	if err != nil {
		t.Fatal(err)
	}
	if st.Size() <= int64(len(pristineGlobal)) {
		t.Fatalf("bin global = %d bytes, esperado > %d (ndice embutido re-appendado)",
			st.Size(), len(pristineGlobal))
	}

	// O ndice embutido AGORA aponta para o setor novo do bin da zona.
	zoneColl := embeddedZoneColl(t, globalBinPath, globalListPath, zoneListName)
	refs := zoneColl.FindByPath(entryRel)
	if len(refs) != 1 {
		t.Fatalf("refs no ndice embutido = %d, esperado 1", len(refs))
	}
	loc, err := fl.ParseFileInfo(zoneColl.Chunks[refs[0].Chunk].Entries[refs[0].Entry].FileInfo)
	if err != nil {
		t.Fatal(err)
	}
	if loc.PosSectors != 2 {
		t.Fatalf("entrada do ndice embutido = setor %d, esperado 2 (fim do bin)", loc.PosSectors)
	}
	if got, err := whitebin.ExtractAt(zoneBinPath, loc.PosSectors, loc.UncmpSize, loc.CmpSize); err != nil {
		t.Fatal(err)
	} else if !bytes.Equal(got, []byte("novo")) {
		t.Fatalf("bytes lidos pelo jogo = %q, esperado \"novo\"", got)
	}

	// --- restore ---
	res, err := svc.RestoreFilelistInserts("part1")
	if err != nil {
		t.Fatalf("RestoreFilelistInserts: %v", err)
	}
	for _, w := range res.Warnings {
		t.Logf("aviso do restore: %s", w)
	}

	// Os dois bins voltam ao contedo pristine (tamanho E bytes).
	for _, tc := range []struct {
		name, path string
		want       []byte
	}{
		{"bin da zona", zoneBinPath, pristineZone},
		{"bin global", globalBinPath, pristineGlobal},
	} {
		got, err := os.ReadFile(tc.path)
		if err != nil {
			t.Fatalf("lendo %s: %v", tc.name, err)
		}
		if !bytes.Equal(got, tc.want) {
			t.Fatalf("%s no voltou ao pristine (%d bytes, esperado %d)",
				tc.name, len(got), len(tc.want))
		}
	}
}

// embeddedZoneColl extrai o filelist de zona de dentro do bin global e o
// parseia —  o caminho que o jogo faz para ler o ndice embutido.
func embeddedZoneColl(t *testing.T, globalBin, globalList, virtualName string) *fl.Collection {
	t.Helper()
	list, err := fl.Parse(mustRead(t, globalList), fl.GameFF131)
	if err != nil {
		t.Fatalf("parse do filelist global: %v", err)
	}
	refs := list.FindByPath("zone/" + virtualName)
	if len(refs) != 1 {
		t.Fatalf("entrada do ndice embutido no global = %d, esperado 1", len(refs))
	}
	loc, err := fl.ParseFileInfo(list.Chunks[refs[0].Chunk].Entries[refs[0].Entry].FileInfo)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := whitebin.ExtractAt(globalBin, loc.PosSectors, loc.UncmpSize, loc.CmpSize)
	if err != nil {
		t.Fatalf("extraindo ndice embutido: %v", err)
	}
	coll, err := fl.Parse(raw, fl.GameFF131)
	if err != nil {
		t.Fatalf("parse do ndice embutido: %v", err)
	}
	return coll
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
