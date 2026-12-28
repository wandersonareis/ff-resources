package interactions

import (
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/interfaces"
)

type IGameLocation interface {
	interfaces.IInteractionBase
}

type GameLocation struct {
	*interactionBase
}

func newGameLocation(path string, config ISetAppConfig) IGameLocation {
	gameLocation := &GameLocation{
		interactionBase: &interactionBase{
			targetDir: path,
			config:    config,
			configKey: "GameFilesLocation",
		},
	}
	gameLocation.seedTargetDirectory(path)
	return gameLocation
}

// SetTargetDirectory persiste imediatamente no config.json (via base) e
// garante a existência do diretório. A sessão ativa reconstrói o Env na
// próxima leitura (revision do AppConfig).
func (g *GameLocation) SetTargetDirectory(path string) error {
	if err := g.interactionBase.SetTargetDirectory(path); err != nil {
		return err
	}
	target := g.interactionBase.GetTargetDirectory()
	if target != "" {
		_ = common.EnsurePathExists(target)
	}
	return nil
}
