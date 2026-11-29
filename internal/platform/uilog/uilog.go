// Package uilog é a ponte do log do app para a JANELA DE LOGS: cada entrada
// vai ao MESMO destino do loggingService (console colorido + arquivo JSON —
// "o mesmo log da janela é o log em arquivo e console") e, além disso, ao
// buffer da sessão (histórico: abrir a janela a qualquer momento mostra tudo
// que já foi feito) e ao bus de eventos do Wails (a exibição aberta — janela
// desktop ou drawer web — renderiza ao vivo).
//
// O log é feito DEPOIS da ação: as funções recebem o resultado em mãos
// (File recebe o status por arquivo — sucesso/falha na MESMA linha do
// caminho) e nunca interrompem o fluxo que as chama.
//
// Pacote separado (nem loggingService, nem services): loggingService é
// zerolog puro (sem dependência do Wails) e services é importado por
// builders. A granularidade por binário do apply NÃO passa por builders:
// quem observa as gravações é o gravador de common
// (common.RecordWrites — todo escritor de binário passa por
// common.WriteBytesToFile) e quem narra é o serviço de import
// (backend/services/import_log.go). Assim builders→uilog nunca existe.
package uilog

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"ffresources/internal/shared/logging"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Níveis das entradas — o frontend colore por aqui: success verde, error
// vermelho, info azul, warn laranja (o padrão de terminal pedido).
const (
	LevelInfo    = "info"
	LevelSuccess = "success"
	LevelWarn    = "warn"
	LevelError   = "error"
)

// Status das linhas de arquivo (File). Os rótulos do appcore (Status.String)
// também são aceitos — o nível é derivado em levelForStatus.
const (
	StatusOk      = "ok"
	StatusFailed  = "falha"
	StatusIgnored = "ignorado"
	StatusExists  = "já existe"
)

// Eventos no bus do Wails — a exibição de logs assina o primeiro e se
// esvazia no segundo (botão "Limpar").
const (
	EventAppend  = "UILog"
	EventCleared = "UILogCleared"
)

// Entry é UMA linha da janela de logs. Path+Status (não vazios) caracterizam
// a linha de arquivo: "caminho — status: mensagem" na mesma linha; sem Path
// é linha de ação: "[ação] mensagem".
type Entry struct {
	Time         int64  `json:"time"`
	Level        string `json:"level"`
	Action       string `json:"action,omitempty"`
	Message      string `json:"message"`
	Path         string `json:"path,omitempty"`
	Status       string `json:"status,omitempty"`
	Event        string `json:"event,omitempty"`
	OperationID  string `json:"operation_id,omitempty"`
	Result       string `json:"result,omitempty"`
	DurationMS   int64  `json:"duration_ms,omitempty"`
	ErrorCode    string `json:"error_code,omitempty"`
	Total        int    `json:"total,omitempty"`
	Processed    int    `json:"processed,omitempty"`
	Written      int    `json:"written,omitempty"`
	Failed       int    `json:"failed,omitempty"`
	Skipped      int    `json:"skipped,omitempty"`
	ChangedTexts int    `json:"changed_texts,omitempty"`
}

// bufferCap é o teto de segurança do histórico da sessão: além disso, as
// entradas mais antigas caem (arquivo/console continuam com tudo — o buffer
// é só para "abrir a janela e ver o que já foi feito").
const bufferCap = 10000

var (
	mu sync.Mutex
	// entries é o histórico da sessão (mais antigas primeiro), fonte única
	// da verdade da exibição — webviews são contextos JS separados, então
	// guardar log no frontend não sobrevive a fechar/abrir a janela.
	entries []Entry
)

func init() {
	loggingService.AddSink(acceptLogEvent)
}

// Info registra uma linha de ação em nível info (azul).
func Info(action, format string, args ...any) {
	publish(LevelInfo, action, fmt.Sprintf(format, args...), "", "")
}

// Success registra uma linha de ação bem-sucedida (verde).
func Success(action, format string, args ...any) {
	publish(LevelSuccess, action, fmt.Sprintf(format, args...), "", "")
}

// Warn registra um aviso recuperável (laranja).
func Warn(action, format string, args ...any) {
	publish(LevelWarn, action, fmt.Sprintf(format, args...), "", "")
}

// Error registra uma falha (vermelho).
func Error(action, format string, args ...any) {
	publish(LevelError, action, fmt.Sprintf(format, args...), "", "")
}

// File registra o resultado de UM arquivo — o caminho e o status na MESMA
// linha ("command.bin — gravado: imported/command.bin"). status aceita as
// constantes Status* e os rótulos do appcore ("gravado", "sobrescrito",
// "incompatível"…); o nível (cor) é derivado. detail carrega o motivo
// (falha) ou o destino (gravado) e pode ser vazio.
func File(action, path, status, detail string) {
	publish(levelForStatus(status), action, detail, path, status)
}

