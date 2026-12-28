package filelist

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/service/core"
)

// PopulateEnv desliga o complemento de dados de teste do BeforeAll
// (PopulatePartsForTest) quando vale "0".
const PopulateEnv = "FF13_TESTDATA_POPULATE"

// InjectSourcesForTest coloca um índice de fontes no cache da part e devolve o
// cleanup. Existe para os testes de integração dos outros pacotes: sem o jogo
// instalado o cache real viria vazio.
func InjectSourcesForTest(env *common.Env, part string, src *core.SourceIndex) func() {
	key := common.NormalizePartID(part) + "|" + env.GameRoot(common.NormalizePartID(part))
	st := stateFor(env)
	st.sourcesMu.Lock()
	st.sourcesCache[key] = src
	st.sourcesMu.Unlock()
	return func() {
		st.sourcesMu.Lock()
		delete(st.sourcesCache, key)
		st.sourcesMu.Unlock()
	}
}

// PopulatePartsForTest complementa a árvore de dados dos testes a partir da
// instalação configurada: para cada part da plataforma de referência
// (win32/steam), materializa apps/ff13/bin/data/steam/partN no runtime do app
// no monorepo — por complemento (pristine é pulado por tamanho+hash,
// corrompido é reparado e fonte com hash divergente — instalação com tradução
// inserida — é recusada arquivo a arquivo).
//
// Registrado no TestMain dos pacotes de domínio via
// servicetest.PopulatePartsHook: a suíte não depende de o app já ter
// extraído a árvore — desde que o jogo esteja instalado (config local), a
// árvore de testes se completa sozinha. Sem instalação configurada devolve
// erro explicativo (o TestMain segue; os testes dependentes pulam, como
// sempre).
//
// Os binários do jogo NUNCA entram no git (AGENTS.md, "Fixtures de teste"):
// o destino é o runtime local do app (apps/ff13/bin, gitignored) e a fonte é
// a instalação do usuário — nada disso é versionado.
//
// FF13_TESTDATA_POPULATE=0 desliga o complemento (o BeforeAll segue sem ele).
func PopulatePartsForTest(env *common.Env) error {
	if strings.TrimSpace(os.Getenv(PopulateEnv)) == "0" {
		return nil
	}
	root := repoRootForTest()
	if root == "" {
		return fmt.Errorf("raiz do monorepo não encontrada a partir do diretório do teste")
	}
	destBase := filepath.Join(root, "apps", "ff13", "bin", "data", common.DataSubdir(common.PlatformWin32))
	var errs []error
	for _, part := range []string{"part1", "part2", "part3"} {
		// Fixtures usam a árvore "plataforma completa" (common é opcional).
		if _, err := PopulateDataCompleteTo(env, part, common.PlatformWin32, filepath.Join(destBase, part)); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", part, err))
		}
	}
	return errors.Join(errs...)
}

// repoRootForTest sobe a partir do CWD até achar o go.mod do monorepo (o
// teste roda com CWD no diretório do pacote).
func repoRootForTest() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}
