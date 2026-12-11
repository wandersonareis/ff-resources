package psarc

// LAYOUT DE DADOS DO PSARC — o que o escritor precisa reproduzir.
//
// O PS3 e o PS4 usam o MESMO formato de container, mas o empacotador do PS4
// alinha as entradas GRANDES: medido em FFX_Data_P1..P13 e FFX-2_Data_P1..P8
// (dump MULTI), toda entrada com mais de um bloco (> blockSize) começa em um
// múltiplo de 8192 bytes; as entradas de um bloco só vêm contíguas. O padding
// é zeros e fica registrado como um slot EXTRA na tabela de zsizes da entrada
// ANTERIOR (o leitor ignora esses slots; o índice dos blocos vem do TOC).
//
// Nada disso é hardcoded no reempacotamento: `DetectLayout` simula os offsets
// da própria fonte e escolhe a regra que os reproduz — arquivo sem padding
// (PS3) cai na regra contígua, e um dump com outro alinhamento é seguido como
// está.

// Layout descreve as regras de posicionamento dos dados de um PSARC.
type Layout struct {
	// AlignMultiBlock é o alinhamento (bytes) aplicado antes de uma entrada
	// com mais de um bloco; 0 = sem padding (layout contíguo).
	AlignMultiBlock int
}

// Contiguous indica que as entradas são escritas uma após a outra.
func (l Layout) Contiguous() bool { return l.AlignMultiBlock <= 0 }

// layoutCandidates são os alinhamentos testados na detecção (do menor para o
// maior: o primeiro que reproduz a fonte é o escolhido).
var layoutCandidates = []int{2048, 4096, 8192, 16384, 32768, 65536}

// entryLayout é o retrato de uma entrada para a simulação: tamanho, número de
// blocos, comprimento comprimido e offset no arquivo.
type entryLayout struct {
	size   uint64
	blocks uint64
	zlen   uint64
	offset uint64
}

// layoutEntries monta o retrato das entradas (lendo só TOC + zsizes).
func layoutEntries(a *Archive) []entryLayout {
	bs := uint64(a.Header.BlockSize)
	out := make([]entryLayout, len(a.Entries))
	for i, e := range a.Entries {
		blocks := uint64(0)
		if bs > 0 {
			blocks = (e.Size + bs - 1) / bs
		}
		var zlen uint64
		for b := uint64(0); b < blocks; b++ {
			z := a.zsizes[int(e.ZIndex)+int(b)]
			if z == 0 {
				zlen += bs
				continue
			}
			zlen += uint64(z)
		}
		out[i] = entryLayout{size: e.Size, blocks: blocks, zlen: zlen, offset: e.Offset}
	}
	return out
}

// DetectLayout descobre o layout da fonte: contíguo (PS3) ou com alinhamento
// antes das entradas multi-bloco (PS4).
func DetectLayout(a *Archive) Layout {
	entries := layoutEntries(a)
	start := uint64(a.Header.StartOfDatas)
	if reproduced(entries, start, 0) {
		return Layout{}
	}
	for _, align := range layoutCandidates {
		if reproduced(entries, start, align) {
			return Layout{AlignMultiBlock: align}
		}
	}
	// Fonte fora das regras conhecidas: escreve contíguo (o leitor usa os
	// offsets do TOC, então o archive continua válido).
	return Layout{}
}

// reproduced simula os offsets com a regra (padding antes de multi-bloco) e
// diz se todos batem com a fonte.
func reproduced(entries []entryLayout, start uint64, align int) bool {
	off := start
	for i, e := range entries {
		if e.offset != off {
			return false
		}
		off += e.zlen
		if align > 0 && i+1 < len(entries) && entries[i+1].blocks > 1 {
			off = alignUp(off, uint64(align))
		}
	}
	return true
}

// alignUp arredonda off para o próximo múltiplo de align.
func alignUp(off, align uint64) uint64 {
	if align <= 1 {
		return off
	}
	rem := off % align
	if rem == 0 {
		return off
	}
	return off + align - rem
}

// paddingAfter devolve o padding que precede a entrada seguinte. Regra do
// PS4: só entradas com mais de um bloco começam alinhadas.
func (l Layout) paddingAfter(cursor uint64, next *entryLayout) uint64 {
	if l.Contiguous() || next == nil || next.blocks <= 1 {
		return 0
	}
	return alignUp(cursor, uint64(l.AlignMultiBlock)) - cursor
}
