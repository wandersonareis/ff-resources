package steam

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Locator resolve o diretório de instalação de um app da Steam.
//
// O zero value descobre a raiz do Steam no sistema. Root, quando preenchido,
// restringe a busca a essa raiz (testes/override).
type Locator struct {
	Root string
}

// Locate devolve o primeiro diretório de instalação encontrado.
func (l Locator) Locate(appID uint32) (string, bool) {
	paths := l.LocateAll(appID)
	if len(paths) == 0 {
		return "", false
	}
	return paths[0], true
}

// LocateAll devolve todos os diretórios encontrados (um por biblioteca).
func (l Locator) LocateAll(appID uint32) []string {
	out := make([]string, 0, 2)
	seen := map[string]bool{}

	for _, root := range l.steamRoots() {
		for _, library := range librariesOf(root) {
			manifestPath := filepath.Join(library, "steamapps", fmt.Sprintf("appmanifest_%d.acf", appID))
			manifest, err := readAppManifest(manifestPath)
			if err != nil || manifest.InstallDir == "" {
				continue
			}
			dir := normalizePath(filepath.Join(library, "steamapps", "common", manifest.InstallDir))
			if dir == "" {
				continue
			}
			key := strings.ToLower(dir)
			if seen[key] {
				continue
			}
			info, err := os.Stat(dir)
			if err != nil || !info.IsDir() {
				continue
			}
			seen[key] = true
			out = append(out, dir)
		}
	}
	return out
}

func (l Locator) steamRoots() []string {
	if root := normalizePath(l.Root); root != "" {
		return []string{root}
	}

	var roots []string
	seen := map[string]bool{}
	for _, raw := range systemSteamRoots() {
		root := normalizePath(raw)
		if root == "" {
			continue
		}
		key := strings.ToLower(root)
		if seen[key] {
			continue
		}
		info, err := os.Stat(root)
		if err != nil || !info.IsDir() {
			continue
		}
		seen[key] = true
		roots = append(roots, root)
	}
	return roots
}

func librariesOf(steamRoot string) []string {
	var raw []string
	for _, candidate := range []string{
		filepath.Join(steamRoot, "config", "libraryfolders.vdf"),
		filepath.Join(steamRoot, "steamapps", "libraryfolders.vdf"),
	} {
		if paths := readLibraryFolders(candidate); len(paths) > 0 {
			raw = paths
			break
		}
	}

	// A própria raiz do Steam também é uma biblioteca (caso o VDF falte).
	raw = append([]string{steamRoot}, raw...)

	out := make([]string, 0, len(raw))
	seen := map[string]bool{}
	for _, value := range raw {
		library := normalizePath(value)
		if library == "" {
			continue
		}
		key := strings.ToLower(library)
		if seen[key] {
			continue
		}
		info, err := os.Stat(library)
		if err != nil || !info.IsDir() {
			continue
		}
		seen[key] = true
		out = append(out, library)
	}
	return out
}

func normalizePath(path string) string {
	path = strings.TrimSpace(path)
	path = strings.Trim(path, `"`)
	if path == "" {
		return ""
	}
	path = filepath.FromSlash(path)
	if !filepath.IsAbs(path) {
		abs, err := filepath.Abs(path)
		if err != nil {
			return ""
		}
		path = abs
	}
	path = filepath.Clean(path)
	if len(path) > 3 {
		path = strings.TrimRight(path, string(os.PathSeparator))
	}
	return path
}
