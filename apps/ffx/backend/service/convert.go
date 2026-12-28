package service

import (
	"strings"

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
	svc := artifactconvert.New(func() formatters.Options {
		return sessionEnv().ArtifactOptions(nil)
	}, platforms)
	// O nome por entrada do FFX singulariza a base bulk ("events" ->
	// "event_…"), como no export canônico; o unir faz o caminho de volta.
	svc.SingularBase = func(base string) string {
		if base == "events" {
			return "event"
		}
		return strings.Replace(base, "_events", "_event", 1)
	}
	svc.PluralBase = func(base string) string {
		if base == "event" {
			return "events"
		}
		return strings.Replace(base, "_event", "_events", 1)
	}
	return svc
}
