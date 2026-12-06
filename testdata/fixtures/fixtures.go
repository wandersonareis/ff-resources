// Package fixtures resolve a raiz dos fixtures de jogo herdados do projeto
// FFX (árvore testData/FFX/binary). Os binários NÃO entram no git: cada dev
// aponta a raiz por FFX_TESTDATA_ROOT ou copia a árvore para testdata/ffx.
//
// Não importa nenhum pacote interno de propósito: pacotes de teste INTERNOS
// (ex.: package services) são importados pelo serviço, então não podem
// importar testdata/ffx (que importa services) — seria ciclo de import.
package fixtures

import (
	"os"
	"path/filepath"
	"runtime"
)

// RootEnv aponta a raiz dos fixtures (a pasta que contém FFX/ e FFX-2/).
const RootEnv = "FFX_TESTDATA_ROOT"

// Root devolve a raiz dos fixtures:
//  1. FFX_TESTDATA_ROOT, quando definida;
//  2. testdata/ffx (pasta padrão dos fixtures trazidos manualmente).
func Root() string {
	if root := os.Getenv(RootEnv); root != "" {
		return root
	}
	return filepath.Join(filepath.Dir(filepath.Dir(currentFilePath())), "ffx")
}

// Path monta um caminho dentro da raiz dos fixtures.
func Path(parts ...string) string {
	return filepath.Join(append([]string{Root()}, parts...)...)
}

// Available informa se a árvore FFX ou FFX-2 está presente na raiz.
func Available() bool {
	return isDir(filepath.Join(Root(), "FFX")) || isDir(filepath.Join(Root(), "FFX-2"))
}

// RepoRoot sobe a partir deste arquivo até achar o go.mod do monorepo.
func RepoRoot() string {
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

// AppDataDirs devolve os candidatos de dados extraídos do app FFX no monorepo
// (build/bin/data primeiro, bin/data depois).
func AppDataDirs() []string {
	root := RepoRoot()
	return []string{
		filepath.Join(root, "apps", "ffx", "build", "bin", "data"),
		filepath.Join(root, "apps", "ffx", "bin", "data"),
	}
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// currentFilePath devolve o caminho deste arquivo em tempo de execução.
func currentFilePath() string {
	_, filename, _, ok := runtime.Caller(1)
	if !ok {
		panic("não foi possível resolver o caminho do helper de fixtures")
	}
	return filename
}
