package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/families/ffx/codecs/converter"
	"ffresources/internal/families/ffx/codecs/encoding"
	"ffresources/internal/families/ffx/profile/common"
)

// glyphs: analisa os glifos da atlas de fonte contra a tabela de encoding.
//
// Modelo (validado nas atlas us/ch): a atlas é empacotada row-major com 9
// colunas de 56px; font_0_0 guarda os slots de índice par (slot 0x30+2k na
// célula k), font_0_1 os ímpares (0x31+2k). A altura das linhas varia (glifos
// de cada linha), então as linhas são recuperadas por um strip-âncora cuja
// contagem de segmentos bate com a esperada pela tabela; os demais segmentos
// são atribuídos à linha por sobreposição vertical, e glifos partidos em dois
// segmentos (ex.: "＝") são fundidos pelo bbox.
//
// Uso:
//
//	go run ./scripts/cjk_encoding_audit glyphs <font_0_0.png> <font_0_1.png> <tabela.bin>
//
// Saída: validação do mapeamento (slots sem glifo da tabela) e comparação
// pixel a pixel dos glifos das repetições — iguais = repetição genuína (o font
// desenha o mesmo glifo nos dois slots, encode canônico basta); diferentes =
// a tabela mapeia dois glifos distintos ao mesmo rune (pelo menos um slot está
// errado, como o ç/Ç da tabela us).

const segGap = 6 // linhas vazias que separam segmentos (glifos ou linhas)

type vseg struct{ y0, y1 int }

type glyph struct {
	bb    [4]int // bbox do ink na atlas
	px    []byte // RGBA recortado
	parts int    // segmentos fundidos
}

// atlas holds one font atlas (font_0_0 or font_0_1) decoded into cells.
type atlas struct {
	img    *image.NRGBA
	strips [][]vseg   // segmentos por coluna
	rows   [][]*glyph // células [row][col] (nil = sem glifo)
}

func loadNRGBA2(path string) *image.NRGBA {
	f, err := os.Open(path)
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
		panic("esperado *image.NRGBA: " + path)
	}
	return n
}

// segmentStrips separa cada coluna em segmentos verticais de ink (gap >= segGap).
func segmentStrips(img *image.NRGBA) [][]vseg {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	out := make([][]vseg, 9)
	for c := 0; c < 9; c++ {
		x0, x1 := c*cellW, min((c+1)*cellW-1, w-1)
		var segs []vseg
		gap := 0
		for y := 0; y < h; y++ {
			ink := false
			for x := x0; x <= x1; x++ {
				p := img.NRGBAAt(x, y)
				if p.A != 0 || (p.R|p.G|p.B) != 0 {
					ink = true
					break
				}
			}
			if ink {
				if len(segs) == 0 || gap >= segGap {
					segs = append(segs, vseg{y, y})
				} else {
					segs[len(segs)-1].y1 = y
				}
				gap = 0
			} else {
				gap++
			}
		}
		out[c] = segs
	}
	return out
}

// expectedCellsPerStrip devolve quantos glifos cada coluna deve ter, dado o
// número de células e as células sem glifo (brancas).
func expectedCellsPerStrip(numCells int, blanks map[int]bool) [9]int {
	var want [9]int
	for k := 0; k < numCells; k++ {
		if !blanks[k] {
			want[k%9]++
		}
	}
	return want
}

