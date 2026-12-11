package imgbcore

// Tiling do Xenos (Xbox 360), usado pelas texturas do FFXIII na plataforma
// x360.
//
// O guest (o jogo) grava as texturas do X360 num layout "tiled": os dados
// ficam agrupados em MACRO tiles de 32x32 unidades e, dentro de cada macro
// tile, a ordem é uma permutação de 8x8 (micro tiles) que espalha os acessos
// entre os bancos de memória da GPU. O resultado é que um export direto sai
// embaralhado — cada bloco está no macro tile certo, mas a ordem interna está
// permutada.
//
// Porte do algoritmo público de endereçamento XGAddress2DTiled, na formulação
// usada pelo plugin inc_xbox360_untile.py (leeao/Noesis-Plugins, que credita
// Banz99 e o editor GTA XTD) — equivalente à implementação em C do Xenia
// (src/xenia/gpu/texture_util.cc, GetTiledOffset2D, licença BSD). As duas
// formulações concordam; a daqui trabalha sobre o OFFSET linear, que é o que
// o laço de conversão precisa.

// x360TilingUnit descreve a unidade endereçável do tiling para um formato.
//
// Formatos de bloco (DXT) usam o bloco 4x4 como unidade; formatos sem
// compressão usam o TEXEL (4 bytes). É a mesma decisão do Xenia, que passa
// bpb_log2 = log2(bytes por bloco) e coordenadas em blocos.
type x360TilingUnit struct {
	bytesPerUnit int
	unitsWidth   int
	unitsHeight  int
}

// x360TilingUnitFor monta a unidade de tiling para um GTEX com as dimensões
// dadas (as do mip, não as da textura inteira). ok=false quando o formato não
// tem tiling conhecido — nesse caso os dados são devolvidos intactos, que é o
// comportamento seguro (não corromper o que não se entende).
func x360TilingUnitFor(gtex *GTEX, width, height int) (u x360TilingUnit, ok bool) {
	switch gtex.Format {
	case GTEXFormatDXT1:
		return x360TilingUnit{bytesPerUnit: 8, unitsWidth: (width + 3) / 4, unitsHeight: (height + 3) / 4}, true
	case GTEXFormatDXT3, GTEXFormatDXT5:
		return x360TilingUnit{bytesPerUnit: 16, unitsWidth: (width + 3) / 4, unitsHeight: (height + 3) / 4}, true
	case GTEXFormatRGB, GTEXFormatRGBA:
		// Sem compressão: a unidade é o texel de 4 bytes.
		return x360TilingUnit{bytesPerUnit: 4, unitsWidth: width, unitsHeight: height}, true
	}
	return x360TilingUnit{}, false
}

// log2Floor devolve o log2 inteiro de um tamanho de unidade (potência de 2).
func log2Floor(v int) uint {
	if v <= 1 {
		return 0
	}
	n := uint(0)
	for v > 1 {
		v >>= 1
		n++
	}
	return n
}

// xgAddress2DTiledX/Y devolvem as coordenadas lineares (x, y) da unidade que
// está no OFFSET linear informado, dentro de uma linha de Width unidades.
//
// LogBpp é o log2 do tamanho da unidade: 3 para DXT1 (8 bytes), 4 para DXT5
// (16 bytes) e 2 para texel de 4 bytes. A fórmula reproduz o bit-twiddling do
// XGAddress2DTiled original.
func xgAddress2DTiledX(offset, width, texelPitch int64) int64 {
	alignedWidth := (width + 31) &^ 31
	logBpp := (texelPitch >> 2) + ((texelPitch >> 1) >> (texelPitch >> 2))

	offsetB := offset << logBpp
	offsetT := ((offsetB &^ 4095) >> 3) + ((offsetB & 1792) >> 2) + (offsetB & 63)
	offsetM := offsetT >> (7 + logBpp)

	macroX := (offsetM % (alignedWidth >> 5)) << 2
	tile := (((offsetT >> (5 + logBpp)) & 2) + (offsetB >> 6)) & 3
	macro := (macroX + tile) << 3
	micro := ((((offsetT >> 1) &^ 15) + (offsetT & 15)) & ((texelPitch << 3) - 1)) >> logBpp

	return macro + micro
}

