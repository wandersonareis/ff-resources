package loggingService_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"

	logging "ffresources/internal/shared/logging"
)

func TestWailsPanicHandlerLogsSanitizedStack(t *testing.T) {
	dir := resetForTest(t)
	logging.HandleWailsPanic(&application.PanicDetails{
		Error:      errors.New("falha interna"),
		StackTrace: "panic\n at fn (C:\\app\\src\\editor.go:42)",
	})
	content := appLogContent(t, dir)
	if !strings.Contains(content, `"event":"app.panic"`) || !strings.Contains(content, "editor.go:42") {
		t.Fatalf("panic estruturado ausente: %s", content)
	}
	if strings.Contains(content, `C:\app`) || strings.Contains(content, "falha interna") {
		t.Fatalf("dados sensíveis no panic: %s", content)
	}
}

func TestLogPanicAcceptsNonErrorValue(t *testing.T) {
	dir := resetForTest(t)
	logging.LogPanic("boom")
	if content := appLogContent(t, dir); !strings.Contains(content, `"event":"app.panic"`) {
		t.Fatalf("panic não registrado: %s", content)
	}
}
