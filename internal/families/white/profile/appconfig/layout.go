package appconfig

import (
	"os"
	"path/filepath"
)

// LayoutVersion: 0 (arquivo sem o campo) = layout legado, onde os originais
// ficavam DIRETO em <app>/data/partN e as traduções em <app>/data/mods/partN,
// sem subpasta de plataforma.
//
// A migração 0 -> 1 uniformiza as três plataformas: data/<plataforma>/partN e
// mods/<plataforma>/partN, com a dimensão disco em
// data/<plataforma>/diskN/partN onde a versão tem mais de um disco.
//
// Diferente do FFX, aqui não há location no arquivo de config: os caminhos
// são DERIVADOS (do diretório do executável, ou dos overrides de ambiente).
// Então a migração mexe só no que está em DISCO.

// SteamSubdir é a subpasta da plataforma Steam no layout de dados.
const SteamSubdir = "steam"

// partDirs são as pastas que a migração movo, se existirem no lugar antigo.
var partDirs = []string{"part1", "part2", "part3"}

// MigrateLayout move a árvore legada (data/partN, mods/partN) para o layout
// com subpasta de plataforma (data/steam/partN, mods/steam/partN) e renomeia
// as chaves de raiz do config para o formato "<part>|<plataforma>".
//
// A operação é um RENAME (move), não cópia: depois dela o caminho antigo
// deixa de ser lido, e uma segunda execução não tem o que mover.
//
// Devolve true quando alguma coisa foi movida. Falhas são silenciosas de
// propósito: a migração não pode impedir o app de abrir — o usuário fica com
// a árvore no lugar antigo e reextrai quando quiser.
func MigrateLayout(execDir string) bool {
	if execDir == "" {
		return false
	}
	moved := false
	if migrateTree(filepath.Join(execDir, "data"), SteamSubdir) {
		moved = true
	}
	if migrateTree(filepath.Join(execDir, "data", "mods"), SteamSubdir) {
		moved = true
	}
	// translated/edits acompanham a árvore de traduções.
	if migrateTree(filepath.Join(execDir, "data", "mods", "translated"), SteamSubdir) {
		moved = true
	}
	if migrateTree(filepath.Join(execDir, "data", "mods", "edits"), SteamSubdir) {
		moved = true
	}
	return moved
}

// MigrateRootKeys renomeia as chaves de raiz sem plataforma ("part1") para o
// formato uniforme ("part1|steam"). Sem isso um config legado continuaria
// com a raiz da Steam inalcançável: o código só lê "<part>|<plataforma>".
//
// Devolve true quando alguma chave foi renomeada.
func MigrateRootKeys(cfg *Config) bool {
	if cfg == nil || cfg.Roots == nil {
		return false
	}
	changed := false
	for _, part := range partDirs {
		root, ok := cfg.Roots[part]
		if !ok {
			continue
		}
		delete(cfg.Roots, part)
		cfg.Roots[rootKey(part, "steam")] = root
		changed = true
	}
	return changed
}

// migrateTree move <root>/partN para <root>/<sub>/partN, para as parts que
// existirem. Se <root>/<sub> já tiver conteúdo, não sobrescreve.
func migrateTree(root, sub string) bool {
	if root == "" {
		return false
	}
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return false
	}
	dst := filepath.Join(root, sub)
	moved := false
	for _, part := range partDirs {
		src := filepath.Join(root, part)
		st, err := os.Stat(src)
		if err != nil || !st.IsDir() {
			continue
		}
		target := filepath.Join(dst, part)
		if _, err := os.Stat(target); err == nil {
			// Já existe no destino: não sobrescreve (o usuário pode ter
			// começado a extrair no layout novo).
			continue
		}
		if err := os.MkdirAll(dst, 0o755); err != nil {
			continue
		}
		if err := os.Rename(src, target); err != nil {
			continue
		}
		moved = true
	}
	if !moved {
		return false
	}
	// A pasta antiga só sai se ficou vazia (não havia mais nada além das
	// parts que moveram).
	removeIfEmpty(root)
	return true
}

// isReparsePoint diz se o arquivo é um junction/symlink do Windows. O Go não
// expõe FILE_ATTRIBUTE_REPARSE_POINT de forma portátil, então no Windows a
// consulta é feita pelo atributo; em os.Stat (que segue o link) a informação
// se perde — por isso aqui se espera um os.Lstat.
func isReparsePoint(info os.FileInfo) bool {
	if info.Mode()&os.ModeSymlink != 0 {
		return true
	}
	return fileAttributeReparsePoint(info)
}
//
// NUNCA remove um junction/reparse point: o `os.Remove` de um junction apaga
// o APONTAMENTO (não o conteúdo), e aí o app perde o caminho para a árvore
// real — que pode estar em outro drive ou outro projeto (foi assim que o FFX
// apontou data/ para a árvore do ffxWails). Se `dir` for um link, sai sem
// tocar.
func removeIfEmpty(dir string) {
	info, err := os.Lstat(dir)
	if err != nil {
		return
	}
	if info.Mode()&os.ModeSymlink != 0 || isReparsePoint(info) {
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) > 0 {
		return
	}
	_ = os.Remove(dir)
}