func xgAddress2DTiledY(offset, width, texelPitch int64) int64 {
	alignedWidth := (width + 31) &^ 31
	logBpp := (texelPitch >> 2) + ((texelPitch >> 1) >> (texelPitch >> 2))

	offsetB := offset << logBpp
	offsetT := ((offsetB &^ 4095) >> 3) + ((offsetB & 1792) >> 2) + (offsetB & 63)
	offsetM := offsetT >> (7 + logBpp)

	macroY := (offsetM / (alignedWidth >> 5)) << 2
	tile := ((offsetT >> (6 + logBpp)) & 1) + ((offsetB & 2048) >> 10)
	macro := (macroY + tile) << 3
	// ATENÇÃO: os parênteses são obrigatórios. Em Go o `&^` tem precedência
	// MAIOR que o `-` (em Python o `&` é menor), então escrever
	// `texelPitch<<6-1 &^ 31` calcularia `(texelPitch<<6) - (1 &^ 31)`.
	micro := ((((offsetT & (((texelPitch << 6) - 1) &^ 31)) + ((offsetT & 15) << 1)) >> (3 + logBpp)) &^ 1)

	return macro + micro + ((offsetT & 16) >> 4)
}

// CanTileX360 diz se uma textura pode passar pelo tiling conhecido: formato
// com unidade definida e permutação exata sobre as dimensões dadas. O teste
// efetivo está em shuffleX360; este é o atalho para quem quer saber sem
// converter.
func CanTileX360(gtex *GTEX, width, height int) bool {
	unit, ok := x360TilingUnitFor(gtex, width, height)
	if !ok || unit.unitsWidth <= 0 || unit.unitsHeight <= 0 {
		return false
	}
	return x360PermutationExact(unit.unitsWidth, unit.unitsHeight, unit.bytesPerUnit)
}

// shuffleX360 move cada unidade entre o layout tiled e o linear (e de volta).
// É a rotina única das duas direções: untile para o export e tile para a
// importação/repack.
//
// A conversão só acontece quando a permutação é EXATA, isto é, quando os
// destinos cobrem o retângulo inteiro sem repetir e sem sobrar. Nas dimensões
// em que o endereçamento espalha as linhas por mais fileiras do que a textura
// tem (alturas "quebradas", como 32x10 ou 32x1), a permutação não fecharia e
// a textura sairia com buracos — nesse regime os dados passam INTACTOS, que é
// melhor que corromper. A verificação custa um bitmap de 1 bit por unidade.
func shuffleX360(data []byte, unitsWidth, unitsHeight, bytesPerUnit int, toTiled bool) []byte {
	if unitsWidth <= 0 || unitsHeight <= 0 || bytesPerUnit <= 0 {
		return data
	}
	total := unitsWidth * bytesPerUnit * unitsHeight
	if len(data) < total {
		// Buffer menor que o layout completo (textura truncada): não arrisca
		// ler/escrever fora. Devolve como veio — o chamador trata.
		return data
	}

	w := int64(unitsWidth)
	h := int64(unitsHeight)
	pitch := int64(bytesPerUnit)
	units := w * h

	used := make([]bool, units)
	dst := make([]int64, units)
	ok := true
	for k := int64(0); k < units; k++ {
		j := k / w
		i := k % w
		linear := j*w + i
		x := xgAddress2DTiledX(linear, w, pitch)
		y := xgAddress2DTiledY(linear, w, pitch)
		if x < 0 || y < 0 || x >= w || y >= h {
			ok = false
			break
		}
		d := y*w + x
		if used[d] {
			ok = false // dois origens no mesmo destino: não é bijeção
			break
		}
		used[d] = true
		dst[k] = d * pitch
	}
	if !ok {
		return data
	}

	out := make([]byte, total)
	for k := int64(0); k < units; k++ {
		src := k * pitch
		d := dst[k]
		if !toTiled {
			src, d = d, src
		}
		if src+pitch > int64(len(data)) || d+pitch > int64(len(out)) {
			continue
		}
		copy(out[d:d+pitch], data[src:src+pitch])
	}
	return out
}

// UntileX360 converte os dados do layout tiled do Xenos para linear.
func UntileX360(data []byte, unitsWidth, unitsHeight, bytesPerUnit int) []byte {
	return shuffleX360(data, unitsWidth, unitsHeight, bytesPerUnit, false)
}

