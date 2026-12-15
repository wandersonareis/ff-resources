package ddsphyre

// LAYOUT GNM (PS4) — o payload do PS4 não está em ordem linear de DDS: ele é
// dividido em tiles de 8×8 ELEMENTOS (um bloco DXT de 4×4 pixels ou um pixel
// nos formatos não comprimidos), os tiles em ordem row-major e os elementos
// de cada tile em Morton (Z-order).
//
// A regra foi derivada comparando as texturas GNM do dump do PS4 com as
// gêmeas DX11 do projeto (mesmos pixels, outra ordem): shadow/battle/meswin
// DXT5 e icon/worldmap ARGB8 batem ~99–100% dos elementos únicos depois do
// unswizzle. Como o PS3 (GCM) usa a mesma codificação de bloco do PS4, a
// extração para DDS é uma permutação — não há recompressão.

import "fmt"

// gnmTile é o lado do tile em elementos (8×8).
const gnmTile = 8

// mortonBitsPerAxis são os bits por eixo do índice Z-order do tile 8×8:
// 2^3 = 8 elementos por lado, 3 bits por eixo (6 bits no total do índice).
const mortonBitsPerAxis = 3

// gnmElement descreve o elemento endereçável do formato: dimensões em texels
// que ele cobre e tamanho em bytes.
func gnmElement(format string) (blockW, blockH, size int, ok bool) {
	switch format {
	case FormatDXT1:
		return 4, 4, 8, true // BC1: 8 bytes por bloco 4×4
	case FormatDXT3, FormatDXT5, FormatBC5:
		return 4, 4, 16, true // BC2/BC3/BC5: 16 bytes por bloco 4×4
	case FormatARGB8:
		return 1, 1, 4, true
	case FormatA8, FormatL8:
		return 1, 1, 1, true
	default:
		return 0, 0, 0, false
	}
}

// morton2D devolve (x,y) do índice Z-order para a grade 8×8 (6 bits).
func morton2D(idx int) (x, y int) {
	for b := range mortonBitsPerAxis {
		x |= ((idx >> (2 * b)) & 1) << b
		y |= ((idx >> (2*b + 1)) & 1) << b
	}
	return x, y
}

// gnmLevelSize devolve o tamanho em bytes de um nível (w×h texels) e as
// dimensões da grade de elementos.
func gnmLevelSize(width, height uint32, format string) (gw, gh, elemSize int, err error) {
	bw, bh, size, ok := gnmElement(format)
	if !ok {
		return 0, 0, 0, fmt.Errorf("gnm: formato %q sem layout de elemento conhecido", format)
	}
	gw = int((width + uint32(bw) - 1) / uint32(bw))
	gh = int((height + uint32(bh) - 1) / uint32(bh))
	return gw, gh, size, nil
}

// gnmChainSize valida/soma a cadeia de níveis. mips é a contagem EXTRA (a
// convenção do DX11/parse): 0 = só o nível base.
func gnmChainSize(width, height uint32, mips uint32, format string) (int, error) {
	total := 0
	w, h := width, height
	for level := uint32(0); level <= mips; level++ {
		gw, gh, sz, err := gnmLevelSize(w, h, format)
		if err != nil {
			return 0, err
		}
		total += gw * gh * sz
		if w > 1 {
			w >>= 1
		}
		if h > 1 {
			h >>= 1
		}
	}
	return total, nil
}

// forEachGnmElement percorre a ordem do payload GNM de um nível, chamando fn
// com (índice linear no nível, offset do elemento no stream). Tiles
// row-major; dentro do tile, Morton sobre a grade 8×8 com os elementos fora
// da borda pulados (tiles parciais são compactados, sem padding).
func forEachGnmElement(gw, gh int, fn func(linear, stream int)) {
	tilesX := (gw + gnmTile - 1) / gnmTile
	tilesY := (gh + gnmTile - 1) / gnmTile
	stream := 0
	for ty := range tilesY {
		for tx := range tilesX {
			tw := min(gnmTile, gw-tx*gnmTile)
			th := min(gnmTile, gh-ty*gnmTile)
			for m := range gnmTile * gnmTile {
				x, y := morton2D(m)
				if x >= tw || y >= th {
					continue
				}
				linear := (ty*gnmTile+y)*gw + (tx*gnmTile + x)
				fn(linear, stream)
				stream++
			}
		}
	}
}

// gnmUnswizzle devolve o payload na ordem linear de DDS.
func gnmUnswizzle(payload []byte, width, height, mips uint32, format string) ([]byte, error) {
	want, err := gnmChainSize(width, height, mips, format)
	if err != nil {
		return nil, err
	}
	if len(payload) < want {
		return nil, fmt.Errorf("gnm: payload de %d bytes, esperado %d para %s %dx%d (mips=%d)",
			len(payload), want, format, width, height, mips)
	}
	out := make([]byte, 0, want)
	w, h := width, height
	off := 0
	for level := uint32(0); level <= mips; level++ {
		gw, gh, sz, _ := gnmLevelSize(w, h, format)
		levelBuf := make([]byte, gw*gh*sz)
		forEachGnmElement(gw, gh, func(linear, stream int) {
			src := off + stream*sz
			copy(levelBuf[linear*sz:linear*sz+sz], payload[src:src+sz])
		})
		out = append(out, levelBuf...)
		off += gw * gh * sz
		if w > 1 {
			w >>= 1
		}
		if h > 1 {
			h >>= 1
		}
	}
	return out, nil
}

// gnmSwizzle é a inversa de gnmUnswizzle (reempacota um DDS linear no layout
// do PS4).
func gnmSwizzle(payload []byte, width, height, mips uint32, format string) ([]byte, error) {
	want, err := gnmChainSize(width, height, mips, format)
	if err != nil {
		return nil, err
	}
	if len(payload) != want {
		return nil, fmt.Errorf("gnm: payload DDS de %d bytes, esperado %d para %s %dx%d (mips=%d)",
			len(payload), want, format, width, height, mips)
	}
	out := make([]byte, 0, want)
	w, h := width, height
	off := 0
	for level := uint32(0); level <= mips; level++ {
		gw, gh, sz, _ := gnmLevelSize(w, h, format)
		levelBuf := make([]byte, gw*gh*sz)
		forEachGnmElement(gw, gh, func(linear, stream int) {
			dst := stream * sz
			copy(levelBuf[dst:dst+sz], payload[off+linear*sz:off+linear*sz+sz])
		})
		out = append(out, levelBuf...)
		off += gw * gh * sz
		if w > 1 {
			w >>= 1
		}
		if h > 1 {
			h >>= 1
		}
	}
	return out, nil
}
