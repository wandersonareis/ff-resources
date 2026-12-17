package converter_test

import (
	"errors"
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
				if got := converter.BytesToString(raw, charset, version); got != string(r) {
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
		if got := converter.BytesToString(raw, "ch", common.GameVersionFFX2); got != string(r) {
			t.Errorf("rune %q round-trip corrompeu → %q", string(r), got)
		}
	}
}
