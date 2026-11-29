package loggingService_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"

	logging "ffresources/internal/shared/logging"
)

func records(t *testing.T, dir string) []map[string]any {
	t.Helper()
	raw := appLogContent(t, dir)
	var out []map[string]any
	for _, line := range strings.Split(raw, "\n") {
		if line == "" {
			continue
		}
		var rec map[string]any
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatalf("linha inválida: %q: %v", line, err)
		}
		out = append(out, rec)
	}
	return out
}

func TestOperationLifecycleEmitsStructuredEvents(t *testing.T) {
	dir := resetForTest(t)

	op := logging.StartLongOperation("text.import.apply", logging.Fields{
		"format": "json",
		"kind":   "event",
		"path":   `C:\segredo\traducao.json`,
	})
	op.SetCounts(logging.Counts{Total: 3, Written: 2, Failed: 1})
	op.Finish(nil, logging.Counts{})

	var started, finished map[string]any
	for _, rec := range records(t, dir) {
		switch rec["event"] {
		case "operation.started":
			started = rec
		case "operation.finished":
			finished = rec
		}
	}
	if started == nil || finished == nil {
		t.Fatalf("eventos de operação ausentes: %+v", records(t, dir))
	}
	if started["session_id"] == "" || started["session_id"] != finished["session_id"] {
		t.Fatalf("session_id inconsistente: start=%v finish=%v", started["session_id"], finished["session_id"])
	}
	if started["operation_id"] == "" || started["operation_id"] != finished["operation_id"] {
		t.Fatalf("operation_id inconsistente: start=%v finish=%v", started["operation_id"], finished["operation_id"])
	}
	if finished["operation"] != "text.import.apply" || finished["result"] != "partial" {
		t.Fatalf("operação/resultado incorretos: %+v", finished)
	}
	if finished["duration_ms"] == nil || finished["written"] != float64(2) || finished["failed"] != float64(1) {
		t.Fatalf("duração/contagens ausentes: %+v", finished)
	}
	if strings.Contains(appLogContent(t, dir), `C:\segredo`) {
		t.Fatal("caminho absoluto vazou para o log")
	}
}

func TestOperationClassifiesFailureAndCancellation(t *testing.T) {
	dir := resetForTest(t)

	logging.StartOperation("text.export", nil).Finish(errors.New("arquivo não encontrado"), logging.Counts{})
	logging.StartOperation("text.import", nil).Finish(context.Canceled, logging.Counts{})

	byOperation := map[string]map[string]any{}
	for _, rec := range records(t, dir) {
		if rec["event"] == "operation.finished" {
			byOperation[rec["operation"].(string)] = rec
		}
	}
	if got := byOperation["text.export"]["error_code"]; got != "not_found" {
		t.Fatalf("error_code = %v, queria not_found", got)
	}
	if got := byOperation["text.export"]["failed"]; got != float64(1) {
		t.Fatalf("failed = %v, queria 1", got)
	}
	if got := byOperation["text.import"]["result"]; got != "cancelled" {
		t.Fatalf("result = %v, queria cancelled", got)
	}
}

func TestSessionLifecycleEmitsSummary(t *testing.T) {
	dir := resetForTest(t)

	logging.StartSession()
	logging.StartOperation("text.search", nil).Finish(nil, logging.Counts{Total: 4, Processed: 4})
	logging.EndSession()
	logging.EndSession()

	var start, end map[string]any
	for _, rec := range records(t, dir) {
		switch rec["event"] {
		case "session.start":
			start = rec
		case "session.end":
			end = rec
		}
	}
	if start == nil || end == nil {
		t.Fatalf("eventos de sessão ausentes: %+v", records(t, dir))
	}
	if start["session_id"] != end["session_id"] {
		t.Fatalf("session_id divergiu: %v != %v", start["session_id"], end["session_id"])
	}
	if end["operations_total"] != float64(1) || end["operations_failed"] != float64(0) {
		t.Fatalf("resumo de sessão incorreto: %+v", end)
	}
	count := 0
	for _, rec := range records(t, dir) {
		if rec["event"] == "session.end" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("session.end emitido %d vezes", count)
	}
}

