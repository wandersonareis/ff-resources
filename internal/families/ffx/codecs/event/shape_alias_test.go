package event_test

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/codecs/converter"
	ffxencoding "ffresources/internal/families/ffx/codecs/encoding"
	"ffresources/internal/families/ffx/codecs/event"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/testdata/fixtures"
)

/*
AMBIENDADE DE FORMA NO ENCODING — evidência para o plano de correção.

O encoding tem DUAS formas de escrever alguns slots: a seção
(0x2B..0x2F + byte baixo) e a extensão de 5 seções (prefixo 0x04 + byte).
As duas decodificam PARA O MESMO índice flat, mas gravam bytes diferentes:

	índice flat  código canônico   forma do arquivo
	0x414         2F D4            04 04   ← corpus real

O encoder sempre emite a forma canônica; o jogo, na prática, usa a outra.
Resultado: encode(decode(bytes)) != bytes para o locale chinês — o TEXTO
é preservado (as duas formas leem o mesmo glifo), só os bytes divergem.

Estes testes MEDEM a ambiguidade e a forma usada pelo jogo contra o corpus
real. Sem fixture eles ABORTAM: a medição é sobre dado real, e dado real não
é versionado (ver AGENTS.md, "Fixtures de teste").
*/

// ambiguousSlot é um slot com as duas formas possíveis.
type ambiguousSlot struct {
	index uint
	// canon e alt são as duas sequências de bytes.
	canon []uint
	alt   []uint
}

// ambiguousSlots devolve os slots com duas formas de encode. A janela
// ambígua é 0x410..0x43F: abaixo dela a seção 4 ainda é canônica; acima, o
// encoder já cai na forma estendida.
func ambiguousSlots() []ambiguousSlot {
	out := []ambiguousSlot{}
	for index := uint(0x410); index <= 0x43F; index++ {
		canon := converter.IndexBytesForSlot(index)
		alt := []uint{0x04, index - 0x410}
		if flatOf(alt) != index {
			continue
		}
		out = append(out, ambiguousSlot{index: index, canon: canon, alt: alt})
	}
	return out
}

// flatOf decodifica uma sequência de bytes de texto e devolve o índice flat.
func flatOf(seq []uint) uint {
	switch len(seq) {
	case 1:
		return seq[0]
	case 2:
		if seq[0] >= 0x2B && seq[0] <= 0x2F {
			return (seq[0]-0x2B)*0xD0 + seq[1]
		}
		if seq[0] == 0x04 {
			return 0x410 + seq[1]
		}
	case 3:
		if seq[0] == 0x04 && seq[1] >= 0x2B && seq[1] <= 0x2F {
			return 0x410 + (seq[1]-0x2B)*0xD0 + seq[2]
		}
	}
	return 0
}

// equalUints compara duas sequências de bytes (o encoding trabalha com []uint).
func equalUints(a, b []uint) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestEncodingTemFormasAmbiguas documenta a existência (e o tamanho) da
// ambiguidade: as duas formas existem em todos os charsets.
func TestEncodingTemFormasAmbiguas(t *testing.T) {
	slots := ambiguousSlots()
	if len(slots) == 0 {
		t.Fatal("nenhum slot ambíguo encontrado — a janela mudou?")
	}
	fmt.Printf("slots com duas formas: %d (janela 0x410..0x43F)\n", len(slots))
	for _, s := range slots {
		if flatOf(s.canon) != s.index || flatOf(s.alt) != s.index {
			t.Fatalf("forma do slot 0x%X não decodifica de volta: canônica %v, alt %v",
				s.index, s.canon, s.alt)
		}
	}
	fmt.Printf("  (ex.: flat 0x%X canônico % X, alternativo % X)\n",
		slots[0].index, slots[0].canon, slots[0].alt)
}

