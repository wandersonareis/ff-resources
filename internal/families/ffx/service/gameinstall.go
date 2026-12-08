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
	"ffresources/internal/platform/psarc"
)

var ffxGameExeNames = []string{"FFX.exe", "FFX-2.exe"}

// ValidateGameInstall valida o caminho configurado no app. Steam usa o
// executável; PS3/PS4 não têm FFX.exe e validam a pasta de dados ativa.
func ValidateGameInstall() common.GameInstallValidation {
	path := ""
	if svc := interactions.NewInteractionService(); svc != nil {
		if cfg := svc.FFXAppConfig(); cfg != nil {
			if common.CurrentPlatform() != common.PlatformSteam {
				path = cfg.GetLocation("GameFilesLocation")
			} else {
				path = cfg.GetGameExeLocation()
			}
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
		switch common.DetectPlatform(root) {
		case common.PlatformPS3:
			return validatePS3(root, res)
		case common.PlatformPS4:
			return validatePS4(root, res)
		}
		// Config explícito PS3/PS4 sobre uma árvore sem textura/marcador:
		// aceita se existe ffx_ps2 (a árvore de texto).
		if common.CurrentPlatform() == common.PlatformPS3 {
			if _, ok := common.FindEntryCI(root, "ffx_ps2"); ok {
				return validatePS3(root, res)
			}
		}
		if common.CurrentPlatform() == common.PlatformPS4 {
			if _, ok := common.FindEntryCI(root, "ffx_ps2"); ok {
				return validatePS4(root, res)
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
			platform := common.CurrentPlatform()
			if common.IsPS4PartName(res.Exe) {
				platform = common.PlatformPS4
			} else if detected := common.DetectPlatform(filepath.Dir(res.Exe)); detected == common.PlatformPS4 {
				platform = detected
			}
			if platform == common.PlatformPS4 {
				return validatePS4File(res.Exe, res)
			}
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

// ---- PS4 -------------------------------------------------------------------
//
// A instalação do PS4 não tem FFX.exe: é o dump com eboot.bin/sce_sys e as
// partes FFX_Data_P1..P13.psarc / FFX-2_Data_P1..P8.psarc. A validação lista
// TODAS as partes (tamanho/entradas pelo header) e avisa lacunas de numeração.

func validatePS4File(path string, res common.GameInstallValidation) common.GameInstallValidation {
	res.Platform = "ps4"
	res.Root = filepath.Dir(path)
	version := common.GameVersionFFX
	if strings.Contains(strings.ToLower(filepath.Base(path)), "ffx-2") {
		version = common.GameVersionFFX2
	}
	paths := []string{path}
	if _, ok := common.PS4PartNumber(path); ok {
		if siblings := common.PS4PartPaths(filepath.Dir(path), version); len(siblings) > 0 {
			paths = siblings
		}
	}
	seen := map[string]bool{}
	for _, p := range paths {
		key := strings.ToLower(p)
		if seen[key] {
			continue
		}
		seen[key] = true
		res.Containers = append(res.Containers, probePS4Part(p))
	}
	valid := 0
	for _, container := range res.Containers {
		if container.OK {
			valid++
		}
	}
	res.OK = valid > 0
	if !res.OK {
		res.Errors = append(res.Errors, "a parte .psarc do PS4 está vazia/ilegível")
		return res
	}
	appendPS4PartWarnings(&res, filepath.Dir(path))
	if expected := expectedPS4Container(common.CurrentGameVersion()); expected != "" && !hasPS4Container(res.Containers, expected) {
		res.Warnings = append(res.Warnings, fmt.Sprintf(
			"a versão ativa (%s) espera %s, que não foi encontrado",
			common.CurrentGameVersion().String(), expected,
		))
	}
	return res
}

func validatePS4(root string, res common.GameInstallValidation) common.GameInstallValidation {
	res.Platform = "ps4"
	res.Root = root

	dirs := ps4Dirs(root)
	seen := map[string]bool{}
	for _, dir := range dirs {
		for _, version := range []common.GameVersion{common.GameVersionFFX, common.GameVersionFFX2} {
			for _, p := range common.PS4PartPaths(dir, version) {
				key := strings.ToLower(p)
				if seen[key] {
					continue
				}
				seen[key] = true
				res.Containers = append(res.Containers, probePS4Part(p))
			}
			// Repack pode ter gerado o arquivo único do PS4.
			if p, ok := common.PS3PsarcPath(dir, version); ok {
				key := strings.ToLower(p)
				if !seen[key] {
					seen[key] = true
					res.Containers = append(res.Containers, probePS4Part(p))
				}
			}
		}
	}

	if len(res.Containers) == 0 {
		// Árvore extraída das partes: aceita para leitura.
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
				"não é uma instalação PS4: sem FFX_Data_P*.psarc e sem árvore ffx_ps2/FFX_Data")
			return res
		}
		res.OK = true
		res.Warnings = append(res.Warnings,
			"árvore extraída do PS4 (sem as partes): leitura OK; o repack das partes não está disponível nesta pasta")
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
		res.Errors = append(res.Errors, "as partes .psarc do PS4 encontradas não são válidas")
		return res
	}
	appendPS4PartWarnings(&res, root)
	if expected := expectedPS4Container(common.CurrentGameVersion()); expected != "" && !hasPS4Container(res.Containers, expected) {
		res.Warnings = append(res.Warnings, fmt.Sprintf(
			"a versão ativa (%s) espera %s, que não foi encontrado",
			common.CurrentGameVersion().String(), expected,
		))
	}
	return res
}

// ps4Dirs devolve os diretórios onde as partes podem estar (a raiz do dump,
// data/ e um USRDIR eventual).
func ps4Dirs(root string) []string {
	dirs := []string{root, filepath.Join(root, common.DirData)}
	if d, ok := common.FindEntryCI(root, "USRDIR"); ok {
		dirs = append(dirs, d)
	}
	return dirs
}

// probePS4Part lê só o header da parte (sem abrir o índice inteiro).
func probePS4Part(path string) common.GameInstallContainer {
	container := common.GameInstallContainer{
		Name:    filepath.Base(path),
		Path:    path,
		Version: ps3ContainerVersion(path),
	}
	probe, err := psarc.ProbeFile(path)
	if err != nil {
		container.Error = err.Error()
		return container
	}
	container.Size = probe.Size
	container.Entries = uint64(probe.Header.FilesCount)
	container.OK = true
	return container
}

// appendPS4PartWarnings avisa lacunas na numeração das partes (P1..PN) por
// versão. Não exige 13/8 partes: o dump pode ter sido repackado com outra
// divisão; o que importa é não faltar um número no meio.
func appendPS4PartWarnings(res *common.GameInstallValidation, root string) {
	dirs := ps4Dirs(root)
	for _, version := range []common.GameVersion{common.GameVersionFFX, common.GameVersionFFX2} {
		present := map[int]bool{}
		max := 0
		for _, dir := range dirs {
			for _, p := range common.PS4PartPaths(dir, version) {
				if n, ok := common.PS4PartNumber(p); ok {
					present[n] = true
					if n > max {
						max = n
					}
				}
			}
		}
		if max == 0 {
			continue
		}
		var missing []string
		for n := 1; n <= max; n++ {
			if !present[n] {
				missing = append(missing, fmt.Sprintf("%s_P%d.psarc", common.PS4DataBaseName(version), n))
			}
		}
		if len(missing) > 0 {
			res.Warnings = append(res.Warnings, fmt.Sprintf(
				"%s: faltam %s — a instalação está incompleta",
				common.PS4DataBaseName(version), strings.Join(missing, ", "),
			))
		}
	}
}

func expectedPS4Container(version common.GameVersion) string {
	switch version.String() {
	case "ffx", "eternalcalm", "ffx2", "lastmiss":
		return common.PS4ExpectedPart(version)
	}
	return ""
}

func hasPS4Container(containers []common.GameInstallContainer, name string) bool {
	return hasPS3Container(containers, name)
}
