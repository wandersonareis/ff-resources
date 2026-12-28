package service

import (
	"path/filepath"
	"strings"

	"ffresources/internal/families/ffx/appcore"
	"ffresources/internal/families/ffx/profile/common"
	services "ffresources/internal/families/ffx/service"
)

// PopulateService expõe o "popular dados" à tela /w/#populate: preview e
// populate por lista embutida da plataforma ESCOLHIDA na tela (vazia = a
// ativa, que é só a sugestão inicial). A tela faz análise → confirmação →
// execução; aqui só se resolve as raízes dos containers a partir da
// CONFIG do app.
type PopulateService struct{}

// PopulateInitialSelection é a plataforma ativa do app — só o ponto de
// partida da tela, que deixa trocar livremente.
type PopulateInitialSelection struct {
	Platform string `json:"platform"`
}

// PopulateInitialSelection devolve a plataforma ativa para a tela abrir nela.
func (PopulateService) PopulateInitialSelection() PopulateInitialSelection {
	return PopulateInitialSelection{Platform: sessionEnv().Platform().String()}
}

// PreviewPopulateData conta o que o populate faria, sem gravar.
func (PopulateService) PreviewPopulateData(platform string) (appcore.PopulateResult, error) {
	env := sessionEnv()
	return appcore.PreviewPopulateData(env, populateRequest(env, platform))
}

// PopulateData materializa a árvore pristine da plataforma escolhida por
// complemento e invalida os caches derivados (a árvore de data/ mudou).
func (PopulateService) PopulateData(platform string) (appcore.PopulateResult, error) {
	env := sessionEnv()
	res, err := appcore.PopulateData(env, populateRequest(env, platform))
	if err != nil {
		return res, err
	}
	services.InvalidateViewCaches(env)
	return res, nil
}

func populateRequest(env *common.Env, platform string) appcore.PopulateRequest {
	chosen := env.Platform()
	if strings.TrimSpace(platform) != "" {
		chosen = common.ParsePlatform(platform)
	}
	roots, looseRoots := populateRoots(env, chosen)
	return appcore.PopulateRequest{Platform: chosen.String(), Roots: roots, LooseRoots: looseRoots}
}

// populateRoots resolve as pastas de containers/soltos da platform a partir da
// CONFIG do app (nunca de uma lista em disco): Steam = pasta do exe do jogo;
// NSW = romfs apontado no campo do executável; PS3 = raiz efetiva (USRDIR),
// que também é a raiz dos soltos (LocKit); PS4 = pasta do dump. Vazio/resulta
// nil cai no fallback de CandidateRoots (env + GameFilesRoot) do populate.
func populateRoots(env *common.Env, platform common.Platform) (roots, looseRoots []string) {
	switch platform {
	case common.PlatformSteam:
		if exe := strings.TrimSpace(env.GameExeLocation()); exe != "" {
			roots = []string{filepath.Dir(exe)}
		}
	case common.PlatformNSW:
		if romfs := strings.TrimSpace(env.GameExeLocation()); romfs != "" {
			roots = []string{romfs}
		}
	case common.PlatformPS3:
		if loc := strings.TrimSpace(env.PlatformLocation(common.PlatformPS3)); loc != "" {
			eff := common.EffectiveRoot(loc, common.PlatformPS3)
			roots = []string{eff, loc}
			looseRoots = []string{eff}
		}
	case common.PlatformPS4:
		if loc := strings.TrimSpace(env.PlatformLocation(common.PlatformPS4)); loc != "" {
			roots = []string{loc}
		}
	}
	return roots, looseRoots
}
