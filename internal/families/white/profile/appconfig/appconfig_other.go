//go:build !linux

package appconfig

// platformBaseDir mantem o comportamento original (pasta do app/executavel)
// em plataformas que nao sao Linux.
func platformBaseDir() string {
	return ""
}

// platformDataBaseDir vazia fora do Linux: a raiz de dados e a pasta do
// executavel.
func platformDataBaseDir() string {
	return ""
}
