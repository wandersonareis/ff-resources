package service

// IMPORT DE IMAGEM NA IMAGEM VISTA: sem nome de arquivo; valida DX,
// dimensões e mipmaps contra a ref aberta.
// TODO(binarios): permitir importar binários ou duplas (tabela + payload).

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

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

// PreviewImportImageNodeBinary é o import do CONTEXTO DA ÁRVORE de um nó de
// imagem: aceita DDS (nome não importa) ou um binário pronto (.imgb ou
// container). O view da imagem continua usando PreviewImportImageFile.
func (s *Service) PreviewImportImageNodeBinary(part, ref, path string, opts dto.ImageImportOptions) (dto.ImageImportFileSummary, error) {
	opts = normalizeImageImportOptions(opts)
	refDecoded, err := DecodeImageRef(ref)
	if err != nil {
		return dto.ImageImportFileSummary{}, err
	}
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".dds":
		return s.PreviewImportImageFile(part, ref, path, opts)
	}

	tableFile, err := ResolveImageFile(part, refDecoded)
	if err != nil {
		return dto.ImageImportFileSummary{}, err
	}
	tableRaw, err := tableFile.Read()
	if err != nil {
		return dto.ImageImportFileSummary{}, err
	}
	candidate, err := os.ReadFile(path)
	if err != nil {
		return dto.ImageImportFileSummary{}, err
	}
	out := dto.ImageImportFileSummary{
		Path: path, Ref: ref, Binary: true, SavesBinary: opts.WriteMods,
		Errors: []string{}, Warnings: []string{}, Compatible: true,
	}

	if ext == ".imgb" {
		target, terr := imageImportTargetFromRef(part, refDecoded)
		if terr != nil {
			out.Compatible = false
			out.Errors = append(out.Errors, terr.Error())
			return out, nil
		}
		report, verr := validateImagePayload(part, target.containerRel, tableRaw, target.payload, candidate)
		if verr != nil {
			out.Compatible = false
			out.Errors = append(out.Errors, verr.Error())
			return out, nil
		}
		if !report.Compatible {
			out.Compatible = false
			out.Errors = append(out.Errors, fmt.Sprintf(
				"payload incompatível (esperado %d bytes, importado %d)", report.Expected, report.Actual))
		}
		return out, nil
	}

	if !IsContainerExt(path) {
		return out, fmt.Errorf("extensão não suportada: %s", ext)
	}
	targetRel := canonicalImageRel(part, refDecoded)
	report, verr := validateImageContainer(part, targetRel, tableRaw, candidate)
	if verr != nil {
		out.Compatible = false
		out.Errors = append(out.Errors, verr.Error())
		return out, nil
	}
	out.Warnings, out.Errors = imageSetIssues(report)
	out.Compatible = len(out.Errors) == 0
	return out, nil
}

// ImportImageNodeBinary aplica o DDS ou o binário pronto no alvo da ref.
func (s *Service) ImportImageNodeBinary(part, ref, path string, opts dto.ImageImportOptions) (dto.ImageImportFileSummary, error) {
	opts = normalizeImageImportOptions(opts)
	summary, err := s.PreviewImportImageNodeBinary(part, ref, path, opts)
	if err != nil {
		return summary, err
	}
	if !summary.Compatible {
		return summary, fmt.Errorf("imagem incompatível")
	}
	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".dds" {
		return summary, s.ImportImage(part, ref, path, opts)
	}
	refDecoded, err := DecodeImageRef(ref)
	if err != nil {
		return summary, err
	}
	variant := imageVariantOfRef(part, refDecoded)
	if variant == "" {
		if v, verr := normalizeImageVariant(part, opts.Variant); verr == nil {
			variant = v
		}
	}
	candidate, err := os.ReadFile(path)
	if err != nil {
		return summary, err
	}
	var rel string
	if ext == ".imgb" {
		target, terr := imageImportTargetFromRef(part, refDecoded)
		if terr != nil {
			return summary, terr
		}
		rel = target.payloadRel
	} else {
		rel = canonicalImageRel(part, refDecoded)
	}
	if rel == "" {
		return summary, fmt.Errorf("caminho do alvo vazio")
	}
	if opts.WriteMods {
		if err := writeModsFileVariant(part, variant, rel, candidate); err != nil {
			return summary, err
		}
	}
	if opts.InsertFilelist {
		out, ierr := s.InsertBlobs(part, []InsertItem{{RelPath: rel, Data: candidate, Variant: variant}}, opts.FilelistConflictResolution)
		if ierr != nil {
			return summary, ierr
		}
		if len(out) == 0 || !out[0].Inserted {
			return summary, fmt.Errorf("não indexado no filelist: %s", rel)
		}
	}
	invalidateCollection(part)
	InvalidateImageFileIndex(part)
	return summary, nil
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