func TestSessionBannerContainsSystemMetadataOnlyOnce(t *testing.T) {
	dir := resetForTest(t)
	logging.StartSession()
	logging.Info("evento comum")
	logging.EndSession()

	var banner string
	for _, rec := range records(t, dir) {
		for _, key := range []string{"os", "arch", "pid"} {
			if _, ok := rec[key]; ok {
				t.Fatalf("campo %s repetido fora do banner: %+v", key, rec)
			}
		}
		if rec["event"] == "session.start" {
			banner, _ = rec["message"].(string)
		}
	}
	for _, wanted := range []string{
		"+---",
		"app=ffx",
		"version=dev",
		"os=" + runtime.GOOS,
		"arch=" + runtime.GOARCH,
		"pid=" + strconv.Itoa(os.Getpid()),
		"session=",
	} {
		if !strings.Contains(banner, wanted) {
			t.Fatalf("banner sem %q: %q", wanted, banner)
		}
	}
}

func TestEventSinkReceivesStructuredEvent(t *testing.T) {
	resetForTest(t)
	var got []map[string]any
	remove := logging.AddSink(func(level, event, message string, fields logging.Fields) {
		got = append(got, map[string]any{"level": level, "event": event, "message": message, "fields": fields})
	})
	defer remove()

	logging.StartOperation("text.search", nil).Finish(nil, logging.Counts{Total: 2, Processed: 2})
	if len(got) != 1 || got[0]["event"] != "operation.finished" {
		t.Fatalf("sink não recebeu o evento estruturado: %+v", got)
	}
	fields := got[0]["fields"].(logging.Fields)
	if fields["operation"] != "text.search" || fields["processed"] != 2 {
		t.Fatalf("fields incorretos no sink: %+v", fields)
	}
}

func TestRecordErrorEmitsSafeFailureEvent(t *testing.T) {
	dir := resetForTest(t)
	logging.RecordError("app.startup", errors.New("permission denied C:\\segredo"), logging.Fields{
		"path": `C:\segredo\app.exe`,
	})
	content := appLogContent(t, dir)
	if !strings.Contains(content, `"event":"app.startup"`) || !strings.Contains(content, `"error_code":"permission_denied"`) {
		t.Fatalf("evento de falha ausente: %s", content)
	}
	if strings.Contains(content, `C:\segredo`) || strings.Contains(content, "permission denied") {
		t.Fatalf("dados sensíveis no evento de falha: %s", content)
	}
}

func TestSanitizeStackPreservesRelativePathsAndRedactsURLs(t *testing.T) {
	stack := "at editor (gamedata/src/editor.ts:12:3)\nat app (http://localhost:3000/src/app.ts:4:5)"
	got := logging.SanitizeStack(stack)
	if !strings.Contains(got, "gamedata/src/editor.ts:12:3") {
		t.Fatalf("caminho relativo foi alterado: %q", got)
	}
	if strings.Contains(got, "http://") || !strings.Contains(got, "app.ts:4:5") {
		t.Fatalf("URL não sanitizada: %q", got)
	}
}

func TestFrontendEventUsesAllowlistAndSanitizesStack(t *testing.T) {
	dir := resetForTest(t)

	err := logging.FromFrontend("error", "mensagem bruta C:\\segredo\\arquivo", map[string]any{
		"event":       "frontend.error",
		"error_name":  "TypeError",
		"stack":       "TypeError\n    at fn (C:\\app\\src\\editor.ts:12:3)",
		"message":     "não deve substituir",
		"session_id":  "invadido",
		"path":        `D:\jogo\texto.ztr`,
		"translation": "conteúdo sensível",
	})
	if err != nil {
		t.Fatalf("FromFrontend: %v", err)
	}

	var rec map[string]any
	for _, candidate := range records(t, dir) {
		if candidate["event"] == "frontend.error" {
			rec = candidate
		}
	}
	if rec == nil {
		t.Fatal("evento frontend.error ausente")
	}
	if rec["session_id"] == "invadido" || rec["message"] != "Erro não tratado no frontend" {
		t.Fatalf("campos reservados não foram bloqueados: %+v", rec)
	}
	if strings.Contains(appLogContent(t, dir), `C:\segredo`) {
		t.Fatalf("caminho vazou na mensagem do frontend: %+v", rec)
	}
	if _, ok := rec["translation"]; ok {
		t.Fatalf("campo sensível aceito: %+v", rec)
	}
	stack, _ := rec["stack"].(string)
	if strings.Contains(stack, `C:\app`) || !strings.Contains(stack, "editor.ts:12:3") {
		t.Fatalf("stack não sanitizado: %q", stack)
	}
}
