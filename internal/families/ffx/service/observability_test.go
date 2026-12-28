package services

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
	logging "ffresources/internal/shared/logging"
	"ffresources/testdata/ffx/tempdir"
)

func TestImageAndVbfOperationsEmitSafeUsageEvents(t *testing.T) {
	env := newSvcTestEnv(tempdir.TempDir(t), common.PlatformSteam, common.GameVersionFFX, true)
	logging.ResetForTest(tempdir.TempDir(t))
	t.Cleanup(func() { logging.ResetForTest(tempdir.TempDir(t)) })
	var operations []string
	remove := logging.AddSink(func(_ string, event, _ string, fields logging.Fields) {
		if event == "operation.finished" {
			operations = append(operations, fields["operation"].(string))
		}
	})
	defer remove()
	svc := NewMetadataServiceForEnv(env, nil)
	version := common.GameVersionFFX

	_, _ = svc.ExtractImage("unknown", "", version)
	_ = svc.ImportImage("unknown", "", "", version)
	_, _ = svc.DeleteImages("unknown", "", nil, "", version)
	_ = svc.SaveImage("unknown", "", "", "", version)
	_, _ = svc.ExtractVbfSelection("missing.vbf", nil, "")
	_, _ = svc.ExportVbfSelection("missing.vbf", "json", nil, nil)

	for _, operation := range []string{"image.extract", "image.import", "image.delete", "image.export", "vbf.extract", "vbf.export"} {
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
	row := dto.TextRow{Index: 7, Key: "chave-secreta", Text: map[string]string{"us": "{CLR:RED}SEGREDO"}}
	row.SetArtifactLine(42)
	lintImportRowFFX(`C:\segredo\arquivo.json`, "entry-secret", row, ffxLintOptions(common.GameVersionFFX))
	files, err := filepath.Glob(filepath.Join(dir, "*.log"))
	if err != nil || len(files) == 0 {
		t.Fatalf("arquivo de log ausente: %v", err)
	}
	raw, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	content := string(raw)
	for _, secret := range []string{"SEGREDO", "chave-secreta", "entry-secret", `C:\segredo`} {
		if strings.Contains(content, secret) {
			t.Fatalf("dado sensível %q persistido: %s", secret, content)
		}
	}
}

func TestTextOperationsEmitSafeUsageEvents(t *testing.T) {
	env := newSvcTestEnv(tempdir.TempDir(t), common.PlatformSteam, common.GameVersionFFX, true)
	logging.ResetForTest(tempdir.TempDir(t))
	t.Cleanup(func() { logging.ResetForTest(tempdir.TempDir(t)) })
	var events []map[string]any
	remove := logging.AddSink(func(_ string, event, _ string, fields logging.Fields) {
		if event != "operation.finished" {
			return
		}
		events = append(events, map[string]any{
			"operation": fields["operation"],
			"result":    fields["result"],
			"error":     fields["error_code"],
		})
	})
	defer remove()
	svc := NewMetadataServiceForEnv(env, nil)
	missing := filepath.Join(t.TempDir(), "nao-existe.json")

	_, _ = svc.PreviewImport(missing, common.GameVersionFFX)
	_, _ = svc.ExportArtifactBatch(nil, common.GameVersionFFX, nil, "invalido")
	_ = svc.ApplyTextCollection(KindObjects, common.GameVersionFFX, nil)
	_, _ = svc.SearchText(common.GameVersionFFX, "consulta sensível")

	payload, err := json.Marshal(events)
	if err != nil {
		t.Fatal(err)
	}
	text := string(payload)
	for _, operation := range []string{"text.import.preview", "text.export", "text.apply", "text.search"} {
		if !strings.Contains(text, operation) {
			t.Fatalf("evento %s ausente: %s", operation, text)
		}
	}
	if strings.Contains(text, "consulta sensível") || strings.Contains(text, missing) {
		t.Fatalf("dados sensíveis no evento de uso: %s", text)
	}
}
