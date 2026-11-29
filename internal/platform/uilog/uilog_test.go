package uilog

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"ffresources/internal/shared/logging"
	"ffresources/testdata/ffx/tempdir"
)

// reset limpa o buffer entre testes (o pacote é estado de sessão).
func reset() {
	Clear()
}

// TestFileLevels confere o mapeamento status → nível (a cor da janela).
func TestFileLevels(t *testing.T) {
	reset()

	cases := map[string]string{
		StatusOk:       LevelSuccess,
		"gravado":      LevelSuccess,
		"sobrescrito":  LevelSuccess,
		StatusFailed:   LevelError,
		"incompatível": LevelError,
		StatusIgnored:  LevelWarn,
		StatusExists:   LevelWarn,
		"qualquer":     LevelInfo,
	}
	for status, want := range cases {
		File("Import", "caminho.bin", status, "detalhe")
		h := History()
		if len(h) == 0 {
			t.Fatalf("status %q: sem entradas", status)
		}
		if got := h[len(h)-1].Level; got != want {
			t.Errorf("status %q: nível %q, queria %q", status, got, want)
		}
		reset()
	}
}

// TestFileEntryShape confere a linha de arquivo: path e status presentes,
// detalhe na mensagem — o contrato do renderizador ("sucesso ou falha na
// mesma linha do caminho").
func TestFileEntryShape(t *testing.T) {
	reset()

	File("Import", `C:\jogo\command.bin`, "gravado", `C:\jogo\imported\command.bin`)

	h := History()
	if len(h) != 1 {
		t.Fatalf("queria 1 entrada, veio %d", len(h))
	}
	e := h[0]
	if e.Path != "command.bin" {
		t.Errorf("path = %q", e.Path)
	}
	if e.Status != "gravado" {
		t.Errorf("status = %q", e.Status)
	}
	if e.Message != "<path>" {
		t.Errorf("message = %q", e.Message)
	}
	if e.Action != "Import" {
		t.Errorf("action = %q", e.Action)
	}
	if e.Time <= 0 {
		t.Errorf("time não preenchido: %d", e.Time)
	}
}

// TestBufferCap confere o teto do histórico: além de bufferCap, as entradas
// mais antigas caem e a ordem se mantém.
func TestBufferCap(t *testing.T) {
	reset()

	for i := 0; i < bufferCap+50; i++ {
		Info("Teste", "linha %d", i)
	}
	h := History()
	if len(h) != bufferCap {
		t.Fatalf("histórico = %d entradas, queria %d", len(h), bufferCap)
	}
	if !strings.Contains(h[0].Message, "linha 50") {
		t.Errorf("a mais antiga deveria ser a linha 50, veio %q", h[0].Message)
	}
	if !strings.Contains(h[len(h)-1].Message, strconv.Itoa(bufferCap+49)) {
		t.Errorf("a mais nova deveria ser a linha %d, veio %q", bufferCap+49, h[len(h)-1].Message)
	}
}

// TestClear zera o histórico.
func TestClear(t *testing.T) {
	reset()

	Info("Teste", "uma linha")
	Success("Teste", "outra linha")
	if len(History()) != 2 {
		t.Fatalf("queria 2 entradas, veio %d", len(History()))
	}
	Clear()
	if got := History(); len(got) != 0 {
		t.Fatalf("depois do Clear queria 0 entradas, veio %d", len(got))
	}
}

// TestWriteThroughFile confere que a MESMA linha chega ao arquivo de log do
// app (JSON, campo message) — "o mesmo log da janela é o log em arquivo".
func TestWriteThroughFile(t *testing.T) {
	reset()

	dir := tempdir.TempDir(t)
	loggingService.ResetForTest(dir)
	defer func() { loggingService.ResetForTest(tempdir.TempDir(t)) }()

	File("Import", `C:\jogo\fscene.bin`, "falha", "reconstrução inválida")
	Success("Import", "lote concluído")

	files, err := filepath.Glob(filepath.Join(dir, "*.log"))
	if err != nil || len(files) == 0 {
		t.Fatalf("sem arquivo de log em %s (err=%v)", dir, err)
	}
	raw, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatalf("lendo log: %v", err)
	}

	var sawFile, sawSuccess bool
	for _, line := range strings.Split(string(raw), "\n") {
		if line == "" {
			continue
		}
		var rec map[string]any
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatalf("linha não-JSON: %q (%v)", line, err)
		}
		if rec["event"] == "ui.import" && rec["action"] == "Import" && rec["path"] == "fscene.bin" && rec["status"] == "falha" {
			sawFile = true
		}
		if rec["event"] == "ui.import" && rec["action"] == "Import" && rec["result"] == "success" {
			sawSuccess = true
		}
	}
	if !sawFile {
		t.Errorf("a linha de arquivo (path — status: detalhe) não chegou ao log: %s", raw)
	}
	if !sawSuccess {
		t.Error("a linha de sucesso não chegou ao log")
	}
}

func TestCentralOperationAppearsInHistory(t *testing.T) {
	reset()
	dir := tempdir.TempDir(t)
	loggingService.ResetForTest(dir)
	defer func() { loggingService.ResetForTest(tempdir.TempDir(t)) }()

	loggingService.StartLongOperation("text.import.apply", loggingService.Fields{"format": "json"}).Finish(nil, loggingService.Counts{Total: 1, Written: 1})

	var found *Entry
	for _, entry := range History() {
		if entry.Event == "operation.finished" && entry.OperationID != "" {
			copy := entry
			found = &copy
		}
	}
	if found == nil {
		t.Fatalf("operação central ausente no histórico: %+v", History())
	}
	if found.Action != "text.import.apply" || found.Result != "success" || found.Written != 1 {
		t.Fatalf("operação sem campos estruturados: %+v", found)
	}
}

// TestConcurrentPublish roda publicações paralelas: sem data race, sem
// perder entradas (go test -race é o juiz final).
func TestConcurrentPublish(t *testing.T) {
	reset()

	const goroutines, perG = 8, 50
	var wg sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < perG; i++ {
				Info("Teste", "g%d-%d", g, i)
			}
		}(g)
	}
	wg.Wait()
	if got := len(History()); got != goroutines*perG {
		t.Errorf("histórico = %d, queria %d", got, goroutines*perG)
	}
}
