package service

import (
	"testing"

	"ffresources/internal/families/white/profile/common"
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

// TestInvalidationResetsEnvStores garante o contrato de invalidação no
// desenho por Env: uma escrita em filelist/imagem chama
// core.InvalidateCollection/InvalidateYkd e o Env descarta os caches/estados
// derivados (stores), de modo que a próxima leitura reconstrói a coleção.
func TestInvalidationResetsEnvStores(t *testing.T) {
	env := common.NewEnv(common.EnvConfig{})
	built := 0
	first := common.StoreFor(env, "white.test.store", func() int { built++; return 1 })
	again := common.StoreFor(env, "white.test.store", func() int { built++; return 2 })
	if first != 1 || again != 1 || built != 1 {
		t.Fatalf("store não cacheado: first=%d again=%d built=%d", first, again, built)
	}

	core.InvalidateCollection(env, "part1")
	afterCollection := common.StoreFor(env, "white.test.store", func() int { built++; return 3 })
	if afterCollection != 3 || built != 2 {
		t.Fatalf("InvalidateCollection não descartou o store: got=%d built=%d", afterCollection, built)
	}

	core.InvalidateYkd(env, "part1")
	afterYkd := common.StoreFor(env, "white.test.store", func() int { built++; return 4 })
	if afterYkd != 4 || built != 3 {
		t.Fatalf("InvalidateYkd não descartou o store: got=%d built=%d", afterYkd, built)
	}

	// Env nil é inofensivo (zero-value/CLI sem contexto).
	core.InvalidateCollection(nil, "part1")
	core.InvalidateYkd(nil, "part1")
}
