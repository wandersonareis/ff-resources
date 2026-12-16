package artifactconvert

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	formatters "ffresources/internal/shared/artifact"
)

func testService() *Service {
	return New(func() formatters.Options { return formatters.DefaultOptions() }, []string{"steam", "ps3"})
}

func TestPreviewConvertBatchRejectsMixedInputFormats(t *testing.T) {
	svc := testService()
	_, err := svc.PreviewConvertBatch([]string{"a.json", "b.csv"}, "po", false, "")
	if err == nil || !strings.Contains(err.Error(), "formatos de entrada mistos") {
		t.Fatalf("esperado recusa de formatos mistos, veio: %v", err)
	}
	if _, err := svc.ConvertBatch([]string{"a.json", "b.strings"}, "csv", false, "", true); err == nil {
		t.Fatal("convert com formatos mistos deveria recusar igual")
	}
	// Homogêneo passa na validação da política (pode falhar depois por
	// arquivo ausente — o que conta é não ser a recusa de mistura).
	if _, err := svc.PreviewConvertBatch([]string{"a.json", "b.json"}, "csv", false, ""); err != nil && strings.Contains(err.Error(), "mistos") {
		t.Fatalf("lote homogêneo não deveria ser recusado como misto: %v", err)
	}
}

// TestSelectArtifactFilesCancelReturnsEmptySlice cobre o cancelamento do
// seletor: fora do ciclo de vida do app (e no cancelamento nativo) o seletor
// não devolve nada — o contrato é slice VAZIA, nunca nil. nil serializa para
// null no binding e o frontend (convert/splitjoin) faria .length em null.
func TestSelectArtifactFilesCancelReturnsEmptySlice(t *testing.T) {
	got := testService().SelectArtifactFiles()
	if got == nil {
		t.Fatal("SelectArtifactFiles devolveu nil no cancelamento — esperava []string{}")
	}
	if len(got) != 0 {
		t.Fatalf("esperado slice vazio no cancelamento, veio %v", got)
	}
}

func TestScanConvertFolderRecursive(t *testing.T) {
	root := t.TempDir()
	must := func(rel string) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	must("top.json")
	must(filepath.Join("part1", "inner.csv"))
	must(filepath.Join("part1", "deep", "too-deep.json")) // depth 3: fora do limite 2
	must(filepath.Join(".hidden", "skip.json"))
	must(filepath.Join("part1", "notes.txt"))

	got, err := testService().ScanConvertFolder(root)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	want := map[string]bool{
		filepath.Join(root, "top.json"):                       true,
		filepath.Join(root, "part1", "inner.csv"):             true,
		filepath.Join(root, ".hidden", "skip.json"):           false,
		filepath.Join(root, "part1", "deep", "too-deep.json"): false,
		filepath.Join(root, "part1", "notes.txt"):             false,
	}
	if len(got) != 2 {
		t.Fatalf("esperado 2 arquivos, veio %v", got)
	}
	for _, p := range got {
		if !want[p] {
			t.Fatalf("path inesperado no scan: %s", p)
		}
	}
}
