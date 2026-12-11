package psarc

// REEMPACOTAMENTO — escreve um PSARC novo reaproveitando o que não mudou.
//
// A regra do projeto: entrada intocada é copiada VERBATIM (os blocos
// comprimidos originais, sem descomprimir nem recomprimir); só as entradas
// substituídas são recomprimidas. O arquivo inteiro é gravado (não existe
// append no PSARC), mas o custo de CPU fica restrito ao que foi editado.
//
// O posicionamento segue o layout da FONTE (ver layout.go): o PS4 alinha em
// 8 KiB as entradas com mais de um bloco e registra o padding como um slot
// extra na tabela de zsizes. Sem substituições, a saída é byte-a-byte igual
// à fonte — é o invariante que valida o escritor.

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// BuildOptions controla o reempacotamento.
type BuildOptions struct {
	// Verify confere a saída depois de gravar: TOC, tamanhos, alinhamento,
	// padding zerado e o conteúdo das entradas substituídas (não relê o
	// payload das intocadas).
	Verify bool
	// VerifyDeep compara também os blocos das entradas intocadas com a
	// fonte — lê os dois arquivos inteiros.
	VerifyDeep bool
	// OnWrite (opcional) recebe quantos bytes foram aceitos pela saída a
	// cada bloco gravado. É o canal de progresso por VOLUME: o total sai do
	// planejamento e o caminho não conhece batch/Wails.
	OnWrite func(n int64)
}

// countingWriter repassa as escritas e conta os bytes aceitos. O callback é
// chamado com o que o writer de baixo realmente aceitou (nunca com b).
type countingWriter struct {
	w  io.Writer
	on func(int64)
	n  int64
}

func (c *countingWriter) Write(b []byte) (int, error) {
	n, err := c.w.Write(b)
	if n > 0 {
		c.n += int64(n)
		if c.on != nil {
			c.on(int64(n))
		}
	}
	return n, err
}

// BuildResult resume o reempacotamento de um archive.
type BuildResult struct {
	Path         string
	Entries      int
	Replaced     int
	Layout       Layout
	PaddingBytes int64
	BytesWritten int64
}

// buildEntry é o plano de UMA entrada.
type buildEntry struct {
	name string
	// orig = entrada intocada: os blocos são copiados da fonte.
	orig     bool
	origOff  uint64
	origZLen uint64
	// size é o tamanho descomprimido da entrada no arquivo novo.
	size uint64
	// payload são os slots de dados (um por bloco) na tabela de zsizes.
	payload []uint16
	// blocks são os bytes recomprimidos (só substituições; nil em intocadas).
	blocks [][]byte
	// data é o conteúdo descomprimido da substituição (verificação).
	data []byte
	// extraZero preserva o slot de 0 de uma entrada de tamanho 0.
	extraZero bool
	// padSlot indica que esta entrada ocupa um slot de padding (o padding
	// vem ANTES da próxima entrada, mas o slot pertence a esta).
	padSlot bool
	// pad é o padding efetivo antes da próxima entrada (pode ser 0 mesmo com
	// padSlot, quando o cursor já está alinhado).
	pad    uint64
	offset uint64
	zidx   uint32
}

// blocksFor devolve o número de blocos de dados de uma entrada de size bytes.
func blocksFor(size uint64, blockSize uint32) uint64 {
	if blockSize == 0 {
		return 0
	}
	return (size + uint64(blockSize) - 1) / uint64(blockSize)
}

// payloadLen soma os bytes de dados dos slots (0 = bloco cru cheio).
func payloadLen(zsizes []uint16, blockSize uint32) uint64 {
	var total uint64
	for _, z := range zsizes {
		if z == 0 {
			total += uint64(blockSize)
			continue
		}
		total += uint64(z)
	}
	return total
}

// entrySlots devolve quantos slots a entrada i ocupa na tabela de zsizes da
// fonte (blocos de dados + eventual slot de padding/entrada vazia).
func (a *Archive) entrySlots(i int) int {
	if i < 0 || i >= len(a.Entries) {
		return 0
	}
	z := int(a.Entries[i].ZIndex)
	if i+1 < len(a.Entries) {
		next := int(a.Entries[i+1].ZIndex)
		if next >= z {
			return next - z
		}
		return 0
	}
	if z > len(a.zsizes) {
		return 0
	}
	return len(a.zsizes) - z
}

