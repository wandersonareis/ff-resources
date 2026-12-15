// Package wpd implementa o container .wpd da trilogia Final Fantasy XIII
// (White Package Data): header big-endian, tabela de 32 bytes por registro
// (nome 16B + offset 4B + size 4B + extensão 8B) e dados crus concatenados.
package wpd

import (
	"encoding/binary"
	"fmt"
)

// Magic identificador do formato: "WPD\0" (4 bytes, big-endian UInt32 == 0x57504400).
const Magic uint32 = 0x57504400

// RecordSize tamanho fixo de cada entrada na tabela (16 + 4 + 4 + 8).
const RecordSize = 32

// HeaderOffset início da tabela de registros (após magic[4] + totalRecords[4] + 8 bytes reservados).
const HeaderOffset = 16

// Record representa uma entrada na tabela do WPD.
type Record struct {
	Name      string // nome do arquivo (sem extensão), max 15 chars + \0
	Offset    uint32 // offset absoluto do dado no arquivo
	Size      uint32 // tamanho do dado em bytes
	Extension string // extensão sem o ponto, max 7 chars + \0 (ex: "ztr", "bin", "imgb")
}

// Header do arquivo .wpd (tudo big-endian):
//
//	[u32 magic][u32 totalRecords][u64 reservado][Record...]
type Header struct {
	Magic        uint32
	TotalRecords uint32
	Records      []Record
}

// parseName lê uma string null-terminated de buffer fixo.
func parseName(buf []byte) string {
	if i := indexByte(buf, 0); i >= 0 {
		return string(buf[:i])
	}
	return string(buf)
}

// indexByte procura byte no slice (evita depender de strings.IndexByte para []byte).
func indexByte(b []byte, c byte) int {
	for i, v := range b {
		if v == c {
			return i
		}
	}
	return -1
}

// padName preenche com zeros até o tamanho fixo.
func padName(name string, maxLen int) []byte {
	b := make([]byte, maxLen)
	n := copy(b, name)
	if n < maxLen {
		b[n] = 0
	}
	return b
}

// parseHeader lê o header e devolve o Header e o offset do início dos dados.
func parseHeader(data []byte) (*Header, int, error) {
	if len(data) < HeaderOffset {
		return nil, 0, fmt.Errorf("wpd: arquivo menor que header mínimo (%d bytes)", len(data))
	}

	magic := binary.BigEndian.Uint32(data[0:4])
	if magic != Magic {
		return nil, 0, fmt.Errorf("wpd: magic %#x, esperado %#x", magic, Magic)
	}

	total := binary.BigEndian.Uint32(data[4:8])
	tableStart := HeaderOffset
	tableEnd := tableStart + int(total)*RecordSize
	if tableEnd > len(data) {
		return nil, 0, fmt.Errorf("wpd: tabela de registros excede arquivo (%d bytes)", tableEnd)
	}

	records := make([]Record, total)
	for i := range total {
		o := tableStart + int(i)*RecordSize
		name := parseName(data[o : o+16])
		offset := binary.BigEndian.Uint32(data[o+16 : o+20])
		size := binary.BigEndian.Uint32(data[o+20 : o+24])
		ext := parseName(data[o+24 : o+32])
		records[i] = Record{Name: name, Offset: offset, Size: size, Extension: ext}
	}

	dataStart := tableEnd
	return &Header{
		Magic:        magic,
		TotalRecords: total,
		Records:      records,
	}, dataStart, nil
}

// appendHeader serializa o header (sem os dados dos registros).
func appendHeader(out []byte, h *Header) []byte {
	var b4 [4]byte
	binary.BigEndian.PutUint32(b4[:], h.Magic)
	out = append(out, b4[:]...)
	binary.BigEndian.PutUint32(b4[:], h.TotalRecords)
	out = append(out, b4[:]...)
	// 8 bytes reservados (zeros)
	out = append(out, 0, 0, 0, 0, 0, 0, 0, 0)

	for _, r := range h.Records {
		out = append(out, padName(r.Name, 16)...)
		binary.BigEndian.PutUint32(b4[:], r.Offset)
		out = append(out, b4[:]...)
		binary.BigEndian.PutUint32(b4[:], r.Size)
		out = append(out, b4[:]...)
		out = append(out, padName(r.Extension, 8)...)
	}
	return out
}

