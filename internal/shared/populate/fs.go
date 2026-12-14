package populate

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	xxhash "github.com/bouine-cache/xxhash/v3"
)

// SafeJoin monta dest/<rel> sem permitir que um caminho da lista/container
// escape do destino (absoluto, drive ou "..").
func SafeJoin(dest, rel string) (string, error) {
	rel = strings.ReplaceAll(rel, "\\", "/")
	rel = strings.TrimPrefix(rel, "/")
	if rel == "" || filepath.IsAbs(filepath.FromSlash(rel)) {
		return "", fmt.Errorf("caminho inválido: %q", rel)
	}
	root, err := filepath.Abs(dest)
	if err != nil {
		return "", err
	}
	target := filepath.Join(append([]string{root}, filepath.FromSlash(rel))...)
	back, err := filepath.Rel(root, target)
	if err != nil || back == ".." || strings.HasPrefix(back, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("caminho sai do destino: %q", rel)
	}
	for _, part := range strings.Split(rel, "/") {
		if part == "" || part == "." || part == ".." {
			return "", fmt.Errorf("caminho inválido: %q", rel)
		}
	}
	return target, nil
}

// WriteAtomic grava data em target via temporário no mesmo diretório +
// rename, para um populate interrompido não deixar arquivo truncado no
// destino com cara de pronto.
func WriteAtomic(target string, data []byte) error {
	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("criando diretório: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".populate-*")
	if err != nil {
		return fmt.Errorf("criando temporário: %w", err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }() // no-op depois do rename
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("gravando temporário: %w", err)
	}
	if err := tmp.Chmod(0o644); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("ajustando permissões: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("fechando temporário: %w", err)
	}
	if err := os.Rename(tmpName, target); err != nil {
		// Windows pode recusar rename sobre destino existente (reparo).
		if rerr := os.Remove(target); rerr == nil {
			if rerr2 := os.Rename(tmpName, target); rerr2 == nil {
				return nil
			} else {
				err = rerr2
			}
		}
		return fmt.Errorf("renomeando temporário: %w", err)
	}
	return nil
}

// HashFile devolve o xxh64 (seed 0) do conteúdo de path, em streaming —
// arquivos do populate passam de centenas de MB e nunca são carregados
// inteiros só para conferir.
func HashFile(path string) (uint64, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer func() { _ = f.Close() }()
	h := xxhash.New()
	if _, err := io.Copy(h, f); err != nil {
		return 0, err
	}
	return h.Sum64(), nil
}

// ReferencePaths enumera os arquivos sob root como caminhos relativos com
// "/", ordenados — a lista de referência (a partir da qual os geradores
// montam a lista congelada de cada plataforma). include nil aceita todos;
// predicados típicos excluem a cópia de índices filelist/.
func ReferencePaths(root string, include func(rel string) bool) ([]string, error) {
	var out []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d == nil || d.IsDir() {
			return nil
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			return rerr
		}
		relSlash := filepath.ToSlash(rel)
		if include == nil || include(relSlash) {
			out = append(out, relSlash)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("varrendo %s: %w", root, err)
	}
	sort.Strings(out)
	return out, nil
}
