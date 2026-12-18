// E2E do fluxo IO com o corpus LOCAL: busca em diretório pelos binários do
// codec events (stride 8) disponíveis em testData, por versão (FFX, FFX-2) e
// por localização (us, jp, ...) — o que estiver disponível, testa.
//
// Os binários do jogo são zona cinza e NÃO são commitados: neste ambiente sem
// a árvore, o teste pula (padrão do repo — "ambiente sem o jogo extraído").
// A garantia permanente do codec, independente de corpus, vem dos binários
// sintéticos (synthetic_roundtrip_test.go); este teste adiciona os casos
// reais — inclusive particularidades encontradas em traduções de terceiros
// que o dono do ambiente deixar na árvore.
//
// Por arquivo, a tríplice de asserção:
//
//  1. fidelidade por string — encode(decode(bytes)) == bytes nos dois lados
//     (regular e simplified), com o charset da localização do arquivo;
//  2. round-trip SEMÂNTICO — parse → EncodeLocalizedStrings (o writer real do
//     IO) → re-parse devolve as MESMAS strings, na mesma ordem;
//  3. ponto fixo — o arquivo que o writer gravou, relido e regravado, sai
//     byte a byte igual.
//
// NÃO se exige que o arquivo regravado seja idêntico ao original: o formato é
// uma gambiarra de ponteiros do PS2 e as otimizações de layout do writer
// (offsets compartilhados no dedupe de armazenamento) são aceitáveis. A
// garantia é sobre o CONTEÚDO — o resto se valida jogando.
//
// LIMITAÇÃO CONHECIDA (não corrigida, documentada): a asserção (1) —
// fidelidade de BYTES — não vale para alguns casos do corpus, porque o
// encoding tem slots repetidos com duas formas de gravar o mesmo slot e a
// forma varia por locale (o chinês tradicional usa a extensão 0x04;
// jp/kr/cn/us usam a seção). Ver docs/architecture.md ("Encoding do FFX e a
// limitação conhecida do CJK") e docs/plano-encoding-forma-ambigua.md. Por
// isso a asserção (1) pula: (a) o locale "ch" inteiro (o re-encode nunca
// casa byte a byte lá — a forma ambígua dos slots diverge os bytes, mas o
// texto é preservado), (b) rows que não são texto limpo (bytes interpretados como
// string, com {UNKOP}/{UNKDBLCHR}/<Missing>) e (c) o menu/model.bin (ambas
// as versões — tabela de dados, não texto). As asserções (2) e (3) — o que
// garante o CONTEÚDO — valem em todos os arquivos, inclusive nesses casos; a
// medição da ambiguidade mora em shape_alias_test.go.
package event_test

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/codecs/converter"
	ffxencoding "ffresources/internal/families/ffx/codecs/encoding"
	"ffresources/internal/families/ffx/codecs/event"
	"ffresources/internal/families/ffx/codecs/reader"
	"ffresources/internal/families/ffx/profile/common"
	testcommon "ffresources/testdata/ffx"
)

// codecDirs são os diretórios (sob a raiz de localização) lidos pelo codec
// events: eventos (event/), battle/btl (battletext, menumain, tuto0000),
// cloudsave e menu (menumain.bin, tutorial.msb). Fora deles — kernel,
// macrodic, encoding — é outro leitor, outro teste.
var codecDirs = []string{"event", filepath.Join("battle", "btl"), "cloudsave", "menu"}

type corpusArquivo struct {
	path    string
	loc     string
	charset string
	version common.GameVersion
	label   string
}

