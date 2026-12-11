package psarc

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestBuildSetGroupsByPartAndCopiesUntouched(t *testing.T) {
	dir := t.TempDir()
	big := bytes.Repeat([]byte("Z"), DefaultBlockSize+77)
	p1 := partPath(t, dir, "FFX_Data_P1.psarc", []synthFile{
		{name: "ffx_ps2/a.bin", data: []byte("a original")},
		{name: "dup.bin", data: []byte("primeira")},
	})
	p2 := partPath(t, dir, "FFX_Data_P2.psarc", []synthFile{
		{name: "ffx_ps2/big.bin", data: big, raw: true},
		{name: "dup.bin", data: []byte("segunda")},
	})
	p3 := partPath(t, dir, "FFX_Data_P3.psarc", []synthFile{
		{name: "ffx_ps2/c.bin", data: []byte("c")},
	})
	set, err := OpenSet([]string{p3, p2, p1})
	if err != nil {
		t.Fatalf("OpenSet: %v", err)
	}
	defer set.Close()

	replacements := map[string][]byte{
		"ffx_ps2/a.bin":      []byte("a traduzido, bem maior"),
		"ffx_ps2/c.bin":      []byte("c traduzido"),
		"ffx_ps2/nao_existe": []byte("x"),
	}
	planned := set.PlannedBytes(replacements, true)
	if planned <= 0 {
		t.Fatalf("PlannedBytes = %d", planned)
	}
	missing := set.MissingReplacements(replacements)
	if len(missing) != 1 || missing[0] != "ffx_ps2/nao_existe" {
		t.Fatalf("MissingReplacements = %#v", missing)
	}

	outDir := filepath.Join(dir, "out")
	res, err := set.BuildSet(replacements, outDir, SetBuildOptions{
		BuildOptions:  BuildOptions{Verify: true, VerifyDeep: true},
		CopyUntouched: true,
	})
	if err != nil {
		t.Fatalf("BuildSet: %v", err)
	}
	if len(res.Parts) != 2 || len(res.Copied) != 1 || len(res.Skipped) != 0 {
		t.Fatalf("partes=%d copiadas=%d puladas=%d", len(res.Parts), len(res.Copied), len(res.Skipped))
	}
	if res.Replaced != 2 {
		t.Fatalf("Replaced = %d", res.Replaced)
	}
	if res.Copied[0] != filepath.Base(p2) {
		t.Fatalf("copiada = %v (esperado %s)", res.Copied, filepath.Base(p2))
	}
	if len(res.Ignored) != 1 {
		t.Fatalf("Ignored = %#v", res.Ignored)
	}

	// A parte copiada é byte-a-byte; as reescritas leem os novos dados.
	copied, err := os.ReadFile(filepath.Join(outDir, filepath.Base(p2)))
	if err != nil {
		t.Fatal(err)
	}
	orig, err := os.ReadFile(p2)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(copied, orig) {
		t.Fatal("parte copiada difere da origem")
	}

	out, err := OpenSet([]string{
		filepath.Join(outDir, "FFX_Data_P1.psarc"),
		filepath.Join(outDir, "FFX_Data_P2.psarc"),
		filepath.Join(outDir, "FFX_Data_P3.psarc"),
	})
	if err != nil {
		t.Fatalf("OpenSet saída: %v", err)
	}
	defer out.Close()
	if got, err := out.Read("ffx_ps2/a.bin"); err != nil || string(got) != "a traduzido, bem maior" {
		t.Fatalf("a.bin = %q/%v", got, err)
	}
	if got, err := out.Read("ffx_ps2/c.bin"); err != nil || string(got) != "c traduzido" {
		t.Fatalf("c.bin = %q/%v", got, err)
	}
	if got, err := out.Read("ffx_ps2/big.bin"); err != nil || !bytes.Equal(got, big) {
		t.Fatalf("big.bin intocado: %v", err)
	}
	if got, err := out.Read("dup.bin"); err != nil || string(got) != "primeira" {
		t.Fatalf("dup.bin = %q/%v", got, err)
	}
}

