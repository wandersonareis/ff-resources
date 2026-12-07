package service

import (
	"testing"

	"ffresources/internal/families/white/service/core"
)

// TestNewAndZeroValue confirmam as duas formas de usar a façade: New() liga
// o progresso do Wails; o zero value (testes/CLI/menu) continua utilizável.
func TestNewAndZeroValue(t *testing.T) {
	for name, svc := range map[string]*Service{
		"new":        New(),
		"zero value": {},
	} {
		if len(svc.ListLanguages()) == 0 {
			t.Errorf("%s: ListLanguages vazia", name)
		}
	}
}

// TestDomainInvalidationHooksRegistered garante que os init() de text e images
// registraram no barramento do core: sem isso, uma escrita em filelist não
// descarta os caches derivados.
func TestDomainInvalidationHooksRegistered(t *testing.T) {
	if !core.InvalidationHooksRegistered() {
		t.Fatal("invalidadores de coleção e YKD não registrados no core")
	}
}