func TestCodecRoundTripCorpusDisponivel(t *testing.T) {
	arvores := []struct {
		version common.GameVersion
		dir     string
	}{
		{common.GameVersionFFX, "FFX"},
		{common.GameVersionFFX2, "FFX-2"},
	}

	testados := 0
	for _, arvore := range arvores {
		binRoot := testcommon.TreeFor(arvore.dir)
		if _, err := os.Stat(binRoot); err != nil {
			continue // árvore ausente: o que estiver disponível, testa
		}
		arquivos := coletarCorpus(t, binRoot, arvore.version)
		if len(arquivos) == 0 {
			continue
		}

		// Internals como o app: charsets embutidos + macros da própria
		// árvore (rows com {MCR} só re-codificam com a store carregada).
		prevRoot, prevMods := common.GameFilesRoot, common.DisableMods
		common.GameFilesRoot, common.DisableMods = binRoot, true
		t.Cleanup(func() {
			common.GameFilesRoot, common.DisableMods = prevRoot, prevMods
		})
		if err := ffxencoding.PrepareVersionCharsets(arvore.version); err != nil {
			t.Fatalf("%s: charsets: %v", arvore.dir, err)
		}
		if err := reader.PrepareVersion(arvore.version); err != nil {
			t.Fatalf("%s: internals (macros): %v", arvore.dir, err)
		}

		for _, arq := range arquivos {
			t.Run(arq.label, func(t *testing.T) {
				roundTripCorpusArquivo(t, arq)
			})
			testados++
		}
	}
	if testados == 0 {
		t.Skip("nenhum binário do codec events disponível em testData (binários do jogo não são commitados)")
	}
	t.Logf("corpus: %d arquivo(s) testado(s)", testados)
}

// coletarCorpus varre os diretórios do codec por localização presente na
// árvore, com o charset de cada uma (new_jppc lê com a tabela jp).
func coletarCorpus(t *testing.T, binRoot string, version common.GameVersion) []corpusArquivo {
	t.Helper()
	var out []corpusArquivo
	for _, loc := range common.SupportedLanguageCodes() {
		locRoot := filepath.Join(binRoot, filepath.FromSlash(common.GetLocalizationRootForVersion(version, loc)))
		if _, err := os.Stat(locRoot); err != nil {
			continue
		}
		charset := ffxencoding.GetCharsetForLanguage(loc)
		for _, dir := range codecDirs {
			root := filepath.Join(locRoot, filepath.FromSlash(dir))
			filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
				if err != nil {
					return err // raiz ausente: WalkDir já devolve nil no primeiro erro de raiz inexistente
				}
				if d.IsDir() {
					return nil
				}
				ext := strings.ToLower(filepath.Ext(path))
				if ext != ".bin" && ext != ".msb" {
					return nil
				}
				rel, _ := filepath.Rel(binRoot, path)
				out = append(out, corpusArquivo{
					path:    path,
					loc:     loc,
					charset: charset,
					version: version,
					label:   filepath.ToSlash(rel),
				})
				return nil
			})
		}
	}
	return out
}

