package common

import (
	"io/fs"
	"time"
)

// PsarcInfo é o retrato do overlay PSARC (para log/snapshot da UI).
type PsarcInfo struct {
	Active  bool
	Path    string
	Parts   int
	Entries uint32
	Size    int64
}

// psarcFileInfo implementa fs.FileInfo para entradas do PSARC.
type psarcFileInfo struct {
	name string
	size int64
	dir  bool
	mod  time.Time
}

func (f psarcFileInfo) Name() string       { return f.name }
func (f psarcFileInfo) Size() int64        { return f.size }
func (f psarcFileInfo) ModTime() time.Time { return f.mod }
func (f psarcFileInfo) IsDir() bool        { return f.dir }
func (f psarcFileInfo) Sys() any           { return nil }
func (f psarcFileInfo) Mode() fs.FileMode {
	if f.dir {
		return fs.ModeDir | 0o755
	}
	return 0o644
}

// psarcDirEntry implementa fs.DirEntry para entradas do PSARC.
type psarcDirEntry struct {
	name string
	dir  bool
	size int64
	mod  time.Time
}

func (e psarcDirEntry) Name() string { return e.name }
func (e psarcDirEntry) IsDir() bool  { return e.dir }
func (e psarcDirEntry) Type() fs.FileMode {
	if e.dir {
		return fs.ModeDir
	}
	return 0
}
func (e psarcDirEntry) Info() (fs.FileInfo, error) {
	return psarcFileInfo{name: e.name, size: e.size, dir: e.dir, mod: e.mod}, nil
}