func TestBuildSetOnlyChangedSkipsUntouched(t *testing.T) {
	dir := t.TempDir()
	p1 := partPath(t, dir, "FFX_Data_P1.psarc", []synthFile{{name: "a.bin", data: []byte("A")}})
	p2 := partPath(t, dir, "FFX_Data_P2.psarc", []synthFile{{name: "b.bin", data: []byte("B")}})
	set, err := OpenSet([]string{p1, p2})
	if err != nil {
		t.Fatalf("OpenSet: %v", err)
	}
	defer set.Close()

	outDir := filepath.Join(dir, "out")
	res, err := set.BuildSet(map[string][]byte{"b.bin": []byte("B novo")}, outDir, SetBuildOptions{})
	if err != nil {
		t.Fatalf("BuildSet: %v", err)
	}
	if len(res.Parts) != 1 || len(res.Copied) != 0 || len(res.Skipped) != 1 {
		t.Fatalf("partes=%d copiadas=%d puladas=%d", len(res.Parts), len(res.Copied), len(res.Skipped))
	}
	if _, err := os.Stat(filepath.Join(outDir, filepath.Base(p2))); err != nil {
		t.Fatalf("parte alterada não gravada: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outDir, filepath.Base(p1))); !os.IsNotExist(err) {
		t.Fatalf("parte intocada deveria ter sido pulada: %v", err)
	}
}

func TestBuildSetRefusesOverwriteSource(t *testing.T) {
	dir := t.TempDir()
	p1 := partPath(t, dir, "FFX_Data_P1.psarc", []synthFile{{name: "a.bin", data: []byte("A")}})
	set, err := OpenSet([]string{p1})
	if err != nil {
		t.Fatalf("OpenSet: %v", err)
	}
	defer set.Close()
	if _, err := set.BuildSet(map[string][]byte{"a.bin": []byte("novo")}, dir, SetBuildOptions{}); err == nil {
		t.Fatal("BuildSet aceitou sobrescrever a origem")
	}
}
// O progresso do repack é por VOLUME: o callback recebe o acumulado em bytes
// (partes copiadas e reescritas) e o total planejado. É o que alimenta a barra
// do "Empacotar PSARC" — 1/1 por parte não servia no PS3 (conjunto de 1 parte).
func TestBuildSetProgressBytes(t *testing.T) {
	dir := t.TempDir()
	p1 := partPath(t, dir, "FFX_Data_P1.psarc", []synthFile{
		{name: "ffx_ps2/a.bin", data: []byte("a original, algum texto")},
	})
	p2 := partPath(t, dir, "FFX_Data_P2.psarc", []synthFile{
		{name: "ffx_ps2/b.bin", data: bytes.Repeat([]byte("B"), 4096)},
	})
	set, err := OpenSet([]string{p1, p2})
	if err != nil {
		t.Fatalf("OpenSet: %v", err)
	}
	defer set.Close()

	replacements := map[string][]byte{"ffx_ps2/a.bin": []byte("a traduzido")}
	outDir := filepath.Join(dir, "out")

	var samples []int64
	var totals []int64
	var parts []string
	res, err := set.BuildSet(replacements, outDir, SetBuildOptions{
		CopyUntouched: true,
		Progress: func(part string, written, total int64) {
			samples = append(samples, written)
			totals = append(totals, total)
			if len(parts) == 0 || parts[len(parts)-1] != part {
				parts = append(parts, part)
			}
		},
	})
	if err != nil {
		t.Fatalf("BuildSet: %v", err)
	}
	if len(samples) == 0 {
		t.Fatal("Progress não foi chamado")
	}
	for i := 1; i < len(samples); i++ {
		if samples[i] < samples[i-1] {
			t.Fatalf("progresso não é monotônico: %v", samples)
		}
	}
	for _, total := range totals {
		if total <= 0 {
			t.Fatalf("total do progresso = %d, quer > 0", total)
		}
	}
	if last := samples[len(samples)-1]; last != res.BytesWritten {
		t.Fatalf("progresso final = %d, BytesWritten = %d", last, res.BytesWritten)
	}
	if len(parts) != 2 {
		t.Fatalf("partes reportadas = %v", parts)
	}
}