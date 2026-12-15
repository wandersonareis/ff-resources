package formatters

// Guarda de compatibilidade por APP e política de versão de escrita das
// ferramentas avulsas (separar/unir e dedupe/resolver). O formato do
// artefato é universal; quem dita se um artefato pertence ao app é a
// lista de prefixos de Options.ArtifactKeyPrefixes da factory do app —
// um app "família completa" declara a união de todos os prefixos e
// tudo passa, sem tocar neste arquivo.

import (
	"strings"

	"ffresources/internal/shared/dto"
)

// CollectionCompatible diz se TODAS as entradas da Collection pertencem
// ao app dono dos prefixos. Lista vazia = sem guarda (compatível). A
// varredura para na primeira entrada estranha: o veredito é do artefato
// inteiro porque a unidade da operação é o arquivo — filtrar por
// entrada descartaria dados em silêncio no separar e mesclaria metade
// de um arquivo alheio no unir. Chave vazia reprova (artefato real
// sempre carrega Metadata.Key nos cinco formatos).
func CollectionCompatible(c dto.Collection, prefixes []string) bool {
	if len(prefixes) == 0 {
		return true
	}
	for _, id := range c.SortedKeys() {
		if !keyHasAnyPrefix(c[id].Metadata.Key, prefixes) {
			return false
		}
	}
	return true
}

func keyHasAnyPrefix(key string, prefixes []string) bool {
	k := strings.ToLower(strings.TrimSpace(key))
	if k == "" {
		return false
	}
	for _, p := range prefixes {
		p = strings.ToLower(strings.TrimSpace(strings.TrimSuffix(p, "/")))
		if p == "" {
			continue
		}
		if k == p || strings.HasPrefix(k, p+"/") {
			return true
		}
	}
	return false
}

// KeepVersion é a versão de escrita do modo "manter a da entrada": a
// própria versão — EXCETO v1, que não tem gravador em nenhum formato e
// sobe forçosamente para a gramática atual. É a única exceção da
// política manter-ou-subir; quem chama avisa o usuário quando ela se
// aplica (v2/v3 mantidos não geram aviso).
func KeepVersion(fromVersion int) int {
	if fromVersion <= 1 {
		return ConvertVersion
	}
	return fromVersion
}

// OutputVersion resolve a versão de saída: requested 0 = manter a da
// entrada (KeepVersion); requested explícito nunca fica abaixo da
// versão mantida — a política nunca regrava para uma gramática mais
// antiga que a origem.
func OutputVersion(fromVersion, requested int) int {
	keep := KeepVersion(fromVersion)
	if requested < keep {
		return keep
	}
	return requested
}
