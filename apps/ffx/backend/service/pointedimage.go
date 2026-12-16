package service

// Métodos bound da tela "Extrair imagens" do appmenu (janela filha
// /w/#image-extract): o usuário aponta texturas .dds.phyre em qualquer
// pasta, vê a lista e a prévia, escolhe formato e extrai AO LADO de cada
// container. Nada aqui lê aba ativa, versão selecionada ou caminho
// canônico do app — toda a regra mora no appcore; esta casca só abre o
// seletor nativo e traduz o formato pedido pela tela.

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

// PointedImageItemDTO é um item da listagem apontada (contrato da tela
// compartilhada; o FF13 devolve a mesma forma a partir do núcleo White).
type PointedImageItemDTO struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	DestBase string `json:"destBase"`
	Format   string `json:"format,omitempty"`
	Width    uint32 `json:"width,omitempty"`
	Height   uint32 `json:"height,omitempty"`
	Platform string `json:"platform,omitempty"`
}

// PointedImageListingDTO é a listagem completa de um lote apontado.
type PointedImageListingDTO struct {
	SourcePath     string                `json:"sourcePath"`
	DestDir        string                `json:"destDir"`
	Items          []PointedImageItemDTO `json:"items"`
	IgnoredRecords int                   `json:"ignoredRecords"`
	TotalRecords   int                   `json:"totalRecords"`
	Errors         []string              `json:"errors,omitempty"`
}

// PointedImagePreviewDTO é a prévia sob demanda de UM item apontado.
type PointedImagePreviewDTO struct {
	PNGData  string `json:"pngData"`
	Width    uint32 `json:"width"`
	Height   uint32 `json:"height"`
	Format   string `json:"format,omitempty"`
	Platform string `json:"platform,omitempty"`
}

// SelectPointedPhyres abre o seletor múltiplo de texturas da tela de
// extração. Devolve os caminhos escolhidos (vazio = cancelou).
func (s *ImageService) SelectPointedPhyres() []string {
	paths, ok := nativedialog.PickOpenMulti("Extrair imagens — selecione as texturas", []application.FileFilter{
		{DisplayName: "Texturas (*.dds.phyre)", Pattern: "*.dds.phyre"},
		{DisplayName: "Todos os arquivos (*.*)", Pattern: "*.*"},
	})
	if !ok {
		return []string{}
	}
	return paths
}

// ListPointedPhyres retrata cada phyre apontado (header parseado, sem
// decodificar o lote). Arquivo inválido vira erro por item na listagem e
// não entra nos itens extraíveis.
func (s *ImageService) ListPointedPhyres(paths []string) PointedImageListingDTO {
	out := PointedImageListingDTO{
		Items:        []PointedImageItemDTO{},
		TotalRecords: len(paths),
	}
	seen := map[string]bool{}
	for _, path := range paths {
		abs, err := filepath.Abs(strings.TrimSpace(path))
		if err != nil {
			out.Errors = append(out.Errors, path+": "+err.Error())
			out.IgnoredRecords++
			continue
		}
		if seen[abs] {
			continue
		}
		seen[abs] = true
		info, perr := appcore.ProbePhyre(abs)
		if perr != nil {
			out.Errors = append(out.Errors, filepath.Base(abs)+": "+perr.Error())
			out.IgnoredRecords++
			continue
		}
		destBase := appcore.PointedPhyreDestBase(abs)
		out.Items = append(out.Items, PointedImageItemDTO{
			ID:       abs,
			Name:     filepath.Base(destBase),
			Size:     info.Size,
			DestBase: destBase,
			Format:   info.Format,
			Width:    info.Width,
			Height:   info.Height,
			Platform: info.Platform,
		})
		if out.SourcePath == "" {
			out.SourcePath = filepath.Dir(abs)
			out.DestDir = filepath.Dir(abs)
		}
	}
	return out
}

// PreviewPointedPhyre decodifica a prévia PNG de UM phyre apontado.
func (s *ImageService) PreviewPointedPhyre(path string) (PointedImagePreviewDTO, error) {
	pngData, info, err := appcore.PhyrePreviewPNG(path)
	if err != nil {
		return PointedImagePreviewDTO{}, err
	}
	return PointedImagePreviewDTO{
		PNGData:  pngData,
		Width:    info.Width,
		Height:   info.Height,
		Format:   info.Format,
		Platform: info.Platform,
	}, nil
}

// pointedArtifacts traduz o formato da tela ("dds"|"png"|"dds+png") para os
// artefatos do appcore.
func pointedArtifacts(format string) ([]appcore.ImageArtifact, error) {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "dds":
		return []appcore.ImageArtifact{appcore.ImageDDS}, nil
	case "png":
		return []appcore.ImageArtifact{appcore.ImagePNG}, nil
	case "dds+png":
		return []appcore.ImageArtifact{appcore.ImageDDS, appcore.ImagePNG}, nil
	default:
		return nil, fmt.Errorf("formato %q inválido (esperado dds, png ou dds+png)", format)
	}
}

// ExtractPointedPhyres extrai os phyres apontados ao lado de cada um, nos
// formatos pedidos. Overwrite=false recusa destino existente por arquivo
// (a tela confirma tudo-antes via modal único).
func (s *ImageService) ExtractPointedPhyres(paths []string, format string, overwrite bool) (dto.BatchResult, error) {
	artifacts, err := pointedArtifacts(format)
	if err != nil {
		return dto.BatchResult{}, err
	}
	collision := appcore.CollisionFail
	if overwrite {
		collision = appcore.CollisionOverwrite
	}
	res, err := appcore.ExtractImages(context.Background(), appcore.ExtractImagesRequest{
		Phyres:    paths,
		Formats:   artifacts,
		Collision: collision,
	})
	if err != nil {
		return dto.BatchResult{}, err
	}
	out := dto.BatchResult{Done: []string{}, Failed: []string{}, Skipped: []string{}}
	for _, oc := range res.Outcomes {
		out.Total++
		label := filepath.Base(oc.Input)
		switch oc.Status {
		case appcore.StatusWritten, appcore.StatusOverwritten:
			out.Done = append(out.Done, oc.Output)
		case appcore.StatusCollision:
			out.Failed = append(out.Failed, oc.Reason+": destino já existe")
		case appcore.StatusMismatch:
			out.Failed = append(out.Failed, label+": "+oc.Reason)
		default:
			out.Failed = append(out.Failed, label+": "+oc.Reason)
		}
	}
	return out, nil
}

// PointedTargetsExist responde, por caminho, se o destino já existe — é a
// conferência que alimenta o modal único de colisão da tela.
func (s *ImageService) PointedTargetsExist(paths []string) []bool {
	out := make([]bool, len(paths))
	for i, p := range paths {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			out[i] = true
		}
	}
	return out
}
