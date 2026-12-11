package appconfig

import (
	"os"
	"syscall"
	"unsafe"
)

// fileAttributeReparsePoint consulta FILE_ATTRIBUTE_REPARSE_POINT pelos
// atributos do arquivo. Junctions do Windows NÃO aparecem como ModeSymlink
// no Go, então sem esta consulta um junction seria tratado como pasta
// comum — e um os.Remove nele apagaria o apontamento, não o conteúdo.
func fileAttributeReparsePoint(info os.FileInfo) bool {
	// os.Lstat já devolveu o FileInfo sem seguir o link; os atributos estão
	// no syscall.Stat_t do Windows.
	type windowsAttr interface {
		FileAttributes() uint32
	}
	a, ok := info.Sys().(*syscall.Win32FileAttributeData)
	if !ok {
		return false
	}
	const fileAttributeReparsePoint = 0x00000400
	return a.FileAttributes&fileAttributeReparsePoint != 0
}

var _ = unsafe.Sizeof(byte(0))