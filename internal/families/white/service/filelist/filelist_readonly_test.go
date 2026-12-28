package filelist

import (
	"crypto/sha256"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/white/profile/config"
)

// Endurecimento da LISTAGEM do filelist: nada em ListFilelistRoots/Dir/Zone pode
// gravar na instalação do jogo. A leitura já é em memória (os.ReadFile + parse)
// e os índices embutidos vão para o temp do SO; estes testes travam esse
// contrato para que uma mudança futura não passe a decriptar/regravar o
// original.
//
// A comparação é por CONTEÚDO (SHA-256) e conjunto de caminhos. mtime não entra:
// a granularidade do FS varia e ler não deve alterar conteúdo de qualquer forma.

type fileSig struct {
	size int64
	sha  [sha256.Size]byte
}

// snapshotTree fotografa todos os arquivos sob root (caminho relativo -> hash).
func snapshotTree(t *testing.T, root string) map[string]fileSig {
	t.Helper()
	out := map[string]fileSig{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			return rerr
		}
		raw, rerr := os.ReadFile(path)
		if rerr != nil {
			return rerr
		}
		out[filepath.ToSlash(rel)] = fileSig{size: int64(len(raw)), sha: sha256.Sum256(raw)}
		return nil
	})
	if err != nil {
		t.Fatalf("snapshot de %s: %v", root, err)
	}
	return out
}

// assertTreeUnchanged falha se algum arquivo do snapshot sumiu, mudou de
// conteúdo/tamanho ou se apareceu um arquivo novo na instalação do jogo.
func assertTreeUnchanged(t *testing.T, root string, before map[string]fileSig) {
	t.Helper()
	after := snapshotTree(t, root)
	for rel, want := range before {
		got, ok := after[rel]
		if !ok {
			t.Errorf("arquivo removido da pasta do jogo: %s", rel)
			continue
		}
		if got.size != want.size || got.sha != want.sha {
			t.Errorf("arquivo alterado na pasta do jogo: %s (tamanho %d -> %d)", rel, want.size, got.size)
		}
	}
	for rel := range after {
		if _, ok := before[rel]; !ok {
			t.Errorf("arquivo novo criado na pasta do jogo: %s", rel)
		}
	}
}

