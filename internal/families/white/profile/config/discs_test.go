package config

import (
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/white/profile/common"
)

// planta uma instalao de part na pasta dada (brancos/zone por disco).
func plantInstall(t *testing.T, root, part string, discos ...string) {
	t.Helper()
	if len(discos) == 0 {
		// Sem disco: planta na prpria raiz (jogo de disco nico).
		discos = []string{""}
	}
	for _, d := range discos {
		sys := filepath.Join(root, d, "white_data", "sys")
		if err := os.MkdirAll(sys, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(sys, "filelistu.win32.bin"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestResolveDiscosSingleRootIsGame(t *testing.T) {
	root := t.TempDir()
	plantInstall(t, root, "part1")

	got := ResolveDiscos("part1", root)
	if len(got) != 1 || got[0] != root {
		t.Fatalf("raiz nica = %v, quer [%s]", got, root)
	}
}

func TestResolveDiscosContainerFindsChildren(t *testing.T) {
	root := t.TempDir()
	plantInstall(t, root, "part1", "Disc 1", "Disc 2", "Disc 3")
	// ruído que no  disco.
	if err := os.MkdirAll(filepath.Join(root, "outros"), 0o755); err != nil {
		t.Fatal(err)
	}

	got := ResolveDiscos("part1", root)
	want := []string{
		filepath.Join(root, "Disc 1"),
		filepath.Join(root, "Disc 2"),
		filepath.Join(root, "Disc 3"),
	}
	if len(got) != len(want) {
		t.Fatalf("discos = %v, quer %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("disco %d = %q, quer %q", i, got[i], want[i])
		}
	}
}

// A ordenao  numrica: "Disc 10" vem depois de "Disc 2".
func TestResolveDiscosNumericOrder(t *testing.T) {
	root := t.TempDir()
	plantInstall(t, root, "part1", "Disc 10", "Disc 2", "Disc 1")

	got := ResolveDiscos("part1", root)
	want := []string{"Disc 1", "Disc 2", "Disc 10"}
	for i, w := range want {
		if filepath.Base(got[i]) != w {
			t.Fatalf("ordem = %v, quer %v", got, want)
		}
	}
}

func TestResolveDiscosEmptyRoot(t *testing.T) {
	if got := ResolveDiscos("part1", ""); got != nil {
		t.Errorf("raiz vazia = %v, quer nil", got)
	}
	// Pasta sem marcador nenhum.
	if got := ResolveDiscos("part1", t.TempDir()); got != nil {
		t.Errorf("pasta sem marcador = %v, quer nil", got)
	}
}

func TestResolveDiscosPs3Marker(t *testing.T) {
	common.SetCurrentPlatform(common.PlatformPS3)
	defer common.SetCurrentPlatform(common.PlatformWin32)

	root := t.TempDir()
	sys := filepath.Join(root, "white_data", "sys")
	if err := os.MkdirAll(sys, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sys, "filelistu.ps3.bin"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := ResolveDiscos("part1", root); len(got) != 1 {
		t.Fatalf("ps3 = %v, quer 1 disco", got)
	}
	// E o marcador .win32 NO vale em ps3.
	root2 := t.TempDir()
	plantInstall(t, root2, "part1")
	if got := ResolveDiscos("part1", root2); got != nil {
		t.Errorf("marcador win32 aceito em ps3: %v", got)
	}
}

// ResolveDiscosFor resolve discos de OUTRA plataforma sem trocar a ativa:
// é o que permite ao popular dados indexar a instalação ps3/x360 escolhida
// na tela com a plataforma ativa em steam.
func TestResolveDiscosForExplicitPlatform(t *testing.T) {
	common.SetCurrentPlatform(common.PlatformWin32)
	defer common.SetCurrentPlatform(common.PlatformWin32)

	root := t.TempDir()
	for _, disc := range []string{"Disc 1", "Disc 2"} {
		sys := filepath.Join(root, disc, "white_data", "sys")
		if err := os.MkdirAll(sys, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(sys, "filelistu.x360.bin"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// Na plataforma ativa (win32) o marcador x360 não reconhece disco nenhum.
	if got := ResolveDiscos("part1", root); got != nil {
		t.Fatalf("win32 devia ignorar marcador x360: %v", got)
	}
	got := ResolveDiscosFor("part1", root, common.PlatformX360)
	if len(got) != 2 {
		t.Fatalf("x360 explícito = %v, quer 2 discos", got)
	}
	if common.CurrentPlatform() != common.PlatformWin32 {
		t.Fatal("ResolveDiscosFor não devia trocar a plataforma ativa")
	}
}