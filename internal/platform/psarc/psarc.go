// Package psarc lê e reempacota arquivos PSARC (PlayStation Archive) v1.4
// com blocos zlib — o container do FFX HD de PS3 (FFX_Data.psarc /
// FFX-2_Data.psarc) e de PS4 (FFX_Data_P1..P13.psarc /
// FFX-2_Data_P1..P8.psarc). As partes do PS4 são lidas como um Set
// (ver set.go), com a primeira ocorrência vencendo.
//
// Layout (validado no FFX_Data.psarc real):
//
//	header  32 bytes: "PSAR", versão u16 BE (1.4), "zlib", startOfDatas u32,
//	         entrySize u32 (30), filesCount u32, blockSize u32 (65536), flags
//	TOC     30 bytes/entrada: MD5 do nome (16), zsizeIndex u32, tamanho u40,
//	         offset u40 (todos BE)
//	zsizes  u16 BE por bloco (0 = bloco cru de blockSize)
//	dados   blocos contíguos na ordem das entradas
//
// A entrada 0 é a tabela de nomes (UTF-8, um caminho "/..." por linha);
// o hash de cada arquivo é o MD5 do caminho exato (com "/" inicial).
//
// BuildReplace reescreve o arquivo inteiro copiando VERBATIM os blocos das
// entradas intocadas e recomprimindo só as substituídas: não há append no
// PSARC, mas o repack em streaming não exige extrair tudo.
package psarc

import (
	"bufio"
	"bytes"
	"compress/zlib"
	"crypto/md5"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	// Magic é a assinatura no disco ("PSAR"; o "C" fica no campo de versão).
	Magic = "PSAR"
	// HeaderSize é o tamanho do header.
	HeaderSize = 32
	// EntrySize é o tamanho de uma entrada da TOC.
	EntrySize = 30
	// DefaultBlockSize é o block size do FFX HD.
	DefaultBlockSize = 65536
)

// Header é o header do PSARC.
type Header struct {
	VersionMajor uint16
	VersionMinor uint16
	Compression  string
	StartOfDatas uint32
	EntrySize    uint32
	FilesCount   uint32
	BlockSize    uint32
	Flags        uint32
}

// Entry é uma entrada da TOC (a 0 é a tabela de nomes).
type Entry struct {
	Index  int
	Hash   [16]byte
	ZIndex uint32
	Size   uint64
	Offset uint64
	Name   string
}

// Archive é um PSARC aberto para leitura.
type Archive struct {
	path    string
	f       *os.File
	Header  Header
	Entries []Entry
	zsizes  []uint16
	names   []string
	byName  map[string]int
	modTime time.Time

	idxOnce sync.Once
	dirs    map[string]map[string]bool
	files   map[string]*Entry
}

// Child é um filho de diretório do índice (nome + se é diretório).
type Child struct {
	Name  string
	IsDir bool
}

func be16(b []byte) uint16 { return binary.BigEndian.Uint16(b) }
func be32(b []byte) uint32 { return binary.BigEndian.Uint32(b) }

// Open abre e indexa o PSARC (header, TOC, zsizes e tabela de nomes).
func Open(path string) (*Archive, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	size := st.Size()
	hdr := make([]byte, HeaderSize)
	if _, err := f.ReadAt(hdr, 0); err != nil {
		f.Close()
		return nil, fmt.Errorf("psarc: header: %w", err)
	}
	if string(hdr[0:4]) != Magic {
		f.Close()
		return nil, fmt.Errorf("psarc: magic %q inválido", string(hdr[0:4]))
	}
	a := &Archive{
		path:    path,
		f:       f,
		modTime: st.ModTime(),
		Header:  parseHeader(hdr),
	}
	if err := validateHeader(a.Header); err != nil {
		f.Close()
		return nil, err
	}
	tocLen := int(a.Header.FilesCount) * int(a.Header.EntrySize)
	if int64(HeaderSize+tocLen) > size {
		f.Close()
		return nil, fmt.Errorf("psarc: TOC de %d bytes não cabe no arquivo de %d", tocLen, size)
	}
	toc := make([]byte, tocLen)
	if _, err := f.ReadAt(toc, HeaderSize); err != nil {
		f.Close()
		return nil, err
	}
	a.Entries = make([]Entry, a.Header.FilesCount)
	for i := 0; i < int(a.Header.FilesCount); i++ {
		b := toc[i*EntrySize:]
		e := Entry{Index: i}
		copy(e.Hash[:], b[0:16])
		e.ZIndex = be32(b[16:20])
		e.Size = uint64(b[20])<<32 | uint64(be32(b[21:25]))
		e.Offset = uint64(b[25])<<32 | uint64(be32(b[26:30]))
		a.Entries[i] = e
	}
	zstart := int64(HeaderSize + tocLen)
	zcount := (int64(a.Header.StartOfDatas) - zstart) / 2
	if zcount < 0 || zstart+zcount*2 > size {
		f.Close()
		return nil, fmt.Errorf("psarc: tabela de zsizes inválida")
	}
	zb := make([]byte, zcount*2)
	if _, err := f.ReadAt(zb, zstart); err != nil {
		f.Close()
		return nil, err
	}
	a.zsizes = make([]uint16, zcount)
	for i := range a.zsizes {
		a.zsizes[i] = be16(zb[i*2 : i*2+2])
	}

	// Entrada 0 = tabela de nomes.
	if names, err := a.ReadEntry(0); err == nil {
		var list []string
		for _, n := range strings.Split(strings.ReplaceAll(string(names), "\r", ""), "\n") {
			if n = strings.TrimSpace(n); n != "" {
				list = append(list, n)
			}
		}
		a.names = list
		for i := 1; i < len(a.Entries); i++ {
			if i-1 < len(list) {
				a.Entries[i].Name = list[i-1]
			}
		}
	}
	a.byName = make(map[string]int, len(a.Entries))
	for i := 1; i < len(a.Entries); i++ {
		if name := a.Entries[i].Name; name != "" {
			a.byName[normName(name)] = i
		}
	}
	return a, nil
}

