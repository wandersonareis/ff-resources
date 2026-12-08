package psarc

// ESPAÇO EM DISCO — o repack das partes grava GBs (uma parte do FFX passa de
// 5,8 GB; o conjunto completo, de 25 GB). O preview precisa avisar antes de
// começar, não falhar no meio.

import (
	"fmt"
	"os"
)

// FreeSpace devolve o espaço livre (bytes) no volume que contém dir. Quando a
// plataforma não permite a consulta, devolve ok=false (o chamador segue sem a
// checagem).
func FreeSpace(dir string) (free int64, ok bool) {
	return freeSpace(dir)
}

// ensureDir cria o diretório (para a consulta de espaço apontar o volume
// certo quando o destino ainda não existe).
func ensureDir(dir string) error {
	return os.MkdirAll(dir, 0o755)
}

// CheckFreeSpace confere se há espaço para need bytes em dir (cria o diretório
// se ainda não existir, para consultar o volume certo).
func CheckFreeSpace(dir string, need int64) error {
	if err := ensureDir(dir); err != nil {
		return err
	}
	free, ok := FreeSpace(dir)
	if !ok {
		return nil
	}
	if need > free {
		return fmt.Errorf("espaço insuficiente em %s: precisa de %s, há %s",
			dir, humanBytes(need), humanBytes(free))
	}
	return nil
}

// humanBytes formata bytes para o aviso (GB/MB/KB).
func humanBytes(n int64) string {
	const (
		kb = 1 << 10
		mb = 1 << 20
		gb = 1 << 30
	)
	switch {
	case n >= gb:
		return fmt.Sprintf("%.2f GB", float64(n)/gb)
	case n >= mb:
		return fmt.Sprintf("%.1f MB", float64(n)/mb)
	case n >= kb:
		return fmt.Sprintf("%.1f KB", float64(n)/kb)
	default:
		return fmt.Sprintf("%d B", n)
	}
}
