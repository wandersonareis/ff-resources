package steam

import (
	"os"
	"strings"
)

// ParseLibraryFolders extrai os caminhos de um libraryfolders.vdf.
//
// Aceita o formato novo (bloco com "path") e o antigo (chave numérica com o
// caminho como valor). Entradas marcadas com mounted 0 são ignoradas.
func ParseLibraryFolders(text string) []string {
	root, err := ParseKeyValues(text)
	if err != nil {
		return nil
	}

	var out []string
	seen := map[string]bool{}
	addPath := func(raw string) {
		path := normalizePath(raw)
		if path == "" {
			return
		}
		key := strings.ToLower(path)
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, path)
	}

	var walk func(*KeyValues)
	walk = func(node *KeyValues) {
		if node == nil {
			return
		}
		if mounted := node.ValueOf("mounted"); mounted == "0" {
			return
		}
		if path := node.ValueOf("path"); path != "" {
			addPath(path)
		}
		if node.Value != "" && looksLikePath(node.Value) {
			addPath(node.Value)
		}
		for _, child := range node.Children {
			walk(child)
		}
	}

	walk(root)
	return out
}

func readLibraryFolders(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return ParseLibraryFolders(string(data))
}

func looksLikePath(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	if strings.HasPrefix(value, "/") || strings.HasPrefix(value, `\\`) {
		return true
	}
	return len(value) >= 3 && value[1] == ':'
}
