package textkey

import "ffresources/internal/shared/hash"

// ContentHash devolve o XXH64 (hex de 16 dígitos minúsculos) do texto-fonte
// canônico. O hash é do CONTEÚDO, nunca da posição: o mesmo texto em arquivos,
// ordens ou plataformas diferentes compartilha o mesmo hash, e textos vazios
// ou só de espaços têm hash próprio (sem fallback posicional).
//
// O texto é hasheado byte a byte, sem trim nem normalização (mesma regra do
// pacote hash dos artefatos, que inclui tags de controle): quem chama deve
// passar o texto-fonte já canônico.
func ContentHash(text string) string {
	return hash.Sum64Hex(text)
}