// TestCorpusFormaUsadaPeloJogo mede a forma que o JOGO usa nos slots
// ambíguos, POR LOCALE. A medição é feita nas posições onde o encoder
// diverge do arquivo original: lá o byte cru diz qual forma o autor
// escolheu.
//
// (Contar bytes soltos não serve: 0x2F e 0x04 também aparecem como
// argumento de operador. Só a posição divergente é inequívoca.)
func TestCorpusFormaUsadaPeloJogo(t *testing.T) {
	tree := fixtures.RequireTree(t, "FFX-2")
	if tree == "" {
		t.Skip("sem fixture")
	}
	if err := ffxencoding.PrepareVersionCharsets(common.GameVersionFFX2); err != nil {
		t.Fatal(err)
	}

	// locale -> [2]int{secao, extensao}
	porLocale := map[string][2]int{}
	porCharset := map[string][2]int{}
	totalAmostra := 0

	for _, loc := range common.SupportedLanguageCodes() {
		charset := ffxencoding.GetCharsetForLanguage(loc)
		bases := []string{}
		for _, sub := range []string{"event", filepath.Join("battle", "btl"), "cloudsave", "menu"} {
			b := filepath.Join(tree, "ffx_ps2", "ffx2", "master", "new_"+loc+"pc", sub)
			if _, err := os.Stat(b); err == nil {
				bases = append(bases, b)
			}
		}
		if len(bases) == 0 {
			continue
		}
		porLocaleArquivo := 0
		for _, base := range bases {
			_ = filepath.WalkDir(base, func(path string, d fs.DirEntry, werr error) error {
				if werr != nil || d == nil || d.IsDir() {
					return nil
				}
				if porLocaleArquivo >= 150 {
					return fs.SkipAll
				}
				if !strings.EqualFold(filepath.Ext(path), ".bin") {
					return nil
				}
				raw, rerr := os.ReadFile(path)
				if rerr != nil {
					return nil
				}
				porLocaleArquivo++
				totalAmostra++
				rows, derr := event.FromFieldStringData(raw, charset, common.GameVersionFFX2)
				if derr != nil {
					return nil
				}
				for _, r := range rows {
					if r == nil {
						continue
					}
					enc, eerr := converter.StringToBytes(r.GetRegularString(), charset, common.GameVersionFFX2)
					if eerr != nil || bytes.Equal(enc, r.RegularBytes) {
						continue
					}
					i := 0
					for i < len(enc) && i < len(r.RegularBytes) && enc[i] == r.RegularBytes[i] {
						i++
					}
					if i+1 >= len(r.RegularBytes) {
						continue
					}
					secao, extensao := porLocale[loc][0], porLocale[loc][1]
					cs, ce := porCharset[charset][0], porCharset[charset][1]
					switch {
					case r.RegularBytes[i] == 0x04 && r.RegularBytes[i+1] < 0x2B:
						extensao++
						ce++
					case r.RegularBytes[i] >= 0x2C && r.RegularBytes[i] <= 0x2F:
						secao++
						cs++
					}
					porLocale[loc] = [2]int{secao, extensao}
					porCharset[charset] = [2]int{cs, ce}
				}
				return nil
			})
		}
	}

	if totalAmostra == 0 {
		t.Skip("nenhum arquivo do corpus na amostra")
	}
	fmt.Printf("amostra: %d arquivos\n", totalAmostra)
	fmt.Printf("%-8s %-8s %-8s %s\n", "locale", "charset", "secao", "extensao")
	for _, loc := range common.SupportedLanguageCodes() {
		v, ok := porLocale[loc]
		if !ok || v[0]+v[1] == 0 {
			continue
		}
		fmt.Printf("%-8s %-8s %-8d %d\n", loc, ffxencoding.GetCharsetForLanguage(loc), v[0], v[1])
	}
	for cs, v := range porCharset {
		if v[0]+v[1] == 0 {
			continue
		}
		fmt.Printf("  total charset %s: secao=%d extensao=%d\n", cs, v[0], v[1])
	}
}

// TestCorpreservaTextoEncodingApesarDaForma: a garantia que o writer já dá
// e que NÃO pode quebrar com a correção da forma — o texto sobrevive ao
// encode/decode mesmo quando os bytes regravam diferente.
func TestCorpreservaTextoEncodingApesarDaForma(t *testing.T) {
	tree := fixtures.RequireTree(t, "FFX-2")
	if tree == "" {
		t.Skip("sem fixture")
	}
	if err := ffxencoding.PrepareVersionCharsets(common.GameVersionFFX2); err != nil {
		t.Fatal(err)
	}
	corpus := filepath.Join(tree, "ffx_ps2", "ffx2", "master", "new_chpc", "event", "obj_ps3", "ak", "akagi0400", "akagi0400.bin")
	raw, err := os.ReadFile(corpus)
	if err != nil {
		t.Skipf("arquivo do corpus ausente: %v", err)
	}
	rows, err := event.FromFieldStringData(raw, "ch", common.GameVersionFFX2)
	if err != nil {
		t.Skipf("fora do codec: %v", err)
	}

	divergentes := 0
	for _, r := range rows {
		if r == nil {
			continue
		}
		enc, eerr := converter.StringToBytes(r.GetRegularString(), "ch", common.GameVersionFFX2)
		if eerr != nil {
			continue
		}
		if !bytes.Equal(enc, r.RegularBytes) {
			divergentes++
		}
		// A garantia que importa: o texto volta igual.
		if back := converter.BytesToString(enc, "ch", common.GameVersionFFX2); back != r.GetRegularString() {
			t.Fatalf("round-trip semântico quebrado: %q -> %q", r.GetRegularString(), back)
		}
	}
	fmt.Printf("corpus akagi0400: %d/%d rows com bytes divergentes (texto preservado em todas)\n",
		divergentes, len(rows))
}
