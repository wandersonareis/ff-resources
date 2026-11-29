package service

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/platform/uilog"
	logging "ffresources/internal/shared/logging"
	"ffresources/testdata/ffx/tempdir"
)

func TestLogServicePersistsFrontendEventsAndClearsView(t *testing.T) {
	uilog.Clear()
	dir := tempdir.TempDir(t)
	logging.ResetForTest(dir)
	t.Cleanup(func() { logging.ResetForTest(tempdir.TempDir(t)) })

	svc := &LogService{}
	if err := svc.WriteLog("error", "frontend error", map[string]any{"event": "frontend.error", "error_name": "TypeError"}); err != nil {
		t.Fatalf("WriteLog: %v", err)
	}
	history := svc.History()
	if len(history) != 1 || history[0].Event != "frontend.error" || history[0].Level != "error" {
		t.Fatalf("histórico incorreto: %+v", history)
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.log"))
	if err != nil || len(files) == 0 {
		t.Fatalf("arquivo de log ausente: %v", err)
	}
	raw, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, line := range strings.Split(string(raw), "\n") {
		if line == "" {
			continue
		}
		var rec map[string]any
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatal(err)
		}
		if rec["event"] == "frontend.error" && rec["entry_point"] == "ui" {
			found = true
		}
	}
	if !found {
		t.Fatalf("evento do frontend não persistido: %s", raw)
	}
	if err := svc.ClearLog(); err != nil {
		t.Fatalf("ClearLog: %v", err)
	}
	if len(svc.History()) != 0 {
		t.Fatal("ClearLog não esvaziou o histórico")
	}
}
