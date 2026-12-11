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
	previousPlatform := CurrentPlatform()
	t.Cleanup(func() { SetCurrentPlatform(previousPlatform) })
	SetCurrentPlatform(PlatformPS3)

	root := t.TempDir()
	usrdir := filepath.Join(root, "PS3_GAME", "USRDIR")
	if err := os.MkdirAll(usrdir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(usrdir, "FFX_Data.psarc"), []byte("psarc"), 0o644); err != nil {
		t.Fatal(err)
	}

	sets := psarcCandidateSets(root, GameVersionFFX)
	if len(sets) != 1 {
		t.Fatalf("conjuntos = %#v, quer 1 (o do USRDIR)", sets)
	}
	if len(sets[0]) != 1 || filepath.Base(sets[0][0]) != "FFX_Data.psarc" {
		t.Fatalf("conjunto = %#v", sets[0])
	}

	// A própria USRDIR como raiz resolve o mesmo archive.
	if got := psarcCandidateSets(usrdir, GameVersionFFX); len(got) != 1 {
		t.Fatalf("USRDIR como raiz: %#v", got)
	}

	// Raiz sem archive da versão não devolve nada (nada a abrir).
	if got := psarcCandidateSets(t.TempDir(), GameVersionFFX); len(got) != 0 {
		t.Fatalf("raiz vazia: %#v", got)
	}
}

// O reload reabre a fonte: sem arquivo em disco o overlay fica FECHADO (e o
// app mostra o aviso), sem pânico e sem conjunto velho pendurado.
func TestRefreshPsarcWithoutFile(t *testing.T) {
	previousPlatform := CurrentPlatform()
	t.Cleanup(func() { SetCurrentPlatform(previousPlatform) })
	SetCurrentPlatform(PlatformPS3)

	previousRoot := GameFilesRoot
	t.Cleanup(func() { GameFilesRoot = previousRoot })

	SetPsarcSet(nil)
	t.Cleanup(func() { SetPsarcSet(nil) })

	GameFilesRoot = t.TempDir()
	RefreshPsarcForRoot(GameFilesRoot, GameVersionFFX)
	if ActivePsarc() != nil {
		t.Fatal("sem PSARC no disco o overlay deveria ficar fechado")
	}

	// Steam nunca usa o overlay.
	SetCurrentPlatform(PlatformSteam)
	RefreshPsarcForRoot(GameFilesRoot, GameVersionFFX)
	if ActivePsarc() != nil {
		t.Fatal("Steam não deveria abrir PSARC")
	}
}
