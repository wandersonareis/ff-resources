// Command linuxsuite monta o zip portátil da suíte Linux com TODOS os apps
// (launcher + ffx/spira + ff13/pulse), manifest Linux, versões e assets.
// É o único lugar do release Linux onde o launcher aparece: ele não é
// distribuído solto; o AppImage também não tem launcher nem suíte.
//
// Uso (da raiz do repo):
//
//	go run ./scripts/linuxsuite -out dist/linux-suite/ff-resources-suite-linux-amd64.zip
package main

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const readmeLinux = `ff-resources (Linux, portable suite)
===================================
Extraia e rode ./launcher (ele abre o spira/pulse ao lado).
A suíte contém todos os apps: launcher, ffx/spira e ff13/pulse.
O launcher não é publicado solto; os pacotes individuais (AppImage, .deb,
.rpm e portátil) existem apenas para os apps FFX/FF13.

Dependências de runtime (stack GTK4/WebKitGTK 6.0 do Wails v3.1):
  Ubuntu/Debian: sudo apt install libgtk-4-1 libwebkitgtk-6.0-4
  Fedora:        sudo dnf install gtk4 webkitgtk6.0
  Arch:          sudo pacman -S gtk4 webkitgtk-6.0
Distros sem WebKitGTK 6.0 (Ubuntu 22.04, Debian 12) não são suportadas.
`

type versionsFile struct {
	Release  string `json:"release"`
	Launcher string `json:"launcher"`
	FFX      string `json:"ffx"`
	FF13     string `json:"ff13"`
}

func main() {
	out := flag.String("out", "dist/linux-suite/ff-resources-suite-linux-amd64.zip", "zip de saída")
	flag.Parse()
	if err := run(*out); err != nil {
		fmt.Fprintln(os.Stderr, "linuxsuite:", err)
		os.Exit(1)
	}
}

func run(out string) error {
	version := readTrimmed("VERSION")
	versions := versionsFile{
		Release:  version,
		Launcher: readTrimmed("apps/launcher/VERSION"),
		FFX:      readTrimmed("apps/ffx/VERSION"),
		FF13:     readTrimmed("apps/ff13/VERSION"),
	}
	versionsJSON, err := json.MarshalIndent(versions, "", "  ")
	if err != nil {
		return err
	}
	versionsJSON = append(versionsJSON, '\n')

	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	tmp := out + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(tmp)
		}
	}()

	zw := zip.NewWriter(f)
	addFile := func(name, src string, mode fs.FileMode) error {
		in, err := os.Open(src)
		if err != nil {
			return fmt.Errorf("abrir %s: %w (rode task package:linux:suite)", src, err)
		}
		defer in.Close()
		return addEntry(zw, name, mode, in)
	}
	addBytes := func(name string, data []byte, mode fs.FileMode) error {
		return addEntry(zw, name, mode, strings.NewReader(string(data)))
	}
	addDir := func(name string) error {
		hdr := &zip.FileHeader{
			Name:   strings.TrimSuffix(name, "/") + "/",
			Method: zip.Store,
		}
		hdr.SetMode(os.ModeDir | 0o755)
		_, err := zw.CreateHeader(hdr)
		return err
	}

	for _, item := range []struct {
		name string
		src  string
	}{
		{"launcher", "apps/launcher/bin/launcher"},
		{"ffx/spira", "apps/ffx/bin/spira"},
		{"ff13/pulse", "apps/ff13/bin/pulse"},
	} {
		if err := addFile(item.name, item.src, 0o755); err != nil {
			_ = zw.Close()
			_ = f.Close()
			return err
		}
	}
	if err := addFile("manifest.json", "apps/launcher/build/linux/manifest.json", 0o644); err != nil {
		_ = zw.Close()
		_ = f.Close()
		return err
	}
	if err := addFile("VERSION", "VERSION", 0o644); err != nil {
		_ = zw.Close()
		_ = f.Close()
		return err
	}
	if err := addBytes("versions.json", versionsJSON, 0o644); err != nil {
		_ = zw.Close()
		_ = f.Close()
		return err
	}
	if err := addBytes("README-LINUX.txt", []byte(readmeLinux), 0o644); err != nil {
		_ = zw.Close()
		_ = f.Close()
		return err
	}
	if err := addDir("assets"); err != nil {
		_ = zw.Close()
		_ = f.Close()
		return err
	}
	err = filepath.WalkDir("assets", func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == "assets" {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel := filepath.ToSlash(path)
		if info.IsDir() {
			return addDir(rel)
		}
		return addFile(rel, path, 0o644)
	})
	if err != nil {
		_ = zw.Close()
		_ = f.Close()
		return err
	}
	if err := zw.Close(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, out); err != nil {
		return err
	}
	ok = true
	fmt.Printf("linuxsuite: %s\n", out)
	return nil
}

func addEntry(zw *zip.Writer, name string, mode fs.FileMode, r io.Reader) error {
	hdr := &zip.FileHeader{Name: filepath.ToSlash(name), Method: zip.Deflate}
	hdr.SetMode(mode)
	w, err := zw.CreateHeader(hdr)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, r)
	return err
}

func readTrimmed(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			fmt.Fprintf(os.Stderr, "linuxsuite: arquivo ausente: %s\n", path)
		}
		return ""
	}
	return strings.TrimSpace(string(b))
}