// Close fecha o arquivo.
func (a *Archive) Close() error {
	if a.f == nil {
		return nil
	}
	err := a.f.Close()
	a.f = nil
	return err
}

// parseHeader decodifica os 32 bytes do header.
func parseHeader(hdr []byte) Header {
	return Header{
		VersionMajor: be16(hdr[4:6]),
		VersionMinor: be16(hdr[6:8]),
		Compression:  string(hdr[8:12]),
		StartOfDatas: be32(hdr[12:16]),
		EntrySize:    be32(hdr[16:20]),
		FilesCount:   be32(hdr[20:24]),
		BlockSize:    be32(hdr[24:28]),
		Flags:        be32(hdr[28:32]),
	}
}

// validateHeader confere os campos que o leitor usa.
func validateHeader(h Header) error {
	if h.Compression != "zlib" {
		return fmt.Errorf("psarc: compressão %q não suportada (só zlib)", h.Compression)
	}
	if h.EntrySize != EntrySize {
		return fmt.Errorf("psarc: entrySize=%d (esperado %d)", h.EntrySize, EntrySize)
	}
	if h.BlockSize == 0 || h.FilesCount == 0 {
		return fmt.Errorf("psarc: header inválido (blockSize=%d filesCount=%d)", h.BlockSize, h.FilesCount)
	}
	return nil
}

// Probe é o retrato barato de um PSARC: header validado e tamanho em disco.
type Probe struct {
	Header Header
	Size   int64
}

// ProbeFile valida o header de um PSARC sem ler TOC, zsizes ou a tabela de
// nomes. É o que a validação da instalação usa para listar as partes do PS4
// (e o FFX_Data.psarc do PS3) sem abrir o índice inteiro.
func ProbeFile(path string) (Probe, error) {
	f, err := os.Open(path)
	if err != nil {
		return Probe{}, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return Probe{}, err
	}
	hdr := make([]byte, HeaderSize)
	if _, err := f.ReadAt(hdr, 0); err != nil {
		return Probe{}, fmt.Errorf("psarc: header: %w", err)
	}
	if string(hdr[0:4]) != Magic {
		return Probe{}, fmt.Errorf("psarc: magic %q inválido", string(hdr[0:4]))
	}
	h := parseHeader(hdr)
	if err := validateHeader(h); err != nil {
		return Probe{}, err
	}
	if h.VersionMajor != 1 || h.VersionMinor < 4 {
		return Probe{}, fmt.Errorf("psarc: versão %d.%d não suportada (esperado 1.4+)", h.VersionMajor, h.VersionMinor)
	}
	return Probe{Header: h, Size: st.Size()}, nil
}

// Path devolve o caminho do PSARC.
func (a *Archive) Path() string { return a.path }

// Names devolve a tabela de nomes (na ordem das entradas 1..N).
func (a *Archive) Names() []string { return append([]string(nil), a.names...) }