// TestListingDoesNotModifyGameFolder lista um índice em DISCO e confere que o
// filelist e o white bin originais continuam byte-idênticos.
func TestListingDoesNotModifyGameFolder(t *testing.T) {
	gameRoot, _ := setupInsertEnv(t)

	filelistPath := filepath.Join(gameRoot, "white_data", "sys", "filelistu.win32.bin")
	binPath := filepath.Join(gameRoot, "white_data", "sys", "white_imgu.win32.bin")
	if err := os.WriteFile(filelistPath, testFilelistData(t, testEntry("txtres/test_us.ztr", 0, 4)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(binPath, make([]byte, 4096), 0o644); err != nil {
		t.Fatal(err)
	}
	InvalidateAfterFilelistWrite(config.LoadEnv(), "part1")

	before := snapshotTree(t, gameRoot)

	var svc FilelistService
	roots, err := svc.ListFilelistRoots("part1")
	if err != nil {
		t.Fatalf("ListFilelistRoots: %v", err)
	}
	if len(roots) == 0 {
		t.Fatal("nenhum filelist encontrado")
	}
	for _, r := range roots {
		if _, err := svc.ListFilelistDir("part1", r.Path, ""); err != nil {
			t.Fatalf("ListFilelistDir(%s): %v", r.Name, err)
		}
		if _, err := svc.ListFilelistDir("part1", r.Path, "txtres"); err != nil {
			t.Fatalf("ListFilelistDir(%s, txtres): %v", r.Name, err)
		}
	}

	assertTreeUnchanged(t, gameRoot, before)
}

// TestEmbeddedListingDoesNotTouchGameFolder lista um índice EMBUTIDO (a cadeia
// filelistu -> zone/filelist_z000u) e confere que a extração foi para o temp do
// SO: a pasta do jogo continua byte-idêntica e sem arquivos novos.
func TestEmbeddedListingDoesNotTouchGameFolder(t *testing.T) {
	gameRoot, _ := setupInsertEnv(t)

	sysDir := filepath.Join(gameRoot, "white_data", "sys")
	zoneDir := filepath.Join(gameRoot, "white_data", "zone")
	parentListPath := filepath.Join(sysDir, "filelistu.win32.bin")
	parentBinPath := filepath.Join(sysDir, "white_imgu.win32.bin")
	zoneBinPath := filepath.Join(zoneDir, "white_z000u_img.win32.bin")

	// Índice de zona mora DENTRO do white bin do pai (setor 0).
	childBytes := testFilelistData(t, testEntry("txtres/zone_us.ztr", 0, 4))
	parentBin := make([]byte, 4096)
	copy(parentBin, childBytes)
	if err := os.WriteFile(parentBinPath, parentBin, 0o644); err != nil {
		t.Fatal(err)
	}

	// Índice global declara o filelist de zona.
	parentList := testFilelistData(t,
		testEntry("zone/filelist_z000u.win32.bin", 0, uint32(len(childBytes))),
	)
	if err := os.WriteFile(parentListPath, parentList, 0o644); err != nil {
		t.Fatal(err)
	}

	// Bin que o índice de zona descreve.
	if err := os.WriteFile(zoneBinPath, make([]byte, 4096), 0o644); err != nil {
		t.Fatal(err)
	}
	InvalidateAfterFilelistWrite(config.LoadEnv(), "part1")

	before := snapshotTree(t, gameRoot)

	var svc FilelistService
	roots, err := svc.ListFilelistRoots("part1")
	if err != nil {
		t.Fatalf("ListFilelistRoots: %v", err)
	}
	if len(roots) == 0 {
		t.Fatal("nenhum filelist encontrado")
	}

	root := parentListPath + "#zone/filelist_z000u.win32.bin"
	children, err := svc.ListFilelistDir("part1", root, "")
	if err != nil {
		t.Fatalf("ListFilelistDir(embutido): %v", err)
	}
	if len(children) == 0 {
		t.Fatal("índice embutido sem filhos")
	}

	nodes, err := svc.ListFilelistZone("part1", "z000")
	if err != nil {
		t.Fatalf("ListFilelistZone: %v", err)
	}
	if len(nodes) == 0 {
		t.Fatal("zona z000 sem conteúdo")
	}

	assertTreeUnchanged(t, gameRoot, before)
}

// TestListingWithReadOnlyGameFiles marca os arquivos do jogo como somente
// leitura antes de listar. Se qualquer caminho de listagem tentasse gravar
// (decriptar no lugar, reescrever o índice, extrair para a pasta do jogo), a
// operação falharia com acesso negado.
func TestListingWithReadOnlyGameFiles(t *testing.T) {
	gameRoot, _ := setupInsertEnv(t)

	filelistPath := filepath.Join(gameRoot, "white_data", "sys", "filelistu.win32.bin")
	binPath := filepath.Join(gameRoot, "white_data", "sys", "white_imgu.win32.bin")
	if err := os.WriteFile(filelistPath, testFilelistData(t, testEntry("txtres/test_us.ztr", 0, 4)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(binPath, make([]byte, 4096), 0o644); err != nil {
		t.Fatal(err)
	}
	InvalidateAfterFilelistWrite(config.LoadEnv(), "part1")

	var files []string
	werr := filepath.WalkDir(gameRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if cerr := os.Chmod(path, 0o444); cerr != nil {
			return cerr
		}
		files = append(files, path)
		return nil
	})
	if werr != nil {
		t.Fatalf("marcando arquivos como somente leitura: %v", werr)
	}
	// Cleanup registrado depois do setupInsertEnv: roda ANTES da remoção do
	// t.TempDir (LIFO), liberando a escrita para a limpeza no Windows.
	t.Cleanup(func() {
		for _, f := range files {
			_ = os.Chmod(f, 0o666)
		}
	})

	var svc FilelistService
	roots, err := svc.ListFilelistRoots("part1")
	if err != nil {
		t.Fatalf("ListFilelistRoots com arquivos somente leitura: %v", err)
	}
	if len(roots) == 0 {
		t.Fatal("nenhum filelist encontrado com arquivos somente leitura")
	}
	for _, r := range roots {
		if _, err := svc.ListFilelistDir("part1", r.Path, ""); err != nil {
			t.Fatalf("ListFilelistDir(%s) com arquivos somente leitura: %v", r.Name, err)
		}
	}
}
