package loggingService

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

type Fields map[string]any

type EventSink func(level, event, message string, fields Fields)

type eventSinkEntry struct {
	id   uint64
	sink EventSink
}

var (
	eventSinksMu sync.RWMutex
	eventSinks   []eventSinkEntry
	nextSinkID   uint64
)

type Counts struct {
	Total        int
	Processed    int
	Written      int
	Failed       int
	Skipped      int
	ChangedTexts int
}

type Operation struct {
	id       string
	name     string
	fields   Fields
	started  time.Time
	mu       sync.Mutex
	counts   Counts
	finished bool
}

type sessionStats struct {
	counts              Counts
	operationsTotal     int
	operationsFailed    int
	operationsPartial   int
	operationsCancelled int
}

var (
	sessionMu      sync.Mutex
	sessionID      string
	sessionStarted time.Time
	sessionActive  bool
	stats          sessionStats
)

func StartOperation(name string, fields Fields) *Operation {
	return startOperation(name, fields, false)
}

func StartLongOperation(name string, fields Fields) *Operation {
	return startOperation(name, fields, true)
}

func startOperation(name string, fields Fields, emitStart bool) *Operation {
	Init()
	op := &Operation{
		id:      newUUID(),
		name:    strings.TrimSpace(name),
		fields:  copyFields(fields),
		started: time.Now(),
	}
	if op.name == "" {
		op.name = "unknown"
	}
	if emitStart {
		fields := copyFields(op.fields)
		fields["operation_id"] = op.id
		fields["operation"] = op.name
		fields["result"] = "started"
		fields["entry_point"] = "backend"
		emitEvent(zerolog.InfoLevel, "operation.started", "Operação iniciada", fields)
	}
	return op
}

func (o *Operation) SetCounts(counts Counts) {
	if o == nil {
		return
	}
	o.mu.Lock()
	o.counts = counts
	o.mu.Unlock()
}

func (o *Operation) SetFields(fields Fields) {
	if o == nil {
		return
	}
	o.mu.Lock()
	for key, value := range fields {
		o.fields[key] = value
	}
	o.mu.Unlock()
}

func (o *Operation) Finish(err error, counts Counts) {
	if o == nil {
		return
	}
	o.mu.Lock()
	if o.finished {
		o.mu.Unlock()
		return
	}
	o.finished = true
	if counts == (Counts{}) {
		counts = o.counts
	}
	o.counts = counts
	duration := time.Since(o.started).Milliseconds()
	name := o.name
	id := o.id
	fields := copyFields(o.fields)
	o.mu.Unlock()

	if err != nil && counts.Failed == 0 {
		counts.Failed = 1
	}
	result, level, code := classifyResult(err, counts)
	fields["operation_id"] = id
	fields["operation"] = name
	fields["result"] = result
	fields["duration_ms"] = duration
	if code != "" {
		fields["error_code"] = code
	}
	addCounts(fields, counts)
	message := "Operação concluída"
	switch result {
	case "partial":
		message = "Operação concluída parcialmente"
	case "failure":
		message = "Operação falhou"
	case "cancelled":
		message = "Operação cancelada"
	}
	emitEvent(level, "operation.finished", message, fields)
	updateSessionStats(result, counts)
}

func StartSession() {
	Init()
	sessionMu.Lock()
	if sessionActive {
		sessionMu.Unlock()
		return
	}
	sessionActive = true
	sessionStarted = time.Now()
	stats = sessionStats{}
	id := sessionID
	point := entryPoint()
	sessionMu.Unlock()
	emitEvent(zerolog.InfoLevel, "session.start", sessionBanner(appName(), appVersion(), id), Fields{
		"entry_point": point,
		"result":      "started",
	})
}

func sessionBanner(app, version, id string) string {
	lines := []string{
		fmt.Sprintf("app=%s version=%s", app, version),
		fmt.Sprintf("os=%s arch=%s pid=%d", runtime.GOOS, runtime.GOARCH, os.Getpid()),
		fmt.Sprintf("session=%s", id),
	}
	width := 40
	for _, line := range lines {
		if len(line)+2 > width {
			width = len(line) + 2
		}
	}
	border := "+" + strings.Repeat("-", width) + "+"
	var banner strings.Builder
	banner.WriteString(border)
	banner.WriteByte('\n')
	for _, line := range lines {
		fmt.Fprintf(&banner, "| %-*s |\n", width-2, line)
	}
	banner.WriteString(border)
	return banner.String()
}

func EndSession() {
	Init()
	sessionMu.Lock()
	if !sessionActive {
		sessionMu.Unlock()
		return
	}
	sessionActive = false
	duration := time.Since(sessionStarted).Milliseconds()
	id := sessionID
	point := entryPoint()
	statsCopy := stats
	sessionMu.Unlock()
	fields := Fields{
		"session_id":           id,
		"entry_point":          point,
		"result":               "success",
		"duration_ms":          duration,
		"operations_total":     statsCopy.operationsTotal,
		"operations_failed":    statsCopy.operationsFailed,
		"operations_partial":   statsCopy.operationsPartial,
		"operations_cancelled": statsCopy.operationsCancelled,
	}
	addCounts(fields, statsCopy.counts)
	emitEvent(zerolog.InfoLevel, "session.end", "Sessão encerrada", fields)
}

func Record(event string, fields Fields) {
	Init()
	emitEvent(zerolog.InfoLevel, event, "Evento registrado", fields)
}

