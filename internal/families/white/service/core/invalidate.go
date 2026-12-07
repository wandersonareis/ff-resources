package core

// BARRAMENTO DE INVALIDAÇÃO entre os pacotes do domínio White.
//
// Os caches são globais de pacote e cada domínio invalida o seu. A coleção de
// dados mora em text, mas quem escreve em disco — filelist, images e a config
// do app — precisa descartá-la. Em vez de importar text (o que fecharia um
// ciclo), esses pacotes chamam core.InvalidateCollection, e text registra o
// invalidador real no init.
//
// Sem registro a chamada é no-op: é o caso de um binário/teste que linka só
// parte dos pacotes. Cada hook deve ser registrado no máximo uma vez, pelo
// init() do domínio dono do cache (text e images, respectivamente).

var (
	invalidateCollectionFn func(part string)
	invalidateYkdFn        func(part string)
)

// OnInvalidateCollection registra o invalidador da coleção de dados da part.
func OnInvalidateCollection(fn func(part string)) {
	invalidateCollectionFn = fn
}

// InvalidateCollection descarta a coleção de dados da part (no-op sem registro).
func InvalidateCollection(part string) {
	if invalidateCollectionFn != nil {
		invalidateCollectionFn(part)
	}
}

// OnInvalidateYkd registra o invalidador dos caches de textura/preview YKD.
func OnInvalidateYkd(fn func(part string)) {
	invalidateYkdFn = fn
}

// InvalidateYkd descarta os caches YKD da part (no-op sem registro).
func InvalidateYkd(part string) {
	if invalidateYkdFn != nil {
		invalidateYkdFn(part)
	}
}

// InvalidationHooksRegistered informa se os dois invalidadores foram
// registrados. É usado por testes/gates que linkam a façade para garantir o
// contrato de init() dos domínios.
func InvalidationHooksRegistered() bool {
	return invalidateCollectionFn != nil && invalidateYkdFn != nil
}
