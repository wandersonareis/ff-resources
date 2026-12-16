package opresult

import "testing"

func TestEmitPublicaResultadoComTomPadrao(t *testing.T) {
	var gotEvent string
	var got Result
	prev := emit
	emit = func(event string, result Result) {
		gotEvent, got = event, result
	}
	t.Cleanup(func() { emit = prev })

	Emit(Result{Kind: "export", Title: "Exportar Eventos", Destination: "/tmp/exports"})
	if gotEvent != EventName {
		t.Fatalf("evento = %q, esperado %q", gotEvent, EventName)
	}
	if got.Tone != ToneSuccess {
		t.Fatalf("tom = %q, esperado %q", got.Tone, ToneSuccess)
	}
	if got.Destination != "/tmp/exports" || got.Title != "Exportar Eventos" {
		t.Fatalf("resultado inesperado: %+v", got)
	}
}

func TestEmitIgnoraResultadoSemTitulo(t *testing.T) {
	calls := 0
	prev := emit
	emit = func(string, Result) { calls++ }
	t.Cleanup(func() { emit = prev })

	Emit(Result{Kind: "import"})
	if calls != 0 {
		t.Fatalf("Emit sem título publicou %d vez(es)", calls)
	}
}
