//go:build windows && !server

package apppresence

import (
	"errors"

	"golang.org/x/sys/windows"
)

func presenceName(instanceID string) string {
	return `Local\ffresources.running.` + instanceID
}

func Acquire(instanceID string) (*Guard, error) {
	name, err := windows.UTF16PtrFromString(presenceName(instanceID))
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateMutex(nil, false, name)
	if err != nil {
		if handle != 0 {
			_ = windows.CloseHandle(handle)
		}
		if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
			return nil, ErrAlreadyRunning
		}
		return nil, err
	}
	return &Guard{release: func() error {
		return windows.CloseHandle(handle)
	}}, nil
}

func IsRunning(instanceID string) bool {
	name, err := windows.UTF16PtrFromString(presenceName(instanceID))
	if err != nil {
		return false
	}
	handle, err := windows.OpenMutex(windows.SYNCHRONIZE, false, name)
	if err == nil {
		_ = windows.CloseHandle(handle)
		return true
	}
	// Se o mutex existe mas o launcher não tem permissão de abri-lo, o app está
	// rodando; tratar como presente é o comportamento conservador.
	return errors.Is(err, windows.ERROR_ACCESS_DENIED)
}

func cleanupImpl(instanceID string) {}
