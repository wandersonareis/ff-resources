package loggingService

import (
	"context"
	"log/slog"
	"strings"

	"github.com/rs/zerolog"
)

type slogHandler struct {
	attrs  []slog.Attr
	groups []string
}

func NewSlogLogger() *slog.Logger {
	return slog.New(&slogHandler{})
}

func SlogLevel() slog.Level {
	switch resolveLevel() {
	case zerolog.DebugLevel:
		return slog.LevelDebug
	case zerolog.WarnLevel:
		return slog.LevelWarn
	case zerolog.ErrorLevel:
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func (h *slogHandler) Enabled(_ context.Context, level slog.Level) bool {
	if level < SlogLevel() {
		return false
	}
	return level >= slog.LevelWarn || resolveLevel() == zerolog.DebugLevel
}

func (h *slogHandler) Handle(_ context.Context, record slog.Record) error {
	message := record.Message
	binding := strings.HasPrefix(message, "Binding call")
	fields := Fields{
		"source":      "wails",
		"entry_point": "backend",
	}
	for _, attr := range h.attrs {
		h.addAttr(fields, attr)
	}
	record.Attrs(func(attr slog.Attr) bool {
		h.addAttr(fields, attr)
		return true
	})
	event := "wails.log"
	if binding {
		event = "wails.binding_call"
		if strings.HasPrefix(message, "Binding call started") {
			fields["result"] = "started"
			message = "Chamada de binding iniciada"
		} else {
			fields["result"] = "success"
			message = "Chamada de binding concluída"
			if record.Level >= slog.LevelError {
				fields["result"] = "failure"
				fields["error_code"] = "internal"
			}
		}
	} else {
		message = RedactText(message)
	}
	emitEvent(toZerologLevel(record.Level), event, message, fields)
	return nil
}

func (h *slogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	clone := *h
	clone.attrs = append([]slog.Attr(nil), h.attrs...)
	clone.attrs = append(clone.attrs, attrs...)
	return &clone
}

func (h *slogHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	clone := *h
	clone.groups = append(append([]string(nil), h.groups...), name)
	return &clone
}

func (h *slogHandler) addAttr(fields Fields, attr slog.Attr) {
	key := strings.ToLower(attr.Key)
	if len(h.groups) > 0 {
		key = strings.Join(h.groups, ".") + "." + key
	}
	switch key {
	case "args", "result", "body", "payload", "error", "err", "cause", "message", "content", "translation":
		return
	}
	value := attr.Value.Resolve()
	if key == "id" {
		fields["operation_id"] = value.String()
		return
	}
	if key == "method" {
		fields["operation"] = value.String()
		return
	}
	fields[key] = value.Any()
}

func toZerologLevel(level slog.Level) zerolog.Level {
	switch {
	case level >= slog.LevelError:
		return zerolog.ErrorLevel
	case level >= slog.LevelWarn:
		return zerolog.WarnLevel
	case level >= slog.LevelInfo:
		return zerolog.InfoLevel
	default:
		return zerolog.DebugLevel
	}
}
