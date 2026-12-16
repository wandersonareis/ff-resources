// Package opresult publica o resultado final de operações disparadas pelo
// appmenu nativo (exportar/importar/extrair) para o modal compartilhado do
// frontend. Espelha o tipo OperationResult do pacote frontend/shared.
//
// O evento Wails "OperationResult" carrega o payload; o OperationResultHost
// montado na janela principal abre o modal e o caminho de destino mostrado é
// clicável (abre no gerenciador de arquivos via explorer.Reveal).
package opresult

import "github.com/wailsapp/wails/v3/pkg/application"

// EventName é o nome do evento Wails consumido pelo OperationResultHost.
const EventName = "OperationResult"

const (
	ToneSuccess = "success"
	ToneWarning = "warning"
	ToneError   = "error"
)

// Section é uma lista de linhas no modal (arquivos gerados, problemas).
type Section struct {
	Title string   `json:"title"`
	Items []string `json:"items"`
	Tone  string   `json:"tone,omitempty"`
}

// Result é o payload do evento "OperationResult".
type Result struct {
	Kind        string    `json:"kind"`
	Tone        string    `json:"tone"`
	Title       string    `json:"title"`
	Summary     string    `json:"summary,omitempty"`
	Destination string    `json:"destination,omitempty"`
	Sections    []Section `json:"sections,omitempty"`
}

// emit é a seam de publicação (testes capturam sem wails).
var emit = emitWails

func emitWails(event string, result Result) {
	if app := application.Get(); app != nil {
		app.Event.Emit(event, result)
	}
}

// Emit publica o resultado no frontend. Sem app/título não faz nada.
func Emit(result Result) {
	if result.Title == "" {
		return
	}
	if result.Tone == "" {
		result.Tone = ToneSuccess
	}
	emit(EventName, result)
}
