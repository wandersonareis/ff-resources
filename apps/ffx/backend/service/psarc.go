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
// A NAVEGAÇÃO do overlay continua no VbfService: a árvore do PSARC e a do
// .vbf são o mesmo navegador no frontend (vbfPath escolhe a fonte), então
// listar/extrair/exportar é um contrato só. Aqui ficam as operações que
// existem apenas no PSARC — empacotar o mods de volta num conjunto novo.
type PsarcService struct {
	meta *services.MetadataService
}

// PsarcBuildDefaults é a carga inicial do diálogo "Empacotar PSARC…": se o
// repack faz sentido com o estado atual (overlay PS3/PS4 aberto) e onde a
// saída é sugerida por padrão (<mods>/repack/<plataforma>).
func (s *PsarcService) PsarcBuildDefaults() dto.PsarcBuildDefaults {
	out := dto.PsarcBuildDefaults{
		Available: services.PsarcBuildAvailable(),
		OutDir:    services.DefaultPsarcBuildDir(),
	}
	out.Platform = common.CurrentPlatform().String()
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
// recomprimidas; destDir vazio usa a pasta sugerida. onlyChanged grava só as
// partes alteradas (padrão: conjunto completo), verify confere a estrutura da
// saída e deepVerify compara também os blocos intocados com a fonte.
func (s *PsarcService) BuildPsarc(version common.GameVersion, destDir string, onlyChanged, verify, deepVerify bool) (common.PsarcBuildResult, error) {
	if s.meta == nil {
		return common.PsarcBuildResult{}, fmt.Errorf("metadata service not initialized")
	}
	return s.meta.BuildPsarcWithOptions(version, destDir, common.PsarcBuildOptions{
		OnlyChanged: onlyChanged,
		Verify:      verify || deepVerify,
		DeepVerify:  deepVerify,
	})
}

// SelectPsarcBuildDir abre o seletor nativo de pasta para o destino do
// repack, começando na sugestão. Devolve "" no cancelamento.
func (s *PsarcService) SelectPsarcBuildDir() string {
	start := services.DefaultPsarcBuildDir()
	if start == "" {
		start = common.ModsRoot()
	}
	return dialog.PickDirectory("Empacotar PSARC em…", start)
}
