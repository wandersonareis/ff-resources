// LISTA CONGELADA — formato binário do codec compartilhado.
//
// Cada plataforma de cada família tem sua lista PRÓPRIA e INDEPENDENTE de
// arquivos esperados em data/<plataforma>, com caminho NATIVO da própria
// plataforma e size+xxh64 dos bytes pristine lidos do container/instalação
// dela (incluindo arquivos fora do container, como soltos LocKit quando
// aplicável). As listas não têm conceito de common: toda repetição existe na
// lista de cada plataforma. O common do /data é derivado em runtime pela
// classificação estrita (SplitCommon: presente em todas as plataformas da
// mesma versão/parte com mesmo caminho lógico + Size + Hash).
//
// O artefato é opaco (magic + versão + count + checksum xxh64 do payload,
// gzip por cima) e embutido via go:embed no pacote da família: em runtime o
// populate depende só da lista embutida e dos containers disponíveis — app
// novo e vazio popula qualquer plataforma sem árvore prévia em disco. A
// política de conteúdo é da auditoria de cada família: só textos úteis podem
// ser acrescentados; a seleção de imagens depende do usuário (FFX/FFX-2 usa
// as imagens de data/steam, as que necessitam de tradução por edição).
//
// Formato (payload antes do gzip):
//
//	magic "FFPL" | u16 versão | u32 count | u64 xxh64(payload)
//	entradas ordenadas por Rel:
//	  uvarint len(Rel) | Rel | uvarint Size | u64 xxh64 do conteúdo (LE)
//
// O magic "FFPL" é histórico do FFX e fica: as listas já commitadas das
// quatro plataformas decodificam igual, sem regeneração.
package populate

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"io"
	"sort"

	xxhash "github.com/bouine-cache/xxhash/v3"
)

// ErrListInvalid marca blob embutido corrompido/adulterado/truncado. Quem
// carrega uma lista deve falhar fechado: nunca montar lista de disco como
// fallback.
var ErrListInvalid = fmt.Errorf("lista embutida inválida")

const (
	listMagic   = "FFPL"
	listVersion = 1
	// listMaxDecompressed caps o payload descomprimido (defesa contra blob
	// adulterado; as listas reais têm ~2 MB descomprimidas).
	listMaxDecompressed = 64 << 20
)

// EncodeList empacota entradas (ordenadas por Rel) no formato sorted
// binário+gzip. Usado pelos geradores de lista das famílias e por testes.
func EncodeList(entries []Entry) ([]byte, error) {
	sorted := append([]Entry(nil), entries...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Rel < sorted[j].Rel })
	for i := 1; i < len(sorted); i++ {
		if sorted[i].Rel == sorted[i-1].Rel {
			return nil, fmt.Errorf("entrada duplicada na lista: %s", sorted[i].Rel)
		}
	}

	var payload bytes.Buffer
	var tmp [binary.MaxVarintLen64]byte
	putUvarint := func(v uint64) {
		n := binary.PutUvarint(tmp[:], v)
		payload.Write(tmp[:n])
	}
	for _, e := range sorted {
		putUvarint(uint64(len(e.Rel)))
		payload.WriteString(e.Rel)
		putUvarint(e.Size)
		var h [8]byte
		binary.LittleEndian.PutUint64(h[:], e.Hash)
		payload.Write(h[:])
	}

	var plain bytes.Buffer
	plain.WriteString(listMagic)
	var hdr [14]byte
	binary.LittleEndian.PutUint16(hdr[0:2], listVersion)
	binary.LittleEndian.PutUint32(hdr[2:6], uint32(len(sorted)))
	binary.LittleEndian.PutUint64(hdr[6:14], xxhash.Sum64(payload.Bytes()))
	plain.Write(hdr[:])
	plain.Write(payload.Bytes())

	var gz bytes.Buffer
	w := gzip.NewWriter(&gz) // header sem nome/mtime: saída determinística
	if _, err := w.Write(plain.Bytes()); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return gz.Bytes(), nil
}

// DecodeList descomprime e valida um blob no formato de EncodeList.
// Qualquer divergência de gzip/magic/versão/count/checksum devolve
// ErrListInvalid embrulhado.
func DecodeList(blob []byte) ([]Entry, error) {
	r, err := gzip.NewReader(bytes.NewReader(blob))
	if err != nil {
		return nil, fmt.Errorf("%w: gzip: %v", ErrListInvalid, err)
	}
	plain, err := io.ReadAll(io.LimitReader(r, listMaxDecompressed+1))
	_ = r.Close()
	if err != nil {
		return nil, fmt.Errorf("%w: descomprimindo: %v", ErrListInvalid, err)
	}
	if len(plain) > listMaxDecompressed {
		return nil, fmt.Errorf("%w: payload grande demais (%d bytes)", ErrListInvalid, len(plain))
	}
	const headerLen = 4 + 2 + 4 + 8
	if len(plain) < headerLen {
		return nil, fmt.Errorf("%w: curto demais (%d bytes)", ErrListInvalid, len(plain))
	}
	if string(plain[:4]) != listMagic {
		return nil, fmt.Errorf("%w: magic %q, esperado %q", ErrListInvalid, plain[:4], listMagic)
	}
	if v := binary.LittleEndian.Uint16(plain[4:6]); v != listVersion {
		return nil, fmt.Errorf("%w: versão %d, esperado %d", ErrListInvalid, v, listVersion)
	}
	count := binary.LittleEndian.Uint32(plain[6:10])
	wantHash := binary.LittleEndian.Uint64(plain[10:18])
	payload := plain[headerLen:]
	if got := xxhash.Sum64(payload); got != wantHash {
		return nil, fmt.Errorf("%w: checksum do payload %016x, esperado %016x", ErrListInvalid, got, wantHash)
	}

	entries := make([]Entry, 0, count)
	rest := payload
	readUvarint := func() (uint64, error) {
		v, n := binary.Uvarint(rest)
		if n <= 0 {
			return 0, fmt.Errorf("uvarint truncado")
		}
		rest = rest[n:]
		return v, nil
	}
	for i := range count {
		pathLen, err := readUvarint()
		if err != nil {
			return nil, fmt.Errorf("%w: entrada %d: %v", ErrListInvalid, i, err)
		}
		if pathLen == 0 || pathLen > uint64(len(rest)) {
			return nil, fmt.Errorf("%w: entrada %d: pathLen %d inválido", ErrListInvalid, i, pathLen)
		}
		rel := string(rest[:pathLen])
		rest = rest[pathLen:]
		size, err := readUvarint()
		if err != nil {
			return nil, fmt.Errorf("%w: entrada %d (%s): %v", ErrListInvalid, i, rel, err)
		}
		if len(rest) < 8 {
			return nil, fmt.Errorf("%w: entrada %d (%s): truncada no hash", ErrListInvalid, i, rel)
		}
		hash := binary.LittleEndian.Uint64(rest[:8])
		rest = rest[8:]
		entries = append(entries, Entry{Rel: rel, Size: size, Hash: hash})
	}
	if len(rest) != 0 {
		return nil, fmt.Errorf("%w: %d bytes sobrando após %d entradas", ErrListInvalid, len(rest), count)
	}
	return entries, nil
}
