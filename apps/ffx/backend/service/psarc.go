package service

import (
	"fmt"

	"ffresources/apps/ffx/backend/dialog"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/service"
	"ffresources/internal/shared/dto"
)

// PsarcService é o módulo de bindings do PSARC (PS3/PS4): o preview e o
// repack do conjunto.
//
// A NAVEGAÇÃO do overlay é do GameContentService (o mesmo contrato do .vbf,
// com o source PSARC por trás). Aqui ficam as operações que existem apenas no
// PSARC — empacotar o mods de volta num conjunto novo e a limpeza do mods.
type PsarcService struct {
	meta *services.MetadataService
}

// PsarcBuildDefaults é a carga inicial do diálogo "Empacotar PSARC…": se o
// repack faz sentido com o estado atual (overlay PS3/PS4 aberto) e onde a
// saída é sugerida por padrão (<mods>/repack/<plataforma>).
func (s *PsarcService) PsarcBuildDefaults() dto.PsarcBuildDefaults {
	env := sessionEnv()
	out := dto.PsarcBuildDefaults{
		Available: services.PsarcBuildAvailable(env),
		OutDir:    services.DefaultPsarcBuildDir(env),
	}
	out.Platform = env.Platform().String()
	return out
}

// PreviewPsarcBuild resume o repack do conjunto aberto (PS3 = 1 arquivo,
// PS4 = P1..PN): quantas entradas o overlay substitui, quais partes são
// reescritas ou copiadas, o espaço que falta e os arquivos ignorados. Não lê
// payload — é o resumo do diálogo, não o build.
func (s *PsarcService) PreviewPsarcBuild(version common.GameVersion) (common.PsarcBuildPreview, error) {
	if s.meta == nil {
		return common.PsarcBuildPreview{}, fmt.Errorf("metadata service not initialized")
	}
	return s.meta.PreviewPsarcBuild(version)
}

// BuildPsarc reempacota o conjunto em destDir. As entradas intocadas são
// copiadas VERBATIM (sem descomprimir/recomprimir) e só as alteradas são
// recomprimidas; destDir vazio usa a pasta sugerida. O conjunto é sempre
// completo: as partes sem substituição são copiadas, nunca puladas, e a
// estrutura da saída é verificada.
func (s *PsarcService) BuildPsarc(version common.GameVersion, destDir string) (common.PsarcBuildResult, error) {
	if s.meta == nil {
		return common.PsarcBuildResult{}, fmt.Errorf("metadata service not initialized")
	}
	return s.meta.BuildPsarcWithOptions(version, destDir, common.PsarcBuildOptions{Verify: true})
}

// ListPsarcBuildIgnored devolve todos os arquivos do mods sem contraparte no
// conjunto aberto nem soltos na árvore do jogo — o preview manda só uma
// amostra e o botão "Sumário" lê a lista completa sob demanda.
func (s *PsarcService) ListPsarcBuildIgnored() ([]string, error) {
	if s.meta == nil {
		return []string{}, fmt.Errorf("metadata service not initialized")
	}
	return s.meta.PsarcBuildIgnoredFiles()
}

// ListPsarcBuildLoose devolve os arquivos do mods que vivem FORA do PSARC
// (ex.: LocKit do PS3) e serão copiados ao lado do conjunto.
func (s *PsarcService) ListPsarcBuildLoose() ([]string, error) {
	if s.meta == nil {
		return []string{}, fmt.Errorf("metadata service not initialized")
	}
	return s.meta.PsarcBuildLooseFiles()
}

// PreviewPsarcBuildCleanup varre o mods da plataforma ativa e resume o que a
// limpeza removeria (idênticos à fonte e fantasmas) sem apagar nada.
func (s *PsarcService) PreviewPsarcBuildCleanup() (common.PsarcBuildCleanupPreview, error) {
	if s.meta == nil {
		return common.PsarcBuildCleanupPreview{}, fmt.Errorf("metadata service not initialized")
	}
	return s.meta.PreviewPsarcBuildCleanup()
}

// CleanPsarcBuildFiles remove do mods os binários redundantes/fantasmas e,
// com nonUS, também os binários de texto de outras localizações (opt-in). A
// UI mostra o preview e pede confirmação antes de chamar.
func (s *PsarcService) CleanPsarcBuildFiles(nonUS bool) (common.PsarcBuildCleanupResult, error) {
	if s.meta == nil {
		return common.PsarcBuildCleanupResult{}, fmt.Errorf("metadata service not initialized")
	}
	return s.meta.CleanPsarcBuildFiles(nonUS)
}

// SelectPsarcBuildDir abre o seletor nativo de pasta para o destino do
// repack, começando na sugestão. Devolve "" no cancelamento.
func (s *PsarcService) SelectPsarcBuildDir() string {
	env := sessionEnv()
	start := services.DefaultPsarcBuildDir(env)
	if start == "" {
		start = env.ModsRoot()
	}
	return dialog.PickDirectory("Empacotar PSARC em…", start)
}
