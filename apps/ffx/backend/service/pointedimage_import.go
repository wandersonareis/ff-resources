package service

// Métodos bound da tela "Importar imagens" do appmenu (janela filha
// /w/#image-import): o usuário aponta texturas .dds.phyre em qualquer pasta,
// escolhe UMA imagem para visualizar + um .dds (avulso: casa por formato e
// dimensões, dispensando o nome) ou VÁRIOS .dds (em lote: casa por nome,
// formato e dimensões). A saída é a pasta imported/ ao lado de cada binário
// (convenção reaproveitável em shared/pointedimport, via
// appcore.ImportOutputPath) — nenhum caminho canônico do app participa.
//
// O casamento é do frontend (metadados da listagem + da prévia do DDS); aqui
// cada par é REVALIDADO na gravação (appcore.ValidateDDSForPhyre +
// ddsphyre.PackDDS) e a gravação em si é o pack sobre o container APONTADO.

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/ffx/appcore"
	"ffresources/internal/platform/nativedialog"
	"ffresources/internal/shared/dto"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// PointedImportPair é um par da tela "Importar imagens": ItemID é o id do
// item apontado (o caminho absoluto do .dds.phyre na listagem) e DDSPath o
// arquivo .dds escolhido.
type PointedImportPair struct {
	ItemID  string `json:"itemId"`
	DDSPath string `json:"ddsPath"`
}

func pointedImportPhyreFilters() []application.FileFilter {
	return []application.FileFilter{
		{DisplayName: "Texturas (*.dds.phyre)", Pattern: "*.dds.phyre"},
		{DisplayName: "Todos os arquivos (*.*)", Pattern: "*.*"},
	}
}

func pointedImportDDSFilters() []application.FileFilter {
	return []application.FileFilter{
		{DisplayName: "DirectDraw Surface (*.dds)", Pattern: "*.dds"},
		{DisplayName: "Todos os arquivos (*.*)", Pattern: "*.*"},
	}
}

// SelectImportPhyres abre o seletor múltiplo de texturas da tela de import.
// Devolve os caminhos escolhidos (vazio = cancelou).
func (s *ImageService) SelectImportPhyres() []string {
	paths, ok := nativedialog.PickOpenMulti("Importar imagens — selecione as texturas", pointedImportPhyreFilters())
	if !ok {
		return []string{}
	}
	return paths
}

// SelectImportDDS abre o seletor de UM .dds (fluxo avulso da tela: o DDS casa
// com a imagem VISUALIZADA por formato e dimensões, dispensando o nome).
func (s *ImageService) SelectImportDDS() string {
	path, ok := nativedialog.PickOpenSingle("Importar imagens — selecione o .dds", pointedImportDDSFilters())
	if !ok {
		return ""
	}
	return path
}

// SelectImportDDSFiles abre o seletor de VÁRIOS .dds (em lote: cada arquivo
// casa sozinho com as imagens do binário por nome, formato e dimensões).
func (s *ImageService) SelectImportDDSFiles() []string {
	paths, ok := nativedialog.PickOpenMulti("Importar imagens — selecione os .dds", pointedImportDDSFilters())
	if !ok {
		return []string{}
	}
	return paths
}

// PreviewPointedDDS decodifica a prévia PNG de UM .dds apontado (o box
// direito da tela) com o retrato do header (formato/dimensões).
func (s *ImageService) PreviewPointedDDS(path string) (PointedImagePreviewDTO, error) {
	pngData, info, err := appcore.PreviewDDSFile(path)
	if err != nil {
		return PointedImagePreviewDTO{}, err
	}
	return PointedImagePreviewDTO{
		PNGData: pngData,
		Width:   info.Width,
		Height:  info.Height,
		Format:  info.Format,
	}, nil
}

// PointedImageIdentical diz se o .dds escolhido produz MESMO conteúdo do
// phyre apontado — a mesma régua do comparador de cópias do app
// (appcore.PhyreDDSIdentical sobre ddsphyre.PayloadHash). Conteúdo idêntico
// NÃO é erro: a tela avisa e desliga o importar (gravar seria um no-op).
func (s *ImageService) PointedImageIdentical(itemID, ddsPath string) (bool, error) {
	dds, err := os.ReadFile(ddsPath)
	if err != nil {
		return false, fmt.Errorf("lendo %s: %w", filepath.Base(ddsPath), err)
	}
	return appcore.PhyreDDSIdentical(itemID, dds)
}

// ImportPointedImages importa cada par (textura apontada ← .dds) para a
// pasta imported/ ao lado do binário: o pack é ddsphyre.PackDDS sobre o
// container APONTADO (reimportar sobrescreve — a pasta é reaproveitável por
// design). Antes do pack o par é revalidado (appcore.ValidateDDSForPhyre:
// formato/dimensões/mips em TODAS as plataformas); divergência é falha por
// par e nada é gravado. O resultado espelha o BatchResult do backend.
func (s *ImageService) ImportPointedImages(pairs []PointedImportPair) (dto.BatchResult, error) {
	res := dto.BatchResult{Done: []string{}, Failed: []string{}, Skipped: []string{}}
	if len(pairs) == 0 {
		return res, fmt.Errorf("nenhum par selecionado")
	}
	ddsCache := map[string][]byte{}
	for _, pair := range pairs {
		res.Total++
		label := strings.TrimSpace(filepath.Base(pair.DDSPath))
		if label == "" {
			label = pair.DDSPath
		}
		if strings.TrimSpace(pair.DDSPath) == "" {
			res.Failed = append(res.Failed, "nenhum .dds selecionado")
			continue
		}
		dds, ok := ddsCache[pair.DDSPath]
		if !ok {
			raw, rerr := os.ReadFile(pair.DDSPath)
			if rerr != nil {
				res.Failed = append(res.Failed, label+": "+rerr.Error())
				continue
			}
			dds = raw
			ddsCache[pair.DDSPath] = dds
		}
		if verr := appcore.ValidateDDSForPhyre(pair.ItemID, dds); verr != nil {
			res.Failed = append(res.Failed, label+": incompatível — "+verr.Error())
			continue
		}
		out, ierr := appcore.ImportImageFile(context.Background(), appcore.ImportImageRequest{
			DDS:       pair.DDSPath,
			Phyres:    []string{pair.ItemID},
			Collision: appcore.CollisionOverwrite,
		})
		if ierr != nil {
			res.Failed = append(res.Failed, label+": "+ierr.Error())
			continue
		}
		for _, oc := range out.Outcomes {
			switch oc.Status {
			case appcore.StatusWritten, appcore.StatusOverwritten:
				res.Done = append(res.Done, oc.Output)
			default:
				res.Failed = append(res.Failed, label+": "+oc.Reason)
			}
		}
	}
	return res, nil
}
