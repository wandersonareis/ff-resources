// Package loggingService é o sistema único de logs do aplicativo: console
// colorido por nível + persistência em arquivo (lumberjack). O arquivo é
// JSON — cabe mais detalhe (caller, campos estruturados) do que a linha
// curta do console; console e arquivo não precisam ser idênticos.
//
// UM arquivo por início de app, em `logs/` ao lado do EXECUTÁVEL (nunca
// relativo ao CWD — o destino não pode mudar dependendo de quem lança o
// processo: app, `go test`, atalho com outro "Início em"):
//
//	logs/ffx-<AAAA-MM-DD_HH-MM-SS>.log
//
// O diagnóstico (DiagInfo/DiagWarn) está FUNDIDO neste mesmo arquivo: a
// linha curta vai ao console e o JSON completo com os detalhes (listas de
// rows, caminhos) vai ao arquivo, identificado pelo campo `key`. Arquivos
// de execuções passadas além da retenção são podados no Init.
package loggingService

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/pkgerrors"
	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	once sync.Once

	// log é o logger geral: console colorido + arquivo (JSON) — todo o app.
	log zerolog.Logger

	// diagLog escreve os eventos de diagnóstico (DiagInfo/DiagWarn) com o
	// JSON completo e detalhes — no MESMO arquivo de `log` (campo `key`);
	// o console recebe só a linha curta (via consoleLog).
	diagLog zerolog.Logger

	// consoleLog emite a linha curta do diagnóstico SÓ no console: o
	// arquivo já recebeu o evento completo, não precisa duplicar a linha.
	consoleLog zerolog.Logger

	logDirPath string

	// consoleOutWriter pode ser trocado em teste (ResetForTest) para
	// silenciar o stdout.
	consoleOutWriter io.Writer = os.Stdout
	userCacheDir               = os.UserCacheDir

	// logDirOverride aponta os arquivos para outro diretório (ResetForTest).
	logDirOverride string

	// arquivo ativo desta execução — fechado no ResetForTest (Windows
	// mantém o arquivo travado enquanto o handle existe).
	activeAppFile *lumberjack.Logger
)

const (
	diagVerboseEnv = "VERBOSE_MODE"
	logLevelEnv    = "LOG_LEVEL"

	// logFilePrefix prefixia todo arquivo gerado (inclusive os backups da
	// rotação) — é o critério da poda de execuções antigas.
	logFilePrefix = "ffx-"

	// logRetention é a idade máxima de um arquivo de log de execução
	// anterior; o Init apaga o que estiver além dela.
	logRetention = 30 * 24 * time.Hour
)

// logFilePrefixOverride permite que cada app use o seu prefixo (FF13 grava
// "ff13-..."). Precisa ser definido ANTES do Init/primeiro log.
var logFilePrefixOverride string

// SetAppName troca o prefixo dos arquivos de log desta execução. Vale para
// builds que compartilham este pacote (ffx/ff13); chamar antes do Init.
func SetAppName(name string) {
	Configure(Options{App: name})
}

// LogDir é o diretório onde os logs são persistidos: absoluto (ao lado do
// executável) no fluxo de app, o diretório de teste depois de ResetForTest.
// Vazio quando não há persistência (só console).
func LogDir() string {
	Init()
	return logDirPath
}

// Get devolve o logger geral (console colorido + arquivo). É o mesmo
// zerolog.Logger usado pelo app para panics.
func Get() zerolog.Logger {
	Init()
	return log
}

// Init inicializa o sistema de logs uma única vez.
func Init() {
	once.Do(initLoggers)
}

