package appconfig

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// LayoutVersion: 0 (arquivo sem o campo) = layout legado, onde os originais
// ficavam DIRETO em <app>/data/partN e as traduções em <app>/data/mods/partN,
// sem subpasta de plataforma.
//
// A migração 0 -> 1 uniformiza as três plataformas: data/<plataforma>/partN e
// mods/<plataforma>/partN, com a dimensão disco em
// data/<plataforma>/diskN/partN onde a versão tem mais de um disco.
//
// A migração 1 -> 2 tira os artefatos de exportação da subpasta de
// plataforma: mods/<plataforma>/edits/ vira a pasta ÚNICA mods/exports/,
// com a plataforma no NOME do arquivo de texto (…_<plataforma>.<ext>);
// a árvore de imagens edits/images/ é preservada em exports/images/ sem
// sufixo (o DDS é portátil e o rel interno é canônico). Binários seguem
// em mods/<plataforma>/partN.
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

// exportPlatforms são as subpastas de plataforma do layout de dados.
var exportPlatforms = []string{"steam", "ps3", "x360"}

// MigrateExportsLayout move os artefatos de mods/<plat>/edits/** para a
// pasta única mods/exports/** (migração 1 -> 2): arquivos de texto ganham
// _<plat> antes da extensão; a árvore images/ é preservada como
// exports/images/** sem sufixo. Destino existente NÃO é sobrescrito (o
// arquivo fica no lugar antigo, que o import bulk ainda lê como fallback).
// Dirs vazios são removidos de baixo para cima; junctions nunca são
// removidos (removeIfEmpty). Silenciosa como a migração 0 -> 1.
func MigrateExportsLayout(execDir string) bool {
	modsRaw := strings.TrimSpace(os.Getenv("FF_RESOURCES_MODS"))
	if modsRaw == "" {
		modsRaw = filepath.Join(execDir, "data", "mods")
	}
	exportsRoot := filepath.Join(modsRaw, "exports")
	moved := false
	for _, platform := range exportPlatforms {
		edits := filepath.Join(modsRaw, platform, "edits")
		if _, err := os.Stat(edits); err != nil {
			continue
		}
		var dirs []string
		_ = filepath.WalkDir(edits, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.Type()&fs.ModeSymlink != 0 {
				return nil
			}
			if d.IsDir() {
				dirs = append(dirs, path)
				return nil
			}
			rel, rerr := filepath.Rel(edits, path)
			if rerr != nil {
				return nil
			}
			dst := exportsMigrationDest(exportsRoot, rel, platform)
			if _, serr := os.Stat(dst); serr == nil {
				return nil
			}
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return nil
			}
			if err := os.Rename(path, dst); err == nil {
				moved = true
			}
			return nil
		})
		sort.Slice(dirs, func(i, j int) bool { return len(dirs[i]) > len(dirs[j]) })
		for _, dir := range dirs {
			removeIfEmpty(dir)
		}
	}
	return moved
}

// exportsMigrationDest resolve o destino de um arquivo da migração 1 -> 2:
// sob images/ o rel é preservado; fora dela, o nome ganha _<plat>.
func exportsMigrationDest(exportsRoot, rel, platform string) string {
	parts := strings.Split(filepath.ToSlash(rel), "/")
	if len(parts) > 1 && parts[0] == "images" {
		return filepath.Join(exportsRoot, filepath.FromSlash(rel))
	}
	name := parts[len(parts)-1]
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	if !strings.HasSuffix(stem, "_"+platform) {
		name = stem + "_" + platform + ext
	}
	parts[len(parts)-1] = name
	return filepath.Join(exportsRoot, filepath.FromSlash(strings.Join(parts, "/")))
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