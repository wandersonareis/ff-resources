package core

// Per-codec content validators. Each one reads/decodes its format, reduces the
// result to the format-neutral models in contentvalidation and delegates the
// actual comparison rules there. Nothing here writes or re-compresses.

import (
	"fmt"
	"strings"

	imgbcore "ffresources/internal/families/white/codecs/imgb/core"
	"ffresources/internal/families/white/codecs/ztr"
	"ffresources/internal/families/white/contentvalidation"
	"ffresources/internal/families/white/imagery"
	"ffresources/internal/shared/dto"
)

// ValidateZTRText compares two raw .ztr files by key occurrence.
func ValidateZTRText(targetRaw, candidateRaw []byte) (contentvalidation.TextReport, error) {
	target, err := ztr.Read(targetRaw)
	if err != nil {
		return contentvalidation.TextReport{}, fmt.Errorf("ZTR alvo inválido: %w", err)
	}
	candidate, err := ztr.Read(candidateRaw)
	if err != nil {
		return contentvalidation.TextReport{}, fmt.Errorf("ZTR importado inválido: %w", err)
	}
	return contentvalidation.CompareText(
		contentvalidation.Text{Keys: target.IDs},
		contentvalidation.Text{Keys: candidate.IDs},
	), nil
}

// ValidateWPDText extracts the first .ztr record from each WPD container and
// delegates to ValidateZTRText.
func ValidateWPDText(targetRaw, candidateRaw []byte) (contentvalidation.TextReport, error) {
	_, target, ok := DetectWpdZtr(targetRaw)
	if !ok {
		return contentvalidation.TextReport{}, fmt.Errorf("container alvo sem registro .ztr")
	}
	_, candidate, ok := DetectWpdZtr(candidateRaw)
	if !ok {
		return contentvalidation.TextReport{}, fmt.Errorf("container importado sem registro .ztr")
	}
	return ValidateZTRText(target, candidate)
}

// ValidateImageContainer compares image records (name + GTEX) from two
// containers. Records without GTEX are ignored, matching the editor listing.
func ValidateImageContainer(part, rel string, targetRaw, candidateRaw []byte) (contentvalidation.ImageSetReport, error) {
	target, err := ImageRecordsFromRaw(part, rel, targetRaw)
	if err != nil {
		return contentvalidation.ImageSetReport{}, fmt.Errorf("container alvo: %w", err)
	}
	candidate, err := ImageRecordsFromRaw(part, rel, candidateRaw)
	if err != nil {
		return contentvalidation.ImageSetReport{}, fmt.Errorf("container importado: %w", err)
	}
	return contentvalidation.CompareImages(target, candidate), nil
}

// ValidateImagePayload compares the candidate .imgb size with the target
// payload size, or with the container's mip-table extent when the target
// payload is unavailable.
func ValidateImagePayload(part, rel string, tableRaw, targetPayload, candidatePayload []byte) (contentvalidation.PayloadReport, error) {
	expected := int64(len(targetPayload))
	if expected == 0 {
		var err error
		expected, err = imagePayloadExtent(part, rel, tableRaw)
		if err != nil {
			return contentvalidation.PayloadReport{}, err
		}
	}
	return contentvalidation.ComparePayload(expected, int64(len(candidatePayload))), nil
}

// validateDDSImage compares a DDS file with the target GTEX record.
func validateDDSImage(target contentvalidation.Image, ddsRaw []byte) (contentvalidation.ImageReport, error) {
	info, err := imagery.ParseDDSHeader(ddsRaw)
	if err != nil {
		return contentvalidation.ImageReport{}, fmt.Errorf("DDS inválido: %w", err)
	}
	actual := contentvalidation.Image{
		Name:     target.Name,
		Format:   info.Format.String(),
		Width:    info.Width,
		Height:   info.Height,
		MipCount: info.MipMapCount,
		Cubemap:  info.Caps2&0x200 != 0,
	}
	if actual.Cubemap && target.MipCount > 0 && info.MipMapCount == target.MipCount*6 {
		actual.MipCount = target.MipCount
	}
	report := contentvalidation.CompareImages([]contentvalidation.Image{target}, []contentvalidation.Image{actual})
	if len(report.Records) == 0 {
		return contentvalidation.ImageReport{}, fmt.Errorf("DDS sem comparação")
	}
	return report.Records[0], nil
}

// ValidateTextArtifact compares the target ZTR keys with the artifact rows.
func ValidateTextArtifact(keys []string, rows []dto.TextRow) contentvalidation.TextReport {
	candidate := make([]string, 0, len(rows))
	for _, row := range rows {
		name := TextNodeRowName(row)
		if name == "" {
			candidate = append(candidate, "")
			continue
		}
		candidate = append(candidate, name)
	}
	return contentvalidation.CompareText(
		contentvalidation.Text{Keys: keys},
		contentvalidation.Text{Keys: candidate},
	)
}

