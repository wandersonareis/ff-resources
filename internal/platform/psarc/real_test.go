package psarc

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// smallestPart devolve a menor parte de dados do PS4 no dump (para o teste
// real não copiar 5 GB). Opt-in por FFX_PS4_ROOT.
func smallestPart(t *testing.T) string {
	t.Helper()
	root := strings.TrimSpace(os.Getenv("FFX_PS4_ROOT"))
	if root == "" {
		t.Skip("FFX_PS4_ROOT não definido")
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Skipf("FFX_PS4_ROOT inacessível: %v", err)
	}
	type cand struct {
		path string
		size int64
	}
	var parts []cand
	for _, e := range entries {
		name := strings.ToLower(e.Name())
		if e.IsDir() || !strings.HasSuffix(name, ".psarc") || !strings.Contains(name, "_p") {
			continue
		}
		info, ierr := e.Info()
		if ierr != nil || info.Size() == 0 {
			continue
		}
		parts = append(parts, cand{filepath.Join(root, e.Name()), info.Size()})
	}
	if len(parts) == 0 {
		t.Skipf("nenhuma parte em %s", root)
	}
	sort.Slice(parts, func(i, j int) bool { return parts[i].size < parts[j].size })
	return parts[0].path
}

func fileSHA(t *testing.T, path string) string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// TestBuildNoopRealPartIsByteIdentical é o aceite do escritor: reempacotar uma
// parte real SEM substituições tem de reproduzir o arquivo byte-a-byte (mesmo
// layout, mesmo padding, mesmos blocos).
//
//	FFX_PS4_ROOT="D:\...\Final.Fantasy.X.X-2.HD.Remaster.MULTI.PS4-PRELUDE" \
//	  go test ./internal/platform/psarc -run TestBuildNoopRealPartIsByteIdentical
func TestBuildNoopRealPartIsByteIdentical(t *testing.T) {
	src := smallestPart(t)
	if testing.Short() {
		t.Skip("teste lento (copia a parte inteira)")
	}
	out := filepath.Join(t.TempDir(), filepath.Base(src))
	res, err := BuildReplaceWithOptions(src, nil, out, BuildOptions{Verify: true, VerifyDeep: true})
	if err != nil {
		t.Fatalf("BuildReplaceWithOptions: %v", err)
	}
	if res.Replaced != 0 || res.Layout.AlignMultiBlock == 0 {
		t.Fatalf("resultado inesperado: %+v", res)
	}
	if want, got := fileSHA(t, src), fileSHA(t, out); want != got {
		t.Fatalf("no-op não é byte-a-byte:\n fonte %s\n saída %s\n (%d bytes)", want, got, res.BytesWritten)
	}
}

// TestBuildRealPartReplacement cobre o caso normal (texto traduzido com
// tamanho diferente): grava, verifica fundo e relê a entrada.
func TestBuildRealPartReplacement(t *testing.T) {
	src := smallestPart(t)
	if testing.Short() {
		t.Skip("teste lento (copia a parte inteira)")
	}
	a, err := Open(src)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer a.Close()

	// Primeira entrada pequena (evita recompressão de MBs); o teste é do
	// container, não do formato do arquivo.
	var name string
	var size uint64
	for _, wantBin := range []bool{true, false} {
		for i := 1; i < len(a.Entries) && name == ""; i++ {
			e := a.Entries[i]
			lower := strings.ToLower(e.Name)
			if wantBin && !strings.HasSuffix(lower, ".bin") {
				continue
			}
			if e.Size < 16 || e.Size > 256<<10 {
				continue
			}
			name, size = e.Name, e.Size
		}
		if name != "" {
			break
		}
	}
	if name == "" {
		t.Skip("nenhuma entrada pequena nesta parte")
	}
	replacement := bytes.Repeat([]byte("texto traduzido;"), int(size/16)+64)
	out := filepath.Join(t.TempDir(), filepath.Base(src))
	res, err := BuildReplaceWithOptions(src, map[string][]byte{name: replacement}, out, BuildOptions{
		Verify:     true,
		VerifyDeep: true,
	})
	if err != nil {
		t.Fatalf("BuildReplaceWithOptions: %v", err)
	}
	if res.Replaced != 1 {
		t.Fatalf("Replaced = %d", res.Replaced)
	}
	built, err := Open(out)
	if err != nil {
		t.Fatalf("Open saída: %v", err)
	}
	defer built.Close()
	got, err := built.Read(name)
	if err != nil || !bytes.Equal(got, replacement) {
		t.Fatalf("entrada substituída: %v (%d bytes)", err, len(got))
	}
	if rep := InspectLayout(built); !rep.OK() {
		t.Fatalf("layout da saída divergente: %v", rep.Issues)
	}
	// Uma entrada intocada continua idêntica.
	other := a.Entries[1]
	if strings.EqualFold(other.Name, name) {
		other = a.Entries[2]
	}
	want, err := a.Read(other.Name)
	if err != nil {
		t.Fatalf("lendo original %s: %v", other.Name, err)
	}
	gotOther, err := built.Read(other.Name)
	if err != nil || !bytes.Equal(gotOther, want) {
		t.Fatalf("entrada intocada %s mudou: %v", other.Name, err)
	}
}