func RecordLevel(level, event, message string, fields Fields) {
	Init()
	var parsed zerolog.Level
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		parsed = zerolog.DebugLevel
	case "warn", "warning":
		parsed = zerolog.WarnLevel
	case "error":
		parsed = zerolog.ErrorLevel
	default:
		parsed = zerolog.InfoLevel
	}
	emitEvent(parsed, event, message, fields)
}

func RecordError(event string, err error, fields Fields) {
	Init()
	safe := copyFields(fields)
	safe["result"] = "failure"
	if err != nil {
		safe["error_code"] = ErrorCode(err)
	}
	emitEvent(zerolog.ErrorLevel, event, "Falha registrada", safe)
}

func SessionID() string {
	Init()
	sessionMu.Lock()
	defer sessionMu.Unlock()
	return sessionID
}

func ErrorCode(err error) string {
	if err == nil {
		return ""
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return "cancelled"
	}
	if os.IsPermission(err) {
		return "permission_denied"
	}
	if os.IsNotExist(err) {
		return "not_found"
	}
	text := strings.ToLower(err.Error())
	switch {
	case containsAny(text, "permission", "acesso negado", "access is denied"):
		return "permission_denied"
	case containsAny(text, "not found", "não encontrado", "nao encontrado", "inexistente"):
		return "not_found"
	case containsAny(text, "cancel", "cancelad"):
		return "cancelled"
	case containsAny(text, "decode", "decod", "parse", "unmarshal", "corromp", "ilegível", "ilegivel"):
		return "decode"
	case containsAny(text, "encode", "codific", "marshal"):
		return "encode"
	case containsAny(text, "conflict", "conflito", "already exists", "já existe", "ja existe"):
		return "conflict"
	case containsAny(text, "valid", "inválid", "invalid", "malform", "desconhec", "unknown", "nada para", "nenhum"):
		return "validation"
	default:
		return "internal"
	}
}

func classifyResult(err error, counts Counts) (string, zerolog.Level, string) {
	code := ErrorCode(err)
	switch {
	case code == "cancelled":
		return "cancelled", zerolog.WarnLevel, code
	case counts.Written > 0 && counts.Failed > 0:
		return "partial", zerolog.WarnLevel, code
	case err != nil:
		return "failure", zerolog.ErrorLevel, code
	default:
		return "success", zerolog.InfoLevel, ""
	}
}

func AddSink(sink EventSink) func() {
	if sink == nil {
		return func() {}
	}
	eventSinksMu.Lock()
	nextSinkID++
	id := nextSinkID
	eventSinks = append(eventSinks, eventSinkEntry{id: id, sink: sink})
	eventSinksMu.Unlock()
	return func() {
		eventSinksMu.Lock()
		defer eventSinksMu.Unlock()
		for index, entry := range eventSinks {
			if entry.id == id {
				eventSinks = append(eventSinks[:index], eventSinks[index+1:]...)
				return
			}
		}
	}
}

func notifySinks(level, event, message string, fields Fields) {
	eventSinksMu.RLock()
	sinks := append([]eventSinkEntry(nil), eventSinks...)
	eventSinksMu.RUnlock()
	for _, entry := range sinks {
		func() {
			defer func() { _ = recover() }()
			entry.sink(level, event, message, fields)
		}()
	}
}

func emitEvent(level zerolog.Level, event, message string, fields Fields) {
	Init()
	if level < resolveLevel() {
		return
	}
	point := entryPoint()
	if value, ok := fields["entry_point"].(string); ok && validEntryPoint(value) {
		point = strings.ToLower(value)
	}
	event = strings.TrimSpace(event)
	if event == "" {
		event = "app.event"
	}
	ev := log.WithLevel(level).Str("event", event).Str("entry_point", point)
	clean := sanitizeFields(fields)
	keys := make([]string, 0, len(clean))
	for key := range clean {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		ev = ev.Interface(key, clean[key])
	}
	ev.Msg(message)
	notifySinks(level.String(), event, message, clean)
}

func addCounts(fields Fields, counts Counts) {
	fields["total"] = counts.Total
	fields["processed"] = counts.Processed
	fields["written"] = counts.Written
	fields["failed"] = counts.Failed
	fields["skipped"] = counts.Skipped
	fields["changed_texts"] = counts.ChangedTexts
}

func updateSessionStats(result string, counts Counts) {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	stats.operationsTotal++
	switch result {
	case "failure":
		stats.operationsFailed++
	case "partial":
		stats.operationsPartial++
	case "cancelled":
		stats.operationsCancelled++
	}
	stats.counts.Total += counts.Total
	stats.counts.Processed += counts.Processed
	stats.counts.Written += counts.Written
	stats.counts.Failed += counts.Failed
	stats.counts.Skipped += counts.Skipped
	stats.counts.ChangedTexts += counts.ChangedTexts
}

func copyFields(fields Fields) Fields {
	out := make(Fields, len(fields))
	for key, value := range fields {
		out[key] = value
	}
	return out
}

func validEntryPoint(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "ui", "native_menu", "backend", "server", "cli":
		return true
	default:
		return false
	}
}

func containsAny(value string, candidates ...string) bool {
	for _, candidate := range candidates {
		if strings.Contains(value, candidate) {
			return true
		}
	}
	return false
}

func newUUID() string {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return fmt.Sprintf("%x", time.Now().UnixNano())
	}
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", bytes[0:4], bytes[4:6], bytes[6:8], bytes[8:10], bytes[10:16])
}

func resetSessionState() {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	sessionID = newUUID()
	sessionStarted = time.Now()
	sessionActive = false
	stats = sessionStats{}
}
