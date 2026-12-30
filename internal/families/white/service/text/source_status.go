package text

// Estado de FONTE de texto de uma plataforma/part (pasta do jogo validada OU
// árvore data/<plataforma>/partN com unidade de texto legível). É a mesma
// régua usada pelo export multi, pelo import multi e pela disponibilidade
// dos itens de menu: sem pasta válida nem data utilizável não se abre o
// multi-escopo e o erro de leitura aponta o motivo real.

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
)

// TextSourceStatus é o retrato da checagem de fonte de texto de UMA
// plataforma/part.
type TextSourceStatus struct {
	// Available é true quando há pasta do jogo validada ou unidade de texto
	// legível em data/.
	Available bool
	// Reason explica por que não há fonte (Available=false).
	Reason string
	// DataAvailable é true quando data/<plataforma|common>/partN tem ao menos
	// uma unidade de texto legível no idioma fonte.
	DataAvailable bool
	// GameRootInvalid marca pasta do jogo configurada mas que não passou na
	// validação (filelist/white bin ausente, ilegível ou inconsistente).
	GameRootInvalid bool
	// GameRootReason é a mensagem de validação da pasta do jogo inválida.
	GameRootReason string
}

// SourceStatusForPart resolve a fonte de texto da (platform, part) sem
// trocar a plataforma do Env nem criar diretórios.
func SourceStatusForPart(env *common.Env, part string, platform common.Platform) TextSourceStatus {
	part = common.NormalizePartID(part)
	if env == nil {
		return TextSourceStatus{Reason: "ambiente sem configuração"}
	}
	sourceLang := env.DefaultLanguage()
	roots := env.DataReadRootsFor(platform, part)
	dataAvailable := false
	for _, root := range roots {
		if textUnitInRoot(root, sourceLang) {
			dataAvailable = true
			break
		}
	}

	gameRoot := strings.TrimSpace(env.GameRootFor(part, platform.String()))
	gameRootInvalid := false
	gameRootReason := ""
	gameRootOK := false
	if gameRoot != "" {
		fl := filelist.FilelistService{}
		envP := env.WithPlatform(platform)
		fl.SetEnvProvider(func() *common.Env { return envP })
		v := fl.ValidateGameRootAt(part, gameRoot)
		if v.Configured && v.OK && len(v.Errors) == 0 {
			gameRootOK = true
		} else {
			gameRootInvalid = true
			errs := v.Errors
			if len(errs) == 0 {
				errs = []string{"instalação inválida"}
			}
			gameRootReason = fmt.Sprintf("instalação de %s (%s) em %s inválida: %s",
				sourcePlatformLabel(platform), sourcePartLabel(part), gameRoot,
				strings.Join(errs, "; "))
		}
	}

	status := TextSourceStatus{
		Available:       dataAvailable || gameRootOK,
		DataAvailable:   dataAvailable,
		GameRootInvalid: gameRootInvalid,
		GameRootReason:  gameRootReason,
	}
	if status.Available {
		return status
	}
	if gameRootInvalid {
		status.Reason = gameRootReason
		return status
	}
	status.Reason = fmt.Sprintf(
		"pasta do jogo de %s (%s) não configurada e sem unidades de texto em %s",
		sourcePlatformLabel(platform), sourcePartLabel(part), joinRoots(roots))
	return status
}

// SourceStatusForPlatform agrega as três parts: a plataforma está disponível
// quando alguma part tem fonte válida. Sem nenhuma, o motivo cita a primeira
// instalação configurada inválida ou a ausência de pasta/data.
func SourceStatusForPlatform(env *common.Env, platform common.Platform) (bool, string) {
	if env == nil {
		return false, "ambiente sem configuração"
	}
	partIDs := []string{"part1", "part2", "part3"}
	var invalidReasons []string
	for _, part := range partIDs {
		st := SourceStatusForPart(env, part, platform)
		if st.Available {
			return true, ""
		}
		if st.GameRootInvalid {
			invalidReasons = append(invalidReasons, st.GameRootReason)
		}
	}
	if len(invalidReasons) > 0 {
		return false, invalidReasons[0]
	}
	return false, fmt.Sprintf(
		"pasta do jogo de %s não configurada e sem unidades de texto em data/%s/part1..part3 (ou data/common)",
		sourcePlatformLabel(platform), common.DataSubdir(platform))
}

// textUnitInRoot procura (parando na primeira) uma unidade de texto com
// arquivo no idioma fonte dentro de root. A pasta filelist/ fica de fora,
// como em ScanDataRoots.
func textUnitInRoot(root, sourceLang string) bool {
	st, err := os.Stat(root)
	if err != nil || !st.IsDir() {
		return false
	}
	sourceLang = strings.ToLower(strings.TrimSpace(sourceLang))
	if sourceLang == "" {
		sourceLang = "us"
	}
	found := false
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, werr error) error {
		if werr != nil || d == nil {
			return nil
		}
		if d.IsDir() {
			if path != root && strings.EqualFold(d.Name(), "filelist") {
				return fs.SkipDir
			}
			return nil
		}
		base, lang := core.ParseUnitFileName(d.Name())
		if base == "" || lang != sourceLang {
			return nil
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			return nil
		}
		if _, ok := core.DetectContainer(path, filepath.ToSlash(rel)); !ok {
			return nil
		}
		found = true
		return fs.SkipAll
	})
	return found
}

func joinRoots(roots []string) string {
	if len(roots) == 0 {
		return "data/<plataforma>/partN"
	}
	return strings.Join(roots, ", ")
}

func sourcePlatformLabel(p common.Platform) string {
	switch p {
	case common.PlatformPS3:
		return "PlayStation 3"
	case common.PlatformX360:
		return "Xbox 360"
	default:
		return "Steam"
	}
}

func sourcePartLabel(part string) string {
	switch common.NormalizePartID(part) {
	case "part2":
		return "FFXIII-2"
	case "part3":
		return "LRFFXIII"
	default:
		return "FFXIII"
	}
}
