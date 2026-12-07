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
)

var ffxGameExeNames = []string{"FFX.exe", "FFX-2.exe"}

// ValidateGameInstall valida o caminho configurado no app.
func ValidateGameInstall() common.GameInstallValidation {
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
func ValidateGameInstallAt(path string) common.GameInstallValidation {
	res := common.GameInstallValidation{
		Exe:        strings.TrimSpace(path),
		Containers: []common.GameInstallContainer{},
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
		if common.DetectPlatform(root) == common.PlatformPS3 {
			return validatePS3(root, res)
		}
		// Config explícito PS3 sobre uma árvore sem textura/marcador: aceita
		// se existe ffx_ps2 (a árvore de texto).
		if common.CurrentPlatform() == common.PlatformPS3 {
			if _, ok := common.FindEntryCI(root, "ffx_ps2"); ok {
				return validatePS3(root, res)
			}
		}
		exe, ok := findFFXGameExe(root)
		if !ok {
			res.OK = false
			res.Errors = append(res.Errors, "a pasta não tem FFX.exe nem FFX-2.exe")
			return res
		}
		res.Exe = exe
	} else {
		if strings.EqualFold(filepath.Ext(res.Exe), ".psarc") {
			return validatePS3File(res.Exe, res)
		}
		if !isFFXGameExe(filepath.Base(res.Exe)) {
			res.OK = false
			res.Errors = append(res.Errors, "escolha FFX.exe ou FFX-2.exe")
			return res
		}
		root = filepath.Dir(res.Exe)
	}
	res.Platform = "steam"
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

func probeFFXContainer(path, name string) common.GameInstallContainer {
	container := common.GameInstallContainer{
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

func hasValidContainer(containers []common.GameInstallContainer, name string) bool {
	for _, container := range containers {
		if container.OK && strings.EqualFold(container.Name, name) {
			return true
		}
	}
	return false
}

// ---- PS3 -------------------------------------------------------------------
//
// A instalação do PS3 não tem FFX.exe nem .vbf: é o disco (PS3_GAME/USRDIR
// com FFX_Data.psarc/FFX-2_Data.psarc) ou a árvore já extraída do PSARC
// (ffx_ps2/ + FFX_Data/). A validação reconhece os dois e devolve a
// plataforma, para a UI não exigir o executável da Steam.

func validatePS3File(path string, res common.GameInstallValidation) common.GameInstallValidation {
	res.Platform = "ps3"
	res.Root = filepath.Dir(path)
	size := int64(0)
	if st, err := os.Stat(path); err == nil {
		size = st.Size()
	}
	name := filepath.Base(path)
	res.Containers = append(res.Containers, common.GameInstallContainer{
		Name: name, Path: path, Version: ps3ContainerVersion(name), Size: size, OK: size > 0,
	})
	res.OK = size > 0
	if !res.OK {
		res.Errors = append(res.Errors, "o .psarc está vazio/ilegível")
	}
	return res
}

func validatePS3(root string, res common.GameInstallValidation) common.GameInstallValidation {
	res.Platform = "ps3"
	res.Root = root

	dirs := []string{root, filepath.Join(root, common.DirData)}
	if d, ok := common.FindEntryCI(root, "PS3_GAME"); ok {
		dirs = append(dirs, filepath.Join(d, "USRDIR"))
	}
	if d, ok := common.FindEntryCI(root, "USRDIR"); ok {
		dirs = append(dirs, d)
	}

	seen := map[string]bool{}
	for _, dir := range dirs {
		for _, name := range []string{"FFX_Data.psarc", "FFX-2_Data.psarc"} {
			p, ok := common.FindEntryCI(dir, name)
			if !ok {
				continue
			}
			key := strings.ToLower(p)
			if seen[key] {
				continue
			}
			seen[key] = true
			size := int64(0)
			if st, err := os.Stat(p); err == nil {
				size = st.Size()
			}
			res.Containers = append(res.Containers, common.GameInstallContainer{
				Name: filepath.Base(p), Path: p, Version: ps3ContainerVersion(name), Size: size, OK: size > 0,
			})
		}
	}

	if len(res.Containers) == 0 {
		// Árvore extraída do PSARC: aceita para leitura (o repack é etapa
		// separada).
		extracted := false
		if _, ok := common.FindEntryCI(root, "ffx_ps2"); ok {
			extracted = true
		}
		if _, ok := common.FindEntryCI(root, "FFX_Data"); ok {
			extracted = true
		}
		if !extracted {
			res.OK = false
			res.Errors = append(res.Errors,
				"não é uma instalação PS3: sem FFX_Data.psarc e sem árvore ffx_ps2/FFX_Data")
			return res
		}
		res.OK = true
		res.Warnings = append(res.Warnings,
			"árvore extraída do PS3 (sem .psarc): leitura OK; o repack do FFX_Data.psarc não está disponível nesta pasta")
		return res
	}

	valid := 0
	for _, container := range res.Containers {
		if container.OK {
			valid++
		}
	}
	res.OK = valid > 0
	if !res.OK {
		res.Errors = append(res.Errors, "os .psarc do PS3 encontrados não são válidos")
	}
	if expected := expectedPS3Container(common.CurrentGameVersion()); res.OK && expected != "" && !hasPS3Container(res.Containers, expected) {
		res.Warnings = append(res.Warnings, fmt.Sprintf(
			"a versão ativa (%s) espera %s, que não foi encontrado",
			common.CurrentGameVersion().String(), expected,
		))
	}
	return res
}

func ps3ContainerVersion(name string) string {
	lower := strings.ToLower(name)
	if strings.Contains(lower, "ffx-2") || strings.Contains(lower, "ffx2") {
		return "ffx2"
	}
	return "ffx"
}

func expectedPS3Container(version common.GameVersion) string {
	switch version.String() {
	case "ffx", "eternalcalm":
		return "FFX_Data.psarc"
	case "ffx2", "lastmiss":
		return "FFX-2_Data.psarc"
	}
	return ""
}

func hasPS3Container(containers []common.GameInstallContainer, name string) bool {
	for _, container := range containers {
		if container.OK && strings.EqualFold(container.Name, name) {
			return true
		}
	}
	return false
}
