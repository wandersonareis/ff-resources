package insertledger

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLedgerRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "filelist-inserts.dat")
	at := time.Date(2026, 12, 3, 4, 0, 0, 0, time.UTC)

	want := &Ledger{
		SchemaVersion: SchemaVersion,
		Product:       "ff13",
		PackageID:     "pkg-1",
		Part:          "part1",
		Status:        StatusInstalled,
		CreatedAt:     at,
		UpdatedAt:     at,
		Bins: map[string]BinRecord{
			"white_data/sys/white_imgu.win32.bin": {Path: "white_data/sys/white_imgu.win32.bin", OriginalSize: 4096, LastSize: 4100},
		},
		Filelists: map[string]FilelistRecord{
			"white_data/sys/filelistu.win32.bin": {
				Path: "white_data/sys/filelistu.win32.bin", BackupPath: ".filelist-backup/a.bak",
				BackupSHA256: "aa", LastWrittenSHA256: "bb",
			},
		},
		Blobs: []BlobRecord{{
			Bin: "white_data/sys/white_imgu.win32.bin", PosSectors: 2,
			UncmpSize: 4, CmpSize: 4, ContentSHA256: "cc", FirstInsertedAt: at,
		}},
		Patches: []PatchRecord{{
			Filelist: "white_data/sys/filelistu.win32.bin", RelPath: "txtres/a_us.ztr",
			EntryPath: "txtres/a_us.ztr", Occurrence: 0, Bin: "white_data/sys/white_imgu.win32.bin",
			OriginalFileInfo: "0:4:4:txtres/a_us.ztr", NewFileInfo: "2:4:4:txtres/a_us.ztr",
			OriginalSource: "backup", At: at,
		}},
	}

	if err := Save(path, want); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got.PackageID != want.PackageID || got.Part != want.Part || got.Status != want.Status {
		t.Fatalf("identidade divergente: %+v", got)
	}
	if len(got.Blobs) != 1 || got.Blobs[0].ContentSHA256 != "cc" {
		t.Fatalf("blobs divergentes: %+v", got.Blobs)
	}
	if len(got.Patches) != 1 || got.Patches[0].OriginalFileInfo != "0:4:4:txtres/a_us.ztr" {
		t.Fatalf("patches divergentes: %+v", got.Patches)
	}
	if !got.CreatedAt.Equal(at) || !got.UpdatedAt.Equal(at) {
		t.Fatalf("datas divergentes: %v / %v", got.CreatedAt, got.UpdatedAt)
	}
}

func TestLedgerRejectsTampering(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "filelist-inserts.dat")
	if err := Save(path, &Ledger{Status: StatusInstalled}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data[len(data)-1] ^= 0xFF
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("erro = %v, esperado ErrCorrupt", err)
	}
}

func TestLedgerRejectsBadMagicAndVersion(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "filelist-inserts.dat")
	if err := Save(path, &Ledger{Status: StatusInstalled}); err != nil {
		t.Fatal(err)
	}

	data, _ := os.ReadFile(path)
	data[0] = 'X'
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("magic: erro = %v", err)
	}

	if err := Save(path, &Ledger{Status: StatusInstalled}); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(path)
	data[len(Magic)] = 99
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("versão: erro = %v", err)
	}
}

func TestLedgerRejectsAbsolutePath(t *testing.T) {
	l := &Ledger{
		SchemaVersion: SchemaVersion,
		Bins:          map[string]BinRecord{`C:\game\white_data\x.bin`: {Path: `C:\game\white_data\x.bin`}},
	}
	if err := l.Validate(); err == nil {
		t.Fatal("esperava erro para caminho absoluto")
	}
}

func TestFindBlob(t *testing.T) {
	l := &Ledger{Blobs: []BlobRecord{
		{Bin: "b", Compressed: true, ContentSHA256: "aa", PosSectors: 7},
	}}
	got, ok := l.FindBlob("B", true, "AA")
	if !ok || got.PosSectors != 7 {
		t.Fatalf("FindBlob = %+v, %v", got, ok)
	}
	if _, ok := l.FindBlob("b", false, "aa"); ok {
		t.Fatal("não deveria casar compressão diferente")
	}
	if _, ok := l.FindBlobVariant("b", "u", true, "aa"); ok {
		t.Fatal("não deveria casar variante diferente")
	}
	l.Blobs[0].Variant = "u"
	if _, ok := l.FindBlobVariant("b", "u", true, "aa"); !ok {
		t.Fatal("deveria casar a variante u")
	}
}