// BuildReplace reescreve o PSARC em outPath substituindo as entradas cujos
// nomes estão em replacements (map nome→bytes) e devolve o nº substituído.
//
// Wrapper de BuildReplaceWithOptions para os chamadores que só querem a
// contagem (CLI do PS3).
func BuildReplace(pristinePath string, replacements map[string][]byte, outPath string) (int, error) {
	res, err := BuildReplaceWithOptions(pristinePath, replacements, outPath, BuildOptions{})
	return res.Replaced, err
}

// BuildReplaceWithOptions é BuildReplace com opções e estatísticas.
func BuildReplaceWithOptions(pristinePath string, replacements map[string][]byte, outPath string, opts BuildOptions) (BuildResult, error) {
	a, err := Open(pristinePath)
	if err != nil {
		return BuildResult{}, err
	}
	defer a.Close()
	return BuildArchive(a, replacements, outPath, opts)
}

// buildReplacementIndex resolve os nomes (sem caixa) para o índice local e
// recusa alvos inválidos.
func buildReplacementIndex(a *Archive, replacements map[string][]byte) (map[int][]byte, error) {
	out := make(map[int][]byte, len(replacements))
	for name, data := range replacements {
		idx, ok := a.Lookup(name)
		if !ok || idx == 0 {
			return nil, fmt.Errorf("psarc: entrada de substituição %q não existe no PSARC", name)
		}
		out[idx] = data
	}
	return out, nil
}

// BuildArchive reempacota um Archive já aberto (o Set usa esta forma para
// gravar uma parte sem reabri-la).
func BuildArchive(a *Archive, replacements map[string][]byte, outPath string, opts BuildOptions) (BuildResult, error) {
	repl, err := buildReplacementIndex(a, replacements)
	if err != nil {
		return BuildResult{}, err
	}
	return buildArchive(a, repl, outPath, opts)
}

