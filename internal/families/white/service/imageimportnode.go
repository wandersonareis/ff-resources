package service

// IMPORT DE IMAGEM NA IMAGEM VISTA: sem nome de arquivo; valida DX,
// dimensões e mipmaps contra a ref aberta.
// TODO(binarios): permitir importar binários ou duplas (tabela + payload).

import (
	"fmt"

	"ffresources/internal/shared/dto"
)

func (s *Service) PreviewImportImageFile(part, ref, path string, opts dto.ImageImportOptions) (dto.ImageImportFileSummary, error) {
	v, err := s.ValidateImage(part, dto.ValidationSourceFilelist, dto.ImageValidateItem{
		Ref: ref, Path: path,
	})
	if err != nil {
		return dto.ImageImportFileSummary{}, err
	}
	out := dto.ImageImportFileSummary{
		Path: path, Ref: ref, SavesBinary: opts.WriteMods,
		FormatExpected: v.FormatExpected, FormatActual: v.FormatActual, FormatOK: v.FormatOK,
		WidthExpected: v.WidthExpected, HeightExpected: v.HeightExpected,
		WidthActual: v.WidthActual, HeightActual: v.HeightActual, DimsOK: v.DimsOK,
		MipsExpected: v.MipsExpected, MipsActual: v.MipsActual, MipsOK: v.MipsOK,
		Compatible: v.Compatible,
		Errors:     v.Errors,
		Warnings:   v.Warnings,
	}
	return out, nil
}

// ImportImageFile aplica o DDS na imagem vista (a ref), sem comparar nome.
func (s *Service) ImportImageFile(part, ref, path string, opts dto.ImageImportOptions) (dto.ImageImportFileSummary, error) {
	summary, err := s.PreviewImportImageFile(part, ref, path, opts)
	if err != nil {
		return summary, err
	}
	if !summary.Compatible {
		return summary, fmt.Errorf("imagem incompatível")
	}
	if err := s.ImportImage(part, ref, path, opts); err != nil {
		return summary, err
	}
	return summary, nil
}
