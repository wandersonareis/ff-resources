package config

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/families/white/profile/common"
)

// Multi-disco: uma part/plataforma pode ter vários discos na INSTALAÇÃO
// (medido: part1 x360 tem 3 discos complementares, 5+5+12 zonas, sem
// sobreposição). A raiz apontada no config pode ser:
//
//   a) o próprio disco (tem <dataDir>/sys/filelist*.bin direto);
//   b) a pasta que CONTÉM os discos (filhos com esse marcador).
//
// Discos só são explicitados quando existirem: jogo de disco único mantém
// data/<plataforma>/partN sem nível intermediário.

// DiscMarker é o arquivo cuja existência identifica uma instalação de jogo
// válida. O sufixo depende da plataforma.
func DiscMarker(part string) string {
	return DiscMarkerFor(part, common.CurrentPlatform())
}

// DiscMarkerFor é DiscMarker para uma plataforma EXPLÍCITA (sem depender da
// ativa): quem resolve discos de outra plataforma (populate) não precisa
// — nem deve — trocar a plataforma global do processo.
func DiscMarkerFor(part string, p common.Platform) string {
	switch p {
	case common.PlatformPS3:
		return "filelistu.ps3.bin"
	case common.PlatformX360:
		return "filelistu.x360.bin"
	default:
		return "filelistu.win32.bin"
	}
}

// ResolveDiscos devolve os diretórios de jogo alcaníveis a partir de uma raiz.
//
// A própria raiz entra quando já é uma instalação (marcador em <dataDir>/sys).
// Senão, os filhos que têm o marcador entram como discos, ordenados por nome
// (Disc 1, Disc 2, Disc 3...). Uma raiz sem nenhum dos dois devolve vazio.
//
// A ordenação é numérica e determinística: os discos são complementares, mas
// a ordem estável faz o desempate ser previsível.
func ResolveDiscos(part, gameRoot string) []string {
	return ResolveDiscosFor(part, gameRoot, common.CurrentPlatform())
}

// ResolveDiscosFor é ResolveDiscos para uma plataforma EXPLÍCITA.
func ResolveDiscosFor(part, gameRoot string, p common.Platform) []string {
	root := strings.TrimSpace(gameRoot)
	if root == "" {
		return nil
	}
	if isGameInstallFor(root, part, p) {
		return []string{root}
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	var found []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		child := filepath.Join(root, e.Name())
		if isGameInstallFor(child, part, p) {
			found = append(found, child)
		}
	}
	if len(found) == 0 {
		return nil
	}
	sort.Slice(found, func(i, j int) bool {
		return discSortKey(found[i]) < discSortKey(found[j])
	})
	return found
}

// isGameInstall diz se a raiz tem o marcador da part.
func isGameInstall(root, part string) bool {
	return isGameInstallFor(root, part, common.CurrentPlatform())
}

func isGameInstallFor(root, part string, p common.Platform) bool {
	dataDir := dataDirName(part)
	for _, sub := range []string{"sys", filepath.Join("sys2", "sys")} {
		candidate := filepath.Join(root, dataDir, sub, DiscMarkerFor(part, p))
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return true
		}
	}
	return false
}

// discSortKey extrai o número do disco quando o nome tem um ("Disc 3"),
// para a ordenação ser numérica e não alfabética (que poria "Disc 10" antes
// de "Disc 2"). Sem número, o nome inteiro.
func discSortKey(path string) string {
	base := strings.ToLower(filepath.Base(path))
	if _, after, ok := strings.Cut(base, "disc"); ok {
		rest := after
		rest = strings.TrimLeft(rest, " .-_")
		if n := leadingNumber(rest); n != "" {
			return padNumber(n)
		}
	}
	return base
}

// leadingNumber devolve os dígitos iniciais de s.
func leadingNumber(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r < '0' || r > '9' {
			break
		}
		b.WriteRune(r)
	}
	return b.String()
}

// padNumber deixa o número com largura fixa para a ordenação por string
// casar com a numérica.
func padNumber(s string) string {
	if len(s) >= 10 {
		return s
	}
	return strings.Repeat("0", 10-len(s)) + s
}

// dataDirName espelha parts.DataDirName sem importar o pacote (evita ciclo).
func dataDirName(part string) string {
	switch strings.ToLower(strings.TrimSpace(part)) {
	case "part2":
		return "alba_data"
	case "part3":
		return "weiss_data"
	default:
		return "white_data"
	}
}
