package common

import (
	"fmt"
	"regexp"

	"ffresources/internal/shared/hash"
)

// Chave estável de uma row de texto do FFX.
//
// O binário não tem id por string: a row é a posição física no arquivo. Entre
// plataformas/revisões as posições mudam (o Steam tem linhas que o PS3 não
// tem e vice-versa), mas o texto-fonte `us` é o mesmo. A chave usa o hash
// xxh64 do `us` (o MESMO eixo do artefato/do dedup) mais a ocorrência do
// mesmo hash no arquivo, o que desempata textos repetidos:
//
//	<16 hex>#<n>          (events/help/tabelas: row sem nome)
//	<16 hex>#<n>|<name>   (objects/macro/lockit: campo da row)
//
// O `{SPACE:...}` é padding de tela e varia entre versões sem mudar a frase;
// ele é removido só da chave (o texto exibido continua intacto). A ocorrência
// é contada sobre o arquivo PRISTINE completo, antes de qualquer filtro de
// export — por isso um artefato subconjunto mantém as chaves do arquivo
// inteiro.
var spaceTagPattern = regexp.MustCompile(`(?i)\{SPACE:[^}]*\}`)

// SourceKeyBase normaliza o texto-fonte (remove `{SPACE:...}`) e devolve o
// hash xxh64 em hex de 16 chars. "" para texto vazio.
func SourceKeyBase(us string) string {
	us = spaceTagPattern.ReplaceAllString(us, "")
	if us == "" {
		return ""
	}
	return hash.Sum64Hex(us)
}

// SourceKey devolve "<hash>#<ocorrência>[|<name>]". A ocorrência é contada
// por (hash, name) no mapa counts (0-based) — o mapa é local ao arquivo.
// Texto-fonte vazio não gera chave (a row cai no casamento posicional).
func SourceKey(us, name string, counts map[string]int) string {
	base := SourceKeyBase(us)
	if base == "" {
		return ""
	}
	return SourceKeyWithBase(base, name, counts)
}

// SourceKeyWithBase monta a chave a partir de um base já calculado (hash do
// `us` ou um sentinela como "<empty>" da ponte de exibição). Não normaliza o
// base: quem chama já o calculou.
func SourceKeyWithBase(base, name string, counts map[string]int) string {
	if base == "" {
		return ""
	}
	occKey := base
	if name != "" {
		occKey = base + "|" + name
	}
	n := counts[occKey]
	counts[occKey] = n + 1
	key := fmt.Sprintf("%s#%d", base, n)
	if name != "" {
		key += "|" + name
	}
	return key
}