// Clear zera o histórico da sessão e avisa as exibições abertas
// (EventCleared). O arquivo e o console de log NÃO são afetados: são o
// histórico permanente da execução.
func Clear() {
	mu.Lock()
	entries = nil
	mu.Unlock()
	if app := application.Get(); app != nil {
		app.Event.Emit(EventCleared)
	}
}

// History devolve uma cópia das entradas da sessão (mais antigas primeiro)
// — é a semeadura da exibição no momento em que abre.
func History() []Entry {
	mu.Lock()
	defer mu.Unlock()
	out := make([]Entry, len(entries))
	copy(out, entries)
	return out
}

func publish(level, action, message, path, status string) {
	e := Entry{
		Time:    time.Now().UnixMilli(),
		Level:   level,
		Action:  action,
		Message: loggingService.RedactText(message),
		Path:    loggingService.RedactPath(path),
		Status:  status,
		Event:   eventForAction(action),
		Result:  resultForLevel(level),
	}
	fields := loggingService.Fields{
		"ui_level": e.Level,
		"source":   "ui",
		"action":   e.Action,
		"path":     e.Path,
		"status":   e.Status,
		"result":   e.Result,
		"detail":   e.Message,
	}
	loggingService.RecordLevel(level, e.Event, consoleLine(e, action), fields)
}

func acceptLogEvent(level, event, message string, fields loggingService.Fields) {
	uiLevel := level
	if value, ok := fields["ui_level"].(string); ok && value != "" {
		uiLevel = value
	}
	action, _ := fields["action"].(string)
	if action == "" {
		action, _ = fields["operation"].(string)
	}
	path, _ := fields["path"].(string)
	status, _ := fields["status"].(string)
	operationID, _ := fields["operation_id"].(string)
	result, _ := fields["result"].(string)
	errorCode, _ := fields["error_code"].(string)
	detail, _ := fields["detail"].(string)
	if detail == "" {
		detail = message
	}
	e := Entry{
		Time:         time.Now().UnixMilli(),
		Level:        uiLevel,
		Action:       action,
		Message:      detail,
		Path:         loggingService.RedactPath(path),
		Status:       status,
		Event:        event,
		OperationID:  operationID,
		Result:       result,
		DurationMS:   int64(intValue(fields["duration_ms"])),
		ErrorCode:    errorCode,
		Total:        intValue(fields["total"]),
		Processed:    intValue(fields["processed"]),
		Written:      intValue(fields["written"]),
		Failed:       intValue(fields["failed"]),
		Skipped:      intValue(fields["skipped"]),
		ChangedTexts: intValue(fields["changed_texts"]),
	}
	mu.Lock()
	entries = append(entries, e)
	if len(entries) > bufferCap {
		entries = entries[len(entries)-bufferCap:]
	}
	mu.Unlock()
	if app := application.Get(); app != nil {
		app.Event.Emit(EventAppend, e)
	}
}

func eventForAction(action string) string {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "import":
		return "ui.import"
	case "export":
		return "ui.export"
	case "save":
		return "ui.save"
	case "vbf":
		return "ui.vbf"
	default:
		return "ui.log"
	}
}

func resultForLevel(level string) string {
	switch level {
	case LevelError:
		return "failure"
	case LevelWarn:
		return "partial"
	default:
		return "success"
	}
}

func intValue(value any) int {
	switch typed := value.(type) {
	case int:
		return typed
	case int64:
		return int(typed)
	case float64:
		return int(typed)
	default:
		return 0
	}
}

// consoleLine monta a linha única: "[ação] mensagem" ou, nas linhas de
// arquivo, "[ação] path — status: detalhe".
func consoleLine(e Entry, action string) string {
	if e.Path == "" {
		return fmt.Sprintf("%s: %s", action, e.Message)
	}
	line := fmt.Sprintf("%s: %s — %s", action, e.Path, e.Status)
	if e.Message != "" {
		line += ": " + e.Message
	}
	return line
}

// levelForStatus deriva o nível (cor) do status da linha de arquivo:
// gravado/sobrescrito são sucesso; falha/incompatível são erro; ignorado e
// colisão são aviso; desconhecido é info.
func levelForStatus(status string) string {
	switch status {
	case StatusOk, "gravado", "sobrescrito":
		return LevelSuccess
	case StatusFailed, "incompatível":
		return LevelError
	case StatusIgnored, StatusExists:
		return LevelWarn
	default:
		return LevelInfo
	}
}