func roundTripCorpusArquivo(t *testing.T, arq corpusArquivo) {
	raw, err := os.ReadFile(arq.path)
	if err != nil {
		t.Fatalf("ler: %v", err)
	}
	rows, err := event.FromFieldStringData(raw, arq.charset, arq.version)
	if err != nil {
		t.Skipf("fora do codec events: %v", err)
	}
	if len(rows) == 0 {
		t.Skip("tabela sem rows")
	}

	// Os ponteiros do formato são uint16: arquivo cujo conteúdo não cabe no
	// espaço de endereçamento está fora do codec por construção — o jogo não
	// consegue endereçar strings além de 0xFFFF, e o round-trip aqui não
	// tem o que validar (ex.: crcr0000 do FFX-2, conhecidamente quebrado).
	if contentOffset := len(rows) * 8; len(raw)-contentOffset > 0xFFFF-contentOffset {
		t.Skipf("conteúdo além do limite uint16 dos ponteiros (%d bytes)", len(raw))
	}

	// (1) fidelidade por string: encode(decode(bytes)) == bytes — só onde o
	// encoding é não ambíguo (ver o LIMITAÇÃO CONHECIDA no topo do arquivo):
	// o locale "ch" grava a janela 0x410..0x43F com a forma extensão e o
	// encoder emite a forma seção; rows de lixo (não texto limpo) não têm
	// garantia de byte a byte; e o menu/model.bin é TABELA DE DADOS, não
	// texto (suas rows caem na janela ambígua 0xD0..0xFF e em bytes de
	// tabela). Nas exceções, (2) e (3) continuam valendo.
	byteExact := arq.loc != "ch" && !isDataTableCorpus(arq.label)
	for i, f := range rows {
		if f == nil {
			t.Fatalf("row %d nil", i)
		}
		if !byteExact || !isCleanTextFieldString(f) {
			continue
		}
		if enc, err := converter.StringToBytes(f.GetRegularString(), arq.charset, arq.version); err != nil {
			t.Errorf("row %d: encode regular: %v (%q)", i, err, f.GetRegularString())
		} else if !bytes.Equal(enc, f.RegularBytes) {
			t.Errorf("row %d: encode(decode(bytes)) != bytes (regular): %q", i, f.GetRegularString())
		}
		if enc, err := converter.StringToBytes(f.GetSimplifiedString(), arq.charset, arq.version); err != nil {
			t.Errorf("row %d: encode simplified: %v (%q)", i, err, f.GetSimplifiedString())
		} else if !bytes.Equal(enc, f.SimplifiedBytes) {
			t.Errorf("row %d: encode(decode(bytes)) != bytes (simplified): %q", i, f.GetSimplifiedString())
		}
	}

	// (2) round-trip semântico pelo writer real do IO: as strings que o
	// jogo lê não mudam.
	locals := make([]*event.LocalizedFieldStringObject, 0, len(rows))
	for _, f := range rows {
		locals = append(locals, event.NewLocalizedFieldStringObjectWithContent(arq.loc, f))
	}
	enc, err := event.EncodeLocalizedStrings(locals, arq.loc, arq.version)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	rows2, err := event.FromFieldStringData(enc, arq.charset, arq.version)
	if err != nil {
		t.Fatalf("releitura do regravado: %v", err)
	}
	if len(rows) != len(rows2) {
		t.Fatalf("contagem de rows mudou: %d -> %d", len(rows), len(rows2))
	}
	for i := range rows {
		if rows[i].GetRegularString() != rows2[i].GetRegularString() {
			t.Errorf("row %d: regular mudou no round-trip:\n antes: %q\n depois: %q",
				i, rows[i].GetRegularString(), rows2[i].GetRegularString())
		}
		if rows[i].GetSimplifiedString() != rows2[i].GetSimplifiedString() {
			t.Errorf("row %d: simplified mudou no round-trip:\n antes: %q\n depois: %q",
				i, rows[i].GetSimplifiedString(), rows2[i].GetSimplifiedString())
		}
	}

	// (3) ponto fixo: regravar o regravado sai byte a byte igual.
	locals2 := make([]*event.LocalizedFieldStringObject, 0, len(rows2))
	for _, f := range rows2 {
		locals2 = append(locals2, event.NewLocalizedFieldStringObjectWithContent(arq.loc, f))
	}
	enc2, err := event.EncodeLocalizedStrings(locals2, arq.loc, arq.version)
	if err != nil {
		t.Fatalf("re-encode: %v", err)
	}
	if !bytes.Equal(enc, enc2) {
		i := 0
		for i < len(enc) && i < len(enc2) && enc[i] == enc2[i] {
			i++
		}
		t.Errorf("ponto fixo violado: 1º save=%d bytes, 2º save=%d, 1º desvio em %#x", len(enc), len(enc2), i)
	}
}

// isCleanTextFieldString diz se a row é texto limpo — sem operadores
// desconhecidos nem macro ausente. Rows de lixo (bytes de tabela interpretados
// como string, o caso das rows do menu/model.bin) decodificam em tokens
// {UNKOP}/{UNKDBLCHR}/<Missing> e não têm garantia de re-encode byte a byte.
func isCleanTextFieldString(f *event.FieldString) bool {
	for _, s := range []string{f.GetRegularString(), f.GetSimplifiedString()} {
		if strings.Contains(s, "{UNKOP") || strings.Contains(s, "{UNKDBLCHR") || strings.Contains(s, "<Missing>") {
			return false
		}
	}
	return true
}

// isDataTableCorpus diz se o arquivo do corpus é TABELA DE DADOS, não texto:
// o menu/model.bin (ambas as versões) tem cells que caem na janela ambígua
// 0xD0..0xFF (o jogo grava a forma seção, o encoder emite byte único) e rows
// de bytes de tabela — a fidelidade de bytes não é garantia que o arquivo
// mereça (ver docs/plano-encoding-forma-ambigua.md). O codec o lê para
// cobertura, mas a asserção (1) não se aplica a ele.
func isDataTableCorpus(label string) bool {
	return strings.HasSuffix(strings.ToLower(filepath.ToSlash(label)), "menu/model.bin")
}
