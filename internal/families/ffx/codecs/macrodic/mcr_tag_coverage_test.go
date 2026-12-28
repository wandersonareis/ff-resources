package macrodic_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/codecs/converter"
	ffxencoding "ffresources/internal/families/ffx/codecs/encoding"
	"ffresources/internal/families/ffx/codecs/macrodic"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/datastore"
	"ffresources/testdata/fixtures"
)

// ============================================================================
// Cobertura encode/decode da tag MCR ({MCR:sXX:lYY}) sobre o macrodic.
//
// O que a tag significa (contrato do formato, ver converter/string_to_bytes.go
// macroBytes e converter/string_bytes.go writeMacro):
//
//   - sXX = SEÇÃO  = byte alto da chave flat do dicionário (idx / 0x100).
//     Fisicamente é o chunk do container, MAS um chunk com mais de 256 entradas
//     transborda: as entradas 256.. ocupam a seção seguinte (idx = chunk*0x100+j
//     passa de 0x?FF para 0x?(?+1)00). Ex.: o chunk 11 do FFX (349 entradas)
//     ocupa s0B (linhas 0..255) + s0C (linhas 0..92).
//   - lYY = CAMADA/linha = byte baixo da chave (idx % 0x100), 0x00..0xFF.
//
// Encoding (tag → bytes do jogo):  [0x13+seção, 0x30+linha]
//   - linha 0x00..0xCF → byte 0x30..0xFF (direto);
//   - linha 0xD0..0xFF → byte 0x00..0x2F (estoura o uint8 e volta a decair —
//     a decode refaz o caminho inverso com a mesma aritmética modular, então o
//     par seção/linha retorna EXATO). O dicionário real USA essa faixa
//     (s0B/s09/s0D do FFX-2 têm 256 linhas cada).
//
// Decode (bytes → tag): seção = byte1-0x13, linha = byte2-0x30 (módulo 256).
//   - seção 0x00 NÃO é MCR: o byte 0x13 é o comando de speaker (PC);
//   - seção ≥ 0x10 NÃO é MCR: o byte 0x23 é o comando de key item (KEY);
//   - a faixa MCR válida é seção 0x01..0x0F (bytes 0x14..0x22).
//
// Os testes abaixo provam o algoritmo atual de conversão de forma MECÂNICA
// (enumerando as possibilidades do dicionário / o espaço de endereços), e não
// por conversão de bytes de um binário de texto — por isso NENHUM valor deve
// retornar <Missing>: tudo que é enumerado existe no dicionário carregado.
// ============================================================================

// mcrCanonicalTag monta a tag MCR na forma canônica que o decoder emite
// (sempre %02X maiúsculo), para comparação exata no round-trip.
func mcrCanonicalTag(section, line int) string {
	return mcrTagPrefix(section, line) + "}"
}

// mcrTagPrefix é o prefixo canônico da tag MCR SEM o fechador — exatamente o
// que o decoder escreve antes do payload (`{MCR:s%02X:l%02X`, ver writeMacro).
func mcrTagPrefix(section, line int) string {
	return fmt.Sprintf("{MCR:s%02X:l%02X", section, line)
}

// mcrRawBytes devolve os bytes do jogo que o encoder deve produzir para um par
// seção/linha: [0x13+seção, (0x30+linha) mod 256].
func mcrRawBytes(section, line int) []byte {
	return []byte{byte(0x13 + section), byte(0x30 + line)}
}

// mcrValue é um valor endereçável do dicionário: a seção/camada canônicas
// derivadas da chave flat (idx = seção*0x100 + linha).
type mcrValue struct {
	section int
	line    int
}

