package progress

import (
	"strings"
	"testing"

	"ffresources/internal/shared/logging"
	"ffresources/testdata/ffx/tempdir"
)

// captured é a seam de publicação: grava (evento, snapshot) sem tocar no
// wails.
type captured struct {
	events []string
	snaps  []BatchSnapshot
}

func newTestEmitter(warn func(string)) (*Emitter, *captured) {
	em := NewEmitter(warn)
	cap := &captured{}
	em.emit = func(event string, snap BatchSnapshot) {
		cap.events = append(cap.events, event)
		cap.snaps = append(cap.snaps, snap)
	}
	return em, cap
}

func (c *captured) count(event string) int {
	n := 0
	for _, e := range c.events {
		if e == event {
			n++
		}
	}
	return n
}

func (c *captured) last() BatchSnapshot {
	return c.snaps[len(c.snaps)-1]
}

// WithWindow devolve uma cópia que tenta a janela alvo e cai no emit normal
// quando a janela não existe (testes/CLI/sem app Wails).
func TestEmitterWithWindowFallsBackToEmit(t *testing.T) {
	em, cap := newTestEmitter(nil)
	scoped := em.WithWindow("multi-export")
	if scoped == em {
		t.Fatal("WithWindow deveria devolver uma cópia")
	}
	batch := scoped.NewBatch("Escopo")
	batch.End()
	if cap.count("ProgressStart") != 1 || cap.count("ProgressEnd") != 1 {
		t.Fatalf("eventos = %v, quer start/end no fallback", cap.events)
	}
	if got := cap.last().Window; got != "multi-export" {
		t.Fatalf("Window do snapshot = %q, quer multi-export", got)
	}
	// Batch normal (janela principal) não carrega destino.
	em2, cap2 := newTestEmitter(nil)
	em2.NewBatch("Main").End()
	if got := cap2.last().Window; got != "" {
		t.Fatalf("Window do batch principal = %q, quer vazio", got)
	}
}

// O padrão é INDETERMINADO: NewBatch publica ProgressStart sem steps (o
// modal abre com barra indeterminada) e End encerra; só quem declara
// Steps/StepsWithTotals sai disso e publica os passos.
func TestBatchIndeterminateByDefault(t *testing.T) {
	em, cap := newTestEmitter(nil)
	batch := em.NewBatch("Operação curta")
	if got := cap.count("ProgressStart"); got != 1 {
		t.Fatalf("ProgressStart: %d, esperado 1", got)
	}
	start := cap.last()
	if start.Title != "Operação curta" || len(start.Steps) != 0 || start.Done {
		t.Fatalf("start indeterminado inesperado: %+v", start)
	}
	if got := cap.count("ProgressUpdate"); got != 0 {
		t.Fatalf("NewBatch não deveria publicar update: %d", got)
	}
	batch.End()
	end := cap.last()
	if !end.Done || len(end.Steps) != 0 {
		t.Fatalf("end indeterminado inesperado: %+v", end)
	}

	// Declarar steps depois do start muda para determinado (Update, não Start).
	em2, cap2 := newTestEmitter(nil)
	b2 := em2.NewBatch("Lote")
	b2.Steps("A")
	if cap2.count("ProgressStart") != 1 || cap2.count("ProgressUpdate") != 1 {
		t.Fatalf("eventos = %v, esperado Start+Update", cap2.events)
	}
	if len(cap2.last().Steps) != 1 {
		t.Fatalf("update deveria levar o step declarado: %+v", cap2.last())
	}
}

