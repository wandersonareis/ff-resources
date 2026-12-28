package converter_test

import (
	"errors"
	"sort"
	"testing"

	"ffresources/internal/families/ffx/codecs/converter"
	"ffresources/internal/families/ffx/codecs/encoding"
	"ffresources/internal/families/ffx/profile/common"
)

// TestCharsetEncodeDecodeRoundTrip percorre TODOS os runas de TODAS as tabelas
// de encoding (ch/cn/jp/kr/us/default × FFX/FFX2 — tabelas embutidas, sem
// fixture) e garante o contrato do encode:
//
//	CharToBytes(r) ou falha com ErrSlotUnencodable (slot morto), ou produz
//	bytes que BytesToString devolve ao runa original.
//
// Nunca pode corromper em silêncio: um rune cujo slot canônico está fora do
// alcance codificável (> 0x84F, ver maxEncodableCode) tem de falhar alto —
// antes disso, 額/樹/獎… do FFX2_ch saíam como "懼"+pontuação.
func TestCharsetEncodeDecodeRoundTrip(t *testing.T) {
	versions := []common.GameVersion{common.GameVersionFFX, common.GameVersionFFX2}
	charsets := common.Charsets // ch, cn, jp, kr, us, default

	for _, version := range versions {
		if err := ffxencoding.PrepareVersionCharsets(version); err != nil {
			t.Fatalf("PrepareVersionCharsets(%v): %v", version, err)
		}
		for _, charset := range charsets {
			c2b := ffxencoding.GetCharToByteMap(version, charset)
			if len(c2b) == 0 {
				t.Fatalf("charset vazio: version=%v charset=%s", version, charset)
			}
			roundTripped, unencodable := 0, 0
			for r, slot := range c2b {
				bs, err := converter.CharToBytes(r, charset, version)
				if err != nil {
					// Único erro aceitável aqui é slot morto; erro de
					// configuração (charset/versão) seria bug do teste.
					if !errors.Is(err, converter.ErrSlotUnencodable) {
						t.Errorf("version=%v charset=%s rune %q (U+%04X) slot 0x%02X: erro inesperado: %v",
							version, charset, string(r), r, slot, err)
					} else {
						unencodable++
					}
					continue
				}
				// Encode com sucesso tem de round-trippar limpo (sem token,
				// sem troca de runa) — o canônico decodifica ao próprio runa.
				raw := make([]byte, len(bs))
				for i, b := range bs {
					raw[i] = byte(b)
				}
				if got := converter.BytesToString(converterTestEnv(), raw, charset, version); got != string(r) {
					t.Errorf("version=%v charset=%s rune %q (U+%04X) slot 0x%02X: round-trip corrompeu → %q",
						version, charset, string(r), r, slot, got)
				} else {
					roundTripped++
				}
			}
			t.Logf("version=%v charset=%s: %d round-trip OK, %d slot morto", version, charset, roundTripped, unencodable)
		}
	}
}

// TestDeadSlotCharsUnencodable fixa o caso conhecido: o FFX2_ch termina em
// 37 slots mortos (0x850..0x874) e seus runas canônicos têm de falhar com
// ErrSlotUnencodable, não corromper. (FFX2_cn também tem slots mortos, mas os
// runas 柜/厅/廊 têm canônico vivo — não entram aqui.)
func TestDeadSlotCharsUnencodable(t *testing.T) {
	if err := ffxencoding.PrepareVersionCharsets(common.GameVersionFFX2); err != nil {
		t.Fatalf("PrepareVersionCharsets: %v", err)
	}
	// Amostra dos 37 runas de slot morto do FFX2_ch (ver scripts/cjk_encoding_audit bounds).
	dead := []rune{'譽', '脈', '富', '額', '譬', '姑', '娘', '愚', '蠢', '灌', '鼓', '乾', '獎', '樹', '倫', '脅'}
	for _, r := range dead {
		_, err := converter.CharToBytes(r, "ch", common.GameVersionFFX2)
		if !errors.Is(err, converter.ErrSlotUnencodable) {
			t.Errorf("rune %q (U+%04X) deveria ser ErrSlotUnencodable no FFX2 ch, got err=%v", string(r), r, err)
		}
	}
	// Controles: runas de slot vivo round-tripiam.
	for _, r := range []rune{'中', '文', '字', '後', '回'} {
		bs, err := converter.CharToBytes(r, "ch", common.GameVersionFFX2)
		if err != nil {
			t.Errorf("rune %q (U+%04X) deveria codificar, got err=%v", string(r), r, err)
			continue
		}
		raw := make([]byte, len(bs))
		for i, b := range bs {
			raw[i] = byte(b)
		}
		if got := converter.BytesToString(converterTestEnv(), raw, "ch", common.GameVersionFFX2); got != string(r) {
			t.Errorf("rune %q round-trip corrompeu → %q", string(r), got)
		}
	}
}

