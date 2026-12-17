// cjk_encoding_audit: audita o encoding CJK do FFX/FFX-2 — compara as tabelas
// embutidas com os bins do jogo, mapeia as repetições e usa a atlas de fonte
// (glifo por slot) para decidir se cada repetição é genuína (font desenha o
// mesmo glifo) ou tabela errada (glifos distintos, como o ç/Ç da tabela us).
// Também verifica os limites de codificação do formato (slots mortos) e o
// round-trip encode→decode via o caminho de produção (CharToBytes).
//
// A atlas de fonte é decodificada do .dds.phyre (codec ddsphyre do repo) — os
// PNG ddsout*.png soltos na pasta do jogo NÃO são a textura do jogo. Grade:
// row-major, 9 colunas de 56px; font_0_0 = slots pares, font_0_1 = ímpares.
//
// Uso:
//
//	go run ./scripts/cjk_encoding_audit dump   <font.dds.phyre> [saida.png] [compara.png]
//	go run ./scripts/cjk_encoding_audit cmp    <font.dds.phyre> <export.png>
//	go run ./scripts/cjk_encoding_audit dups   <tabela.bin>
//	go run ./scripts/cjk_encoding_audit grid   <font.png>
//	go run ./scripts/cjk_encoding_audit glyphs <font_0_0.png> <font_0_1.png> <tabela.bin>
//	go run ./scripts/cjk_encoding_audit xcmp   <tblA> <f00A> <f01A> <slotA> <tblB> <f00B> <f01B> <slotB>
//	go run ./scripts/cjk_encoding_audit scan   <diretório-texto> <slot-hex> [contexto]
//	go run ./scripts/cjk_encoding_audit bounds <tabela.bin> [...]
//	go run ./scripts/cjk_encoding_audit enc    <charset> <ffx|ffx2> <rune> [rune...]
package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"sort"
	"strings"
	"unicode/utf8"

	"ffresources/internal/families/ffx/codecs/ddsphyre"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "modos: dump | cmp | dups | grid | glyphs | xcmp | scan | bounds | enc")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "dump":
		cmdDump()
	case "dups":
		cmdDups()
	case "grid":
		cmdGrid()
	case "cmp":
		cmdCmp()
	case "glyphs":
		cmdGlyphs()
	case "xcmp":
		cmdXcmp()
	case "scan":
		cmdScan()
	case "bounds":
		cmdBounds()
	case "enc":
		cmdEnc()
	default:
		fmt.Fprintf(os.Stderr, "modo desconhecido: %q\n", os.Args[1])
		os.Exit(2)
	}
}

// cmdCmp compara a textura phyre (decode + flip, como o jogo a usa) com um
// PNG exportado, testando as duas orientações (direta e verticalmente espelhada).
func cmdCmp() {
	phyrePath, pngPath := os.Args[2], os.Args[3]
	tex, err := ddsphyre.ParseFile(phyrePath)
	if err != nil {
		panic(err)
	}
	pngBytes, err := tex.ToPNG()
	if err != nil {
		panic(err)
	}
	mine, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		panic(err)
	}
	otherBytes, err := os.ReadFile(pngPath)
	if err != nil {
		panic(err)
	}
	other, err := png.Decode(bytes.NewReader(otherBytes))
	if err != nil {
		panic(err)
	}
	na := mine.(*image.NRGBA)
	nb := other.(*image.NRGBA)
	flipped := flipRows(nb)
	dDirect := countDiff(na, nb)
	dFlip := countDiff(na, flipped)
	fmt.Printf("%s: diff direto=%d diff espelhado=%d (total %d)\n",
		phyrePath, dDirect, dFlip, na.Bounds().Dx()*na.Bounds().Dy())
}

func flipRows(img *image.NRGBA) *image.NRGBA {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	copy(out.Pix, img.Pix)
	row := w * 4
	tmp := make([]byte, row)
	for y := 0; y < h/2; y++ {
		top := out.Pix[y*out.Stride : y*out.Stride+row]
		bot := out.Pix[(h-1-y)*out.Stride : (h-1-y)*out.Stride+row]
		copy(tmp, top)
		copy(top, bot)
		copy(bot, tmp)
	}
	return out
}

func countDiff(a, b *image.NRGBA) int {
	w, h := a.Bounds().Dx(), a.Bounds().Dy()
	if b.Bounds().Dx() != w || b.Bounds().Dy() != h {
		return -1
	}
	diff := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if a.NRGBAAt(x, y) != b.NRGBAAt(x, y) {
				diff++
			}
		}
	}
	return diff
}

