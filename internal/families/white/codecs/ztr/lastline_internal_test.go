package ztr

import (
	"strings"
	"testing"
)

// TestLastLineEnd cobre o fim da ÚLTIMA linha: o terminador é o último 00 00
// do bloco, porque o par também aparece no conteúdo ({END}=0x00 + terminador
// e arquivos com 00 00 antes do {ESC} do nome do falante).
func TestLastLineEnd(t *testing.T) {
	cases := []struct {
		name    string
		blob    string
		start   int
		want    int
		wantErr string
	}{
		{
			name: "terminador simples",
			blob: "AB\x00\x00",
			want: 4,
		},
		{
			// Linha terminando em {END} (0x00) + terminador: "00 00 00".
			// O primeiro par cai no {END}+1º zero e cortava a linha.
			name: "END antes do terminador",
			blob: "AB\x00\x00\x00",
			want: 5,
		},
		{
			// Arquivo real do quest1533 (_kr): 00 00 antes do {ESC} (0x01) do
			// nome do falante. Fechar no primeiro par cortava o sufixo.
			name: "00 00 antes do ESC do falante",
			blob: "어서 오세요\x00\x00\x01마을 식당\x00\x00",
			want: len("어서 오세요\x00\x00\x01마을 식당\x00\x00"),
		},
		{
			name:  "linha anterior fica de fora do cálculo",
			blob:  "X\x00\x00AB\x00\x00",
			start: 3,
			want:  7,
		},
		{
			name:    "sem terminador",
			blob:    "AB",
			wantErr: "sem terminador",
		},
		{
			name:    "lixo não-zero depois do terminador",
			blob:    "AB\x00\x00\x01",
			wantErr: "sobram 1 bytes",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := lastLineEnd([]byte(c.blob), c.start)
			if c.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), c.wantErr) {
					t.Fatalf("erro = %v, quer %q", err, c.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("lastLineEnd: %v", err)
			}
			if got != c.want {
				t.Fatalf("fim = %d, quer %d", got, c.want)
			}
			// A linha devolvida termina no par e inclui os bytes de conteúdo.
			if !strings.HasSuffix(c.blob[c.start:got], "\x00\x00") {
				t.Fatalf("linha não termina com 00 00: %q", c.blob[c.start:got])
			}
		})
	}
}
