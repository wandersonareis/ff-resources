//go:build !windows && !server

package apppresence

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

func presenceDir() (string, error) {
	base := os.Getenv("XDG_RUNTIME_DIR")
	if base == "" {
		var err error
		base, err = os.UserCacheDir()
		if err != nil {
			return "", err
		}
	}
	dir := filepath.Join(base, "ff-resources", "running")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return dir, nil
}

func lockPath(instanceID string) (string, error) {
	dir, err := presenceDir()
	if err != nil {
		return "", err
	}
	name := strings.NewReplacer("/", "_", `\`, "_", ":", "_").Replace(instanceID)
	return filepath.Join(dir, name+".lock"), nil
}

func Acquire(instanceID string) (*Guard, error) {
	path, err := lockPath(instanceID)
	if err != nil {
		return nil, err
	}
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	if err := unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		_ = file.Close()
		if errors.Is(err, unix.EWOULDBLOCK) || errors.Is(err, unix.EAGAIN) {
			return nil, ErrAlreadyRunning
		}
		return nil, err
	}
	_ = file.Truncate(0)
	_, _ = file.WriteAt([]byte(fmt.Sprintf("%d\n", os.Getpid())), 0)
	return &Guard{release: func() error {
		_ = unix.Flock(int(file.Fd()), unix.LOCK_UN)
		return file.Close()
	}}, nil
}

func IsRunning(instanceID string) bool {
	path, err := lockPath(instanceID)
	if err != nil {
		return false
	}
	file, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return false
	}
	defer file.Close()
	if err := unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		return errors.Is(err, unix.EWOULDBLOCK) || errors.Is(err, unix.EAGAIN)
	}
	_ = unix.Flock(int(file.Fd()), unix.LOCK_UN)
	return false
}

func cleanupImpl(instanceID string) {
	path, err := lockPath(instanceID)
	if err == nil {
		_ = os.Remove(path)
	}
}
