package service

import (
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/platform/artifactconvert"
	formatters "ffresources/internal/shared/artifact"
)

// NewConvertService monta o serviço COMPARTILHADO do conversor com o
// perfil do FFX (fonte us, alvo br, identidade posicional). A factory é
// reavaliada a cada chamada frontend.
func NewConvertService() *artifactconvert.Service {
	platforms := make([]string, 0, 4)
	for _, p := range common.ConfigurablePlatforms() {
		platforms = append(platforms, p.String())
	}
	return artifactconvert.New(func() formatters.Options {
		return common.ArtifactOptions(nil)
	}, platforms)
}