// enumerateMacroDicValues percorre MECANICAMENTE as possibilidades do
// dicionário: cada chunk válido do container e cada uma das suas entradas. A
// chave flat é chunk*0x100+índice (a mesma de GetMapObjects/PublishStrings), e
// seção/camada derivam dela — então um chunk com >256 entradas aparece nas duas
// seções que ocupa.
func enumerateMacroDicValues(c *macrodic.MacroDictionaryBinaryFile) []mcrValue {
	files, err := c.Files()
	if err != nil {
		return nil
	}
	var out []mcrValue
	for _, f := range files {
		if f == nil {
			continue
		}
		for j, seg := range f.Segments {
			if seg == nil {
				continue
			}
			key := f.Index*0x100 + j
			out = append(out, mcrValue{section: key / 0x100, line: key % 0x100})
		}
	}
	return out
}

// snapshotMacros / restoreMacros isolam o datastore global deste teste (o
// pacote compartilha o singleton entre os arquivos de teste).
func snapshotMacros(env *common.Env, version common.GameVersion) map[int]datastore.IGlobalLocalizedMacroStringObject {
	snap := map[int]datastore.IGlobalLocalizedMacroStringObject{}
	datastore.StoreFor(env).GetMacros(version).ForEach(func(idx int, m datastore.IGlobalLocalizedMacroStringObject) {
		snap[idx] = m
	})
	return snap
}

func restoreMacros(env *common.Env, version common.GameVersion, snap map[int]datastore.IGlobalLocalizedMacroStringObject) {
	ds := datastore.StoreFor(env)
	ds.ClearMacros(version)
	for idx, m := range snap {
		if m != nil {
			ds.SetMacro(version, idx, m)
		}
	}
}

// maxReportedFailures limita o relatório para não explodir a saída nos loops
// mecânicos de dezenas de milhares de casos.
const maxReportedFailures = 25

type failureRecorder struct {
	failures []string
	total    int
}

func (fr *failureRecorder) add(format string, args ...any) {
	fr.total++
	if len(fr.failures) < maxReportedFailures {
		fr.failures = append(fr.failures, fmt.Sprintf(format, args...))
	}
}

func (fr *failureRecorder) report(t *testing.T, context string) {
	t.Helper()
	if len(fr.failures) == 0 {
		return
	}
	b := strings.Builder{}
	b.WriteString(context)
	b.WriteString(": ")
	b.WriteString(fmt.Sprint(fr.total))
	b.WriteString(" falha(s); primeiras:\n")
	for _, f := range fr.failures {
		b.WriteString("  - ")
		b.WriteString(f)
		b.WriteString("\n")
	}
	t.Error(b.String())
}

// ----------------------------------------------------------------------------
// PARTE A — prova mecânica do ALGORITMO de conversão em todo o espaço de
// endereços MCR endereçável (seções 0x01..0x0F × camadas 0x00..0xFF), para
// todos os idiomas. Não depende de fixture nem de dicionário carregado: com o
// datastore de macros vazio (HasMacros=false) o decoder emite a tag sem
// payload, então o round-trip tag→bytes→tag é EXATO e <Missing> é impossível.
// ----------------------------------------------------------------------------
func TestMCRTagRoundTripFullAddressSpace(t *testing.T) {
	const (
		minSection = 0x01 // byte 0x14 (0x13 é PC)
		maxSection = 0x0F // byte 0x22 (0x23 é KEY)
		minLine    = 0x00
		maxLine    = 0xFF // inclui a faixa de wrap 0xD0..0xFF
	)

	for _, version := range []common.GameVersion{common.GameVersionFFX, common.GameVersionFFX2} {
		env := macroTestEnv(version)
		// HasMacros=false é pré-condição do round-trip exato: esvazia os macros
		// da versão e restaura ao final.
		snap := snapshotMacros(env, version)
		datastore.StoreFor(env).ClearMacros(version)
		t.Cleanup(func() { restoreMacros(env, version, snap) })

		if datastore.StoreFor(env).IsEmpty(version) {
			t.Fatalf("%s: macros não esvaziados (HasMacros=true)", version)
		}

		for _, loc := range common.SupportedLanguageCodes() {
			fr := &failureRecorder{}
			checked := 0
			for sec := minSection; sec <= maxSection; sec++ {
				for line := minLine; line <= maxLine; line++ {
					checked++
					tag := mcrCanonicalTag(sec, line)

					// Encode: tag → bytes. O payload (ausente aqui) é irrelevante;
					// os bytes devem ser exatamente [0x13+sec, 0x30+line].
					enc, err := converter.StringToBytes(tag, loc, version)
					if err != nil {
						fr.add("encode %q (%s): %v", tag, loc, err)
						continue
					}
					want := mcrRawBytes(sec, line)
					if len(enc) != len(want) || enc[0] != want[0] || enc[1] != want[1] {
						fr.add("encode %q (%s) = % X, queria % X", tag, loc, enc, want)
					}

					// Decode: bytes → tag. Sem dicionário, sai a tag nua e exata.
					dec := converter.BytesToString(env, enc, loc, version)
					if dec != tag {
						fr.add("decode % X (%s) = %q, queria %q", enc, loc, dec, tag)
					}
					if strings.Contains(dec, "Missing") {
						fr.add("decode % X (%s) contém <Missing>: %q", enc, loc, dec)
					}
				}
			}
			fr.report(t, fmt.Sprintf("%s/%s (%d combinações)", version, loc, checked))
		}
	}
}

