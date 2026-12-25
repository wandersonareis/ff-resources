package loggingService_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	loggingService "ffresources/internal/shared/logging"
	"ffresources/testdata/ffx/tempdir"
)

func readActionLogLines(t *testing.T, path string) []string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ler %s: %v", path, err)
	}
	var lines []string
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func resetActionLogDir(t *testing.T) string {
	t.Helper()
	dir := tempdir.TempDir(t)
	loggingService.ResetForTest(dir)
	t.Cleanup(func() { loggingService.ResetForTest(dir) })
	return dir
}

// Modo normal: um arquivo .log separado do log de sessão do app, JSON Lines
// com os mesmos campos base do app, só o resumo (leve) e sem os detalhes.
func TestActionLogServiceNormalModeWritesSummaryOnly(t *testing.T) {
	dir := resetActionLogDir(t)
	t.Setenv("VERBOSE_MODE", "0")

	log, err := loggingService.NewActionLogService("export-multi")
	if err != nil {
		t.Fatalf("NewActionLogService: %v", err)
	}
	path := log.Path()
	if filepath.Dir(path) != dir {
		t.Fatalf("log de ação fora do diretório de logs: %q vs %q", path, dir)
	}
	base := filepath.Base(path)
	if !strings.HasPrefix(base, "ffx-export-multi-") || !strings.HasSuffix(base, ".log") {
		t.Fatalf("nome do log de ação = %q, quer ffx-export-multi-*.log", base)
	}
	if log.Action() != "export-multi" || log.Verbose() {
		t.Fatalf("metadados inesperados: action=%q verbose=%v", log.Action(), log.Verbose())
	}

	err = log.Record(
		map[string]any{"files": 2, "rows": 10},
		map[string]any{"files": []string{"a.json"}, "segredo_detalhe": "não deve entrar"},
	)
	if err != nil {
		t.Fatalf("Record: %v", err)
	}
	if err := log.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	lines := readActionLogLines(t, path)
	if len(lines) != 1 {
		t.Fatalf("modo normal deveria gravar 1 linha (resumo), achei %d:\n%s", len(lines), strings.Join(lines, "\n"))
	}
	line := lines[0]
	for _, want := range []string{
		`"level":"info"`,
		`"event":"action.summary"`,
		`"action":"export-multi"`,
		`"files":2`,
		`"rows":10`,
		`"session_id":"`,
		`"app":"ffx"`,
	} {
		if !strings.Contains(line, want) {
			t.Fatalf("resumo sem %q: %s", want, line)
		}
	}
	if strings.Contains(line, "segredo_detalhe") || strings.Contains(line, "action.details") {
		t.Fatalf("detalhes não podem entrar no modo normal: %s", line)
	}

	// Separado do log do app: o log de sessão continua sendo outro arquivo.
	loggingService.Info("log do app")
	entries, rerr := os.ReadDir(dir)
	if rerr != nil {
		t.Fatal(rerr)
	}
	var appLogs int
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "ffx-") && !strings.HasPrefix(entry.Name(), "ffx-export-multi-") {
			appLogs++
		}
	}
	if appLogs != 1 {
		t.Fatalf("logs do app = %d, quer 1 separado do log de ação", appLogs)
	}
}

// Verbose: o arquivo .log recebe o resumo e os detalhes completos.
func TestActionLogServiceVerboseWritesDetails(t *testing.T) {
	resetActionLogDir(t)
	t.Setenv("VERBOSE_MODE", "1")

	log, err := loggingService.NewActionLogService("export-multi")
	if err != nil {
		t.Fatalf("NewActionLogService: %v", err)
	}
	path := log.Path()
	if !log.Verbose() {
		t.Fatal("Verbose deveria ser true com VERBOSE_MODE=1")
	}
	err = log.Record(
		map[string]any{"files": 1, "rows": 3},
		map[string]any{"files": []string{"b.json"}, "warnings": []string{"aviso completo"}},
	)
	if err != nil {
		t.Fatalf("Record: %v", err)
	}
	if err := log.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	lines := readActionLogLines(t, path)
	if len(lines) != 2 {
		t.Fatalf("modo verbose deveria gravar 2 linhas (resumo+detalhes), achei %d:\n%s", len(lines), strings.Join(lines, "\n"))
	}
	if !strings.Contains(lines[0], `"event":"action.summary"`) {
		t.Fatalf("linha 0 deveria ser o resumo: %s", lines[0])
	}
	detail := lines[1]
	for _, want := range []string{
		`"event":"action.details"`,
		`"level":"debug"`,
		`"b.json"`,
		`"aviso completo"`,
	} {
		if !strings.Contains(detail, want) {
			t.Fatalf("detalhes sem %q: %s", want, detail)
		}
	}
}

// Cada chamada abre um arquivo próprio, mesmo para a mesma ação no mesmo
// segundo; o nome é sanitizado.
func TestActionLogServiceSeparateFilePerCall(t *testing.T) {
	resetActionLogDir(t)
	t.Setenv("VERBOSE_MODE", "0")

	first, err := loggingService.NewActionLogService("Export Multi")
	if err != nil {
		t.Fatalf("primeiro NewActionLogService: %v", err)
	}
	second, err := loggingService.NewActionLogService("export-multi")
	if err != nil {
		t.Fatalf("segundo NewActionLogService: %v", err)
	}
	if first.Path() == second.Path() {
		t.Fatalf("duas chamadas reutilizaram o mesmo arquivo: %s", first.Path())
	}
	if !strings.Contains(filepath.Base(first.Path()), "export-multi-") {
		t.Fatalf("ação não sanitizada no nome: %s", first.Path())
	}
	if err := first.Record(map[string]any{"n": 1}, nil); err != nil {
		t.Fatal(err)
	}
	if err := second.Record(map[string]any{"n": 2}, nil); err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	if err := second.Close(); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{first.Path(), second.Path()} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("arquivo de log de ação ausente %s: %v", path, err)
		}
	}
	if err := first.Record(map[string]any{"n": 3}, nil); err == nil {
		t.Fatal("Record após Close deveria falhar")
	}
}