// TestTextoInteiroDoCharsetRoundTrip: a garantia de NÍVEL DE TEXTO do encode
// CJK — a tabela inteira de um charset como UM texto só round-tripia por
// encode→decode→mesmo texto. Não exige fidelidade de byte (a forma ambígua do
// ch na janela 0x410..0x43F muda bytes, não glifo): exige que a ÚNICA perda de
// texto seja os slots mortos conhecidos (ErrSlotUnencodable). Nos charsets sem
// slot morto (ch/cn/jp/kr do FFX e jp/kr/cn do FFX-2) a asserção é round-trip
// perfeito.
//
// Runas de sintaxe de tag ('{', '}' e '\n') ficam de fora: a sintaxe de tags é
// coberta pelos testes do converter/macrodic, não pelo round-trip de glifo.
func TestTextoInteiroDoCharsetRoundTrip(t *testing.T) {
	charsets := []string{"ch", "cn", "jp", "kr"}
	versions := []common.GameVersion{common.GameVersionFFX, common.GameVersionFFX2}

	for _, version := range versions {
		if err := ffxencoding.PrepareVersionCharsets(version); err != nil {
			t.Fatalf("PrepareVersionCharsets(%v): %v", version, err)
		}
		for _, charset := range charsets {
			c2b := ffxencoding.GetCharToByteMap(version, charset)
			if len(c2b) == 0 {
				t.Fatalf("charset vazio: version=%v charset=%s", version, charset)
			}

			var texto []rune
			esperados := map[rune]bool{} // perdas esperadas: slots mortos
			for r := range c2b {
				if r == '\n' || r == '{' || r == '}' {
					continue
				}
				texto = append(texto, r)
				if _, err := converter.CharToBytes(r, charset, version); err != nil {
					// Slot morto (ErrSlotUnencodable): o encode de texto inteiro
					// também o pula — perda esperada, não corrupção.
					esperados[r] = true
				}
			}
			sort.Slice(texto, func(i, j int) bool { return texto[i] < texto[j] })

			bs, err := converter.StringToBytes(string(texto), charset, version)
			if err != nil {
				t.Fatalf("version=%v charset=%s: StringToBytes: %v", version, charset, err)
			}
			got := converter.BytesToString(converterTestEnv(), bs, charset, version)

			// Perdas reais: runas do texto ausentes no round-trip (por contagem).
			restam := map[rune]int{}
			for _, r := range got {
				restam[r]++
			}
			perdidos := map[rune]bool{}
			for _, r := range texto {
				if restam[r] > 0 {
					restam[r]--
				} else {
					perdidos[r] = true
				}
			}

			if !runasSetIguais(perdidos, esperados) {
				t.Errorf("version=%v charset=%s: perdas de texto %v != slots mortos esperados %v",
					version, charset, runasOrdenadas(perdidos), runasOrdenadas(esperados))
				continue
			}
			t.Logf("version=%v charset=%s: %d runas, %d perda(s) esperada(s) — round-trip de texto OK",
				version, charset, len(texto), len(esperados))
		}
	}
}

// TestForaDoCharsetCaiSemCorromperOTexto: runa fora da tabela (ErrCharNotFound)
// é PULO com log — o texto perde só o runa desconhecido e o resto round-tripia
// intacto. É o limite real do encode CJK: o font do jogo não tem glifo para
// runa fora da tabela, então não existe codificação válida (não é falha de
// round-trip nem corrupção silenciosa).
func TestForaDoCharsetCaiSemCorromperOTexto(t *testing.T) {
	charset := "ch"
	for _, version := range []common.GameVersion{common.GameVersionFFX, common.GameVersionFFX2} {
		if err := ffxencoding.PrepareVersionCharsets(version); err != nil {
			t.Fatalf("PrepareVersionCharsets(%v): %v", version, err)
		}
		c2b := ffxencoding.GetCharToByteMap(version, charset)

		// Um runa vivo que ESTÁ no charset.
		var dentro rune
		for r := range c2b {
			if r == '\n' || r == '{' || r == '}' {
				continue
			}
			if _, err := converter.CharToBytes(r, charset, version); err == nil {
				dentro = r
				break
			}
		}
		if dentro == 0 {
			t.Skipf("version=%v charset=%s: sem runa vivo — cenário impossível", version, charset)
		}

		// Um runa que NÃO está no charset (fora da tabela).
		var fora rune
		for _, cand := range []rune{'€', '㐀', '🀄'} {
			if _, err := ffxencoding.CharToByte(cand, charset, version); err != nil {
				fora = cand
				break
			}
		}
		if fora == 0 {
			t.Skipf("version=%v charset=%s: nenhum candidato fora da tabela", version, charset)
		}

		texto := string([]rune{dentro, fora, dentro})
		bs, err := converter.StringToBytes(texto, charset, version)
		if err != nil {
			t.Fatalf("version=%v charset=%s: StringToBytes: %v", version, charset, err)
		}
		got := converter.BytesToString(converterTestEnv(), bs, charset, version)
		esperado := string([]rune{dentro, dentro})
		if got != esperado {
			t.Errorf("version=%v charset=%s: %q round-tripou %q, esperado %q (runa fora %q cairia, o resto sobrevive)",
				version, charset, texto, got, esperado, string(fora))
			continue
		}
		t.Logf("version=%v charset=%s: %q (com %q fora) -> %q — só o runa fora caiu",
			version, charset, texto, string(fora), got)
	}
}

func runasSetIguais(a, b map[rune]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for r := range a {
		if !b[r] {
			return false
		}
	}
	return true
}

func runasOrdenadas(m map[rune]bool) []rune {
	out := make([]rune, 0, len(m))
	for r := range m {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}