// O ciclo agrupado: steps declarados upfront (o ProgressStart leva a
// lista completa), conduzidos como Reporter, encerrados um a um até o
// ProgressEnd com o estado final.
func TestBatchCycle(t *testing.T) {
	em, cap := newTestEmitter(nil)
	batch := em.NewBatch("Exportando textos (XLSX)…")
	steps := batch.Steps("Eventos", "Sistema")
	if len(steps) != 2 {
		t.Fatalf("steps declarados: %d, esperado 2", len(steps))
	}

	// Primeira declaração é o ProgressStart: modal abre com os dois steps
	// pendentes.
	if got := cap.count("ProgressStart"); got != 1 {
		t.Fatalf("ProgressStart: %d, esperado 1", got)
	}
	start := cap.last()
	if start.Title != "Exportando textos (XLSX)…" || len(start.Steps) != 2 {
		t.Fatalf("start: %+v", start)
	}
	for _, st := range start.Steps {
		if st.State != StepPending {
			t.Fatalf("step %q deveria abrir pendente, veio %q", st.Label, st.State)
		}
	}

	// Ação 1: begin indeterminado, total chega com a extração (SetTotal),
	// tick por item, end. Ticks de meio de lote são throttled — o estado
	// completo só aparece na transição (End publica forçado).
	steps[0].Begin("", 0)
	steps[0].SetTotal(301)
	for range 3 {
		steps[0].Step("ev")
	}
	if snap := cap.last(); snap.Current != 0 || snap.Steps[0].State != StepRunning {
		t.Fatalf("durante ação 1: %+v", snap)
	}
	steps[0].End()
	if snap := cap.last(); snap.Steps[0].Total != 301 || snap.Steps[0].Processed != 3 || snap.Steps[0].State != StepDone {
		t.Fatalf("end da ação 1 deveria levar 3/301 done: %+v", snap.Steps[0])
	}

	// Ação 2: começa e encerra — a corrente anda.
	steps[1].Begin("", 1)
	steps[1].Step("command")
	steps[1].End()
	if snap := cap.last(); snap.Current != 1 || snap.Steps[1].State != StepDone {
		t.Fatalf("durante ação 2: %+v", snap)
	}

	batch.SetSummary(7, "mods/edits")
	batch.End()
	end := cap.last()
	if !end.Done || end.Written != 7 || end.Destination != "mods/edits" {
		t.Fatalf("end: %+v", end)
	}
	if end.Steps[0].Processed != 3 || end.Steps[0].State != StepDone {
		t.Fatalf("end step 1: %+v", end.Steps[0])
	}
	if end.Steps[1].Processed != 1 || end.Steps[1].State != StepDone {
		t.Fatalf("end step 2: %+v", end.Steps[1])
	}
	if end.Current != 1 {
		t.Fatalf("current final %d, esperado 1 (última ação)", end.Current)
	}

	// End idempotente: nenhum evento extra. Steps pós-End: canais
	// soltos, publicam nada.
	before := len(cap.events)
	batch.End()
	batch.Step("Tarde").Begin("", 0)
	if len(cap.events) != before {
		t.Fatalf("End/step pós-End publicou %d evento(s)", len(cap.events)-before)
	}
}

// StepsWithTotals: o ProgressStart leva os TOTAIS já declarados (o modal
// reserva a largura da contagem antes de a ação começar), com os steps
// ainda pendentes; a condução (Begin/Step/End) segue igual à de Steps.
func TestStepsWithTotalsStartCarriesTotals(t *testing.T) {
	em, cap := newTestEmitter(nil)
	batch := em.NewBatch("Exportando textos (JSON)…")
	steps := batch.StepsWithTotals(
		StepSpec{Label: "Eventos", Total: 301},
		StepSpec{Label: "Habilidades", Total: 42},
		StepSpec{Label: "Residentes"}, // total ainda desconhecido
	)
	if len(steps) != 3 {
		t.Fatalf("steps declarados: %d, esperado 3", len(steps))
	}
	if got := cap.count("ProgressStart"); got != 1 {
		t.Fatalf("ProgressStart: %d, esperado 1", got)
	}
	start := cap.last()
	wantTotals := []int{301, 42, 0}
	for i, st := range start.Steps {
		if st.State != StepPending {
			t.Fatalf("step %q deveria abrir pendente, veio %q", st.Label, st.State)
		}
		if st.Total != wantTotals[i] {
			t.Fatalf("step %q total %d, esperado %d", st.Label, st.Total, wantTotals[i])
		}
	}

	// O Begin do export não zera o total declarado (repete o mesmo valor).
	steps[0].Begin("Eventos", 301)
	steps[0].Step("ev")
	steps[0].End()
	if snap := cap.last(); snap.Steps[0].Processed != 1 || snap.Steps[0].Total != 301 {
		t.Fatalf("step 1: %+v", snap.Steps[0])
	}
}

// O throttle: rajada de ticks no mesmo instante não re-renderiza a UI —
// só transições (Begin/End) publicam; o End do step leva o estado CHEIO.
func TestBatchThrottle(t *testing.T) {
	em, cap := newTestEmitter(nil)
	batch := em.NewBatch("Extração")
	step := batch.Step("Arquivos")
	step.Begin("", 100)
	updates := cap.count("ProgressUpdate")
	for range 100 {
		step.Step("f")
	}
	if more := cap.count("ProgressUpdate") - updates; more > 5 {
		t.Fatalf("rajada de 100 ticks publicou %d updates (throttle de 10/s)", more)
	}
	step.End()
	if last := cap.last(); last.Steps[0].Processed != 100 || last.Steps[0].State != StepDone {
		t.Fatalf("o End deveria publicar o estado cheio, veio %+v", last.Steps[0])
	}
}

