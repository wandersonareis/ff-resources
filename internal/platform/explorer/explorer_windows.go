//go:build windows

package explorer

import (
	"fmt"
	"path/filepath"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Reveal no Windows:
//   - arquivo: SHOpenFolderAndSelectItems com o PIDL do item (o Explorer abre
//     a pasta pai e destaca o arquivo);
//   - diretório: ShellExecuteW "open" abre a pasta em si.
//
// As APIs de shell exigem COM inicializado na thread; o Wails despacha
// handlers/bindings em goroutines que correm em threads sem COM. Por isso a
// chamada trava a thread (runtime.LockOSThread) e inicializa COM em STA
// (COINIT_APARTMENTTHREADED) antes de tocar na shell.
//
// SHOpenFolderAndSelectItems não passa por linha de comando: recebe os PIDLs
// direto. A forma canônica é pai+filho (pidlFolder = pasta pai, cidl = 1,
// apidl = último ID do arquivo) — a forma cidl = 0 (PIDL completo do item no
// pidlFolder) abre a pasta pai mas nem sempre destaca o arquivo, então fica
// só como fallback.
var (
	shell32                        = windows.NewLazySystemDLL("shell32.dll")
	ole32                          = windows.NewLazySystemDLL("ole32.dll")
	procILCreateFromPathW          = shell32.NewProc("ILCreateFromPathW")
	procILFindLastID               = shell32.NewProc("ILFindLastID")
	procSHOpenFolderAndSelectItems = shell32.NewProc("SHOpenFolderAndSelectItems")
	procILFree                     = shell32.NewProc("ILFree")
	procShellExecuteW              = shell32.NewProc("ShellExecuteW")
	procCoInitializeEx             = ole32.NewProc("CoInitializeEx")
	procCoUninitialize             = ole32.NewProc("CoUninitialize")
)

const (
	coinitApartmentThreaded = 0x2
	coinitDisableOLE1DDE    = 0x4
	swShowNormal            = 1
	rpcEChangedMode         = 0x80010106
)

// comInit inicializa COM em STA na thread atual e devolve a função de
// limpeza. RPC_E_CHANGED_MODE significa que a thread já tinha COM em outro
// modelo — não desinicializamos o que não inicializamos.
func comInit() (func(), error) {
	runtime.LockOSThread()
	hr, _, _ := procCoInitializeEx.Call(0, uintptr(coinitApartmentThreaded|coinitDisableOLE1DDE))
	code := uint32(hr)
	if code == rpcEChangedMode {
		return runtime.UnlockOSThread, nil
	}
	if code != 0 && code != 1 { // S_OK / S_FALSE
		runtime.UnlockOSThread()
		return nil, fmt.Errorf("COM indisponível (hr=0x%08X)", code)
	}
	return func() {
		procCoUninitialize.Call()
		runtime.UnlockOSThread()
	}, nil
}

func revealOnOS(abs string, isDir bool) error {
	cleanup, err := comInit()
	if err != nil {
		return err
	}
	defer cleanup()

	if isDir {
		verb, err := windows.UTF16PtrFromString("open")
		if err != nil {
			return fmt.Errorf("ação inválida: %w", err)
		}
		target, err := windows.UTF16PtrFromString(abs)
		if err != nil {
			return fmt.Errorf("caminho inválido: %w", err)
		}
		res, _, _ := procShellExecuteW.Call(
			0,
			uintptr(unsafe.Pointer(verb)),
			uintptr(unsafe.Pointer(target)),
			0, 0,
			swShowNormal,
		)
		if res <= 32 {
			return fmt.Errorf("não foi possível abrir a pasta (código %d): %s", res, abs)
		}
		return nil
	}

	pidl, err := pidlFromPath(abs)
	if err != nil {
		return fmt.Errorf("caminho inválido: %w", err)
	}
	if pidl == 0 {
		return fmt.Errorf("arquivo não encontrado pela shell: %s", abs)
	}
	defer procILFree.Call(pidl)

	// Forma canônica pai+filho: pidlFolder = PIDL da pasta pai, cidl = 1,
	// apidl = último ID do PIDL completo do arquivo (aponta para dentro de
	// pidl, liberado só depois da chamada). É a forma que efetivamente
	// seleciona o arquivo na janela aberta.
	if pidlParent, perr := pidlFromPath(filepath.Dir(abs)); perr == nil && pidlParent != 0 {
		defer procILFree.Call(pidlParent)
		child, _, _ := procILFindLastID.Call(pidl)
		if child != 0 {
			apidl := child
			hr, _, _ := procSHOpenFolderAndSelectItems.Call(pidlParent, 1, uintptr(unsafe.Pointer(&apidl)), 0)
			if hr == 0 {
				return nil
			}
		}
	}

	// Fallback: cidl = 0 com o PIDL completo do item.
	hr, _, _ := procSHOpenFolderAndSelectItems.Call(pidl, 0, 0, 0)
	if hr != 0 {
		return fmt.Errorf("não foi possível revelar o arquivo (hr=0x%08X): %s", uint32(hr), abs)
	}
	return nil
}

// pidlFromPath cria o PIDL absoluto de um caminho (quem chama libera com
// ILFree). Caminho inexistente devolve (0, nil) para o chamador decidir.
func pidlFromPath(path string) (uintptr, error) {
	ptr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	pidl, _, _ := procILCreateFromPathW.Call(uintptr(unsafe.Pointer(ptr)))
	return pidl, nil
}
