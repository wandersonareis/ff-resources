package service

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"ffresources/internal/families/white/profile/appconfig"
	"ffresources/internal/families/white/profile/config"
	whiteservice "ffresources/internal/families/white/service"
)

func isolateConfig(t *testing.T) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "ff13.config.json")
	if err := os.WriteFile(path, []byte(`{"roots":{}}`), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	t.Setenv(appconfig.EnvPath, path)
}

func TestEnsurePrioritizesActivePartAndResolvesOthersInBackground(t *testing.T) {
	isolateConfig(t)

	var mu sync.Mutex
	var calls []string
	svc := NewGameInstallService()
	svc.locateAll = func(id uint32) []string {
		return []string{"root-" + itoa(id)}
	}
	svc.validate = func(part, root string) whiteservice.GameRootValidation {
		mu.Lock()
		calls = append(calls, part)
		mu.Unlock()
		return whiteservice.GameRootValidation{Part: part, Root: root, Configured: true, OK: true}
	}

	svc.EnsureGameRootResolved("part2")
	// Espera as outras (o background ou estas chamadas resolvem uma única vez).
	svc.EnsureGameRootResolved("part1")
	svc.EnsureGameRootResolved("part3")

	mu.Lock()
	first := calls[0]
	mu.Unlock()
	if first != "part2" {
		t.Fatalf("primeira part resolvida = %q, queria part2", first)
	}

	for part, want := range map[string]string{
		"part1": "root-292120",
		"part2": "root-292140",
		"part3": "root-345350",
	} {
		if got := config.GameRoot(part); got != want {
			t.Fatalf("%s root = %q, queria %q", part, got, want)
		}
	}
}

func TestEnsureKeepsInvalidWhenNoValidCandidate(t *testing.T) {
	isolateConfig(t)
	const invalid = `D:\nao-existe`
	if err := config.SetGameRoot("part2", invalid); err != nil {
		t.Fatalf("SetGameRoot: %v", err)
	}

	svc := NewGameInstallService()
	svc.locateAll = func(uint32) []string { return nil }
	svc.validate = func(part, root string) whiteservice.GameRootValidation {
		return whiteservice.GameRootValidation{Part: part, Root: root, Configured: root != "", OK: false}
	}

	svc.EnsureGameRootResolved("part2")
	svc.EnsureGameRootResolved("part1")
	svc.EnsureGameRootResolved("part3")

	if got := config.GameRoot("part2"); got != invalid {
		t.Fatalf("part2 root = %q, queria manter %q", got, invalid)
	}
	status := svc.GameRootStatus("part2")
	if !status.Resolved || status.OK {
		t.Fatalf("status = %+v", status)
	}
}

func TestEnsureSwitchesInvalidToValidCandidate(t *testing.T) {
	isolateConfig(t)
	if err := config.SetGameRoot("part1", `D:\nao-existe`); err != nil {
		t.Fatalf("SetGameRoot: %v", err)
	}

	svc := NewGameInstallService()
	svc.locateAll = func(id uint32) []string { return []string{"valid-" + itoa(id)} }
	svc.validate = func(part, root string) whiteservice.GameRootValidation {
		ok := strings.HasPrefix(root, "valid-")
		return whiteservice.GameRootValidation{Part: part, Root: root, Configured: true, OK: ok}
	}

	svc.EnsureGameRootResolved("part1")
	if got := config.GameRoot("part1"); got != "valid-292120" {
		t.Fatalf("part1 root = %q", got)
	}
}

func TestDetectAndApplyUpdatesStatus(t *testing.T) {
	isolateConfig(t)

	svc := NewGameInstallService()
	svc.locateAll = func(id uint32) []string { return []string{"valid-" + itoa(id)} }
	svc.validate = func(part, root string) whiteservice.GameRootValidation {
		return whiteservice.GameRootValidation{Part: part, Root: root, Configured: true, OK: true}
	}

	status := svc.DetectAndApplyGameRoot("part3")
	if !status.Resolved || !status.OK {
		t.Fatalf("status = %+v", status)
	}
	if got := config.GameRoot("part3"); got != "valid-345350" {
		t.Fatalf("part3 root = %q", got)
	}
}

func itoa(value uint32) string {
	// evita importar strconv só para os fixtures
	if value == 0 {
		return "0"
	}
	var buf [10]byte
	i := len(buf)
	for value > 0 {
		i--
		buf[i] = byte('0' + value%10)
		value /= 10
	}
	return string(buf[i:])
}