// EntriesByName devolve as entradas ordenadas pelo nome (para UI/listagem).
func (a *Archive) EntriesByName() []Entry {
	out := append([]Entry(nil), a.Entries[1:]...)
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Lookup resolve um nome/path para o índice da entrada (case-insensitive,
// com ou sem "/" inicial e com "\" ou "/").
func (a *Archive) Lookup(name string) (int, bool) {
	i, ok := a.byName[normName(name)]
	return i, ok
}

// ensureIndex monta o índice de diretórios/arquivos (uma vez).
func (a *Archive) ensureIndex() {
	a.idxOnce.Do(func() {
		a.dirs = make(map[string]map[string]bool, 1024)
		a.files = make(map[string]*Entry, len(a.Entries))
		for i := 1; i < len(a.Entries); i++ {
			name := a.Entries[i].Name
			if name == "" {
				continue
			}
			rel := normName(name)
			a.files[rel] = &a.Entries[i]
			parts := strings.Split(rel, "/")
			cur := ""
			for j, p := range parts {
				if p == "" {
					continue
				}
				if a.dirs[cur] == nil {
					a.dirs[cur] = make(map[string]bool)
				}
				isDir := j < len(parts)-1
				if old, ok := a.dirs[cur][p]; ok && old {
					isDir = true
				}
				a.dirs[cur][p] = isDir
				cur = strings.TrimPrefix(cur+"/"+p, "/")
			}
		}
	})
}

// Children devolve os filhos imediatos de um diretório do arquivo (nomes em
// minúsculas; é o id canônico do app).
func (a *Archive) Children(dir string) []Child {
	a.ensureIndex()
	m := a.dirs[normName(dir)]
	out := make([]Child, 0, len(m))
	for name, isDir := range m {
		out = append(out, Child{Name: name, IsDir: isDir})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// FilesUnder devolve os arquivos (relativos normalizados) sob um diretório.
func (a *Archive) FilesUnder(dir string) []string {
	a.ensureIndex()
	prefix := normName(dir)
	if prefix != "" {
		prefix += "/"
	}
	out := make([]string, 0, 64)
	for rel := range a.files {
		if prefix == "" || strings.HasPrefix(rel, prefix) {
			out = append(out, rel)
		}
	}
	sort.Strings(out)
	return out
}

// Stat consulta um nome no arquivo (tamanho, se é diretório e se existe).
func (a *Archive) Stat(name string) (size uint64, isDir, ok bool) {
	a.ensureIndex()
	rel := normName(name)
	if e, ok := a.files[rel]; ok {
		return e.Size, false, true
	}
	if _, ok := a.dirs[rel]; ok {
		return 0, true, true
	}
	return 0, false, false
}

// Read lê uma entrada pelo nome.
func (a *Archive) Read(name string) ([]byte, error) {
	i, ok := a.Lookup(name)
	if !ok {
		return nil, fmt.Errorf("psarc: %q não encontrado", name)
	}
	return a.ReadEntry(i)
}

// ReadEntry descomprime a entrada i (blocos zlib/crus).
func (a *Archive) ReadEntry(i int) ([]byte, error) {
	if i < 0 || i >= len(a.Entries) {
		return nil, fmt.Errorf("psarc: entrada %d fora da faixa", i)
	}
	e := a.Entries[i]
	bs := uint64(a.Header.BlockSize)
	blocks := (e.Size + bs - 1) / bs
	if e.ZIndex > uint32(len(a.zsizes)) || uint64(e.ZIndex)+blocks > uint64(len(a.zsizes)) {
		return nil, fmt.Errorf("psarc: zsizes da entrada %d fora da faixa", i)
	}
	out := make([]byte, 0, e.Size)
	off := e.Offset
	remaining := e.Size
	for b := uint64(0); b < blocks; b++ {
		z := int(a.zsizes[int(e.ZIndex)+int(b)])
		raw := z == 0
		if z == 0 {
			z = int(a.Header.BlockSize)
		}
		buf := make([]byte, z)
		if _, err := a.f.ReadAt(buf, int64(off)); err != nil {
			return nil, fmt.Errorf("psarc: lendo bloco da entrada %d: %w", i, err)
		}
		off += uint64(z)
		want := int(bs)
		if remaining < bs {
			want = int(remaining)
		}
		// O bloco é cru quando o zsize é 0 (bloco cheio) ou igual ao tamanho
		// descomprimido (último bloco parcial). O teste NÃO pode ser pelo
		// primeiro byte: um bloco cru pode começar com 0x78 (header zlib) e
		// o PS4 guarda muitos arquivos pequenos sem comprimir.
		raw = raw || z == want
		if !raw {
			zr, err := zlib.NewReader(bytes.NewReader(buf))
			if err != nil {
				return nil, fmt.Errorf("psarc: zlib da entrada %d: %w", i, err)
			}
			dec, err := io.ReadAll(zr)
			zr.Close()
			if err != nil {
				return nil, fmt.Errorf("psarc: zlib da entrada %d: %w", i, err)
			}
			if len(dec) > want {
				dec = dec[:want]
			}
			out = append(out, dec...)
		} else {
			if len(buf) > want {
				buf = buf[:want]
			}
			out = append(out, buf...)
		}
		remaining -= uint64(want)
	}
	return out, nil
}

// ExtractAll grava as entradas (exceto a tabela de nomes) sob dest. filter
// (case-insensitive) limita pelo nome do arquivo; "" = tudo. Devolve o nº de
// arquivos gravados.
func (a *Archive) ExtractAll(dest, filter string) (int, error) {
	filter = strings.ToLower(filter)
	n := 0
	for i := 1; i < len(a.Entries); i++ {
		e := a.Entries[i]
		name := strings.TrimPrefix(e.Name, "/")
		if name == "" {
			continue
		}
		if filter != "" && !strings.Contains(strings.ToLower(name), filter) {
			continue
		}
		data, err := a.ReadEntry(i)
		if err != nil {
			return n, err
		}
		out := filepath.Join(dest, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return n, err
		}
		if err := os.WriteFile(out, data, 0o644); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// BuildReplace reescreve o PSARC em outPath substituindo as entradas cujos
// nomes estão em replacements (map nome→bytes). Entradas intocadas são
// copiadas verbatim (blocos comprimidos originais); as substituídas são
// recomprimidas em blocos de blockSize. A tabela de nomes (entrada 0) é
// preservada. Devolve o nº de entradas substituídas.
func BuildReplace(pristinePath string, replacements map[string][]byte, outPath string) (int, error) {
	a, err := Open(pristinePath)
	if err != nil {
		return 0, err
	}
	defer a.Close()

	type plan struct {
		orig     bool
		size     uint64
		zsizes   []uint16
		blocks   [][]byte
		origOff  uint64
		origZLen uint64
		offset   uint64
		zidx     uint32
	}
	plans := make([]plan, len(a.Entries))
	replaced := 0
	repl := make(map[int][]byte, len(replacements))
	for name, data := range replacements {
		idx, ok := a.Lookup(name)
		if !ok || idx == 0 {
			return 0, fmt.Errorf("psarc: entrada de substituição %q não existe no PSARC", name)
		}
		repl[idx] = data
	}
	for i, e := range a.Entries {
		p := plan{orig: true, size: e.Size, origOff: e.Offset, origZLen: a.zLen(i)}
		if data, ok := repl[i]; ok {
			blocks, zs, err := compressBlocks(data, int(a.Header.BlockSize))
			if err != nil {
				return 0, fmt.Errorf("psarc: comprimindo %q: %w", e.Name, err)
			}
			p = plan{size: uint64(len(data)), zsizes: zs, blocks: blocks}
			replaced++
		} else {
			bs := uint64(a.Header.BlockSize)
			blocks := (e.Size + bs - 1) / bs
			p.zsizes = a.zsizes[e.ZIndex : e.ZIndex+uint32(blocks)]
		}
		plans[i] = p
	}

	var zcount uint64
	for _, p := range plans {
		zcount += uint64(len(p.zsizes))
	}
	startData := uint64(HeaderSize) + uint64(len(a.Entries))*EntrySize + zcount*2
	off := startData
	var zidx uint32
	for i := range plans {
		plans[i].offset = off
		plans[i].zidx = zidx
		var zlen uint64
		for _, z := range plans[i].zsizes {
			zlen += uint64(z)
			if z == 0 {
				zlen += uint64(a.Header.BlockSize)
			}
		}
		off += zlen
		zidx += uint32(len(plans[i].zsizes))
	}

	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return 0, err
	}
	tmp := outPath + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return 0, err
	}
	ok := false
	defer func() {
		if !ok {
			f.Close()
			os.Remove(tmp)
		}
	}()
	bw := bufio.NewWriterSize(f, 1<<20)

	hdr := make([]byte, HeaderSize)
	copy(hdr[0:4], Magic)
	binary.BigEndian.PutUint16(hdr[4:6], a.Header.VersionMajor)
	binary.BigEndian.PutUint16(hdr[6:8], a.Header.VersionMinor)
	copy(hdr[8:12], "zlib")
	binary.BigEndian.PutUint32(hdr[12:16], uint32(startData))
	binary.BigEndian.PutUint32(hdr[16:20], EntrySize)
	binary.BigEndian.PutUint32(hdr[20:24], uint32(len(a.Entries)))
	binary.BigEndian.PutUint32(hdr[24:28], a.Header.BlockSize)
	binary.BigEndian.PutUint32(hdr[28:32], a.Header.Flags)
	if _, err := bw.Write(hdr); err != nil {
		return 0, err
	}

	toc := make([]byte, len(a.Entries)*EntrySize)
	for i, e := range a.Entries {
		b := toc[i*EntrySize:]
		copy(b[0:16], e.Hash[:])
		binary.BigEndian.PutUint32(b[16:20], plans[i].zidx)
		put40(b[20:25], plans[i].size)
		put40(b[25:30], plans[i].offset)
	}
	if _, err := bw.Write(toc); err != nil {
		return 0, err
	}

	zs := make([]byte, zcount*2)
	k := 0
	for _, p := range plans {
		for _, z := range p.zsizes {
			binary.BigEndian.PutUint16(zs[k*2:k*2+2], z)
			k++
		}
	}
	if _, err := bw.Write(zs); err != nil {
		return 0, err
	}

	for i, p := range plans {
		if p.orig {
			section := io.NewSectionReader(a.f, int64(p.origOff), int64(p.origZLen))
			if _, err := io.Copy(bw, section); err != nil {
				return 0, fmt.Errorf("psarc: copiando %q: %w", a.Entries[i].Name, err)
			}
			continue
		}
		for _, b := range p.blocks {
			if _, err := bw.Write(b); err != nil {
				return 0, err
			}
		}
	}
	if err := bw.Flush(); err != nil {
		return 0, err
	}
	if err := f.Close(); err != nil {
		return 0, err
	}
	if err := os.Rename(tmp, outPath); err != nil {
		return 0, err
	}
	ok = true
	return replaced, nil
}

// zLen devolve o total comprimido da entrada i (soma dos blocos).
func (a *Archive) zLen(i int) uint64 {
	e := a.Entries[i]
	bs := uint64(a.Header.BlockSize)
	blocks := (e.Size + bs - 1) / bs
	var total uint64
	for b := uint64(0); b < blocks; b++ {
		z := a.zsizes[int(e.ZIndex)+int(b)]
		if z == 0 {
			total += bs
			continue
		}
		total += uint64(z)
	}
	return total
}

// compressBlocks comprime data em blocos de blockSize; bloco incompressível
// vira cru (zsize 0 para bloco cheio; zsize=len para o último parcial).
func compressBlocks(data []byte, blockSize int) ([][]byte, []uint16, error) {
	if blockSize <= 0 || blockSize > 65536 {
		return nil, nil, fmt.Errorf("blockSize inválido: %d", blockSize)
	}
	var blocks [][]byte
	var zsizes []uint16
	for off := 0; off < len(data); off += blockSize {
		end := off + blockSize
		if end > len(data) {
			end = len(data)
		}
		chunk := data[off:end]
		var buf bytes.Buffer
		zw, err := zlib.NewWriterLevel(&buf, zlib.BestCompression)
		if err != nil {
			return nil, nil, err
		}
		if _, err := zw.Write(chunk); err != nil {
			return nil, nil, err
		}
		if err := zw.Close(); err != nil {
			return nil, nil, err
		}
		comp := buf.Bytes()
		if len(comp) < len(chunk) && len(comp) <= 65535 {
			blocks = append(blocks, comp)
			zsizes = append(zsizes, uint16(len(comp)))
			continue
		}
		blocks = append(blocks, chunk)
		if len(chunk) == blockSize {
			zsizes = append(zsizes, 0)
		} else {
			zsizes = append(zsizes, uint16(len(chunk)))
		}
	}
	if len(data) == 0 {
		// Entrada vazia: um bloco cru de tamanho 0 não é representável; o
		// FFX não tem entradas vazias. Devolve erro claro.
		return nil, nil, fmt.Errorf("substituição vazia não suportada")
	}
	return blocks, zsizes, nil
}

func normName(s string) string {
	s = strings.ReplaceAll(strings.TrimSpace(s), "\\", "/")
	s = strings.TrimPrefix(s, "/")
	return strings.ToLower(s)
}

func put40(b []byte, v uint64) {
	b[0] = byte(v >> 32)
	binary.BigEndian.PutUint32(b[1:5], uint32(v))
}

// NameHash devolve o MD5 do nome como o PSARC usa (caminho com "/" inicial).
func NameHash(name string) [16]byte {
	if !strings.HasPrefix(name, "/") {
		name = "/" + name
	}
	return md5.Sum([]byte(name))
}

// ModTime devolve o mtime do arquivo PSARC (usado no carimbo dos binários
// do overlay: o conteúdo do archive não muda entre leituras).
func (a *Archive) ModTime() time.Time { return a.modTime }
