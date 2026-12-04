// Package insertledger guarda o registro binário (gob) das inserções feitas
// no filelist/white bin. É intencionalmente binário e interno ao Go: não é um
// formato de texto para ser aberto/editado no Notepad. Magic/versão/checksum
// existem para integridade e evolução de schema, não como fronteira de
// segurança.
package insertledger

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// SchemaVersion é a versão do payload gob.
const SchemaVersion = 1

// Status do ledger.
const (
	StatusInstalling = "installing"
	StatusInstalled  = "installed"
)

// Ledger é o registro completo de uma instalação/inserção.
type Ledger struct {
	SchemaVersion int
	Product       string
	PackageID     string
	Part          string
	Status        string
	CreatedAt     time.Time
	UpdatedAt     time.Time

	// Bins e Filelists usam caminhos relativos ao game root, com "/" como
	// separador. Filelists[].BackupPath é relativo ao mods root.
	Bins      map[string]BinRecord
	Filelists map[string]FilelistRecord

	Blobs   []BlobRecord
	Patches []PatchRecord

	Pending *Pending
}

// BinRecord guarda somente tamanhos/hashes do white bin; nunca o conteúdo.
type BinRecord struct {
	Path            string
	OriginalSize    int64
	LastSize        int64
	LastModUnixNano int64
}

// FilelistRecord guarda o backup do filelist e a identidade do último estado
// gravado pelo app/instalador.
type FilelistRecord struct {
	Path              string
	BackupPath        string
	BackupSHA256      string
	OriginalSHA256    string
	LastWrittenSHA256 string
}

// BlobRecord é um conteúdo já anexado ao white bin.
type BlobRecord struct {
	Bin             string
	Variant         string // alvo de áudio (u/c/a/v); vazio = legado/neutro
	PosSectors      uint64
	UncmpSize       uint32
	CmpSize         uint32
	Compressed      bool
	ContentSHA256   string
	PayloadSHA256   string
	FirstInsertedAt time.Time
	LastVerifiedAt  time.Time
	PackageID       string
}

// PatchRecord guarda a linha exata antes/depois de uma ocorrência do filelist.
type PatchRecord struct {
	Filelist     string
	Variant      string // alvo de áudio (u/c/a/v); vazio = legado/neutro
	IndexVirtual []string
	Level        int
	RelPath      string
	EntryPath    string
	Occurrence   int
	Bin          string

	OriginalFileInfo string
	OriginalPos      uint64
	OriginalUncmp    uint32
	OriginalCmp      uint32
	OriginalSource   string

	PreviousFileInfo string
	PreviousPos      uint64
	PreviousUncmp    uint32
	PreviousCmp      uint32

	NewFileInfo string
	NewPos      uint64
	NewUncmp    uint32
	NewCmp      uint32

	ContentSHA256 string
	At            time.Time
}

// Pending é o diário mínimo para reconciliar um crash entre escrever os bins e
// finalizar o ledger.
type Pending struct {
	Files map[string]string
	Bins  map[string]int64
}

// FindBlob procura um blob reutilizável por bin/compressão/hash de conteúdo.
func (l *Ledger) FindBlob(bin string, compressed bool, contentSHA256 string) (BlobRecord, bool) {
	return l.FindBlobVariant(bin, "", compressed, contentSHA256)
}

// FindBlobVariant restringe o dedup ao alvo de áudio. Variant vazio mantém o
// comportamento legado (blobs antigos sem variante).
func (l *Ledger) FindBlobVariant(bin, variant string, compressed bool, contentSHA256 string) (BlobRecord, bool) {
	if l == nil {
		return BlobRecord{}, false
	}
	for _, b := range l.Blobs {
		if b.Compressed == compressed &&
			strings.EqualFold(b.Bin, bin) &&
			strings.EqualFold(b.Variant, variant) &&
			strings.EqualFold(b.ContentSHA256, contentSHA256) {
			return b, true
		}
	}
	return BlobRecord{}, false
}

// Sort ordena os registros para uma codificação estável.
func (l *Ledger) Sort() {
	if l == nil {
		return
	}
	sort.Slice(l.Blobs, func(i, j int) bool {
		a, b := l.Blobs[i], l.Blobs[j]
		if !strings.EqualFold(a.Bin, b.Bin) {
			return strings.ToLower(a.Bin) < strings.ToLower(b.Bin)
		}
		if !strings.EqualFold(a.Variant, b.Variant) {
			return strings.ToLower(a.Variant) < strings.ToLower(b.Variant)
		}
		if a.ContentSHA256 != b.ContentSHA256 {
			return a.ContentSHA256 < b.ContentSHA256
		}
		return a.PosSectors < b.PosSectors
	})
	sort.Slice(l.Patches, func(i, j int) bool {
		a, b := l.Patches[i], l.Patches[j]
		if !strings.EqualFold(a.Filelist, b.Filelist) {
			return strings.ToLower(a.Filelist) < strings.ToLower(b.Filelist)
		}
		if ka, kb := strings.Join(a.IndexVirtual, "/"), strings.Join(b.IndexVirtual, "/"); ka != kb {
			return ka < kb
		}
		if !strings.EqualFold(a.EntryPath, b.EntryPath) {
			return strings.ToLower(a.EntryPath) < strings.ToLower(b.EntryPath)
		}
		return a.Occurrence < b.Occurrence
	})
}

// Validate garante que o schema e os caminhos são portáveis.
func (l *Ledger) Validate() error {
	if l == nil {
		return fmt.Errorf("ledger vazio")
	}
	if l.SchemaVersion != SchemaVersion {
		return fmt.Errorf("versão de ledger não suportada: %d", l.SchemaVersion)
	}
	for p := range l.Bins {
		if err := validateRel(p); err != nil {
			return fmt.Errorf("bin %q: %w", p, err)
		}
	}
	for p, f := range l.Filelists {
		if err := validateRel(p); err != nil {
			return fmt.Errorf("filelist %q: %w", p, err)
		}
		if err := validateRel(f.BackupPath); err != nil {
			return fmt.Errorf("backup de %q: %w", p, err)
		}
	}
	for _, b := range l.Blobs {
		if err := validateRel(b.Bin); err != nil {
			return fmt.Errorf("blob %q: %w", b.Bin, err)
		}
	}
	for _, p := range l.Patches {
		if err := validateRel(p.Filelist); err != nil {
			return fmt.Errorf("patch filelist %q: %w", p.Filelist, err)
		}
		if err := validateRel(p.Bin); err != nil {
			return fmt.Errorf("patch bin %q: %w", p.Bin, err)
		}
	}
	if l.Pending != nil {
		for p := range l.Pending.Files {
			if err := validateRel(p); err != nil {
				return fmt.Errorf("pending filelist %q: %w", p, err)
			}
		}
		for p := range l.Pending.Bins {
			if err := validateRel(p); err != nil {
				return fmt.Errorf("pending bin %q: %w", p, err)
			}
		}
	}
	return nil
}

func validateRel(p string) error {
	if p == "" {
		return fmt.Errorf("caminho vazio")
	}
	if filepath.IsAbs(p) || (len(p) >= 2 && p[1] == ':') {
		return fmt.Errorf("caminho absoluto não permitido")
	}
	clean := filepath.ToSlash(filepath.Clean(filepath.FromSlash(p)))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return fmt.Errorf("caminho fora da raiz")
	}
	return nil
}
