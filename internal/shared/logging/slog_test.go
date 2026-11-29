package loggingService_test

import (
	"log/slog"
	"strings"
	"testing"

	logging "ffresources/internal/shared/logging"
)

func TestSlogAdapterDropsBindingPayloads(t *testing.T) {
	dir := resetForTest(t)
	t.Setenv("LOG_LEVEL", "debug")
	logger := logging.NewSlogLogger()

	logger.Debug("Binding call started:",
		"id", "call-1",
		"method", "Text.Import",
		"args", `{"translation":"segredo"}`,
	)
	logger.Error("Binding call complete:",
		"id", "call-1",
		"method", "Text.Import",
		"args", `{"translation":"segredo"}`,
		"result", `{"written":1}`,
		"body", "conteúdo bruto",
	)

	content := appLogContent(t, dir)
	if strings.Contains(content, "segredo") || strings.Contains(content, "conteúdo bruto") || strings.Contains(content, `"written":1`) {
		t.Fatalf("payload vazou no log Wails: %s", content)
	}
	if !strings.Contains(content, `"event":"wails.binding_call"`) ||
		!strings.Contains(content, `"operation_id":"call-1"`) ||
		!strings.Contains(content, `"operation":"Text.Import"`) {
		t.Fatalf("contexto de binding ausente: %s", content)
	}
}

func TestSlogAdapterRedactsMessagePaths(t *testing.T) {
	dir := resetForTest(t)
	logger := logging.NewSlogLogger()
	logger.Error("falha ao abrir C:\\segredo\\texto.ztr")
	content := appLogContent(t, dir)
	if strings.Contains(content, `C:\segredo`) || !strings.Contains(content, "<path>") {
		t.Fatalf("caminho não redigido: %s", content)
	}
}

func TestSlogLevelTracksConfiguredLevel(t *testing.T) {
	t.Setenv("LOG_LEVEL", "warn")
	if got := logging.SlogLevel(); got != slog.LevelWarn {
		t.Fatalf("SlogLevel = %v, queria warn", got)
	}
	t.Setenv("LOG_LEVEL", "debug")
	if got := logging.SlogLevel(); got != slog.LevelDebug {
		t.Fatalf("SlogLevel = %v, queria debug", got)
	}
}