// ----------------------------------------------------------------------------
// PARTE B — todos os valores DISPONÍVEIS no macrodic de cada idioma: enumera as
// possibilidades do dicionário (chunk×entrada → seção/camada), publica o
// dicionário no datastore e verifica que cada valor (a) encode para os bytes
// corretos, (b) a tag com payload encode para os MESMOS bytes (payload é
// display), e (c) o decode dos bytes devolve a seção/camada originais com
// payload resolvido — NUNCA <Missing>, pois todo valor enumerado existe.
// ----------------------------------------------------------------------------
func TestMCRTagDictionaryValuesRoundTrip(t *testing.T) {
	root := fixtures.Root()
	if root == "" {
		t.Skip("fixtures de macrodic indisponíveis (aponte FFX_TESTDATA_ROOT ou extraia o container — ver AGENTS.md)")
	}

	for _, version := range []common.GameVersion{common.GameVersionFFX, common.GameVersionFFX2} {
		vpath := common.VersionPathName(version) // "ffx" / "ffx2"
		env := macroTestEnv(version)

		// Charsets embutidos (sem I/O) para o payload do decode resolver texto
		// de verdade; isola o estado global do pacote.
		charSnap := snapshotCharMaps()
		if err := ffxencoding.PrepareVersionCharsets(version); err != nil {
			t.Fatalf("%s: charsets: %v", version, err)
		}
		t.Cleanup(func() { restoreCharMaps(charSnap) })

		macroSnap := snapshotMacros(env, version)
		t.Cleanup(func() { restoreMacros(env, version, macroSnap) })

		for _, loc := range common.SupportedLanguageCodes() {
			rel := filepath.Join("ffx_ps2", vpath, "master", "new_"+loc+"pc", "menu", "macrodic.dcp")
			raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
			if err != nil {
				// Idioma sem macrodic nesta árvore: pula (regra do repo — nunca
				// falhar por fixture ausente).
				t.Logf("%s/%s: sem macrodic (%v)", version, loc, err)
				continue
			}
			container, err := macrodic.NewMacroDictionaryBinaryFileFromBytes(env, raw, loc, version)
			if err != nil {
				t.Fatalf("%s/%s: parse do macrodic: %v", version, loc, err)
			}

			values := enumerateMacroDicValues(container)
			if len(values) == 0 {
				t.Errorf("%s/%s: dicionário sem valores enumeráveis", version, loc)
				continue
			}

			// Publica SOMENTE este idioma: cada valor enumerado passa a ter
			// conteúdo em `loc`, então o decode com `loc` resolve (sem Missing).
			datastore.StoreFor(env).ClearMacros(version)
			if err := container.PublishStrings(); err != nil {
				t.Errorf("%s/%s: PublishStrings: %v", version, loc, err)
			}

			fr := &failureRecorder{}
			unaddressable := 0
			for _, v := range values {
				// Seção fora da faixa MCR (0x00 é PC, ≥0x10 é KEY) não é
				// endereçável por tag — não deve ocorrer no dado real, mas se
				// ocorrer é uma descoberta, não um round-trip.
				if v.section < 0x01 || v.section > 0x0F {
					unaddressable++
					continue
				}
				tag := mcrCanonicalTag(v.section, v.line)
				want := mcrRawBytes(v.section, v.line)

				// (a) encode da tag nua.
				enc, err := converter.StringToBytes(tag, loc, version)
				if err != nil {
					fr.add("encode %q: %v", tag, err)
				} else if len(enc) != 2 || enc[0] != want[0] || enc[1] != want[1] {
					fr.add("encode %q = % X, queria % X", tag, enc, want)
				}

				// (b) encode com payload seguro DENTRO das chaves: o payload é
				// display, os bytes têm de ser os MESMOS da tag nua.
				withPayload := mcrTagPrefix(v.section, v.line) + `:"Macro"}`
				encP, err := converter.StringToBytes(withPayload, loc, version)
				if err != nil {
					fr.add("encode %q: %v", withPayload, err)
				} else if len(encP) != 2 || encP[0] != want[0] || encP[1] != want[1] {
					fr.add("encode %q = % X, queria % X (payload alterou os bytes?)", withPayload, encP, want)
				}

				// (c) decode dos bytes crus: seção/camada originais + payload
				// resolvido (prefixo `{MCR:sXX:lYY:"`), jamais <Missing>.
				dec := converter.BytesToString(env, want, loc, version)
				prefix := mcrTagPrefix(v.section, v.line) + `:"`
				if !strings.HasPrefix(dec, prefix) {
					fr.add("decode s%02X:l%02X (% X) = %q, queria prefixo %q",
						v.section, v.line, want, dec, prefix)
					continue
				}
				if strings.Contains(dec, "<Missing>") {
					fr.add("decode s%02X:l%02X devolveu <Missing>: %q", v.section, v.line, dec)
				}
			}

			status := "OK"
			if fr.total > 0 || unaddressable > 0 {
				status = "FALHA"
			}
			t.Logf("%s/%s: %d valores, %d endereçáveis, %d não endereçáveis → %s",
				version, loc, len(values), len(values)-unaddressable, unaddressable, status)
			if unaddressable > 0 {
				t.Errorf("%s/%s: %d valor(es) fora da faixa de seção MCR (0x01..0x0F) — não endereçáveis por tag",
					version, loc, unaddressable)
			}
			fr.report(t, fmt.Sprintf("%s/%s", version, loc))
		}
	}
}