// cmdDump decodifica um .dds.phyre e grava o PNG (mip 0, flip aplicado); com
// um segundo arquivo, compara com o PNG existente.
func cmdDump() {
	path := os.Args[2]
	tex, err := ddsphyre.ParseFile(path)
	if err != nil {
		panic(err)
	}
	fmt.Printf("formato=%s %dx%d mips=%d\n", tex.Format, tex.Width, tex.Height, tex.MipmapCount)
	pngBytes, err := tex.ToPNG()
	if err != nil {
		panic(err)
	}
	if len(os.Args) > 3 {
		if err := os.WriteFile(os.Args[3], pngBytes, 0644); err != nil {
			panic(err)
		}
		fmt.Println("escrito:", os.Args[3])
	}
	if len(os.Args) > 4 {
		comparePNG(pngBytes, os.Args[4])
	}
}

func comparePNG(mine []byte, other string) {
	otherBytes, err := os.ReadFile(other)
	if err != nil {
		panic(err)
	}
	a, err := png.Decode(bytes.NewReader(mine))
	if err != nil {
		panic(err)
	}
	b, err := png.Decode(bytes.NewReader(otherBytes))
	if err != nil {
		panic(err)
	}
	fmt.Printf("comparando com %s: %v vs %v\n", other, a.Bounds(), b.Bounds())
	if a.Bounds() != b.Bounds() {
		fmt.Println("DIMENSÕES DIFERENTES")
		return
	}
	na, oka := a.(*image.NRGBA)
	nb, okb := b.(*image.NRGBA)
	if !oka || !okb {
		fmt.Printf("tipos: %T vs %T\n", a, b)
		return
	}
	diff := 0
	w, h := na.Bounds().Dx(), na.Bounds().Dy()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if na.NRGBAAt(x, y) != nb.NRGBAAt(x, y) {
				diff++
			}
		}
	}
	fmt.Printf("pixels diferentes: %d de %d\n", diff, w*h)
}

// cmdDups lista as repetições de uma tabela (runes com mais de um slot).
func cmdDups() {
	data, err := os.ReadFile(os.Args[2])
	if err != nil {
		panic(err)
	}
	str := strings.TrimPrefix(string(data), "\ufeff")
	str = strings.TrimRight(str, "\r\n")
	runes := []rune(str)
	pos := make(map[rune][]uint)
	for i, r := range runes {
		pos[r] = append(pos[r], uint(0x30+i))
	}
	var dups []rune
	for r, slots := range pos {
		if len(slots) > 1 {
			dups = append(dups, r)
		}
	}
	sort.Slice(dups, func(a, b int) bool { return pos[dups[a]][0] < pos[dups[b]][0] })
	fmt.Printf("%d slots, %d runes únicos, %d duplicados\n", len(runes), len(pos), len(dups))
	for _, r := range dups {
		var sb strings.Builder
		for _, s := range pos[r] {
			fmt.Fprintf(&sb, " 0x%02X", s)
		}
		fmt.Printf("  %q (U+%04X)%s\n", string(utf8.AppendRune(nil, r)), r, sb.String())
	}
}

// cmdGrid imprime a grade de ink da atlas (9 colunas por banda).
func cmdGrid() {
	f, err := os.Open(os.Args[2])
	if err != nil {
		panic(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		panic(err)
	}
	n, ok := img.(*image.NRGBA)
	if !ok {
		panic("esperado *image.NRGBA")
	}
	bands := detectBands(n)
	fmt.Printf("%d bandas\n", len(bands))
	for bi, bd := range bands {
		var sb strings.Builder
		for c := 0; c < 9; c++ {
			if cellInk(n, bd, c) {
				sb.WriteString("1")
			} else {
				sb.WriteString("0")
			}
		}
		fmt.Printf("banda %3d y=[%4d..%4d] %s\n", bi, bd.y0, bd.y1, sb.String())
	}
}

const cellW = 56

type band struct{ y0, y1 int }

func detectBands(img *image.NRGBA) []band {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	var bands []band
	inBand := false
	for y := 0; y < h; y++ {
		nonEmpty := false
		for x := 0; x < w; x++ {
			p := img.NRGBAAt(x, y)
			if p.A != 0 || (p.R|p.G|p.B) != 0 {
				nonEmpty = true
				break
			}
		}
		if nonEmpty && !inBand {
			inBand = true
			bands = append(bands, band{y, y})
		} else if nonEmpty {
			bands[len(bands)-1].y1 = y
		} else {
			inBand = false
		}
	}
	return bands
}

func cellInk(img *image.NRGBA, bd band, c int) bool {
	x0, x1 := c*cellW, (c+1)*cellW-1
	if x1 >= img.Bounds().Dx() {
		x1 = img.Bounds().Dx() - 1
	}
	for y := bd.y0; y <= bd.y1; y++ {
		for x := x0; x <= x1; x++ {
			p := img.NRGBAAt(x, y)
			if p.A != 0 || (p.R|p.G|p.B) != 0 {
				return true
			}
		}
	}
	return false
}