// Issue: conta na ação, avança o item e tosta com cap — além do cap o
// erro segue só no diagnóstico.
func TestStepIssueCap(t *testing.T) {
	loggingService.ResetForTest(tempdir.TempDir(t))
	t.Cleanup(func() { loggingService.ResetForTest(tempdir.TempDir(t)) })

	warns := 0
	em, cap := newTestEmitter(func(string) { warns++ })
	batch := em.NewBatch("Lote")
	step := batch.Step("Eventos")
	step.Begin("", 20)
	for range maxIssueToasts + 5 {
		step.Issue("ev", "falha")
	}
	if warns != maxIssueToasts {
		t.Fatalf("toasts: %d, esperado o cap %d", warns, maxIssueToasts)
	}
	step.End()
	batch.End()
	end := cap.last()
	if end.IssueCount != maxIssueToasts+5 {
		t.Fatalf("issueCount %d, esperado %d", end.IssueCount, maxIssueToasts+5)
	}
	if end.Steps[0].Processed != maxIssueToasts+5 {
		t.Fatalf("issue deveria contar como item concluído: processed %d", end.Steps[0].Processed)
	}
}

// Fail marca a ação como falha no resultado — vale mesmo depois do End
// (o autor do batch decide o veredito) — e o batch sai failed.
func TestStepFail(t *testing.T) {
	em, cap := newTestEmitter(nil)
	batch := em.NewBatch("Export")
	step := batch.Step("Macro")
	step.Begin("", 10)
	step.End()
	step.Fail("no matching macro chunks")
	batch.End()
	final := cap.last()
	if !final.Failed || final.Steps[0].State != StepError || !strings.Contains(final.Steps[0].Error, "macro") {
		t.Fatalf("batch falho: %+v", final)
	}
	if final.Steps[0].State == StepDone {
		t.Fatalf("Fail deveria sobrescrever o done: %+v", final.Steps[0])
	}
}

// Sem emitter (testes/CLI/appcore): batch nil, steps nil, tudo no-op —
// nenhuma operação derruba por falta de progresso.
func TestNilSafety(t *testing.T) {
	var em *Emitter
	batch := em.NewBatch("Nada")
	if batch != nil {
		t.Fatal("emitter nil deveria dar batch nil")
	}
	if steps := batch.Steps("A", "B"); steps != nil {
		t.Fatal("steps de batch nil deveria ser nil")
	}
	if steps := batch.StepsWithTotals(StepSpec{Label: "A", Total: 1}); steps != nil {
		t.Fatal("steps com total de batch nil deveria ser nil")
	}
	if step := batch.Step("A"); step != nil {
		t.Fatal("step de batch nil deveria ser nil")
	}
	// Todos os canais são nil-receiver-safe: chamar direto não pânica.
	var nilStep *Step
	nilStep.Begin("", 0)
	nilStep.SetTotal(1)
	nilStep.Step("x")
	nilStep.Issue("x", "boom")
	nilStep.End()
	nilStep.Fail("boom")
	batch.SetSummary(0, "")
	batch.Fail()
	batch.End()

	// OrNop: nil vira no-op explícito.
	r := OrNop(nil)
	r.Begin("", 0)
	r.Step("x")
	r.Issue("x", "boom")
	r.End()
	if _, ok := r.(nopReporter); !ok {
		t.Fatal("OrNop(nil) deveria devolver o no-op")
	}
}

// Ação medida por VOLUME: o backend conta bytes (repack do PSARC), o total é o
// planejado e a unidade viaja no snapshot para o frontend formatar em GB.
func TestStepAddCountsBytes(t *testing.T) {
	em, cap := newTestEmitter(nil)
	batch := em.NewBatch("Empacotando FFX_Data")
	const total = 5 * 1024 * 1024 * 1024
	steps := batch.StepsWithTotals(StepSpec{Label: "Empacotando", Total: total, Unit: UnitBytes})
	if len(steps) != 1 {
		t.Fatalf("steps: %d", len(steps))
	}
	steps[0].Begin("Empacotando", total)
	if snap := cap.last(); snap.Steps[0].Unit != UnitBytes {
		t.Fatalf("unit no snapshot = %q", snap.Steps[0].Unit)
	}

	// Ticks de meio de lote são throttled; o End publica o estado cheio.
	steps[0].Add(1024)
	steps[0].Add(2048)
	steps[0].End()
	snap := cap.last()
	if snap.Steps[0].Processed != 3072 {
		t.Fatalf("processed = %d, quer 3072", snap.Steps[0].Processed)
	}
	if snap.Steps[0].Total != total {
		t.Fatalf("total = %d", snap.Steps[0].Total)
	}
}

// Add em step/batch nil não pânica (testes/CLI sem emitter).
func TestStepAddNilSafe(t *testing.T) {
	var nilStep *Step
	nilStep.Add(10)
}
