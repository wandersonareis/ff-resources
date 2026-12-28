package common

import (
	"os"
	"path/filepath"
	"testing"
)

// A busca do PSARC cobre as três formas de raiz que o app aceita: o USRDIR
// (onde o archive mora), o disc root (PS3_GAME/USRDIR) e a raiz com data/
// dentro. A ordem importa: o primeiro conjunto é o que vira overlay.
func TestPsarcCandidateSets(t *testing.T) {
	root := t.TempDir()
	usrdir := filepath.Join(root, "PS3_GAME", "USRDIR")
	if err := os.MkdirAll(usrdir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(usrdir, "FFX_Data.psarc"), []byte("psarc"), 0o644); err != nil {
		t.Fatal(err)
	}

	sets := psarcCandidateSetsFor(root, PlatformPS3, GameVersionFFX)
	if len(sets) != 1 {
		t.Fatalf("conjuntos = %#v, quer 1 (o do USRDIR)", sets)
	}
	if len(sets[0]) != 1 || filepath.Base(sets[0][0]) != "FFX_Data.psarc" {
		t.Fatalf("conjunto = %#v", sets[0])
	}

	// A própria USRDIR como raiz resolve o mesmo archive.
	if got := psarcCandidateSetsFor(usrdir, PlatformPS3, GameVersionFFX); len(got) != 1 {
		t.Fatalf("USRDIR como raiz: %#v", got)
	}

	// Raiz sem archive da versão não devolve nada (nada a abrir).
	if got := psarcCandidateSetsFor(t.TempDir(), PlatformPS3, GameVersionFFX); len(got) != 0 {
		t.Fatalf("raiz vazia: %#v", got)
	}
}

// O reload reabre a fonte: sem arquivo em disco o overlay fica FECHADO (e o
// app mostra o aviso), sem pânico e sem conjunto velho pendurado.
func TestRefreshPsarcWithoutFile(t *testing.T) {
	env := NewEnv(EnvConfig{
		Root:     t.TempDir(),
		Platform: PlatformPS3,
		Version:  GameVersionFFX,
	})
	if refreshed := env.RefreshPSARC(); refreshed.ActivePsarc() != nil {
		t.Fatal("sem PSARC no disco o overlay deveria ficar fechado")
	}

	// Steam nunca usa o overlay.
	steam := NewEnv(EnvConfig{
		Root:     env.Root(),
		Platform: PlatformSteam,
		Version:  GameVersionFFX,
	})
	if refreshed := steam.RefreshPSARC(); refreshed.ActivePsarc() != nil {
		t.Fatal("Steam não deveria abrir PSARC")
	}
}
