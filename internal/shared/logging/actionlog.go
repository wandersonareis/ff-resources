package loggingService

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

// ActionLogService grava o log de UMA ação do appmenu (ex.: export-multi) em
// um arquivo .log próprio, separado do log de sessão do app. O formato é o
// mesmo do app (JSON Lines via zerolog, com timestamp/nível/mensagem e campos
// estruturados). O resumo é gravado sempre; os detalhes completos só com
// VERBOSE_MODE=1 — no modo normal o arquivo fica leve.
//
// Uma instância = um arquivo em logs/<prefixo><ação>-<timestamp>.log. Abra
// com NewActionLogService, grave com Record e feche com Close.
type ActionLogService struct {
	action string
	path   string

	mu   sync.Mutex
	file *os.File
}

// NewActionLogService abre um arquivo .log próprio para a ação em logs/ (ao
// lado do executável, como o log do app). Devolve erro de I/O sem derrubar a
// ação; o chamador decide se apenas avisa no log do app.
func NewActionLogService(action string) (*ActionLogService, error) {
	Init()
	dir := LogDir()
	if dir == "" {
		return nil, fmt.Errorf("diretório de logs indisponível")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	action = strings.TrimSpace(action)
	if action == "" {
		action = "action"
	}
	path, file, err := createActionLogFile(dir, action)
	if err != nil {
		return nil, err
	}
	return &ActionLogService{action: action, path: path, file: file}, nil
}

func createActionLogFile(dir, action string) (string, *os.File, error) {
	stamp := time.Now().Format("2006-01-02_15-04-05")
	base := effectivePrefix() + sanitizeAction(action) + "-" + stamp
	for attempt := 0; ; attempt++ {
		name := base + ".log"
		if attempt > 0 {
			name = fmt.Sprintf("%s-%d.log", base, attempt)
		}
		path := filepath.Join(dir, name)
		file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			return path, file, nil
		}
		if !os.IsExist(err) {
			return "", nil, err
		}
	}
}

// ActionLog é o atalho para uma ação pontual: abre o log próprio, grava o
// resumo (e os detalhes em VERBOSE_MODE=1), fecha e devolve o caminho do
// .log gravado.
func ActionLog(action string, summary, details any) (string, error) {
	log, err := NewActionLogService(action)
	if err != nil {
		return "", err
	}
	path := log.Path()
	if err := log.Record(summary, details); err != nil {
		_ = log.Close()
		return "", err
	}
	if err := log.Close(); err != nil {
		return "", err
	}
	return path, nil
}

// Path é o caminho absoluto do arquivo .log da ação ("" em instância nil).
func (l *ActionLogService) Path() string {
	if l == nil {
		return ""
	}
	return l.path
}

// Action é o nome normalizado da ação deste log ("" em instância nil).
func (l *ActionLogService) Action() string {
	if l == nil {
		return ""
	}
	return l.action
}

// Verbose diz se VERBOSE_MODE=1 está ativo (detalhes completos no log).
func (l *ActionLogService) Verbose() bool {
	return verboseEnabled()
}

// Record grava o resumo (sempre; modo normal mais leve) e os detalhes
// (somente com VERBOSE_MODE=1). summary e details podem ser map[string]any,
// Fields ou qualquer valor JSON: objetos têm os campos achatados no evento,
// como nos diagnósticos do app; valores não-objeto entram em "payload".
func (l *ActionLogService) Record(summary, details any) error {
	if l == nil {
		return fmt.Errorf("log de ação não inicializado")
	}
	if err := l.write("action.summary", zerolog.InfoLevel, "Resumo da ação "+l.action, summary); err != nil {
		return err
	}
	if !verboseEnabled() || details == nil {
		return nil
	}
	return l.write("action.details", zerolog.DebugLevel, "Detalhes da ação "+l.action, details)
}

func (l *ActionLogService) write(event string, level zerolog.Level, message string, payload any) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return fmt.Errorf("log de ação já fechado")
	}

	sessionMu.Lock()
	session := sessionID
	sessionMu.Unlock()

	var buf bytes.Buffer
	base := zerolog.New(&buf).Level(zerolog.DebugLevel).With().
		Timestamp().
		Str("session_id", session).
		Str("app", appName()).
		Str("app_version", appVersion()).
		Str("action", l.action).
		Logger()
	ev := base.WithLevel(level).
		Str("event", event).
		Str("entry_point", entryPoint())
	fields := actionPayloadFields(payload)
	for _, key := range sortedKeys(fields) {
		ev = ev.Interface(key, fields[key])
	}
	ev.Msg(message)
	_, err := l.file.Write(buf.Bytes())
	return err
}

// Close fecha o arquivo .log da ação (idempotente; solta o handle no Windows).
func (l *ActionLogService) Close() error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return nil
	}
	err := l.file.Close()
	l.file = nil
	return err
}

func actionPayloadFields(payload any) map[string]any {
	switch v := payload.(type) {
	case nil:
		return nil
	case map[string]any:
		return v
	case Fields:
		out := make(map[string]any, len(v))
		for k, val := range v {
			out[k] = val
		}
		return out
	default:
		raw, err := json.Marshal(v)
		if err != nil {
			return map[string]any{"payload_error": err.Error()}
		}
		var asMap map[string]any
		if json.Unmarshal(raw, &asMap) == nil && asMap != nil {
			return asMap
		}
		return map[string]any{"payload": json.RawMessage(raw)}
	}
}

func sanitizeAction(action string) string {
	action = strings.ToLower(strings.TrimSpace(action))
	if action == "" {
		return "action"
	}
	out := make([]rune, 0, len(action))
	for _, r := range action {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			out = append(out, r)
		} else if r == ' ' || r == '.' || r == '/' {
			out = append(out, '-')
		}
	}
	if len(out) == 0 {
		return "action"
	}
	return string(out)
}