func initLoggers() {
	zerolog.TimeFieldFormat = time.RFC3339Nano
	zerolog.ErrorStackMarshaler = pkgerrors.MarshalStack
	resetSessionState()

	consoleWriter := zerolog.ConsoleWriter{
		Out:        consoleOut(),
		TimeFormat: "15:04:05",
		FormatLevel: func(i interface{}) string {
			return strings.ToUpper(fmt.Sprintf("[%s]", i))
		},
		FormatMessage: func(i interface{}) string {
			return fmt.Sprintf("| %s |", i)
		},
		FormatCaller: func(i interface{}) string {
			if i == nil {
				return ""
			}
			return filepath.Base(fmt.Sprintf("%s", i))
		},
		PartsExclude: []string{zerolog.TimestampFieldName},
		FieldsExclude: []string{
			"session_id", "app", "app_version", "os", "arch", "pid",
			"entry_point", "source", "ui_level", "action", "path", "status", "result", "detail",
			"total", "processed", "written", "failed", "skipped", "changed_texts",
		},
	}

	// UM arquivo por início de app, em `logs/` ao lado do executável.
	// Sem base resolvível ou sem pasta: segue só no console — logging não
	// pode derrubar a aplicação.
	dir := ensureLogDir(logDir())
	if dir != "" {
		pruneOldLogs(dir)
		activeAppFile = rollingFile(filepath.Join(dir, startFileName()))
		logDirPath = dir
	}

	// Console re-renderiza o evento JSON (colorido por nível); o arquivo
	// recebe o JSON cru — mesmos campos, formatos distintos.
	var sink io.Writer = consoleWriter
	if activeAppFile != nil {
		sink = zerolog.MultiLevelWriter(consoleWriter, activeAppFile)
	}
	log = newLogger(sink, zerolog.DebugLevel)
	consoleLog = newLogger(consoleWriter, zerolog.DebugLevel)

	// Diagnóstico: MESMO arquivo do app (o campo `key` distingue), sem
	// repetir a linha curta. Sem arquivo (pasta não criada) os detalhes vão
	// ao console — nada se perde na degradação.
	if activeAppFile != nil {
		diagLog = newLogger(activeAppFile, zerolog.DebugLevel)
	} else {
		diagLog = newLogger(consoleWriter, zerolog.DebugLevel)
	}
}

func newLogger(writer io.Writer, level zerolog.Level) zerolog.Logger {
	sessionMu.Lock()
	id := sessionID
	sessionMu.Unlock()
	return zerolog.New(writer).
		Level(level).
		With().
		Timestamp().
		Str("session_id", id).
		Str("app", appName()).
		Str("app_version", appVersion()).
		Logger()
}

// closeFiles solta o handle de arquivo (Windows trava o arquivo aberto).
func closeFiles() {
	if activeAppFile != nil {
		_ = activeAppFile.Close()
	}
	activeAppFile = nil
}

// logDir devolve o diretório de persistência: o override de teste ou
// `logs/` ao lado do EXECUTÁVEL. NUNCA relativo ao CWD — o destino não
// pode mudar dependendo de quem lança o processo (app, `go test`, atalho).
// Vazio quando o executável não é resolvível (fica só o console).
//
// O cálculo de common.GetExecDir é local: não se importa backend/common
// aqui, que é o pacote que importa este (fachada de log) — seria ciclo.
func logDir() string {
	if logDirOverride != "" {
		return logDirOverride
	}
	if dir := optionValue(func(opts Options) string { return opts.LogDir }); dir != "" {
		return dir
	}
	if dir := strings.TrimSpace(os.Getenv("FF_RESOURCES_LOG_DIR")); dir != "" {
		return dir
	}
	exe, err := os.Executable()
	if err != nil || exe == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(exe), "logs")
}

func fallbackLogDir() string {
	base, err := userCacheDir()
	if err != nil || strings.TrimSpace(base) == "" {
		return ""
	}
	return filepath.Join(base, "ff-resources", "logs", appName())
}

