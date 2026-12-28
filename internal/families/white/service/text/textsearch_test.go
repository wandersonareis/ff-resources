package text

import (
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/servicetest"
)

func TestSearchTextContentFoldsAccents(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/book/txtres"
	servicetest.WriteFile(t, filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr"),
		testZtrBlob(t, []string{"k1", "k2"}, []string{"Hello world", "Ação"}))

	resp, err := (&TextService{}).SearchTextEntries("part1", "acao")
	if err != nil {
		t.Fatalf("SearchTextEntries: %v", err)
	}
	if resp.TotalFiles != 1 || len(resp.Results) != 1 {
		t.Fatalf("resultado = %+v, esperado 1 arquivo", resp)
	}
	rows := resp.Results[0].Rows
	if len(rows) != 1 || rows[0].Name != "k2" {
		t.Fatalf("rows = %+v, esperado k2", rows)
	}
	if !strings.Contains(rows[0].SnippetHit, "Ação") {
		t.Fatalf("snippet deve manter acento/caixa: %+v", rows[0])
	}
}

func TestSearchTextMinQuery(t *testing.T) {
	setupBulkRoot(t)
	resp, err := (&TextService{}).SearchTextEntries("part1", "a")
	if err != nil {
		t.Fatalf("SearchTextEntries: %v", err)
	}
	if len(resp.Results) != 0 || resp.TotalFiles != 0 {
		t.Fatalf("consulta curta deve voltar vazia: %+v", resp)
	}
}

func TestSearchTextInvalidation(t *testing.T) {
	root := setupBulkRoot(t)
	unitID := "txtres/resident/book/txtres"
	dataFile := filepath.Join(root, "data", "steam", "part1", unitID+"_us.ztr")
	servicetest.WriteFile(t, dataFile, testZtrBlob(t, []string{"k1"}, []string{"alpha"}))
	env := config.LoadEnv()
	svc := &TextService{}
	svc.SetEnvProvider(func() *common.Env { return env })
	if resp, _ := svc.SearchTextEntries("part1", "alpha"); resp.TotalFiles != 1 {
		t.Fatalf("esperado alpha, veio %+v", resp)
	}

	servicetest.WriteFile(t, dataFile, testZtrBlob(t, []string{"k1"}, []string{"beta"}))
	InvalidateTextSearch(env, "part1")
	if resp, _ := svc.SearchTextEntries("part1", "beta"); resp.TotalFiles != 1 {
		t.Fatalf("cache não invalidou: %+v", resp)
	}
	if resp, _ := svc.SearchTextEntries("part1", "alpha"); resp.TotalFiles != 0 {
		t.Fatalf("texto antigo continua no índice: %+v", resp)
	}
}

func TestClassifyFilelistEntry(t *testing.T) {
	p := parts.Get("part1")
	text, ok := classifyFilelistEntry(p, "filelistu.win32.bin", "filelist:filelistu.win32.bin|",
		"txtres/resident/book/txtres_us.ztr", "txtres/resident/book/txtres_us.ztr", 10)
	if !ok || text.Kind != "resident" || text.ID != "txtres/resident/book/txtres" {
		t.Fatalf("texto = %+v ok=%v", text, ok)
	}
	if text.Leaf != "filelist:filelistu.win32.bin|txtres/resident/book/txtres_us.ztr" {
		t.Fatalf("leaf = %s", text.Leaf)
	}

	if _, ok := classifyFilelistEntry(p, "filelistu.win32.bin", "filelist:filelistu.win32.bin|",
		"txtres/resident/book/txtres_jp.ztr", "txtres/resident/book/txtres_jp.ztr", 10); ok {
		t.Fatalf("idioma jp não deve entrar no índice")
	}

	container, ok := classifyFilelistEntry(p, "filelistu.win32.bin", "filelist:filelistu.win32.bin|",
		"vfx/menu/resident/veffs.us.win32.xfv", "vfx/menu/resident/veffs.us.win32.xfv", 10)
	if !ok || container.Kind != "images" {
		t.Fatalf("container = %+v ok=%v", container, ok)
	}
	if !strings.HasPrefix(container.Leaf, "imagecontainer:") {
		t.Fatalf("leaf de container = %s", container.Leaf)
	}

	opaque, ok := classifyFilelistEntry(p, "filelistu.win32.bin", "filelist:filelistu.win32.bin|",
		"audio/voice/foo.ogg", "audio/voice/foo.ogg", 10)
	if !ok || opaque.Kind != "" || opaque.Leaf == "" {
		t.Fatalf("opaco = %+v ok=%v", opaque, ok)
	}
}
