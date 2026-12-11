package ddsphyre

// LAYOUT NVN (Nintendo Switch) — o payload do Switch NÃO é GNM: ele usa o
// "block linear" do Tegra (GOBs de 512 bytes hospedando 8×blockHeight
// linhas), e não os tiles 8×8 + Morton do PS4. Aplicar o unswizzle do GNM
// em um arquivo NVN devolve imagem errada (medido contra as gêmeas DX11 do
// PC: só ~90 % dos blocos batem na mesma posição e o conteúdo legível sai
// espalhado).
//
// A regra é a do Tegra K1 TRM (p.1187-1188) — a mesma que o yuzu usa nos
// decoders e que os plugins de Noesis para PhyreEngine trazem em
// inc_switchunswizzling.py:
//
//	GOB_address = (Y / (8*blockHeight)) * 512*blockHeight*gobsWide
//	            + (X*bpb / 64)          * 512*blockHeight
//	            + (Y % (8*blockHeight)) / 8 * 512
//	address     = GOB_address
//	            + ((X*bpb) % 64 / 32) * 256
//	            + (Y % 8 / 2)          * 64
//	            + ((X*bpb) % 32 / 16)  * 32
//	            + (Y % 2)              * 16
//	            + (X*bpb) % 16
//
// X/Y varrem a grade de ELEMENTOS (pixels nos formatos não comprimidos,
// blocos 4×4 nos BCn) PADDEADA: a largura a um múltiplo que feche 64 bytes
// por GOB e a altura a 8*blockHeight. O dump guarda a textura já paddeada
// (97×97 ARGB8 → stream de 112×128×4 = 57.344 B) e só o que está dentro da
// grade real vira dado do DDS.

import "fmt"

// nvnBlockHeight devolve a altura de bloco do GOB para uma grade de
// elementos: min(16, pow2(gh)/8), com piso 1 (texturas de uma linha de
// elementos ainda cabem em um GOB). Foi medida contra as gêmeas DX11 do PC
// (2.142 pares): a fórmula min(max(gh/8,1),16) dos plugins erra os ARGB8
// cuja altura não é potência de 2.
func nvnBlockHeight(gh int) int {
	if gh < 1 {
		gh = 1
	}
	pow := 1
	for pow < gh {
		pow *= 2
	}
	bh := pow / 8
	if bh < 1 {
		bh = 1
	}
	if bh > 16 {
		bh = 16
	}
	return bh
}

// nvnElement devolve (blocoW, blocoH, bytes por elemento) do formato — a
// mesma geometria do GNM: bloco 4×4 nos BCn, pixel nos demais.
func nvnElement(format string) (bw, bh, size int, err error) {
	bw, bh, size, ok := gnmElement(format)
	if !ok {
		return 0, 0, 0, fmt.Errorf("nvn: formato %q sem layout de elemento conhecido", format)
	}
	return bw, bh, size, nil
}

// nvnElementGrid devolve a grade de elementos (largura, altura) de um nível.
func nvnElementGrid(width, height uint32, bw, bh int) (gw, gh int) {
	gw = int((width + uint32(bw) - 1) / uint32(bw))
	gh = int((height + uint32(bh) - 1) / uint32(bh))
	return gw, gh
}

// nvnGobsWide é a largura da grade em GOBs de 64 bytes (arredondada para
// CIMA): a última coluna de elementos pode ser parcial — 97 elementos de
// 4 B dão 388 bytes, que são 7 GOBs, e a grade paddeada fica com 112
// elementos.
func nvnGobsWide(gw, bpb int) int {
	if gw <= 0 || bpb <= 0 {
		return 1
	}
	return (gw*bpb + 63) / 64
}

// nvnPaddedWidth devolve a largura paddeada da grade, em elementos: os GOBs
// inteiros de 64 bytes (16 elementos em ARGB8, 4 em BC1, 1 em BC2/3/5).
func nvnPaddedWidth(gw, bpb int) int {
	return nvnGobsWide(gw, bpb) * 64 / bpb
}

// nvnGobRows é a altura de uma "linha de GOBs", em linhas de elementos.
func nvnGobRows(blockHeight int) int {
	if blockHeight < 1 {
		blockHeight = 1
	}
	return 8 * blockHeight
}

// nvnPaddedHeight arredonda a altura até um múltiplo de 8*blockHeight.
func nvnPaddedHeight(gh, blockHeight int) int {
	rows := nvnGobRows(blockHeight)
	if rows < 1 {
		rows = 1
	}
	return (gh + rows - 1) / rows * rows
}

// nvnStreamLevelSize é o tamanho, no stream, de UM nível já paddeado.
func nvnStreamLevelSize(width, height uint32, format string) (gw, gh, size int, err error) {
	bw, bh, sz, err := nvnElement(format)
	if err != nil {
		return 0, 0, 0, err
	}
	gw, gh = nvnElementGrid(width, height, bw, bh)
	return gw, gh, sz, nil
}

// nvnLevelSize devolve (grade, bytes por elemento) do nível w×h texels.
func nvnLevelSize(width, height uint32, format string) (gw, gh, sz int, err error) {
	return nvnStreamLevelSize(width, height, format)
}