// buildArchive é o núcleo do reempacotamento (substituições por índice).
func buildArchive(a *Archive, repl map[int][]byte, outPath string, opts BuildOptions) (BuildResult, error) {
	bs := a.Header.BlockSize
	layout := DetectLayout(a)
	plans := make([]buildEntry, len(a.Entries))
	replaced := 0

	for i, e := range a.Entries {
		if data, ok := repl[i]; ok {
			blocks, zsizes, err := compressBlocks(data, int(bs))
			if err != nil {
				return BuildResult{}, fmt.Errorf("psarc: comprimindo %q: %w", e.Name, err)
			}
			plans[i] = buildEntry{name: e.Name, size: uint64(len(data)), payload: zsizes, blocks: blocks, data: data}
			replaced++
			continue
		}

		blocks := blocksFor(e.Size, bs)
		p := buildEntry{name: e.Name, orig: true, origOff: e.Offset, origZLen: a.zLen(i), size: e.Size}
		if blocks > 0 {
			p.payload = append([]uint16(nil), a.zsizes[e.ZIndex:e.ZIndex+uint32(blocks)]...)
		}
		// Slot extra da fonte: o padding pertence à entrada anterior. Um
		// slot de valor 0 em entrada de tamanho 0 é preservado como slot
		// vazio (o slot de padding é decidido pela regra do layout).
		if blocks == 0 && a.entrySlots(i) > 0 {
			p.extraZero = true
		}
		plans[i] = p
	}

	// O slot de padding existe SEMPRE que a próxima entrada é multi-bloco
	// (mesmo com padding 0): é assim na fonte e mantém o número de slots
	// independente do alinhamento calculado (sem circularidade no startData).
	for i := range plans {
		if i+1 >= len(plans) || layout.Contiguous() {
			plans[i].padSlot = false
			continue
		}
		plans[i].padSlot = blocksFor(plans[i+1].size, bs) > 1
	}

	var zcount uint64
	for _, p := range plans {
		zcount += uint64(len(p.payload))
		if p.extraZero {
			zcount++
		}
		if p.padSlot {
			zcount++
		}
	}
	startData := uint64(HeaderSize) + uint64(len(a.Entries))*EntrySize + zcount*2
	if startData > 0xFFFFFFFF {
		return BuildResult{}, fmt.Errorf("psarc: tabela de zsizes grande demais (%d bytes)", startData)
	}

	cursor := startData
	var zidx uint32
	var padding int64
	for i := range plans {
		plans[i].offset = cursor
		plans[i].zidx = zidx
		cursor += payloadLen(plans[i].payload, bs)
		zidx += uint32(len(plans[i].payload))
		if plans[i].extraZero {
			zidx++
		}
		if plans[i].padSlot {
			zidx++
			if !layout.Contiguous() && i+1 < len(plans) {
				plans[i].pad = alignUp(cursor, uint64(layout.AlignMultiBlock)) - cursor
				cursor += plans[i].pad
				padding += int64(plans[i].pad)
			}
		}
	}
	if uint64(zidx) != zcount {
		return BuildResult{}, fmt.Errorf("psarc: tabela de zsizes inconsistente (%d slots, esperado %d)", zidx, zcount)
	}

	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return BuildResult{}, err
	}
	tmp := outPath + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return BuildResult{}, err
	}
	ok := false
	defer func() {
		if !ok {
			f.Close()
			os.Remove(tmp)
		}
	}()
	bw := bufio.NewWriterSize(f, 1<<20)
	// O progresso conta os bytes LÓGICOS (entrada do buffer), não o flush:
	// o volume anda de forma suave e o stat final é a verdade.
	out := &countingWriter{w: bw, on: opts.OnWrite}

	hdr := make([]byte, HeaderSize)
	copy(hdr[0:4], Magic)
	binary.BigEndian.PutUint16(hdr[4:6], a.Header.VersionMajor)
	binary.BigEndian.PutUint16(hdr[6:8], a.Header.VersionMinor)
	copy(hdr[8:12], "zlib")
	binary.BigEndian.PutUint32(hdr[12:16], uint32(startData))
	binary.BigEndian.PutUint32(hdr[16:20], EntrySize)
	binary.BigEndian.PutUint32(hdr[20:24], uint32(len(a.Entries)))
	binary.BigEndian.PutUint32(hdr[24:28], bs)
	binary.BigEndian.PutUint32(hdr[28:32], a.Header.Flags)
	if _, err := out.Write(hdr); err != nil {
		return BuildResult{}, err
	}

	toc := make([]byte, len(a.Entries)*EntrySize)
	for i, e := range a.Entries {
		b := toc[i*EntrySize:]
		copy(b[0:16], e.Hash[:])
		binary.BigEndian.PutUint32(b[16:20], plans[i].zidx)
		put40(b[20:25], plans[i].size)
		put40(b[25:30], plans[i].offset)
	}
	if _, err := out.Write(toc); err != nil {
		return BuildResult{}, err
	}

	zs := make([]byte, zcount*2)
	k := 0
	putSlot := func(z uint16) {
		binary.BigEndian.PutUint16(zs[k*2:k*2+2], z)
		k++
	}
	for _, p := range plans {
		for _, z := range p.payload {
			putSlot(z)
		}
		if p.extraZero {
			putSlot(0)
		}
		if p.padSlot {
			putSlot(padSlotValue(p.pad))
		}
	}
	if _, err := out.Write(zs); err != nil {
		return BuildResult{}, err
	}

	padZeros := make([]byte, 64<<10)
	for i, p := range plans {
		if p.orig {
			section := io.NewSectionReader(a.f, int64(p.origOff), int64(p.origZLen))
			if _, err := io.Copy(out, section); err != nil {
				return BuildResult{}, fmt.Errorf("psarc: copiando %q: %w", a.Entries[i].Name, err)
			}
		} else {
			for _, b := range p.blocks {
				if _, err := out.Write(b); err != nil {
					return BuildResult{}, err
				}
			}
		}
		if err := writeZeros(out, p.pad, padZeros); err != nil {
			return BuildResult{}, err
		}
	}
	if err := bw.Flush(); err != nil {
		return BuildResult{}, err
	}
	if err := f.Close(); err != nil {
		return BuildResult{}, err
	}
	if err := os.Rename(tmp, outPath); err != nil {
		return BuildResult{}, err
	}
	ok = true

	res := BuildResult{
		Path:         outPath,
		Entries:      len(a.Entries),
		Replaced:     replaced,
		Layout:       layout,
		PaddingBytes: padding,
	}
	if st, err := os.Stat(outPath); err == nil {
		res.BytesWritten = st.Size()
	}
	if opts.Verify || opts.VerifyDeep {
		if err := verifyBuild(a, plans, outPath, layout, opts.VerifyDeep); err != nil {
			return BuildResult{}, fmt.Errorf("psarc: verificação de %s: %w", filepath.Base(outPath), err)
		}
	}
	return res, nil
}

