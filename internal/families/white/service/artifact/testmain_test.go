package artifact

import (
	"testing"

	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/families/white/service/servicetest"
)

func TestMain(m *testing.M) {
	// BeforeAll: complementa a árvore de dados de teste a partir da instalação
	// configurada (ver filelist.PopulatePartsForTest). Sem instalação, o
	// populate falha e os testes dependentes pulam.
	servicetest.PopulatePartsHook = filelist.PopulatePartsForTest
	servicetest.Main(m)
}
