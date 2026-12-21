package common

import (
	"io/fs"
	"path/filepath"
)

// Árvore pristine LOCAL da plataforma (o workspace do app), separada do
// mods/: <app>/data/{steam,ps3,ps4}. A pasta é criada pela migração de
// layout, mas pode ficar vazia (dump externo, ou plataforma que lê do
// container): vazia, ela não é fonte de nada para o navegador.

// DataPlatformDir devolve <exec>/data/<plataforma>.
func DataPlatformDir(platform Platform) string {
	return filepath.Join(GetExecDir(), DirData, platform.String())
}

// dataCommonDirOverride permite que testes isolem data/common sem tocar no
// diretório do executável. Produção mantém vazio.
var dataCommonDirOverride string

// DataCommonDir devolve <exec>/data/common, o complemento compartilhado de
// leitura (nunca derivado de GameFilesRoot: PS3/PS4 podem apontar dump
// externo). A pasta é opcional.
func DataCommonDir() string {
	if dataCommonDirOverride != "" {
		return dataCommonDirOverride
	}
	return filepath.Join(GetExecDir(), DirData, "common")
}

// HasLocalData informa se o workspace da plataforma ATIVA (ou o common) tem
// ao menos um arquivo no disco. É o gate do grupo "data/" da sidebar: o
// conteúdo que só existe no PSARC/.vbf não conta (ele já é navegável no grupo
// do container).
func HasLocalData() bool {
	return DirHasFiles(DataPlatformDir(CurrentPlatform())) || DirHasFiles(DataCommonDir())
}

// DirHasFiles informa se dir tem ao menos um ARQUIVO (recursivo, parando na
// primeira ocorrência). Diretório inexistente ou só com subpastas vazias
// devolve false.
func DirHasFiles(dir string) bool {
	found := false
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d == nil {
			return nil
		}
		if !d.IsDir() {
			found = true
			return fs.SkipAll
		}
		return nil
	})
	return found
}