// ----------------------------------------------------------------------------
// Fronteiras do espaço de endereços: confirma (a) a faixa de seção MCR válida
// 0x01..0x0F e (b) que a faixa de camada 0x00..0xFF volta exata (inclusive a
// região de wrap 0xD0..0xFF, cujos bytes caem em 0x00..0x2F). Seções 0x00 e
// ≥0x10 colidem com PC/KEY e NÃO devem voltar como MCR — documenta o limite
// atual do algoritmo para que uma mudança no range seja detectada.
// ----------------------------------------------------------------------------
func TestMCRTagAddressableRangeBoundaries(t *testing.T) {
	version := common.GameVersionFFX
	env := macroTestEnv(version)
	snap := snapshotMacros(env, version)
	datastore.StoreFor(env).ClearMacros(version)
	t.Cleanup(func() { restoreMacros(env, version, snap) })

	t.Run("secao_invalida_nao_vira_mcr", func(t *testing.T) {
		// s00 → byte 0x13 (PC) e s10 → byte 0x23 (KEY): o decode não devolve MCR.
		for _, sec := range []int{0x00, 0x10, 0x11} {
			tag := mcrCanonicalTag(sec, 0x00)
			enc, err := converter.StringToBytes(tag, "us", version)
			if err != nil {
				t.Fatalf("encode %q: %v", tag, err)
			}
			dec := converter.BytesToString(env, enc, "us", version)
			if strings.HasPrefix(dec, "{MCR:") {
				t.Errorf("seção 0x%02X (bytes % X) decodificou como MCR %q — colisão não documentada", sec, enc, dec)
			}
		}
	})

	t.Run("camada_wrap_retorna_exata", func(t *testing.T) {
		// Camadas 0xD0..0xFF codificam em bytes 0x00..0x2F e voltam exatas.
		for _, line := range []int{0x00, 0xCF, 0xD0, 0xD1, 0xFE, 0xFF} {
			tag := mcrCanonicalTag(0x0B, line)
			enc, err := converter.StringToBytes(tag, "us", version)
			if err != nil {
				t.Fatalf("encode %q: %v", tag, err)
			}
			want := mcrRawBytes(0x0B, line)
			if enc[0] != want[0] || enc[1] != want[1] {
				t.Fatalf("encode %q = % X, queria % X", tag, enc, want)
			}
			if dec := converter.BytesToString(env, enc, "us", version); dec != tag {
				t.Errorf("round-trip camada 0x%02X: %q, queria %q (bytes % X)", line, dec, tag, enc)
			}
		}
	})
}

