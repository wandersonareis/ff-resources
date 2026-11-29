package loggingService

import (
	"strings"
	"sync"
)

type Options struct {
	App        string
	Version    string
	EntryPoint string
	Level      string
	LogDir     string
}

var (
	optionsMu      sync.Mutex
	runtimeOptions = Options{App: "ffx", Version: "dev", EntryPoint: "backend"}
)

func Configure(opts Options) {
	optionsMu.Lock()
	defer optionsMu.Unlock()
	if value := strings.TrimSpace(opts.App); value != "" {
		runtimeOptions.App = strings.ToLower(value)
		logFilePrefixOverride = runtimeOptions.App + "-"
	}
	if value := strings.TrimSpace(opts.Version); value != "" {
		runtimeOptions.Version = value
	}
	if value := strings.TrimSpace(opts.EntryPoint); value != "" {
		runtimeOptions.EntryPoint = strings.ToLower(value)
	}
	if value := strings.TrimSpace(opts.Level); value != "" {
		runtimeOptions.Level = strings.ToLower(value)
	}
	if value := strings.TrimSpace(opts.LogDir); value != "" {
		runtimeOptions.LogDir = value
	}
}

func optionValue(get func(Options) string) string {
	optionsMu.Lock()
	defer optionsMu.Unlock()
	return get(runtimeOptions)
}

func appName() string {
	return optionValue(func(opts Options) string { return opts.App })
}

func appVersion() string {
	return optionValue(func(opts Options) string { return opts.Version })
}

func entryPoint() string {
	return optionValue(func(opts Options) string { return opts.EntryPoint })
}
