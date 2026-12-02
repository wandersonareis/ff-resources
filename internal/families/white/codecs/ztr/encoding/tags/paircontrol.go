// Origem: ztrgo/backend/core/encoding/key_tables.go, reorganizado por grupo
// de tag. Os bytes são a identidade; o nome é apenas display.

package tags

// PairControl é um par de 2 bytes com nome canônico de CONTROLE. Diferente de
// Tag, o texto não segue {CLASSE:B1:B2[:NOME]}: o decode emite o Value puro
// (ex.: {TEXT_U3000}) e o encode resolve o par fixo.
type PairControl struct {
	Value string
	B1    byte
	B2    byte
}

// pairControls: pares nomeados que o decode emite como controle.
//
// 0x81 0x40 é o espaço ideográfico U+3000 no Shift-JIS (aparece como
// espaçamento em textos JP/EN). O alias legado {RAW:81:40} continua aceito no
// encode/HasTag, mas o decode canônico é {TEXT_U3000}.
var pairControls = []PairControl{
	{Value: "{TEXT_U3000}", B1: 0x81, B2: 0x40},
}