// ----------------------------------------------------------------------------
// Caracterização dos DOIS mecanismos não óbvios do algoritmo, sobre o dado real:
//
//  1. Camada com wrap: um chunk com 256 entradas ocupa camadas 0x00..0xFF; as
//     camadas 0xD0..0xFF codificam o byte de camada em 0x00..0x2F (0x30+linha
//     estoura o uint8). O byte 0x00 (camada 0xD0) é também o terminador de
//     string — só volta inteiro porque o decoder consome o byte seguinte à
//     seção como argumento do MCR (d.arg()) ANTES de checar terminador.
//
//  2. Chunk multi-seção: um chunk com mais de 256 entradas tem chaves
//     chunk*0x100+j que passam de 0x?FF para 0x?(?+1)00 — as entradas além de
//     255 caem na SEÇÃO IMEDIATAMENTE SEGUINTE (que pode até estar vazia no
//     container). Ex.: chunk 11 do FFX (349 entradas) = s0B (256) + s0C (93).
//
// O teste localiza os chunks de overflow no macrodic real, confirma a divisão
// em duas seções e que TODOS os seus valores (inclusive a seção de transbordo e
// a faixa de wrap) round-trip com o dicionário publicado.
// ----------------------------------------------------------------------------
func TestMacroDicMultiSectionChunksAndWrap(t *testing.T) {
	root := fixtures.Root()
	if root == "" {
		t.Skip("fixtures de macrodic indisponíveis (aponte FFX_TESTDATA_ROOT — ver AGENTS.md)")
	}

	for _, version := range []common.GameVersion{common.GameVersionFFX, common.GameVersionFFX2} {
		vpath := common.VersionPathName(version)
		env := macroTestEnv(version)
		charSnap := snapshotCharMaps()
		if err := ffxencoding.PrepareVersionCharsets(version); err != nil {
			t.Fatalf("%s: charsets: %v", version, err)
		}
		t.Cleanup(func() { restoreCharMaps(charSnap) })
		macroSnap := snapshotMacros(env, version)
		t.Cleanup(func() { restoreMacros(env, version, macroSnap) })

		// Usa um idioma com macrodic disponível (a estrutura de chunks é a
		// mesma entre idiomas da mesma versão).
		loc := ""
		for _, cand := range common.SupportedLanguageCodes() {
			rel := filepath.Join("ffx_ps2", vpath, "master", "new_"+cand+"pc", "menu", "macrodic.dcp")
			if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err == nil {
				loc = cand
				break
			}
		}
		if loc == "" {
			t.Logf("%s: nenhum macrodic disponível; pulando caracterização", version)
			continue
		}

		rel := filepath.Join("ffx_ps2", vpath, "master", "new_"+loc+"pc", "menu", "macrodic.dcp")
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("%s/%s: ler macrodic: %v", version, loc, err)
		}
		container, err := macrodic.NewMacroDictionaryBinaryFileFromBytes(env, raw, loc, version)
		if err != nil {
			t.Fatalf("%s/%s: parse: %v", version, loc, err)
		}
		datastore.StoreFor(env).ClearMacros(version)
		if err := container.PublishStrings(); err != nil {
			t.Fatalf("%s/%s: publish: %v", version, loc, err)
		}

		files, err := container.Files()
		if err != nil {
			t.Fatalf("%s: Files: %v", version, err)
		}
		overflowFound := 0
		for _, f := range files {
			if f == nil || len(f.Segments) <= 0x100 {
				continue // chunk de até 256 entradas: uma seção só
			}
			overflowFound++
			// Chunk com >256 entradas: as chaves ocupam a seção do chunk e a
			// seguinte (chunk*0x100+j ultrapassa 0x?FF quando j >= 256).
			baseSec := f.Index
			sections := map[int]int{} // seção → nº de valores
			wrapValues := 0
			for j := range f.Segments {
				key := f.Index*0x100 + j
				sec, line := key/0x100, key%0x100
				sections[sec]++
				if line >= 0xD0 {
					wrapValues++
				}
				// Cada valor round-tripa: encode da tag → bytes → decode devolve
				// a MESMA seção/camada (payload resolvido, sem Missing).
				tag := mcrCanonicalTag(sec, line)
				enc, err := converter.StringToBytes(tag, loc, version)
				if err != nil {
					t.Errorf("%s/%s chunk %d j=%d: encode %q: %v", version, loc, f.Index, j, tag, err)
					continue
				}
				want := mcrRawBytes(sec, line)
				if enc[0] != want[0] || enc[1] != want[1] {
					t.Errorf("%s/%s chunk %d j=%d: encode %q = % X, queria % X", version, loc, f.Index, j, tag, enc, want)
				}
				dec := converter.BytesToString(env, want, loc, version)
				if prefix := mcrTagPrefix(sec, line) + `:"`; !strings.HasPrefix(dec, prefix) {
					t.Errorf("%s/%s chunk %d j=%d (s%02X:l%02X): decode = %q, queria prefixo %q",
						version, loc, f.Index, j, sec, line, dec, prefix)
				}
			}
			// A divisão em seções tem de ser exatamente {chunk, chunk+1, ...}
			// contíguos a partir da seção do chunk.
			t.Logf("%s/%s: chunk %d com %d entradas ocupa seções %v (valores em wrap 0xD0..0xFF: %d)",
				version, loc, f.Index, len(f.Segments), sortedKeys(sections), wrapValues)
			for sec := range sections {
				if sec < baseSec || sec > baseSec+1 {
					t.Errorf("%s/%s: chunk %d com seção inesperada 0x%02X (esperado 0x%02X..0x%02X)",
						version, loc, f.Index, sec, baseSec, baseSec+1)
				}
			}
			if _, ok := sections[baseSec+1]; !ok {
				t.Errorf("%s/%s: chunk %d (%d entradas) deveria ter valores na seção 0x%02X",
					version, loc, f.Index, len(f.Segments), baseSec+1)
			}
		}
		if overflowFound == 0 {
			t.Logf("%s: nenhum chunk com >256 entradas neste macrodic (nada a caracterizar)", version)
		}
	}
}

func sortedKeys(m map[int]int) []int {
	out := make([]int, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	// ordenação simples por valor (poucos elementos)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j-1] > out[j]; j-- {
			out[j-1], out[j] = out[j], out[j-1]
		}
	}
	return out
}
