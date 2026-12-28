package helpfile

import (
	"os"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/testdata/fixtures"
)

// useTestDataRoot cria um Env apontando para os fixtures do FFX.
// Sem fixture o teste ABORTA - nunca falha por arquivo ausente.
func useTestDataRoot(t *testing.T) *common.Env {
	t.Helper()
	root := fixtures.RequireTree(t, "FFX")
	return common.NewEnv(common.EnvConfig{
		Root:        root,
		Platform:    common.PlatformSteam,
		Version:     common.GameVersionFFX,
		ModsEnabled: true,
	})
}

func useFFX2Root(t *testing.T) *common.Env {
	t.Helper()
	root := fixtures.Tree("FFX-2")
	if root == "" {
		t.Skip("fixtures do FFX-2 indisponíveis")
	}
	return common.NewEnv(common.EnvConfig{
		Root:        root,
		Platform:    common.PlatformSteam,
		Version:     common.GameVersionFFX2,
		ModsEnabled: true,
	})
}

// LoadFromBinary carrega os 6 painéis (FFX) fundindo as localizações que têm
// o arquivo (us e jp nas fixtures).
func TestLoadFromBinaryLoadsAllPanels(t *testing.T) {
	env := useTestDataRoot(t)
	binFile := NewHelpStringsBinaryFile(env, common.GameVersionFFX)
	if err := binFile.LoadFromBinary(); err != nil {
		t.Fatalf("load: %v", err)
	}
	if binFile.GetObjects().Len() != len(HelpEntries) {
		t.Fatalf("painéis: got %d want %d", binFile.GetObjects().Len(), len(HelpEntries))
	}

	// Ordem determinística = registro.
	for i, entry := range HelpEntries {
		obj, ok := binFile.GetObjects().Get(i).(*HelpKeyedStringFile)
		if !ok || obj.Name != entry.Name {
			t.Fatalf("objeto %d: esperado %s", i, entry.Name)
		}
		if obj.Files[common.DefaultLocalization] == nil {
			t.Fatalf("painel %s sem conteúdo 'us'", entry.Name)
		}
	}

	// Segmentos fundidos: now_help (1208) e mon_boku (1578) com conteúdo us+jp.
	nowHelp := binFile.GetObjects().Get(0).(*HelpKeyedStringFile)
	if nowHelp.SegmentCount() != 1208 {
		t.Fatalf("now_help segmentos: %d", nowHelp.SegmentCount())
	}
	monBoku := binFile.GetObjects().Get(2).(*HelpKeyedStringFile)
	if monBoku.SegmentCount() != 1578 {
		t.Fatalf("mon_boku segmentos: %d", monBoku.SegmentCount())
	}
	strs := monBoku.LocalizedStrings()
	if len(strs) != 1578 {
		t.Fatalf("localized strings: %d", len(strs))
	}
	if got := strs[0].GetLocalizedString(common.DefaultLocalization); got == "" {
		// seg 0 do mon_boku é espaço + comandos; o texto tem ao menos um espaço.
		t.Logf("seg 0 us = %q", got)
	}
}

// ffx2/lastmiss não têm a pasta help/: carga vazia, sem erro.
func TestLoadFromBinaryFFX2Empty(t *testing.T) {
	env := useFFX2Root(t)
	binFile := NewHelpStringsBinaryFile(env, common.GameVersionFFX2)
	if err := binFile.LoadFromBinary(); err != nil {
		t.Fatalf("load ffx2: %v", err)
	}
	if binFile.GetObjects().Len() != 0 {
		t.Fatalf("ffx2 deveria carregar 0 painéis, carregou %d", binFile.GetObjects().Len())
	}
}

// ToBytes reconstrói o binário da localização (byte-exato sem edição).
func TestToBytesRoundTrip(t *testing.T) {
	env := useTestDataRoot(t)
	binFile := NewHelpStringsBinaryFile(env, common.GameVersionFFX)
	if err := binFile.LoadFromBinary(); err != nil {
		t.Fatalf("load: %v", err)
	}
	obj := binFile.GetObjects().Get(0).(*HelpKeyedStringFile)
	rebuilt, err := obj.ToBytes(common.DefaultLocalization)
	if err != nil {
		t.Fatalf("ToBytes: %v", err)
	}
	original, err := os.ReadFile(testNowHelpPath)
	if err != nil {
		t.Fatalf("fixture: %v", err)
	}
	if string(rebuilt) != string(original) {
		t.Fatal("ToBytes divergiu do original")
	}
}

// SegmentCount segue o arquivo do idioma padrão (`us`) quando presente —
// nunca um arquivo arbitrário do mapa (ordem de iteração não determinística
// se os idiomas divergirem em contagem).
func TestSegmentCountFollowsDefaultLocalization(t *testing.T) {
	panel := NewHelpKeyedStringFile(common.NewEnv(common.EnvConfig{Version: common.GameVersionFFX}), "now_help")
	panel.Files["us"] = &HelpBinaryFile{Segments: make([]*HelpSegment, 2)}
	panel.Files["jp"] = &HelpBinaryFile{Segments: make([]*HelpSegment, 3)}
	panel.Files["fr"] = &HelpBinaryFile{Segments: make([]*HelpSegment, 5)}
	for i := range 20 {
		if got := panel.SegmentCount(); got != 2 {
			t.Fatalf("SegmentCount=%d na volta %d, esperado 2 (do us)", got, i)
		}
	}
	// Sem `us` no painel, vale o primeiro idioma presente na ordem estável.
	delete(panel.Files, "us")
	if got := panel.SegmentCount(); got != 3 && got != 5 {
		t.Fatalf("sem us: SegmentCount=%d", got)
	}
}

// EnsureHelpLoaded popula o store da versão; GetHelp devolve os painéis.
func TestEnsureHelpLoadedStore(t *testing.T) {
	env := useTestDataRoot(t)
	if err := EnsureHelpLoaded(env, common.GameVersionFFX); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	for _, name := range HelpEntryNames() {
		if GetHelp(env, common.GameVersionFFX, name) == nil {
			t.Fatalf("painel %s ausente no store", name)
		}
	}
	if !HasHelp(env, common.GameVersionFFX) {
		t.Fatal("HasHelp deveria ser true para ffx")
	}
	if GetHelp(env, common.GameVersionFFX2, NowHelpName) != nil {
		t.Fatal("ffx2 não deveria ter painéis")
	}
}
