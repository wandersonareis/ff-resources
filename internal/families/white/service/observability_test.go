package service

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/servicetest"
	"ffresources/internal/families/white/service/text"
	"ffresources/internal/shared/dto"
	logging "ffresources/internal/shared/logging"
	"ffresources/testdata/ffx/tempdir"
)

func TestImageFilelistAndYkdOperationsEmitSafeUsageEvents(t *testing.T) {
	logging.ResetForTest(tempdir.TempDir(t))
	t.Cleanup(func() { logging.ResetForTest(tempdir.TempDir(t)) })
	var operations []string
	remove := logging.AddSink(func(_ string, event, _ string, fields logging.Fields) {
		if event == "operation.finished" {
			operations = append(operations, fields["operation"].(string))
		}
	})
	defer remove()
	svc := &Service{}
	dir := servicetest.TempDir(t)

	_, _ = svc.ExtractImageFiles("part1", []string{"invalid"}, dir, false)
	_, _ = svc.ExtractImageSelection("part1", []string{"invalid"}, dir)
	_, _ = svc.DeleteImages("part1", []string{"invalid"}, "both")
	_, _ = svc.ImportImages("part1", dto.ImageImportSelection{})
	_ = svc.ImportImage("part1", "invalid", "missing.dds", dto.ImageImportOptions{WriteMods: true})
	_, _ = svc.ExtractFilelistEntries("part1", "missing", nil, false)
	_, _ = svc.ExtractFilelistToData("part1", "missing", nil, false)
	_, _ = svc.ApplyYkdText("part1", "invalid", common.YkdTextPatch{})
	_, _ = svc.ApplyYkdResourceSource("part1", "invalid", common.YkdResourcePatch{})

	for _, operation := range []string{"image.extract", "image.delete", "image.import", "filelist.extract", "image.quads.apply", "image.ykd.apply"} {
		found := false
		for _, candidate := range operations {
			if candidate == operation {
				found = true
			}
		}
		if !found {
			t.Fatalf("evento %s ausente: %v", operation, operations)
		}
	}
}

func TestSensitiveLintDetailsDoNotReachPersistedLog(t *testing.T) {
	dir := tempdir.TempDir(t)
	logging.ResetForTest(dir)
	t.Cleanup(func() { logging.ResetForTest(tempdir.TempDir(t)) })
	row := dto.TextRow{Index: 7, Key: "chave-secreta", Target: "{CLR:RED}SEGREDO"}
	row.SetArtifactLine(42)
	env := config.LoadEnv()
	text.LintTextRowFF13(env, "part1", nil, "unit-secret", `C:\segredo\arquivo.json`, row, text.FF13LintOptions(env, "part1", "event", nil))
	files, err := filepath.Glob(filepath.Join(dir, "*.log"))
	if err != nil || len(files) == 0 {
		t.Fatalf("arquivo de log ausente: %v", err)
	}
	raw, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	content := string(raw)
	for _, secret := range []string{"SEGREDO", "chave-secreta", "unit-secret", `C:\segredo`} {
		if strings.Contains(content, secret) {
			t.Fatalf("dado sensível %q persistido: %s", secret, content)
		}
	}
}

func TestTextOperationsEmitSafeUsageEvents(t *testing.T) {
	logging.ResetForTest(tempdir.TempDir(t))
	t.Cleanup(func() { logging.ResetForTest(tempdir.TempDir(t)) })
	var operations []string
	remove := logging.AddSink(func(_ string, event, _ string, fields logging.Fields) {
		if event == "operation.finished" {
			operations = append(operations, fields["operation"].(string))
		}
	})
	defer remove()
	svc := &Service{}
	missing := filepath.Join(servicetest.TempDir(t), "nao-existe.json")
	opts := common.TextImportOptions{WriteMods: true}

	_, _ = svc.PreviewImport("part1", missing, opts)
	_, _ = svc.ExportArtifactBatch(nil, "part1", nil, "invalido", dto.ExportOptions{})
	_ = svc.ApplyTextCollection("part1", nil)
	_, _ = svc.SearchTextEntries("part1", "consulta sensível")
	_, _ = svc.PreviewImportNode("part1", "unidade", "arquivo.unsupported", opts)

	payload, err := json.Marshal(operations)
	if err != nil {
		t.Fatal(err)
	}
	text := string(payload)
	for _, operation := range []string{"text.import.preview", "text.export", "text.apply", "text.search", "text.import.node.preview"} {
		if !strings.Contains(text, operation) {
			t.Fatalf("evento %s ausente: %s", operation, text)
		}
	}
	if strings.Contains(text, "consulta sensível") || strings.Contains(text, missing) {
		t.Fatalf("dados sensíveis no evento de uso: %s", text)
	}
}