// buildAtlas segmenta a atlas e monta as células usando um strip-âncora.
func buildAtlas(img *image.NRGBA, numCells int, blanks map[int]bool) *atlas {
	a := &atlas{img: img, strips: segmentStrips(img)}
	want := expectedCellsPerStrip(numCells, blanks)

	// Âncora: strip cuja contagem de segmentos bate com a esperada (prefere o
	// primeiro em caso de empate).
	anchor := -1
	for c := 0; c < 9; c++ {
		if len(a.strips[c]) == want[c] {
			anchor = c
			break
		}
	}
	if anchor < 0 {
		// Sem âncora exata: usa o strip com menor divergência.
		best := 0
		for c := 1; c < 9; c++ {
			if abs(len(a.strips[c])-want[c]) < abs(len(a.strips[best])-want[best]) {
				best = c
			}
		}
		anchor = best
		fmt.Printf("  [aviso] nenhum strip bate exatamente com o esperado; âncora = strip %d (%d segmentos, esperado %d)\n",
			anchor, len(a.strips[anchor]), want[anchor])
	}

	nRows := (numCells + 8) / 9
	a.rows = make([][]*glyph, nRows)
	for r := range a.rows {
		a.rows[r] = make([]*glyph, 9)
	}

	// Linhas verticais do âncora (com folga) definem as faixas de cada linha.
	pad := 5
	type rowRange struct{ y0, y1 int }
	rr := make([]rowRange, nRows)
	for r := 0; r < nRows; r++ {
		cell := r*9 + anchor
		if cell >= numCells {
			// Última linha parcial: usa a faixa do segmento anterior + folga.
			if r > 0 {
				rr[r].y0 = rr[r-1].y1 + 1
				rr[r].y1 = rr[r-1].y1 + 60
			}
			continue
		}
		// Segmento do âncora na linha r: índice = glifos não-brancos antes.
		segIdx := 0
		for k := 0; k < cell; k++ {
			if k%9 == anchor && !blanks[k] {
				segIdx++
			}
		}
		if segIdx < len(a.strips[anchor]) {
			s := a.strips[anchor][segIdx]
			rr[r].y0 = s.y0 - pad
			rr[r].y1 = s.y1 + pad
		}
	}

	// Atribui cada segmento de cada strip à linha de maior sobreposição vertical.
	for c := 0; c < 9; c++ {
		for _, s := range a.strips[c] {
			bestRow, bestOv := -1, 0
			for r := 0; r < nRows; r++ {
				ov := min(s.y1, rr[r].y1) - max(s.y0, rr[r].y0) + 1
				if ov > bestOv {
					bestOv, bestRow = ov, r
				}
			}
			if bestRow < 0 {
				continue
			}
			cell := bestRow*9 + c
			if cell >= numCells {
				continue
			}
			g := a.rows[bestRow][c]
			bb := cellBBox2(img, c, s)
			if g == nil {
				if bb[0] < 0 {
					continue
				}
				a.rows[bestRow][c] = &glyph{bb: bb, px: cropBytes2(img, bb), parts: 1}
			} else {
				// Segmento partido do mesmo glifo: funde pelo bbox.
				if bb[0] >= 0 {
					g.bb = mergeBBox(g.bb, bb)
					g.px = cropBytes2(img, g.bb)
				}
				g.parts++
			}
		}
	}
	return a
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func cellBBox2(img *image.NRGBA, c int, s vseg) [4]int {
	x0, x1 := c*cellW, min((c+1)*cellW-1, img.Bounds().Dx()-1)
	minX, minY, mxX, mxY := -1, -1, -1, -1
	for y := s.y0; y <= s.y1; y++ {
		for x := x0; x <= x1; x++ {
			p := img.NRGBAAt(x, y)
			if p.A != 0 || (p.R|p.G|p.B) != 0 {
				if minX < 0 || x < minX {
					minX = x
				}
				if x > mxX {
					mxX = x
				}
				if minY < 0 || y < minY {
					minY = y
				}
				if y > mxY {
					mxY = y
				}
			}
		}
	}
	if minX < 0 {
		return [4]int{}
	}
	return [4]int{minX, minY, mxX, mxY}
}

func mergeBBox(a, b [4]int) [4]int {
	if a[0] < 0 {
		return b
	}
	if b[0] < 0 {
		return a
	}
	return [4]int{min(a[0], b[0]), min(a[1], b[1]), max(a[2], b[2]), max(a[3], b[3])}
}

func cropBytes2(img *image.NRGBA, bb [4]int) []byte {
	if bb[0] < 0 {
		return nil
	}
	w := bb[2] - bb[0] + 1
	h := bb[3] - bb[1] + 1
	out := make([]byte, 0, w*h*4)
	for y := bb[1]; y <= bb[3]; y++ {
		for x := bb[0]; x <= bb[2]; x++ {
			p := img.NRGBAAt(x, y)
			out = append(out, p.R, p.G, p.B, p.A)
		}
	}
	return out
}

func cmdGlyphs() {
	img00 := loadNRGBA2(os.Args[2])
	img01 := loadNRGBA2(os.Args[3])
	tblPath := os.Args[4]

	data, err := os.ReadFile(tblPath)
	if err != nil {
		panic(err)
	}
	str := strings.TrimPrefix(string(data), "\ufeff")
	str = strings.TrimRight(str, "\r\n")
	runes := []rune(str)

	// Células sem glifo (espaço / espaço ideográfico).
	isBlank := func(r rune) bool { return r == ' ' || r == '　' || r == 0x00A0 }
	blanks00, blanks01 := map[int]bool{}, map[int]bool{}
	for i, r := range runes {
		if isBlank(r) {
			if i%2 == 0 {
				blanks00[i/2] = true
			} else {
				blanks01[i/2] = true
			}
		}
	}
	numCells00 := (len(runes) + 1) / 2 // slots pares: i=0,2,4,...
	numCells01 := len(runes) / 2

	a00 := buildAtlas(img00, numCells00, blanks00)
	a01 := buildAtlas(img01, numCells01, blanks01)

	// Validação: as células brancas esperadas não têm glifo.
	checkBlanks := func(a *atlas, blanks map[int]bool, name string) {
		for cell := range blanks {
			row, col := cell/9, cell%9
			if row < len(a.rows) && a.rows[row][col] != nil {
				fmt.Printf("  [ERRO] %s célula %d (linha %d col %d): esperada vazia, tem glifo %dx%d\n",
					name, cell, row, col,
					a.rows[row][col].bb[2]-a.rows[row][col].bb[0]+1,
					a.rows[row][col].bb[3]-a.rows[row][col].bb[1]+1)
			}
		}
	}
	checkBlanks(a00, blanks00, "font_0_0")
	checkBlanks(a01, blanks01, "font_0_1")

	// Estatísticas: glifos extraídos x esperados.
	countGlyphs := func(a *atlas) int {
		n := 0
		for _, row := range a.rows {
			for _, g := range row {
				if g != nil {
					n++
				}
			}
		}
		return n
	}
	got00, got01 := countGlyphs(a00), countGlyphs(a01)
	want00 := numCells00 - len(blanks00)
	want01 := numCells01 - len(blanks01)
	fmt.Printf("glifos: font_0_0 %d/%d, font_0_1 %d/%d\n", got00, want00, got01, want01)

	// Células esperadas sem glifo extraído (possível falha de extração).
	reportMissing := func(a *atlas, numCells int, blanks map[int]bool, name string) {
		for k := 0; k < numCells; k++ {
			if blanks[k] {
				continue
			}
			row, col := k/9, k%9
			if row < len(a.rows) && a.rows[row][col] == nil {
				i := 2 * k
				if name == "font_0_1" {
					i = 2*k + 1
				}
				fmt.Printf("  [aviso] %s célula %d (slot 0x%02X, linha %d col %d) sem glifo extraído\n",
					name, k, 0x30+i, row, col)
			}
		}
	}
	reportMissing(a00, numCells00, blanks00, "font_0_0")
	reportMissing(a01, numCells01, blanks01, "font_0_1")

	// Glifo de um slot.
	slotGlyph := func(slot uint) *glyph {
		i := int(slot) - 0x30
		a, cell := a00, i/2
		if i%2 == 1 {
			a, cell = a01, i/2
		}
		row, col := cell/9, cell%9
		if row >= len(a.rows) || col >= 9 {
			return nil
		}
		return a.rows[row][col]
	}

	// Repetições.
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

	// Índice de todos os glifos (bitmap → lista de slots) para identificar
	// glifos "órfãos" (o glifo de um slot suspeito pode ser o de outro rune).
	type slotRef struct {
		slot uint
		rune rune
	}
	byBitmap := make(map[string][]slotRef)
	indexSlot := func(slot uint) {
		g := slotGlyph(slot)
		if g == nil || len(g.px) == 0 {
			return
		}
		i := int(slot) - 0x30
		byBitmap[string(g.px)] = append(byBitmap[string(g.px)], slotRef{slot, runes[i]})
	}
	for i := range runes {
		indexSlot(uint(0x30 + i))
	}

	fmt.Printf("\nrepetições (%d runes, %d slots redundantes):\n", len(dups), len(runes)-len(pos))
	nGenuine, nDiff, nMissing := 0, 0, 0
	for _, r := range dups {
		slots := pos[r]
		var parts []string
		var pxs [][]byte
		for _, slot := range slots {
			g := slotGlyph(slot)
			if g == nil || len(g.px) == 0 {
				parts = append(parts, fmt.Sprintf("0x%02X:sem-glyfo", slot))
				pxs = append(pxs, nil)
				continue
			}
			parts = append(parts, fmt.Sprintf("0x%02X:%dx%d(p%d)", slot,
				g.bb[2]-g.bb[0]+1, g.bb[3]-g.bb[1]+1, g.parts))
			pxs = append(pxs, g.px)
		}
		verdict := "?"
		if containsNil(pxs) {
			verdict = "FALTA-GLIFO"
			nMissing++
		} else if allEqual(pxs) {
			verdict = "IGUAIS(genuína)"
			nGenuine++
		} else {
			verdict = "DIFERENTES(suspeita)"
			nDiff++
			// Identifica o glifo de cada slot: procura o bitmap na atlas toda.
			for _, slot := range slots {
				g := slotGlyph(slot)
				if g == nil || len(g.px) == 0 {
					continue
				}
				matches := byBitmap[string(g.px)]
				var sb strings.Builder
				for _, m := range matches {
					fmt.Fprintf(&sb, " 0x%02X:%q", m.slot, string(m.rune))
				}
				fmt.Printf("      slot 0x%02X (tabela diz %q) → glifo idêntico a:%s\n",
					slot, string(r), sb.String())
			}
		}
		fmt.Printf("  %q U+%04X  %s  → %s\n", string(r), r, strings.Join(parts, " "), verdict)
	}
	fmt.Printf("\nresumo: %d genuínas, %d diferentes, %d sem glifo\n", nGenuine, nDiff, nMissing)
}

func containsNil(pxs [][]byte) bool {
	for _, p := range pxs {
		if p == nil {
			return true
		}
	}
	return false
}

// loadRunes lê uma tabela .bin (UTF-8 com BOM opcional).
func loadRunes(path string) []rune {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	str := strings.TrimPrefix(string(data), "\ufeff")
	str = strings.TrimRight(str, "\r\n")
	return []rune(str)
}

// buildPair monta as duas atlas de uma tabela (font_0_0/font_0_1).
func buildPair(tblPath, png00, png01 string) (*atlas, *atlas, []rune) {
	runes := loadRunes(tblPath)
	isBlank := func(r rune) bool { return r == ' ' || r == '　' || r == 0x00A0 }
	blanks00, blanks01 := map[int]bool{}, map[int]bool{}
	for i, r := range runes {
		if isBlank(r) {
			if i%2 == 0 {
				blanks00[i/2] = true
			} else {
				blanks01[i/2] = true
			}
		}
	}
	a00 := buildAtlas(loadNRGBA2(png00), (len(runes)+1)/2, blanks00)
	a01 := buildAtlas(loadNRGBA2(png01), len(runes)/2, blanks01)
	return a00, a01, runes
}

// glyphOf devolve o glifo do slot numa atlas par.
func glyphOf(a00, a01 *atlas, slot uint) *glyph {
	i := int(slot) - 0x30
	a, cell := a00, i/2
	if i%2 == 1 {
		a, cell = a01, i/2
	}
	row, col := cell/9, cell%9
	if row >= len(a.rows) || col >= 9 {
		return nil
	}
	return a.rows[row][col]
}

// cmdXcmp compara o glifo de um slot numa tabela/atlas com o de outro slot em
// outra tabela/atlas (ex.: o mesmo rune em FFX e FFX-2).
//
//	go run ./scripts/cjk_encoding_audit xcmp <tblA> <f00A> <f01A> <slotA> <tblB> <f00B> <f01B> <slotB>
func cmdXcmp() {
	a00A, a01A, runesA := buildPair(os.Args[2], os.Args[3], os.Args[4])
	slotA := parseSlot(os.Args[5])
	a00B, a01B, runesB := buildPair(os.Args[6], os.Args[7], os.Args[8])
	slotB := parseSlot(os.Args[9])

	gA := glyphOf(a00A, a01A, slotA)
	gB := glyphOf(a00B, a01B, slotB)
	if gA == nil || gB == nil {
		fmt.Println("glifo ausente (A ou B)")
		return
	}
	iA, iB := int(slotA)-0x30, int(slotB)-0x30
	fmt.Printf("A: slot 0x%02X = %q (U+%04X) %dx%d\n", slotA, string(runesA[iA]), runesA[iA],
		gA.bb[2]-gA.bb[0]+1, gA.bb[3]-gA.bb[1]+1)
	fmt.Printf("B: slot 0x%02X = %q (U+%04X) %dx%d\n", slotB, string(runesB[iB]), runesB[iB],
		gB.bb[2]-gB.bb[0]+1, gB.bb[3]-gB.bb[1]+1)
	if bytes.Equal(gA.px, gB.px) {
		fmt.Println("→ BITMAPS IDÊNTICOS")
		return
	}
	// Diferentes: estatística de sobreposição (alinha pelo canto e conta pixels
	// com canal alfa > 128 em ambas).
	dim, diff := glyphDiffStats(gA, gB)
	fmt.Printf("→ DIFERENTES: dim differs=%d, pixels ink em ambas=%d, só A=%d, só B=%d\n",
		dim, diff.both, diff.onlyA, diff.onlyB)
}

type diffStats struct{ both, onlyA, onlyB int }

// glyphDiffStats compara os pixels de ink (alfa > 128) de dois glifos. Só
// conta sobreposição quando as dimensões coincidem (senão devolve só a
// diferença de dimensão).
func glyphDiffStats(a, b *glyph) (int, diffStats) {
	wA := a.bb[2] - a.bb[0] + 1
	hA := a.bb[3] - a.bb[1] + 1
	wB := b.bb[2] - b.bb[0] + 1
	hB := b.bb[3] - b.bb[1] + 1
	dim := abs(wA-wB) + abs(hA-hB)
	var st diffStats
	if wA == wB && hA == hB {
		for i := 0; i+3 < len(a.px) && i+3 < len(b.px); i += 4 {
			pa := a.px[i+3] > 128
			pb := b.px[i+3] > 128
			switch {
			case pa && pb:
				st.both++
			case pa:
				st.onlyA++
			case pb:
				st.onlyB++
			}
		}
	}
	return dim, st
}

func parseSlot(s string) uint {
	var v uint
	fmt.Sscanf(s, "0x%x", &v)
	return v
}

// cmdEnc testa o round-trip encode→decode de runes: CharToByte (canônico) →
// indexBytes → BytesToString. Mostra se o rune sobrevive (decode igual) ou se
// a codificação corrompe (slot morto / forma inválida).
//
//	go run ./scripts/cjk_encoding_audit enc <charset> <ffx|ffx2> <rune> [rune...]
func cmdEnc() {
	charset := os.Args[2]
	version := common.GameVersionFFX
	if os.Args[3] == "ffx2" {
		version = common.GameVersionFFX2
	}
	if err := ffxencoding.PrepareVersionCharsets(version); err != nil {
		panic(err)
	}
	env := common.NewEnv(common.EnvConfig{Version: version})
	for _, rs := range os.Args[4:] {
		runes := []rune(rs)
		if len(runes) != 1 {
			continue
		}
		r := runes[0]
		// Caminho de produção: CharToBytes (com o guard de slot morto).
		bs, err := converter.CharToBytes(r, charset, version)
		if err != nil {
			fmt.Printf("%q (U+%04X): CharToBytes erro: %v\n", string(r), r, err)
			continue
		}
		raw := make([]byte, len(bs))
		for i, b := range bs {
			raw[i] = byte(b)
		}
		back := converter.BytesToString(env, raw, charset, version)
		verdict := "OK"
		if back != string(r) {
			verdict = "CORROMPE"
		}
		fmt.Printf("%q (U+%04X): → bytes % X → decode %q  [%s]\n",
			string(r), r, raw, back, verdict)
	}
}

// cmdBounds verifica os limites de codificação: o decoder atinge no máximo o
// código 0x84F (seções 0x2C..0x2F + extensão 0x04). Slots acima disso NÃO são
// alcançáveis por bytes de texto. Testa o encoder (indexBytes) nos limites e
// lista, por tabela, os slots mortos (inatingíveis) e se algum rune tem seu
// canônico (1ª ocorrência) num slot morto — o que corromperia o encode.
//
//	go run ./scripts/cjk_encoding_audit bounds <tabela.bin> [...]
func cmdBounds() {
	const maxCode = 0x84F
	for _, path := range os.Args[2:] {
		runes := loadRunes(path)
		// indexBytes via o converter (exportado para testes).
		encodable := func(slot uint) ([]uint, bool) {
			b := converter.IndexBytesForSlot(slot)
			for _, x := range b {
				if x > 0xFF {
					return b, false // overflow: byte fora da faixa
				}
			}
			return b, true
		}
		// Demonstra os limites.
		fmt.Printf("%s (%d slots, último 0x%02X):\n", filepath.Base(path), len(runes), 0x30+len(runes)-1)
		for _, slot := range []uint{0x84F, 0x850, 0x30 + uint(len(runes)) - 1} {
			if slot > 0x30+uint(len(runes))-1 {
				continue
			}
			b, ok := encodable(slot)
			fmt.Printf("  indexBytes(0x%02X) = % X  ok=%v\n", slot, b, ok)
		}
		// Slots mortos e canônicos mortos.
		deadSlots := 0
		var deadCanon []struct {
			rune rune
			slot uint
		}
		seen := make(map[rune]bool)
		for i, r := range runes {
			slot := uint(0x30 + i)
			if slot > maxCode {
				deadSlots++
				if !seen[r] {
					seen[r] = true
					deadCanon = append(deadCanon, struct {
						rune rune
						slot uint
					}{r, slot})
				}
				continue
			}
			seen[r] = true
		}
		fmt.Printf("  slots mortos (>0x%02X): %d; runes cujo canônico está num slot morto: %d\n", maxCode, deadSlots, len(deadCanon))
		for _, dc := range deadCanon {
			fmt.Printf("    %q (U+%04X) canônico no slot morto 0x%02X\n", string(dc.rune), dc.rune, dc.slot)
		}
		fmt.Println()
	}
}

// cmdScan varre os arquivos de texto de um diretório (new_krpc etc.) e imprime
// o contexto decodificado das ocorrências de um slot. O decode usa as tabelas
// embutidas (sem fixture): slot canônico vira o rune puro, slot duplicado vira
// {PUA:XX:CHAR}.
//
//	go run ./scripts/cjk_encoding_audit scan <diretório> <slot-hex> [contexto=40]
func cmdScan() {
	dir := os.Args[2]
	slot := parseSlot(os.Args[3])
	ctx := 40
	if len(os.Args) > 4 {
		fmt.Sscanf(os.Args[4], "%d", &ctx)
	}

	if err := ffxencoding.PrepareVersionCharsets(common.GameVersionFFX); err != nil {
		panic(err)
	}
	env := common.NewEnv(common.EnvConfig{Version: common.GameVersionFFX})
	chr, err := ffxencoding.ByteToChar(slot, "kr", common.GameVersionFFX)
	if err != nil {
		panic(err)
	}
	canon, _ := ffxencoding.CharToByte(chr, "kr", common.GameVersionFFX)
	// Token que o decode emite para este slot.
	token := string(chr)
	if canon != slot {
		token = fmt.Sprintf("{PUA:%X:%c}", slot, chr)
	}
	fmt.Printf("slot 0x%02X = %q (U+%04X), canônico 0x%02X → token no decode: %s\n\n",
		slot, string(chr), chr, canon, token)

	// Os arquivos de texto têm um cabeçalho (tabela de offsets uint32) antes
	// das strings; o decoder para no primeiro 0x00. Dividimos o arquivo por
	// nul e decodificamos cada segmento não-vazio (os fragmentos do cabeçalho
	// decodificam como lixo/tokens UNK e não casam com o token procurado).
	var files, hits int
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		for _, segment := range bytes.Split(raw, []byte{0}) {
			if len(segment) < 2 {
				continue
			}
			decoded := converter.BytesToString(env, segment, "kr", common.GameVersionFFX)
			idx := 0
			for {
				p := strings.Index(decoded[idx:], token)
				if p < 0 {
					break
				}
				hits++
				files++
				pos := idx + p
				lo := max(0, pos-ctx)
				hi := min(len(decoded), pos+len(token)+ctx)
				fmt.Printf("%s:\n  …%s…\n", rel, decoded[lo:hi])
				idx = pos + len(token)
				if hits >= 30 {
					return fs.SkipAll
				}
			}
		}
		return nil
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("\n%d ocorrências em %d segmentos/arquivos\n", hits, files)
}

func allEqual(pxs [][]byte) bool {
	if len(pxs) == 0 {
		return true
	}
	for _, p := range pxs[1:] {
		if !bytes.Equal(pxs[0], p) {
			return false
		}
	}
	return true
}
