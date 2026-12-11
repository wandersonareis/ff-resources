package service

import (
	"ffresources/apps/ffx/backend/dialog"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/service"
)

// VbfService guarda só o que NÃO pertence ao navegador de conteúdo: os
// seletores nativos de pasta do "Extrair para…". O navegador do container
// (.vbf e PSARC) é o GameContentService, que resolve a plataforma.
type VbfService struct {
	meta *services.MetadataService
}

// SelectVbfExtractDir abre o seletor nativo de pasta para o "Extrair
// para…", começando na raiz de dados do jogo. Devolve "" no cancelamento.
func (s *VbfService) SelectVbfExtractDir() string {
	return dialog.PickDirectory("Extrair para…", common.GameFilesRoot)
}

// SelectVbfImageExtractDir escolhe a RAIZ onde DDS/PNG extraídos do .vbf
// serão gravados — mods/images por padrão; abaixo dela o caminho interno do
// container é somado na gravação (por isso o picker abre na raiz e não já
// com o caminho interno, que duplicaria a raiz). O picker é o mesmo do
// export de imagens da árvore data/.
func (s *VbfService) SelectVbfImageExtractDir() string {
	return pickImageExportDir()
}