// nvnLinearChainSize soma os níveis na forma LINEAR de DDS (o que o
// ExtractToDDS devolve).
func nvnLinearChainSize(width, height uint32, mips uint32, format string) (int, error) {
	bw, bh, sz, err := nvnElement(format)
	if err != nil {
		return 0, err
	}
	total := 0
	w, h := width, height
	for level := uint32(0); level <= mips; level++ {
		gw, gh := nvnElementGrid(w, h, bw, bh)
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

// nvnAddress devolve o offset do elemento (X,Y) no stream do GOB — a
// tradução direta da fórmula do Tegra TRM.
func nvnAddress(X, Y, bpb, blockHeight, gobsWide int) int {
	gob := (Y/(8*blockHeight))*512*blockHeight*gobsWide +
		(X*bpb/64)*512*blockHeight +
		(Y%(8*blockHeight)/8)*512
	Xb := X * bpb
	return gob + ((Xb%64)/32)*256 + ((Y%8)/2)*64 + ((Xb%32)/16)*32 + (Y%2)*16 + (Xb % 16)
}

// nvnUnswizzle devolve o payload na ordem linear de DDS: cada nível é
// desembaralhado da sua própria grade paddeada e concatenado sem padding
// (que é o que o header DDS espera).
func nvnUnswizzle(payload []byte, width, height, mips uint32, format string) ([]byte, error) {
	want, err := nvnLinearChainSize(width, height, mips, format)
	if err != nil {
		return nil, err
	}
	if _, _, _, err := nvnElement(format); err != nil {
		return nil, err
	}
	out := make([]byte, 0, want)
	w, h := width, height
	off := 0
	for level := uint32(0); level <= mips; level++ {
		gw, gh, sz, err := nvnLevelSize(w, h, format)
		if err != nil {
			return nil, err
		}
		blockHeight := nvnBlockHeight(gh)
		wp := nvnPaddedWidth(gw, sz)
		hp := nvnPaddedHeight(gh, blockHeight)
		gobsWide := nvnGobsWide(wp, sz)
		levelStream := wp * hp * sz
		if off+levelStream > len(payload) {
			return nil, fmt.Errorf(
				"nvn: nível %d de %s %dx%d precisa de %d bytes em %d (payload de %d)",
				level, format, w, h, levelStream, off, len(payload))
		}
		levelBuf := make([]byte, gw*gh*sz)
		stream := 0
		for Y := 0; Y < hp; Y++ {
			for X := 0; X < wp; X++ {
				if X < gw && Y < gh {
					src := off + nvnAddress(X, Y, sz, blockHeight, gobsWide)
					if src+sz > len(payload) {
						return nil, fmt.Errorf("nvn: elemento (%d,%d) fora do payload", X, Y)
					}
					linear := Y*gw + X
					copy(levelBuf[linear*sz:linear*sz+sz], payload[src:src+sz])
				}
				stream++
			}
		}
		out = append(out, levelBuf...)
		off += levelStream
		if w > 1 {
			w >>= 1
		}
		if h > 1 {
			h >>= 1
		}
	}
	return out, nil
}

// nvnSwizzle é a inversa de nvnUnswizzle: reempacota um DDS linear no
// layout do Tegra. O padding entre níveis é preservado (zerado), então o
// resultado tem o tamanho do stream do container.
func nvnSwizzle(payload []byte, width, height, mips uint32, format string) ([]byte, error) {
	bw, bh, sz, err := nvnElement(format)
	if err != nil {
		return nil, err
	}
	linear, err := nvnLinearChainSize(width, height, mips, format)
	if err != nil {
		return nil, err
	}
	if len(payload) != linear {
		return nil, fmt.Errorf("nvn: payload DDS de %d bytes, esperado %d para %s %dx%d",
			len(payload), linear, format, width, height)
	}
	total := 0
	w, h := width, height
	for level := uint32(0); level <= mips; level++ {
		gw, gh := nvnElementGrid(w, h, bw, bh)
		blockHeight := nvnBlockHeight(gh)
		wp := nvnPaddedWidth(gw, sz)
		hp := nvnPaddedHeight(gh, blockHeight)
		total += wp * hp * sz
		if w > 1 {
			w >>= 1
		}
		if h > 1 {
			h >>= 1
		}
	}
	out := make([]byte, total)
	w, h = width, height
	offIn, offOut := 0, 0
	for level := uint32(0); level <= mips; level++ {
		gw, gh := nvnElementGrid(w, h, bw, bh)
		blockHeight := nvnBlockHeight(gh)
		wp := nvnPaddedWidth(gw, sz)
		hp := nvnPaddedHeight(gh, blockHeight)
		gobsWide := nvnGobsWide(wp, sz)
		for Y := 0; Y < gh; Y++ {
			for X := 0; X < gw; X++ {
				src := nvnAddress(X, Y, sz, blockHeight, gobsWide)
				copy(out[offOut+src:offOut+src+sz], payload[offIn+(Y*gw+X)*sz:offIn+(Y*gw+X+1)*sz])
			}
		}
		offIn += gw * gh * sz
		offOut += wp * hp * sz
		if w > 1 {
			w >>= 1
		}
		if h > 1 {
			h >>= 1
		}
	}
	return out, nil
}

// nvnStreamSize devolve o tamanho do stream paddeado de todos os níveis.
func nvnStreamSize(width, height uint32, mips uint32, format string) (int, error) {
	bw, bh, sz, err := nvnElement(format)
	if err != nil {
		return 0, err
	}
	total := 0
	w, h := width, height
	for level := uint32(0); level <= mips; level++ {
		gw, gh := nvnElementGrid(w, h, bw, bh)
		blockHeight := nvnBlockHeight(gh)
		total += nvnPaddedWidth(gw, sz) * nvnPaddedHeight(gh, blockHeight) * sz
		if w > 1 {
			w >>= 1
		}
		if h > 1 {
			h >>= 1
		}
	}
	return total, nil
}