// ReadTable lê SOMENTE o cabeçalho e a tabela de registros (sem os payloads).
// É o que a varredura do FF13 usa para descobrir se um .bin é um container
// WPD com registro de texto sem ler o arquivo inteiro: o caller lê o
// cabeçalho (16 bytes) e a tabela (32*n bytes) e passa o buffer inteiro.
func ReadTable(data []byte) (*Header, error) {
	h, _, err := parseHeader(data)
	if err != nil {
		return nil, err
	}
	return h, nil
}

// File é o conteúdo lógico completo de um .wpd.
type File struct {
	Header  *Header
	Data    []byte // concatenação dos dados de todos os registros (ordem da tabela)
	RawData []byte // arquivo original completo (para acesso por offset absoluto)
}

// Read interpreta um .wpd completo e devolve a estrutura lógica.
func Read(data []byte) (*File, error) {
	h, _, err := parseHeader(data)
	if err != nil {
		return nil, err
	}

	// Verifica se os dados batem com a tabela (offsets são absolutos, do início do arquivo)
	var totalSize uint32
	for _, r := range h.Records {
		if r.Offset+r.Size > uint32(len(data)) {
			return nil, fmt.Errorf("wpd: registro %s.%s fora do arquivo (off=%d size=%d)",
				r.Name, r.Extension, r.Offset, r.Size)
		}
		totalSize += r.Size
	}

	// Extrai os dados na ordem da tabela (offsets absolutos)
	fileData := make([]byte, 0, totalSize)
	for _, r := range h.Records {
		start := int(r.Offset)
		end := start + int(r.Size)
		fileData = append(fileData, data[start:end]...)
	}

	return &File{Header: h, Data: fileData, RawData: data}, nil
}

// WriteFromParts monta um .wpd a partir de partes (nome, extensão, dados).
// Calcula offsets e alinhamento automaticamente.
func WriteFromParts(parts []Part) ([]byte, error) {
	if len(parts) == 0 {
		return nil, fmt.Errorf("wpd: nenhuma parte fornecida")
	}

	// Header size = 16 (magic + totalRecords + reserved) + numRecords * 32
	headerSize := uint32(16 + len(parts)*RecordSize)

	var records []Record
	var data []byte
	dataOffset := uint32(0)

	for _, p := range parts {
		// Alinha o offset absoluto (header + dataOffset) a 4 bytes
		absOffset := headerSize + dataOffset
		if absOffset%4 != 0 {
			pad := 4 - (absOffset % 4)
			data = append(data, make([]byte, pad)...)
			dataOffset += pad
		}

		rec := Record{
			Name:      p.Name,
			Offset:    headerSize + dataOffset, // offset absoluto no arquivo
			Size:      uint32(len(p.Data)),
			Extension: p.Extension,
		}
		records = append(records, rec)
		data = append(data, p.Data...)
		dataOffset += uint32(len(p.Data))
	}

	h := &Header{
		Magic:        Magic,
		TotalRecords: uint32(len(records)),
		Records:      records,
	}

	out := appendHeader(nil, h)
	out = append(out, data...)
	return out, nil
}

// Part representa um arquivo a ser empacotado no WPD.
type Part struct {
	Name      string // nome base (sem extensão)
	Extension string // extensão sem ponto (ex: "ztr")
	Data      []byte // conteúdo do arquivo
}

// ExtractRecord extrai os dados de um registro específico pelo nome+ext.
func (f *File) ExtractRecord(name, ext string) ([]byte, bool) {
	for _, r := range f.Header.Records {
		if r.Name == name && r.Extension == ext {
			start := int(r.Offset)
			end := start + int(r.Size)
			if end <= len(f.RawData) {
				return f.RawData[start:end], true
			}
			return nil, false
		}
	}
	return nil, false
}
