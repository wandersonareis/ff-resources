package filelist

import (
	"testing"

	"ffresources/internal/families/white/service/servicetest"
)

func TestMain(m *testing.M) {
	// BeforeAll: complementa a árvore de dados de teste (apps/ff13/bin/data/
	// steam/partN) a partir da instalação configurada — por complemento, sem
	// sobrescrever pristine. Sem instalação, o populate falha e os testes
	// dependentes pulam (o erro vai para o stderr, a suíte não quebra).
	servicetest.PopulatePartsHook = PopulatePartsForTest
	servicetest.Main(m)
}