func ensureLogDir(dir string) string {
	if dir == "" {
		return ""
	}
	if err := os.MkdirAll(dir, 0o755); err == nil {
		probe, err := os.CreateTemp(dir, ".ff-log-write-*")
		if err == nil {
			name := probe.Name()
			_ = probe.Close()
			_ = os.Remove(name)
			return dir
		}
		fmt.Fprintf(os.Stderr, "loggingService: diretório não gravável %s: %v\n", dir, err)
	} else {
		fmt.Fprintf(os.Stderr, "loggingService: não criou %s: %v\n", dir, err)
	}
	fallback := fallbackLogDir()
	if fallback == "" || fallback == dir {
		return ""
	}
	if err := os.MkdirAll(fallback, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "loggingService: não criou fallback %s: %v\n", fallback, err)
		return ""
	}
	fmt.Fprintf(os.Stderr, "loggingService: usando fallback %s\n", fallback)
	return fallback
}

func consoleOut() io.Writer {
	if consoleOutWriter != nil {
		return consoleOutWriter
	}
	return os.Stdout
}

// rollingFile é a rotação padrão do log de aplicação: por segurança em
// sessões muito longas — a retenção dos arquivos de execuções passadas é
// da poda do Init (logRetention).
func rollingFile(name string) *lumberjack.Logger {
	return &lumberjack.Logger{
		Filename:   name,
		MaxSize:    5,
		MaxBackups: 10,
		MaxAge:     int(logRetention.Hours() / 24),
		Compress:   true,
	}
}

func resolveLevel() zerolog.Level {
	if verboseEnabled() {
		return zerolog.DebugLevel
	}
	raw := optionValue(func(opts Options) string { return opts.Level })
	if raw == "" {
		raw = strings.TrimSpace(os.Getenv(logLevelEnv))
	}
	switch strings.ToLower(raw) {
	case "debug":
		return zerolog.DebugLevel
	case "info":
		return zerolog.InfoLevel
	case "warn", "warning":
		return zerolog.WarnLevel
	case "error":
		return zerolog.ErrorLevel
	}
	if numeric, err := strconv.Atoi(raw); err == nil {
		switch {
		case numeric <= int(zerolog.DebugLevel):
			return zerolog.DebugLevel
		case numeric == int(zerolog.InfoLevel):
			return zerolog.InfoLevel
		case numeric == int(zerolog.WarnLevel):
			return zerolog.WarnLevel
		default:
			return zerolog.ErrorLevel
		}
	}
	return zerolog.InfoLevel
}

func verboseEnabled() bool {
	return os.Getenv(diagVerboseEnv) == "1"
}

func debugEnabled() bool {
	return resolveLevel() == zerolog.DebugLevel
}

func startFileName() string {
	sessionMu.Lock()
	id := sessionID
	sessionMu.Unlock()
	if len(id) < 8 {
		id = newUUID()
	}
	return effectivePrefix() + time.Now().Format("2006-01-02_15-04-05") + "-" + id[:8] + ".log"
}

// effectivePrefix devolve o prefixo ativo (override do app ou o padrão ffx-).
func effectivePrefix() string {
	if logFilePrefixOverride != "" {
		return logFilePrefixOverride
	}
	return logFilePrefix
}

// pruneOldLogs apaga, em `dir`, os arquivos de log (do prefixo logFilePrefix,
// inclusive backups da rotação) mais velhos que logRetention. Roda no Init,
// antes de abrir o arquivo desta execução — o MaxAge do lumberjack só
// cuida dos backups. Erros são ignorados: logging não pode derrubar a
// aplicação.
func pruneOldLogs(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	limit := time.Now().Add(-logRetention)
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), effectivePrefix()) {
			continue
		}
		info, ierr := e.Info()
		if ierr != nil || !info.ModTime().Before(limit) {
			continue
		}
		_ = os.Remove(filepath.Join(dir, e.Name()))
	}
}

// ResetForTest reinicializa o sistema de logs escrevendo em `dir` e
// silenciando o console (os testes asserem os ARQUIVOS, não o stdout).
func ResetForTest(dir string) {
	closeFiles()
	once = sync.Once{}
	logDirOverride = dir
	consoleOutWriter = io.Discard
	logDirPath = ""
	Init()
}
