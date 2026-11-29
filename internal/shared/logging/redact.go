package loggingService

import (
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var allowedFields = map[string]struct{}{
	"action": {}, "app": {}, "app_version": {}, "arch": {}, "cancelled": {},
	"changed_texts": {}, "detail": {}, "duration_ms": {}, "entry_point": {}, "error_code": {},
	"error_name": {}, "failed": {}, "files": {}, "format": {}, "kind": {},
	"languages": {}, "mode": {}, "operation": {}, "operation_id": {},
	"operations_cancelled": {}, "operations_failed": {}, "operations_partial": {},
	"operations_total": {}, "os": {}, "part": {}, "path": {}, "pid": {},
	"processed": {}, "result": {}, "scope": {}, "session_id": {}, "skipped": {},
	"source": {}, "source_lang": {}, "stack": {}, "stage": {}, "target_lang": {},
	"status": {}, "total": {}, "ui_level": {}, "updated": {}, "version": {}, "written": {},
}

var reservedFields = map[string]struct{}{
	"app": {}, "app_version": {}, "arch": {}, "entry_point": {}, "event": {},
	"level": {}, "message": {}, "os": {}, "pid": {}, "session_id": {}, "time": {},
}

var (
	windowsPathPattern      = regexp.MustCompile(`(?i)[a-z]:[\\/][^\s()]+`)
	uncPathPattern          = regexp.MustCompile(`\\\\[^\s()]+`)
	unixAbsolutePathPattern = regexp.MustCompile(`(^|[\s("'=])(/(?:[^\s()/]+/)*[^\s()]+)`)
	urlPathPattern          = regexp.MustCompile(`https?://[^\s()]+`)
	drivePathPattern        = regexp.MustCompile(`(?i)^[a-z]:/`)
	eventNamePattern        = regexp.MustCompile(`^[a-z0-9_.-]{1,64}$`)
)

func sanitizeFields(fields Fields) Fields {
	if len(fields) == 0 {
		return nil
	}
	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	out := make(Fields)
	for _, key := range keys {
		clean := strings.ToLower(strings.TrimSpace(key))
		if _, ok := allowedFields[clean]; !ok {
			continue
		}
		if _, reserved := reservedFields[clean]; reserved {
			continue
		}
		if value, ok := sanitizeValue(clean, fields[key], 0); ok {
			out[clean] = value
		}
		if len(out) >= 32 {
			break
		}
	}
	return out
}

func sanitizeValue(key string, value any, depth int) (any, bool) {
	if depth > 3 {
		return nil, false
	}
	switch typed := value.(type) {
	case string:
		text := truncate(typed, 1000)
		if key == "stack" {
			text = SanitizeStack(text)
		}
		if key == "path" {
			text = RedactPath(text)
		}
		return text, true
	case bool, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return typed, true
	case map[string]any:
		out := make(map[string]any)
		for nestedKey, nestedValue := range typed {
			clean := strings.ToLower(strings.TrimSpace(nestedKey))
			if _, ok := allowedFields[clean]; !ok {
				continue
			}
			if _, reserved := reservedFields[clean]; reserved {
				continue
			}
			if sanitized, ok := sanitizeValue(clean, nestedValue, depth+1); ok {
				out[clean] = sanitized
			}
			if len(out) >= 16 {
				break
			}
		}
		return out, true
	case []any:
		out := make([]any, 0, len(typed))
		for _, item := range typed {
			if sanitized, ok := sanitizeValue(key, item, depth+1); ok {
				out = append(out, sanitized)
			}
			if len(out) >= 16 {
				break
			}
		}
		return out, true
	case []string:
		out := make([]string, 0, len(typed))
		for _, item := range typed {
			out = append(out, truncate(item, 200))
			if len(out) >= 16 {
				break
			}
		}
		return out, true
	default:
		return nil, false
	}
}

func RedactPath(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	normalized := strings.ReplaceAll(value, "\\", "/")
	if filepath.IsAbs(value) || strings.HasPrefix(normalized, "/") || drivePathPattern.MatchString(normalized) || strings.HasPrefix(normalized, "//") {
		base := path.Base(normalized)
		if base == "." || base == "/" || base == "" {
			return "<arquivo>"
		}
		return truncate(base, 200)
	}
	cleaned := path.Clean(normalized)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "<arquivo>"
	}
	return truncate(cleaned, 200)
}

func SanitizeStack(value string) string {
	lines := strings.Split(value, "\n")
	if len(lines) > 1 {
		first := strings.TrimSpace(lines[0])
		if first != "" && !strings.HasPrefix(first, "at ") && !strings.HasPrefix(first, "goroutine ") && !strings.HasPrefix(first, "panic") {
			lines = lines[1:]
		}
	}
	value = strings.Join(lines, "\n")
	value = windowsPathPattern.ReplaceAllStringFunc(value, stackPathBase)
	value = uncPathPattern.ReplaceAllStringFunc(value, stackPathBase)
	value = urlPathPattern.ReplaceAllStringFunc(value, stackPathBase)
	value = unixAbsolutePathPattern.ReplaceAllStringFunc(value, sanitizeAbsoluteUnixPath)
	return truncate(value, 4000)
}

func sanitizeAbsoluteUnixPath(value string) string {
	prefix := ""
	if value != "" && value[0] != '/' {
		prefix = value[:1]
		value = value[1:]
	}
	return prefix + stackPathBase(value)
}

func stackPathBase(value string) string {
	value = strings.TrimRight(value, ".,;:")
	normalized := strings.ReplaceAll(value, "\\", "/")
	base := path.Base(normalized)
	if base == "." || base == "/" || base == "" {
		return "<arquivo>"
	}
	return base
}

func RedactText(value string) string {
	value = windowsPathPattern.ReplaceAllString(value, "<path>")
	value = uncPathPattern.ReplaceAllString(value, "<path>")
	value = unixAbsolutePathPattern.ReplaceAllString(value, `${1}<path>`)
	return truncate(value, 1000)
}

func sanitizeDiagnosticDetails(details map[string]any) map[string]any {
	if details == nil {
		return nil
	}
	out := make(map[string]any, len(details))
	for key, value := range details {
		out[key] = sanitizeDiagnosticValue(value)
	}
	return out
}

func sanitizeDiagnosticValue(value any) any {
	switch typed := value.(type) {
	case string:
		return RedactText(typed)
	case map[string]any:
		return sanitizeDiagnosticDetails(typed)
	case []any:
		out := make([]any, 0, len(typed))
		for _, item := range typed {
			out = append(out, sanitizeDiagnosticValue(item))
		}
		return out
	case []string:
		out := make([]string, 0, len(typed))
		for _, item := range typed {
			out = append(out, RedactText(item))
		}
		return out
	default:
		return value
	}
}

func sanitizeEventName(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if !eventNamePattern.MatchString(value) {
		return "frontend.log"
	}
	return value
}
