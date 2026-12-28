package service

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/text"
	"ffresources/internal/platform/artifactconvert"
	formatters "ffresources/internal/shared/artifact"
)

// NewConvertService monta o serviço COMPARTILHADO do conversor com o
// perfil do FF13 (identidade por chave, par da config). A factory é
// reavaliada a cada chamada frontend — o par vem da config viva. A
// plataforma (segmento final do nome canônico v3) é a configurada,
// igual à do export (common.DataSubdir(config.Platform())).
func NewConvertService() *artifactconvert.Service {
	platforms := make([]string, 0, 3)
	for _, p := range common.ConfigurablePlatforms() {
		platforms = append(platforms, common.DataSubdir(p))
	}
	return artifactconvert.New(func() formatters.Options {
		env := config.LoadEnv()
		opts := text.TextArtifactOptions(env)
		opts.Platform = common.DataSubdir(env.Platform())
		return opts
	}, platforms)
}