// TileX360 converte dados lineares para o layout tiled do Xenos — o caminho
// inverso, usado na importação/repack.
func TileX360(data []byte, unitsWidth, unitsHeight, bytesPerUnit int) []byte {
	return shuffleX360(data, unitsWidth, unitsHeight, bytesPerUnit, true)
}

// swapEndianX360 troca a ordem dos bytes em palavras de wordSize. Os dados de
// textura do X360 são big-endian; o DDS que montamos é little-endian.
//
// A granularidade segue o plugin fmt_bulletwitch_cpr.py do Noesis: 2 bytes
// para os formatos de bloco (DXT) e 4 para os sem compressão.
func swapEndianX360(data []byte, wordSize int) []byte {
	if wordSize <= 1 || len(data) == 0 {
		return data
	}
	out := make([]byte, len(data))
	for i := 0; i+wordSize <= len(data); i += wordSize {
		for k := 0; k < wordSize; k++ {
			out[i+k] = data[i+wordSize-1-k]
		}
	}
	return out
}

// ProcessX360ImageData desfaz o tiling e o endian de um mip de textura x360,
// deixando os bytes prontos para o DDS little-endian linear.
//
// Formato sem tiling conhecido (ou largura fora do regime suportado) devolve
// os dados intactos — não corrompe o que não entende.
func ProcessX360ImageData(gtex *GTEX, width, height int, data []byte) []byte {
	if !CanTileX360(gtex, width, height) {
		return data
	}
	unit, _ := x360TilingUnitFor(gtex, width, height)
	// Endian primeiro (como no Noesis), depois o untile — as unidades movidas
	// são múltiplos da palavra, então a ordem não muda o resultado.
	data = swapEndianX360(data, x360SwapWordSize(gtex))
	return UntileX360(data, unit.unitsWidth, unit.unitsHeight, unit.bytesPerUnit)
}

// x360SwapWordSize devolve a granularidade do swap de endian por formato.
func x360SwapWordSize(gtex *GTEX) int {
	switch gtex.Format {
	case GTEXFormatDXT1, GTEXFormatDXT3, GTEXFormatDXT5:
		return 2
	}
	return 4
}

// XGMappingForCompare expõe o mapeamento offset -> (x, y) para o teste de
// paridade com a referência Python.
func XGMappingForCompare(width, height int, texelPitch int) [][2]int64 {
	res := make([][2]int64, 0, width*height)
	w := int64(width)
	p := int64(texelPitch)
	for off := int64(0); off < w*int64(height); off++ {
		res = append(res, [2]int64{
			xgAddress2DTiledX(off, w, p),
			xgAddress2DTiledY(off, w, p),
		})
	}
	return res
}

// x360PermutationExact confere que o endereçamento cobre o retângulo
// inteiro, sem repetir destino e sem sair dele.
func x360PermutationExact(unitsWidth, unitsHeight, bytesPerUnit int) bool {
	w := int64(unitsWidth)
	h := int64(unitsHeight)
	used := make([]bool, w*h)
	for k := int64(0); k < w*h; k++ {
		j := k / w
		i := k % w
		linear := j*w + i
		x := xgAddress2DTiledX(linear, w, int64(bytesPerUnit))
		y := xgAddress2DTiledY(linear, w, int64(bytesPerUnit))
		if x < 0 || y < 0 || x >= w || y >= h {
			return false
		}
		d := y*w + x
		if used[d] {
			return false
		}
		used[d] = true
	}
	return true
}

// RestoreX360ImageData é a INVOLUÇÃO de ProcessX360ImageData: recebe os bytes
// lineares (como vieram no DDS de import) e devolve o mip no layout tiled do
// Xenos, em big-endian, pronto para voltar ao white bin.
func RestoreX360ImageData(gtex *GTEX, width, height int, data []byte) []byte {
	if !CanTileX360(gtex, width, height) {
		return data
	}
	unit, _ := x360TilingUnitFor(gtex, width, height)
	data = TileX360(data, unit.unitsWidth, unit.unitsHeight, unit.bytesPerUnit)
	return swapEndianX360(data, x360SwapWordSize(gtex))
}

// MipDimensions devolve as dimensões de um nível de mip.
func MipDimensions(gtex *GTEX, level int) (width, height int) {
	w := int(gtex.Width)
	h := int(gtex.Height)
	for i := 0; i < level; i++ {
		if w > 1 {
			w >>= 1
		}
		if h > 1 {
			h >>= 1
		}
	}
	return w, h
}