// ImageRecordsFromRaw builds the neutral image records of a WPD/TRB container
// without reading the payload.
func ImageRecordsFromRaw(part, rel string, raw []byte) ([]contentvalidation.Image, error) {
	ref := ImageRef{Source: "data", Path: rel, Platform: ImagePlatformOf(rel)}
	nodes, err := ListContainerNodes(part, ref, raw)
	if err != nil {
		return nil, err
	}
	kind := ContainerKind(rel, raw)
	out := make([]contentvalidation.Image, 0, len(nodes))
	for _, node := range nodes {
		if node.Kind != "image" {
			continue
		}
		nodeRef, err := DecodeImageRef(node.ImageRef)
		if err != nil {
			continue
		}
		sec, err := ImageRecordSection(kind, raw, nodeRef.Entry)
		if err != nil {
			continue
		}
		gtex, err := imgbcore.SectionGTEX(sec)
		if err != nil {
			continue
		}
		out = append(out, contentvalidation.Image{
			Name:     node.Name,
			Format:   GTEXDDSFormat(gtex.Format).String(),
			Width:    uint32(gtex.Width),
			Height:   uint32(gtex.Height),
			MipCount: uint32(gtex.MipCount),
			Cubemap:  gtex.Type.IsCubemap(),
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("container sem registros de imagem com GTEX")
	}
	return out, nil
}

// imagePayloadExtent is the highest offset+size across all image mip tables.
func imagePayloadExtent(part, rel string, tableRaw []byte) (int64, error) {
	ref := ImageRef{Source: "data", Path: rel, Platform: ImagePlatformOf(rel)}
	nodes, err := ListContainerNodes(part, ref, tableRaw)
	if err != nil {
		return 0, err
	}
	kind := ContainerKind(rel, tableRaw)
	var extent int64
	found := false
	for _, node := range nodes {
		if node.Kind != "image" {
			continue
		}
		nodeRef, derr := DecodeImageRef(node.ImageRef)
		if derr != nil {
			continue
		}
		sec, serr := ImageRecordSection(kind, tableRaw, nodeRef.Entry)
		if serr != nil {
			continue
		}
		gtex, gerr := imgbcore.SectionGTEX(sec)
		if gerr != nil {
			continue
		}
		mips, merr := imgbcore.ParseMipInfoTable(sec, gtex)
		if merr != nil {
			continue
		}
		for _, m := range mips {
			end := int64(m.Offset) + int64(m.Size)
			if end > extent {
				extent = end
			}
			found = true
		}
	}
	if !found {
		return 0, fmt.Errorf("tabela sem mipmaps de imagem")
	}
	return extent, nil
}

// TextReportIssues formats a key report for the bulk/node summaries.
func TextReportIssues(report contentvalidation.TextReport, unitID, source string) (warnings, errors []string) {
	if !report.Compatible {
		errors = append(errors, fmt.Sprintf(
			"incompatível: nenhuma chave do binário existe na unidade %q (%s)", unitID, source))
		return warnings, errors
	}
	if report.Missing > 0 {
		warnings = append(warnings, fmt.Sprintf(
			"%s: %d chave(s) da unidade não estão no binário; permanecem como estão", unitID, report.Missing))
	}
	if report.Extra > 0 {
		warnings = append(warnings, fmt.Sprintf(
			"%s: %d chave(s) do binário não existem na unidade; serão ignoradas", unitID, report.Extra))
	}
	return warnings, errors
}

// ImageSetIssues formats the set report. Missing candidate names are errors;
// target records absent from the candidate are warnings.
func ImageSetIssues(report contentvalidation.ImageSetReport) (warnings, errors []string) {
	if len(report.MissingNames) > 0 {
		errors = append(errors, fmt.Sprintf(
			"imagem(ns) sem registro no container alvo: %s", strings.Join(report.MissingNames, ", ")))
	}
	for _, rep := range report.Records {
		if !rep.Found || rep.Compatible {
			continue
		}
		var diffs []string
		if !rep.FormatOK {
			diffs = append(diffs, fmt.Sprintf("DX %s → %s", rep.FormatExpected, rep.FormatActual))
		}
		if !rep.DimsOK {
			diffs = append(diffs, fmt.Sprintf("dimensões %dx%d → %dx%d",
				rep.WidthExpected, rep.HeightExpected, rep.WidthActual, rep.HeightActual))
		}
		if !rep.MipsOK {
			diffs = append(diffs, fmt.Sprintf("mips %d → %d", rep.MipsExpected, rep.MipsActual))
		}
		if !rep.CubeOK {
			diffs = append(diffs, "cubemap divergente")
		}
		errors = append(errors, fmt.Sprintf("%s: incompatível (%s)", rep.Name, strings.Join(diffs, "; ")))
	}
	if len(report.MissingTargetNames) > 0 {
		warnings = append(warnings, fmt.Sprintf(
			"%d imagem(ns) do container alvo não estão no binário importado", len(report.MissingTargetNames)))
	}
	return warnings, errors
}
