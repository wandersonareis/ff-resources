package common

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"ffresources/testdata/ffx/tempdir"
)

// Escopo do .vbf: o overlay vive no Env derivado, resolve pelo accessor
// (nunca pelo disco) e o decodificador de reserva cobre o que o conjunto
// pré-montado não previu.

func vbfTestEnv(t *testing.T, modsEnabled bool) *Env {
	t.Helper()
	return NewEnv(EnvConfig{
		Root:        tempdir.TempDir(t),
		Platform:    PlatformSteam,
		Version:     GameVersionFFX,
		ModsEnabled: modsEnabled,
	})
}

func writeFile(t *testing.T, path string, content []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
}

// Overlay resolve no Env derivado e não aparece no Env original.
func TestWithVBF_ResolveNoOverlayEDepoisSome(t *testing.T) {
	env := vbfTestEnv(t, false)
	rel := filepath.FromSlash("ffx_data/gamedata/ps3data/lockit/us.bin")

	vbfEnv := env.WithVBF(map[string][]byte{rel: []byte("do-container")}, nil)
	acc, aerr := vbfEnv.NewFileAccessorFrom(rel, SourceVbf)
	if aerr != nil {
		t.Fatalf("accessor: %v", aerr)
	}
	if !acc.Exists {
		t.Fatal("fonte SourceVbf não enxergou o overlay")
	}
	if !acc.IsVbf() {
		t.Fatal("accessor deveria estar marcado como vindo do .vbf")
	}
	data, rerr := acc.ReadBytes()
	if rerr != nil {
		t.Fatalf("ReadBytes: %v", rerr)
	}
	if string(data) != "do-container" {
		t.Fatalf("conteúdo = %q, queria %q", data, "do-container")
	}
	if !vbfEnv.VBFActive() {
		t.Fatal("VBFActive deveria ser true no Env derivado")
	}

	if env.VBFActive() {
		t.Fatal("o Env original não pode ficar com overlay ativo")
	}
	acc, err := env.NewFileAccessorFrom(rel, SourceVbf)
	if err != nil {
		t.Fatalf("accessor fora do escopo: %v", err)
	}
	if acc.Exists {
		t.Fatal("fora do escopo a fonte SourceVbf não pode enxergar nada")
	}
	if data, rerr := acc.ReadBytes(); !errors.Is(rerr, ErrVbfMissing) {
		t.Fatalf("ReadBytes fora do escopo = %v, queria ErrVbfMissing (conteúdo %q)", rerr, data)
	}
}

// Miss do overlay cai no decodificador de reserva - mas HIT não o chama
// (o overlay é a memória-cache; a reserva só cobre o que faltou).
func TestWithVBF_DecodificadorDeReservaSoNoMiss(t *testing.T) {
	env := vbfTestEnv(t, false)
	hits, misses := 0, 0
	overlay := map[string][]byte{"a/b.bin": []byte("cache")}
	decode := func(p string) ([]byte, bool) {
		if p == "a/b.bin" {
			hits++
		}
		misses++
		return []byte("reserva:" + p), true
	}

	vbfEnv := env.WithVBF(overlay, decode)
	for _, p := range []string{"a/b.bin", "c/d.bin"} {
		acc, aerr := vbfEnv.NewFileAccessorFrom(p, SourceVbf)
		if aerr != nil {
			t.Fatalf("%s: %v", p, aerr)
		}
		if !acc.Exists {
			t.Fatalf("%s: não resolveu", p)
		}
		data, rerr := acc.ReadBytes()
		if rerr != nil {
			t.Fatalf("%s: %v", p, rerr)
		}
		want := "cache"
		if p != "a/b.bin" {
			want = "reserva:" + p
		}
		if string(data) != want {
			t.Fatalf("%s = %q, queria %q", p, data, want)
		}
	}
	if hits != 0 {
		t.Fatalf("overlay hit chamou a reserva %d vezes", hits)
	}
	if misses != 1 {
		t.Fatalf("reserva chamada %d vezes, queria 1", misses)
	}
}

// SourceVbfPreferred mantém mods-first: o arquivo traduzido vence o
// container; sem ele, o container.
func TestWithVBF_PreferredModsFirst(t *testing.T) {
	env := vbfTestEnv(t, true)
	rel := filepath.FromSlash("ffx_data/menu/x.bin")
	writeFile(t, filepath.Join(env.ModsDirFor(), rel), []byte("de-mods"))
	overlay := map[string][]byte{rel: []byte("do-container")}

	vbfEnv := env.WithVBF(overlay, nil)
	acc, aerr := vbfEnv.NewFileAccessorFrom(rel, SourceVbfPreferred)
	if aerr != nil {
		t.Fatalf("accessor: %v", aerr)
	}
	data, rerr := acc.ReadBytes()
	if rerr != nil {
		t.Fatalf("ReadBytes: %v", rerr)
	}
	if string(data) != "de-mods" {
		t.Fatalf("mods-first violado: %q", data)
	}
	if acc.IsVbf() {
		t.Fatal("conteúdo veio do disco: não deve estar marcado como .vbf")
	}

	// Sem o arquivo em mods/, o mesmo caminho cai no container.
	if err := os.Remove(filepath.Join(env.ModsDirFor(), rel)); err != nil {
		t.Fatalf("removendo mods: %v", err)
	}
	acc2, aerr2 := vbfEnv.NewFileAccessorFrom(rel, SourceVbfPreferred)
	if aerr2 != nil {
		t.Fatalf("accessor sem mods: %v", aerr2)
	}
	data2, rerr2 := acc2.ReadBytes()
	if rerr2 != nil {
		t.Fatalf("ReadBytes sem mods: %v", rerr2)
	}
	if string(data2) != "do-container" {
		t.Fatalf("sem mods deveria vir do container, veio %q", data2)
	}
}

// Fontes normais (data/ e preferred) continuam lendo DISCO dentro do
// escopo: o overlay só existe para quem pediu fonte de .vbf.
func TestWithVBF_FontesNormaisIgnoramOverlay(t *testing.T) {
	env := vbfTestEnv(t, false)
	rel := filepath.FromSlash("ffx_data/menu/y.bin")
	writeFile(t, filepath.Join(env.Root(), rel), []byte("de-data"))

	vbfEnv := env.WithVBF(map[string][]byte{rel: []byte("do-container")}, nil)
	for _, src := range []FileSource{SourceData, SourcePreferred} {
		acc, aerr := vbfEnv.NewFileAccessorFrom(rel, src)
		if aerr != nil {
			t.Fatalf("%s: %v", src, aerr)
		}
		data, rerr := acc.ReadBytes()
		if rerr != nil {
			t.Fatalf("%s: %v", src, rerr)
		}
		if string(data) != "de-data" {
			t.Fatalf("fonte %s leu %q, queria o arquivo de data/", src, data)
		}
	}
}

// WithVBF devolve um Env derivado sem mutar o original.
func TestWithVBF_NaoMutaOriginal(t *testing.T) {
	env := vbfTestEnv(t, false)
	derived := env.WithVBF(map[string][]byte{"a/b.bin": []byte("x")}, nil)
	if !derived.VBFActive() {
		t.Fatal("Env derivado deveria ter o overlay ativo")
	}
	if env.VBFActive() {
		t.Fatal("Env original não pode ter overlay ativo")
	}
}
