package services

// VALIDAÇÃO DA INSTALAÇÃO DO FFX.
//
// O detector compartilhado (internal/platform/steam) só devolve o diretório
// de instalação. Aqui ficam as réguas do jogo: executável esperado e os
// containers de conteúdo (.vbf). A checagem usa o cabeçalho do container —
// não lê o payload nem abre o índice inteiro.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/ffx/codecs/vbf"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/interactions"
	"ffresources/internal/shared/dto"
)

var ffxGameExeNames = []string{"FFX.exe", "FFX-2.exe"}

// ValidateGameInstall valida o caminho configurado no app.
func ValidateGameInstall() dto.GameInstallValidation {
	path := ""
	if svc := interactions.NewInteractionService(); svc != nil {
		if cfg := svc.FFXAppConfig(); cfg != nil {
			path = cfg.GetGameExeLocation()
		}
	}
	return ValidateGameInstallAt(path)
}

// ValidateGameInstallAt valida um caminho explícito (executável ou pasta).
// Nunca retorna erro de binding: problemas vão em Errors/Warnings.
func ValidateGameInstallAt(path string) dto.GameInstallValidation {
	res := dto.GameInstallValidation{
		Exe:        strings.TrimSpace(path),
		Containers: []dto.GameInstallContainer{},
		Warnings:   []string{},
		Errors:     []string{},
		OK:         true,
	}
	if res.Exe == "" {
		// Sem caminho não há o que validar: vazio é um estado válido.
		return res
	}
	res.Configured = true

	info, err := os.Stat(res.Exe)
	if err != nil {
		res.OK = false
		res.Errors = append(res.Errors, "o executável do jogo não existe: "+res.Exe)
		return res
	}

	root := res.Exe
	if info.IsDir() {
		root = res.Exe
		exe, ok := findFFXGameExe(root)
		if !ok {
			res.OK = false
			res.Errors = append(res.Errors, "a pasta não tem FFX.exe nem FFX-2.exe")
			return res
		}
		res.Exe = exe
	} else {
		if !isFFXGameExe(filepath.Base(res.Exe)) {
			res.OK = false
			res.Errors = append(res.Errors, "escolha FFX.exe ou FFX-2.exe")
			return res
		}
		root = filepath.Dir(res.Exe)
	}
	res.Root = root

	found := map[string]bool{}
	for _, dir := range []string{root, filepath.Join(root, common.DirData)} {
		entries, readErr := os.ReadDir(dir)
		if readErr != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() || !isContentVbf(entry.Name()) {
				continue
			}
			abs := filepath.Join(dir, entry.Name())
			key := strings.ToLower(abs)
			if found[key] {
				continue
			}
			found[key] = true
			res.Containers = append(res.Containers, probeFFXContainer(abs, entry.Name()))
		}
	}

	valid := 0
	for _, container := range res.Containers {
		if container.OK {
			valid++
		}
	}
	switch {
	case len(res.Containers) == 0:
		res.OK = false
		res.Errors = append(res.Errors, "nenhum FFX_Data.vbf ou FFX2_Data.vbf na pasta do jogo (ou data/)")
	case valid == 0:
		res.OK = false
		res.Errors = append(res.Errors, "os containers .vbf encontrados não são válidos")
	}

	if res.OK {
		expected := expectedFFXContainer(common.CurrentGameVersion())
		if expected != "" && !hasValidContainer(res.Containers, expected) {
			res.Warnings = append(res.Warnings, fmt.Sprintf(
				"a versão ativa (%s) espera %s, que não foi encontrado",
				common.CurrentGameVersion().String(), expected,
			))
		}
	}
	return res
}

func probeFFXContainer(path, name string) dto.GameInstallContainer {
	container := dto.GameInstallContainer{
		Name:    name,
		Path:    path,
		Version: vbfVersionOf(name, "").String(),
	}
	probe, err := vbf.ProbeFile(path)
	if err != nil {
		container.Error = err.Error()
		return container
	}
	container.Size = probe.Size
	container.Entries = probe.NumFiles
	container.OK = probe.NumFiles > 0
	if !container.OK {
		container.Error = "container sem arquivos no índice"
	}
	return container
}

func findFFXGameExe(root string) (string, bool) {
	for _, name := range ffxGameExeNames {
		path := filepath.Join(root, name)
		info, err := os.Stat(path)
		if err == nil && !info.IsDir() {
			return path, true
		}
	}
	return "", false
}

func isFFXGameExe(base string) bool {
	for _, name := range ffxGameExeNames {
		if strings.EqualFold(base, name) {
			return true
		}
	}
	return false
}

func expectedFFXContainer(version common.GameVersion) string {
	switch version.String() {
	case "ffx", "eternalcalm":
		return "FFX_Data.vbf"
	case "ffx2", "lastmiss":
		return "FFX2_Data.vbf"
	default:
		return ""
	}
}

func hasValidContainer(containers []dto.GameInstallContainer, name string) bool {
	for _, container := range containers {
		if container.OK && strings.EqualFold(container.Name, name) {
			return true
		}
	}
	return false
}
