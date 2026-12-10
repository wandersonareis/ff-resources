// Package testcommon concentra os HELPERS dos testes Go herdados do projeto
// FFX: a raiz dos fixtures, o ambiente do binário de teste e o notificador
// falso.
//
// Os FIXTURES de jogo (testdata/ffx/FFX/..., FFX-2/...) são trazidos
// manualmente e não entram no git (.gitignore); este código, sim, porque as
// importações dos testes apontam para ele.
package testcommon

import (
	"os"
	"path/filepath"
	"runtime"

	"ffresources/testdata/fixtures"
)

// GetTestDataRootDirectory devolve a raiz da ÁRVORE do FFX nos fixtures.
// A resolução (env FFX_TESTDATA_ROOT → data/steam → extração do container →
// data/) fica em testdata/fixtures, que não importa serviços e pode ser usado
// por pacotes de teste internos. String vazia = nenhuma fonte disponível: o
// teste dependente deve abortar (ver fixtures.Require).
func GetTestDataRootDirectory() string {
	return fixtures.Tree("FFX")
}

// GetFFX2RootDirectory é o mesmo para a árvore do FFX-2.
func GetFFX2RootDirectory() string {
	return fixtures.Tree("FFX-2")
}

// TreeFor devolve a árvore do jogo indicado ("FFX"/"FFX-2", maiúsculo ou
// minúsculo), já sem o wrapper "binary" do layout legado.
func TreeFor(game string) string {
	return fixtures.Tree(game)
}

// SetBuildBinPath aponta APP_BASE_PATH para o diretório de binários do app
// FFX. O monorepo não consome a variável (os caminhos de dados vêm de
// common.GameFilesRoot), mas o contrato dos testes herdados espera sucesso.
func SetBuildBinPath() error {
	root := findRepoRoot()
	candidates := []string{
		filepath.Join(root, "apps", "ffx", "build", "bin"),
		filepath.Join(root, "apps", "ffx", "bin"),
	}
	for _, bin := range candidates {
		if info, err := os.Stat(bin); err == nil && info.IsDir() {
			return os.Setenv("APP_BASE_PATH", bin)
		}
	}
	return nil
}

// findRepoRoot sobe a partir deste arquivo até achar o go.mod do monorepo.
func findRepoRoot() string {
	current := filepath.Dir(currentFilePath())
	for {
		if _, err := os.Stat(filepath.Join(current, "go.mod")); err == nil {
			return current
		}
		parent := filepath.Dir(current)
		if parent == current {
			panic("go.mod não encontrado na hierarquia de diretórios")
		}
		current = parent
	}
}

// currentFilePath devolve o caminho deste arquivo em tempo de execução.
func currentFilePath() string {
	_, filename, _, ok := runtime.Caller(1)
	if !ok {
		panic("não foi possível resolver o caminho do helper de teste")
	}
	return filename
}
