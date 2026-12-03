package insertledger

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/gob"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	// Magic identifica o ledger de inserções do FF13 (8 bytes).
	Magic = "FF13ILG\x00"
	// MaxSize limita a alocação/decodificação de um ledger corrompido.
	MaxSize = 64 << 20

	headerSize = len(Magic) + 1 + 4 + sha256.Size
)

var (
	// ErrNotFound indica que o ledger não existe.
	ErrNotFound = errors.New("ledger de inserções não encontrado")
	// ErrCorrupt indica magic/versão/tamanho/checksum inválidos.
	ErrCorrupt = errors.New("ledger de inserções inválido")
)

// Save grava o ledger de forma atômica, com magic, versão, tamanho e checksum.
func Save(path string, l *Ledger) error {
	if l == nil {
		return fmt.Errorf("ledger vazio")
	}
	if l.SchemaVersion == 0 {
		l.SchemaVersion = SchemaVersion
	}
	if err := l.Validate(); err != nil {
		return err
	}
	l.Sort()

	var payload bytes.Buffer
	if err := gob.NewEncoder(&payload).Encode(l); err != nil {
		return fmt.Errorf("codificando ledger: %w", err)
	}
	if payload.Len() > MaxSize {
		return fmt.Errorf("ledger grande demais: %d bytes", payload.Len())
	}

	sum := sha256.Sum256(payload.Bytes())

	var out bytes.Buffer
	out.WriteString(Magic)
	out.WriteByte(byte(SchemaVersion))
	var size [4]byte
	binary.LittleEndian.PutUint32(size[:], uint32(payload.Len()))
	out.Write(size[:])
	out.Write(sum[:])
	out.Write(payload.Bytes())

	return writeFileAtomic(path, out.Bytes())
}

// Load lê e valida o ledger. Arquivo ausente devolve ErrNotFound; qualquer
// alteração de bytes/corrupção devolve ErrCorrupt.
func Load(path string) (*Ledger, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if len(data) < headerSize {
		return nil, fmt.Errorf("%w: arquivo truncado", ErrCorrupt)
	}
	if string(data[:len(Magic)]) != Magic {
		return nil, fmt.Errorf("%w: magic inválido", ErrCorrupt)
	}
	if version := data[len(Magic)]; version != SchemaVersion {
		return nil, fmt.Errorf("%w: versão %d não suportada", ErrCorrupt, version)
	}
	size := binary.LittleEndian.Uint32(data[len(Magic)+1 : len(Magic)+5])
	if size > MaxSize || len(data) != headerSize+int(size) {
		return nil, fmt.Errorf("%w: tamanho inválido", ErrCorrupt)
	}
	payload := data[headerSize:]
	sum := sha256.Sum256(payload)
	if !bytes.Equal(data[len(Magic)+5:headerSize], sum[:]) {
		return nil, fmt.Errorf("%w: checksum não confere", ErrCorrupt)
	}

	var l Ledger
	if err := gob.NewDecoder(bytes.NewReader(payload)).Decode(&l); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCorrupt, err)
	}
	if err := l.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCorrupt, err)
	}
	return &l, nil
}

func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".ff13-ledger-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}