// padSlotValue converte o padding para o slot de zsize (uint16 cobre todos os
// alinhamentos medidos).
func padSlotValue(pad uint64) uint16 {
	if pad > 0xFFFF {
		return 0xFFFF
	}
	return uint16(pad)
}

// writeZeros grava n bytes zero usando o buffer reaproveitado.
func writeZeros(w io.Writer, n uint64, buf []byte) error {
	for n > 0 {
		chunk := uint64(len(buf))
		if n < chunk {
			chunk = n
		}
		if _, err := w.Write(buf[:chunk]); err != nil {
			return err
		}
		n -= chunk
	}
	return nil
}

// verifyBuild confere a saída: mesma TOC (nomes/tamanhos/offsets), alinhamento
// das entradas multi-bloco, padding zerado e conteúdo das substituições. Com
// deep=true compara também os blocos das entradas intocadas com a fonte.
func verifyBuild(src *Archive, plans []buildEntry, outPath string, layout Layout, deep bool) error {
	out, err := Open(outPath)
	if err != nil {
		return err
	}
	defer out.Close()
	if len(out.Entries) != len(plans) {
		return fmt.Errorf("%d entradas na saída (esperado %d)", len(out.Entries), len(plans))
	}
	bs := src.Header.BlockSize
	align := uint64(layout.AlignMultiBlock)
	for i, p := range plans {
		oe := out.Entries[i]
		if oe.Size != p.size {
			return fmt.Errorf("entrada %d (%s): tamanho %d (esperado %d)", i, p.name, oe.Size, p.size)
		}
		if normName(oe.Name) != normName(p.name) {
			return fmt.Errorf("entrada %d: nome %q (esperado %q)", i, oe.Name, p.name)
		}
		if oe.Offset != p.offset {
			return fmt.Errorf("entrada %d (%s): offset %d (esperado %d)", i, p.name, oe.Offset, p.offset)
		}
		if align > 0 && i > 0 && blocksFor(p.size, bs) > 1 && oe.Offset%align != 0 {
			return fmt.Errorf("entrada %d (%s): offset %d não alinhado em %d", i, p.name, oe.Offset, align)
		}
		if p.pad > 0 {
			padStart := int64(p.offset + payloadLen(p.payload, bs))
			buf := make([]byte, p.pad)
			if _, err := out.f.ReadAt(buf, padStart); err != nil {
				return fmt.Errorf("entrada %d (%s): lendo padding: %w", i, p.name, err)
			}
			for _, b := range buf {
				if b != 0 {
					return fmt.Errorf("entrada %d (%s): padding não zerado em %d", i, p.name, padStart)
				}
			}
		}
		if !p.orig {
			got, err := out.ReadEntry(i)
			if err != nil {
				return fmt.Errorf("entrada %d (%s): relendo: %w", i, p.name, err)
			}
			if !bytes.Equal(got, p.data) {
				return fmt.Errorf("entrada %d (%s): conteúdo relido difere do gravado (%d bytes relidos, %d escritos)",
					i, p.name, len(got), len(p.data))
			}
		}
		if !deep || !p.orig || p.origZLen == 0 {
			continue
		}
		if err := compareRegions(src.f, int64(p.origOff), out.f, int64(oe.Offset), int64(p.origZLen)); err != nil {
			return fmt.Errorf("entrada %d (%s): blocos intocados diferem: %w", i, p.name, err)
		}
	}
	return nil
}

// compareRegions compara n bytes de duas regiões (streaming).
func compareRegions(af *os.File, aoff int64, bf *os.File, boff int64, n int64) error {
	const chunk = 1 << 20
	ba := make([]byte, chunk)
	bb := make([]byte, chunk)
	for n > 0 {
		size := int64(chunk)
		if n < size {
			size = n
		}
		if _, err := af.ReadAt(ba[:size], aoff); err != nil {
			return err
		}
		if _, err := bf.ReadAt(bb[:size], boff); err != nil {
			return err
		}
		for i := int64(0); i < size; i++ {
			if ba[i] != bb[i] {
				return fmt.Errorf("byte %d difere", i)
			}
		}
		aoff += size
		boff += size
		n -= size
	}
	return nil
}
