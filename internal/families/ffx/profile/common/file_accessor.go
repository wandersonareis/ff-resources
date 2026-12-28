package common

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/shared/modslayout"
)

const (
	// Os nomes do layout ficam no pacote neutro `modslayout` (compartilhado
	// com o FF13 quando ele migrar); aqui são aliases para o resto do FFX.
	ModsFolderName     = modslayout.FolderName
	ModsTranslatedDir  = modslayout.TranslatedDir
	ModsImagesDir      = modslayout.ImagesDir
	ModsExportsDirName = modslayout.ExportsDir
	DirData            = modslayout.DataDir
	DirTranslated      = modslayout.TranslatedDir
)

// DefaultTranslatedDir deriva o diretório de tradução de uma raiz de mods:
// <mods>/translated. Usado quando não há valor no config.json.
func DefaultTranslatedDir(modsRoot string) string {
	return modslayout.DefaultTranslatedDir(modsRoot)
}

// DefaultExportsDir deriva a raiz dos artefatos de exportação de uma raiz de
// mods: <mods>/exports - pasta ÚNICA, sem subpasta de plataforma (a
// plataforma vai no nome do arquivo, via shared/artifact.ArtifactNameSpec).
func DefaultExportsDir(modsRoot string) string {
	return modslayout.DefaultExportsDir(modsRoot)
}

// FileSource escolhe a árvore usada na LEITURA de um caminho relativo ao
// GameFilesRoot. `data/` é imutável e é a fonte da verdade; `mods/` guarda
// o binário traduzido do último save e só pode ser usado para a coluna
// Traduzido (e para export/apply, que nunca escrevem em data/).
type FileSource int

const (
	// SourcePreferred mantém o fluxo mods-first: mods/ quando EnableMods,
	// senão a árvore original.
	SourcePreferred FileSource = iota

	// SourceData lê SEMPRE a árvore original (data/), ignorando mods/ e o
	// toggle EnableMods. É a fonte da verdade: coluna Original e presença
	// de arquivo/linha/idioma.
	SourceData

	// SourceMods lê SEMPRE a árvore mods/.
	SourceMods

	// SourceVbf lê SEMPRE o overlay do .vbf em memória (coluna Original
	// vinda do container).
	SourceVbf

	// SourceVbfPreferred é o mods-first de SourcePreferred com data/ trocado
	// pelo .vbf: mods/ quando existe, senão o container.
	SourceVbfPreferred
)

// IsVbfSource informa se a fonte resolve pelo overlay do .vbf.
func (s FileSource) IsVbfSource() bool {
	return s == SourceVbf || s == SourceVbfPreferred
}

// String devolve o rótulo da fonte (logs/diagnóstico).
func (s FileSource) String() string {
	switch s {
	case SourceData:
		return "data"
	case SourceMods:
		return "mods"
	case SourceVbf:
		return "vbf"
	case SourceVbfPreferred:
		return "mods>vbf"
	default:
		return "preferred"
	}
}

// CreateDirectories creates the necessary directories for a given file path.
func CreateDirectories(path string) {
	info, err := os.Stat(path)
	var dirPath string
	if err == nil && info.IsDir() {
		dirPath = path
	} else {
		dirPath = filepath.Dir(path)
	}
	if dirPath == "" || dirPath == "." {
		return
	}
	err = os.MkdirAll(dirPath, os.ModePerm)
	if err != nil {
		fmt.Println("Failed to create directories: ", err)
	}
}

type FileAccessor struct {
	RootPath     string
	ResolvedPath string
	Info         os.FileInfo
	Size         int64
	Exists       bool

	source FileSource
	mem    []byte
	vbf    bool
	psarc  bool
	env    *Env
}

// IsPsarc informa se o arquivo resolvido veio do FFX_Data.psarc.
func (f *FileAccessor) IsPsarc() bool { return f.psarc }

// IsVbf informa se o arquivo resolvido veio do overlay do .vbf.
func (f *FileAccessor) IsVbf() bool { return f.vbf }

// Source devolve a árvore/fonte da qual o accessor foi resolvido.
func (f *FileAccessor) Source() FileSource { return f.source }

func (f *FileAccessor) ReadBytes() ([]byte, error) {
	if f.vbf || f.psarc {
		if f.mem == nil {
			if f.psarc {
				if f.env == nil {
					return nil, ErrVbfMissing
				}
				data, ok := f.env.psarcReadEntry(f.RootPath)
				if !ok {
					return nil, ErrVbfMissing
				}
				f.mem = data
				return f.mem, nil
			}
			return nil, ErrVbfMissing
		}
		return f.mem, nil
	}
	data, err := os.ReadFile(f.ResolvedPath)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func getFileInfo(path string) (os.FileInfo, bool) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, false
	}
	return info, true
}

func getFileSize(info os.FileInfo) int64 {
	if info == nil {
		return 0
	}
	return info.Size()
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func (f *FileAccessor) String() string {
	if f.Exists {
		return fmt.Sprintf("FileAccessor{RootPath: %s, ResolvedPath: %s, Size: %d bytes}", f.RootPath, f.ResolvedPath, f.Size)
	}
	return fmt.Sprintf("FileAccessor{RootPath: %s, ResolvedPath: %s, Exists: false}", f.RootPath, f.ResolvedPath)
}

func vbfPathFor(p string) string {
	return filepath.Join("<vbf>", filepath.FromSlash(p))
}

func vbfKey(p string) string {
	s := strings.ReplaceAll(p, "\\", "/")
	s = filepath.ToSlash(filepath.Clean("/" + s))
	s = strings.TrimPrefix(s, "/")
	if s == "." {
		s = ""
	}
	return strings.ToLower(s)
}
