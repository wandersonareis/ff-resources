package core

import "ffresources/internal/families/white/profile/common"

// InvalidateCollection descarta os caches/estados derivados da árvore no
// contexto. Cada Env tem os seus stores; a invalidação zera todos.
func InvalidateCollection(env *common.Env, part string) {
	if env != nil {
		env.ResetStores()
	}
}

// InvalidateYkd descarta os caches de textura/preview YKD do contexto.
func InvalidateYkd(env *common.Env, part string) {
	if env != nil {
		env.ResetStores()
	}
}
