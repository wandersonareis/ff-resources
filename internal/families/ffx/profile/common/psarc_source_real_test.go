package common

import (
	"os"
	"strings"
	"testing"
)

// TestReopenPS4Real valida o overlay multi-parte contra um dump real. É
// opt-in (não depende do fixture de CI):
//
//	FFX_PS4_ROOT="D:\...\Final.Fantasy.X.X-2.HD.Remaster.MULTI.PS4-PRELUDE" go test ./internal/families/ffx/profile/common -run TestReopenPS4Real
func TestReopenPS4Real(t *testing.T) {
	root := strings.TrimSpace(os.Getenv("FFX_PS4_ROOT"))
	if root == "" {
		t.Skip("FFX_PS4_ROOT não definido")
	}
	if _, err := os.Stat(root); err != nil {
		t.Skipf("FFX_PS4_ROOT inacessível: %v", err)
	}

	env := NewEnv(EnvConfig{
		Root:     root,
		Platform: PlatformPS4,
		Version:  GameVersionFFX,
	}).ReopenPSARC()
	t.Cleanup(env.Close)

	info := env.PsarcInfo()
	if !info.Active {
		t.Fatal("overlay PS4 não abriu")
	}
	if info.Parts < 2 {
		t.Fatalf("Parts = %d (esperado várias)", info.Parts)
	}
	if info.Entries < 40_000 {
		t.Fatalf("Entries = %d (esperado > 40k no FFX completo)", info.Entries)
	}

	md, ok := env.psarcReadEntry("ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp")
	if !ok || len(md) != 14625 {
		t.Fatalf("macrodic.dcp = %d bytes/%v (esperado 14625)", len(md), ok)
	}
	if _, isDir, ok := env.psarcStat("ffx_ps2/ffx/master/new_uspc"); !ok || !isDir {
		t.Fatal("ffx_ps2/ffx/master/new_uspc não apareceu no overlay")
	}
	if _, ok := env.psarcReadEntry("ffx_ps2/ffx/master/new_uspc/battle/btl/bika00_10/bika00_10.bin"); !ok {
		t.Fatal("bin de texto não lido do overlay")
	}

	// Troca para o FFX-2: abre as 8 partes do outro jogo.
	env2 := env.WithVersion(GameVersionFFX2).ReopenPSARC()
	t.Cleanup(env2.Close)
	info = env2.PsarcInfo()
	if !info.Active || info.Parts < 2 {
		t.Fatalf("overlay FFX-2 = %+v", info)
	}
	if _, ok := env2.psarcReadEntry("ffx_ps2/ffx2/master/new_uspc/menu/macrodic.dcp"); !ok {
		t.Fatal("macrodic.dcp do FFX-2 não lido")
	}
}
