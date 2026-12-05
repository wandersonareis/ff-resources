package service

// Validação de IMAGEM. Duas fontes:
//   - bulk: o caminho do DDS é o rastro "<containerRel>/<nome>.dds"; container
//     e nome são procurados na visão de baseline por caminho (backup pristine,
//     filelist atual para caminho externo e data/partN como fallback). Não
//     achou nas duas fontes = erro.
//   - nó do filelist: o alvo é a imagem ABERTA (ref); o nome do arquivo
//     escolhido não importa.
//
// Cada arquivo é um job; DDS do mesmo container compartilham UMA leitura do
// container (a unidade de trabalho paralela é o container, com os arquivos
// dele validados em sequência).

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/white/imagery"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/shared/dto"
)

// ValidateImagesWithSource validates path-based image artifacts (bulk /
// translated / edits) against the destination baseline. The legacy
// ValidateImages keeps the ref-only behavior used by the image view.
func (s *Service) ValidateImagesWithSource(part, source string, items []dto.ImageValidateItem) ([]dto.ImageValidation, error) {
	part = config.NormalizePart(part)
	src, ok := normalizeValidationSource(source)
	if !ok {
		return nil, fmt.Errorf("fonte de validação inválida: %s", source)
	}
	if src == dto.ValidationSourceFilelist {
		for _, item := range items {
			if strings.TrimSpace(item.Ref) != "" {
				return s.validateImagesRef(part, items), nil
			}
		}
	}
	return s.validateImagesPath(part, src, items), nil
}

// validateImagesPath valida DDS por caminho contra a fonte escolhida.
func (s *Service) validateImagesPath(part, source string, items []dto.ImageValidateItem) []dto.ImageValidation {
	out := make([]dto.ImageValidation, len(items))
	for i := range out {
		out[i] = newImageValidation(source, items[i].Path)
	}

	type group struct {
		container string
		variant   string
		indexes   []int
	}
	groups := map[string]*group{}
	order := make([]string, 0, len(items))
	for i, item := range items {
		rel := normalizeTranslatedRel(item.Path)
		out[i].Path = rel
		if rel == "" {
			out[i].Warnings = append(out[i].Warnings, "caminho inválido")
			continue
		}
		dir := filepath.ToSlash(filepath.Dir(filepath.FromSlash(rel)))
		if dir == "" || dir == "." {
			out[i].Warnings = append(out[i].Warnings,
				"arquivo solto: o .dds precisa estar na pasta do container (o export deixa esse rastro)")
			continue
		}
		variant, _ := normalizeImageVariant(part, item.Variant)
		base := filepath.Base(rel)
		record := strings.TrimSuffix(base, filepath.Ext(base))
		out[i].Container = normalizeTranslatedRel(dir)
		out[i].ImageName = record
		key := variantRelKey(variant, dir)
		g := groups[key]
		if g == nil {
			g = &group{container: dir, variant: variant}
			groups[key] = g
			order = append(order, key)
		}
		g.indexes = append(g.indexes, i)
	}

	runFileWorkers(len(order), func(gi int) {
		key := order[gi]
		g := groups[key]
		dir, variant := g.container, g.variant
		effective := source
		var raw []byte
		var err error
		switch source {
		case dto.ValidationSourceData:
			effective = dto.ValidationSourceData
			raw, err = readDataOnlyFile(part, dir)
		case validationSourceInsertOnly:
			effective, raw, err = resolveBaseline(part, dir, baselineInsertOnly, variant)
		default:
			effective, raw, err = resolveBaseline(part, dir, baselineCompress, variant)
		}
		if err != nil {
			for _, i := range g.indexes {
				out[i].Source = effective
				if effective == dto.ValidationSourceData && source != validationSourceInsertOnly {
					out[i].Warnings = append(out[i].Warnings, containerMissingMessage(dir))
					continue
				}
				out[i].Errors = append(out[i].Errors, err.Error())
			}
			return
		}
		ref := ImageRef{Source: effective, Path: dir, Platform: ImagePlatformOf(dir), Variant: variant}
		nodes, nerr := listContainerNodes(part, ref, raw)
		if nerr != nil {
			for _, i := range g.indexes {
				out[i].Source = effective
				out[i].Errors = append(out[i].Errors, nerr.Error())
			}
			return
		}
		kind := ContainerKind(dir, raw)
		for _, i := range g.indexes {
			v := &out[i]
			v.Source = effective
			var found *common.ImageNode
			for n := range nodes {
				if imageNodeMatches(nodes[n], v.ImageName) {
					node := nodes[n]
					found = &node
					break
				}
			}
			if found == nil {
				v.Errors = append(v.Errors, imageMissingMessage(v.ImageName, dir))
				continue
			}
			nodeRef, derr := DecodeImageRef(found.ImageRef)
			if derr != nil {
				v.Errors = append(v.Errors, derr.Error())
				continue
			}
			sec, serr := ImageRecordSection(kind, raw, nodeRef.Entry)
			if serr != nil {
				v.Errors = append(v.Errors, serr.Error())
				continue
			}
			target, terr := imageTargetFromSection(part, nodeRef, sec)
			if terr != nil {
				v.Errors = append(v.Errors, terr.Error())
				continue
			}
			target.containerRel = dir
			target.payloadRel = found.Pair
			v.Found = true
			v.Container = dir
			v.Payload = found.Pair
			if c := CheckFilelistConflictVariant(part, []string{dir, found.Pair}, variant); c.Changed {
				v.Conflict = &c
			}
			dds, rerr := os.ReadFile(filepath.Join(
				imageItemRoot(part, items[i]), filepath.FromSlash(v.Path)))
			if rerr != nil {
				v.Errors = append(v.Errors, rerr.Error())
				continue
			}
			fillImageValidation(v, target, dds)
		}
	})
	return out
}

// ValidateImages valida UM OU VÁRIOS arquivos de imagem.
func (s *Service) ValidateImages(part, source string, items []dto.ImageValidateItem) ([]dto.ImageValidation, error) {
	part = config.NormalizePart(part)
	src, ok := normalizeValidationSource(source)
	if !ok {
		return nil, fmt.Errorf("fonte de validação inválida: %s", source)
	}
	if src == dto.ValidationSourceFilelist {
		return s.validateImagesRef(part, items), nil
	}
	return s.validateImagesData(part, items), nil
}

// ValidateImage é o caso de UM arquivo (array de 1).
func (s *Service) ValidateImage(part, source string, item dto.ImageValidateItem) (dto.ImageValidation, error) {
	res, err := s.ValidateImages(part, source, []dto.ImageValidateItem{item})
	if err != nil {
		return dto.ImageValidation{}, err
	}
	if len(res) == 0 {
		return dto.ImageValidation{}, nil
	}
	return res[0], nil
}

func newImageValidation(source, path string) dto.ImageValidation {
	return dto.ImageValidation{
		Path: path, Source: source,
		Warnings: []string{}, Errors: []string{},
	}
}

// validateImagesRef valida contra a imagem ABERTA (ref) — import pelo nó.
func (s *Service) validateImagesRef(part string, items []dto.ImageValidateItem) []dto.ImageValidation {
	out := make([]dto.ImageValidation, len(items))
	for i := range out {
		out[i] = newImageValidation(dto.ValidationSourceFilelist, items[i].Path)
		out[i].Ref = items[i].Ref
	}
	runFileWorkers(len(items), func(i int) {
		v := &out[i]
		item := items[i]
		if strings.TrimSpace(item.Ref) == "" {
			v.Errors = append(v.Errors, "referência da imagem ausente")
			return
		}
		ref, err := DecodeImageRef(item.Ref)
		if err != nil {
			v.Errors = append(v.Errors, err.Error())
			return
		}
		target, err := imageImportTargetFromRef(part, ref)
		if err != nil {
			v.Errors = append(v.Errors, err.Error())
			return
		}
		v.Container = target.containerRel
		v.Payload = target.payloadRel
		v.Found = true
		dds, err := os.ReadFile(item.Path)
		if err != nil {
			v.Errors = append(v.Errors, err.Error())
			return
		}
		fillImageValidation(v, target, dds)
	})
	return out
}

// validateImagesData valida o lote traduzido contra data/partN.
func (s *Service) validateImagesData(part string, items []dto.ImageValidateItem) []dto.ImageValidation {
	out := make([]dto.ImageValidation, len(items))
	for i := range out {
		out[i] = newImageValidation(dto.ValidationSourceData, items[i].Path)
	}

	type group struct {
		container string
		indexes   []int
	}
	groups := map[string]*group{}
	order := make([]string, 0, len(items))
	for i, item := range items {
		rel := normalizeTranslatedRel(item.Path)
		out[i].Path = rel
		if rel == "" {
			out[i].Warnings = append(out[i].Warnings, "caminho inválido")
			continue
		}
		dir := filepath.ToSlash(filepath.Dir(filepath.FromSlash(rel)))
		if dir == "" || dir == "." {
			out[i].Warnings = append(out[i].Warnings,
				"arquivo solto: o .dds precisa estar na pasta do container (o export deixa esse rastro)")
			continue
		}
		base := filepath.Base(rel)
		record := strings.TrimSuffix(base, filepath.Ext(base))
		out[i].Container = normalizeTranslatedRel(dir)
		out[i].ImageName = record
		g := groups[dir]
		if g == nil {
			g = &group{container: dir}
			groups[dir] = g
			order = append(order, dir)
		}
		g.indexes = append(g.indexes, i)
	}

	runFileWorkers(len(order), func(gi int) {
		dir := order[gi]
		g := groups[dir]
		raw, err := readDataOnlyFile(part, dir)
		if err != nil {
			msg := containerMissingMessage(dir)
			for _, i := range g.indexes {
				out[i].Warnings = append(out[i].Warnings, msg)
			}
			return
		}
		ref := ImageRef{Source: "data", Path: dir, Platform: ImagePlatformOf(dir)}
		nodes, err := listContainerNodes(part, ref, raw)
		if err != nil {
			for _, i := range g.indexes {
				out[i].Warnings = append(out[i].Warnings, err.Error())
			}
			return
		}
		kind := ContainerKind(dir, raw)
		for _, i := range g.indexes {
			v := &out[i]
			var found *common.ImageNode
			for n := range nodes {
				if imageNodeMatches(nodes[n], v.ImageName) {
					node := nodes[n]
					found = &node
					break
				}
			}
			if found == nil {
				v.Errors = append(v.Errors, imageMissingMessage(v.ImageName, dir))
				continue
			}
			nodeRef, err := DecodeImageRef(found.ImageRef)
			if err != nil {
				v.Errors = append(v.Errors, err.Error())
				continue
			}
			sec, err := ImageRecordSection(kind, raw, nodeRef.Entry)
			if err != nil {
				v.Errors = append(v.Errors, err.Error())
				continue
			}
			target, err := imageTargetFromSection(part, nodeRef, sec)
			if err != nil {
				v.Errors = append(v.Errors, err.Error())
				continue
			}
			target.containerRel = dir
			target.payloadRel = found.Pair
			v.Found = true
			v.Container = dir
			v.Payload = found.Pair
			dds, err := os.ReadFile(filepath.Join(
				imageItemRoot(part, items[i]), filepath.FromSlash(v.Path)))
			if err != nil {
				v.Errors = append(v.Errors, err.Error())
				continue
			}
			fillImageValidation(v, target, dds)
		}
	})
	return out
}

// fillImageValidation compara o DDS com o GTEX do container.
func fillImageValidation(v *dto.ImageValidation, target *imageImportTarget, dds []byte) {
	info, err := imagery.ParseDDSHeader(dds)
	if err != nil {
		v.Errors = append(v.Errors, "DDS inválido: "+err.Error())
		return
	}
	expected := gtexDDSFormat(target.gtex.Format)
	v.FormatExpected = expected.String()
	v.FormatActual = info.Format.String()
	v.FormatOK = info.Format == expected
	v.WidthExpected = uint32(target.gtex.Width)
	v.HeightExpected = uint32(target.gtex.Height)
	v.WidthActual = info.Width
	v.HeightActual = info.Height
	v.DimsOK = info.Width == v.WidthExpected && info.Height == v.HeightExpected
	v.MipsExpected = uint32(target.gtex.MipCount)
	v.MipsActual = info.MipMapCount
	v.MipsOK = info.MipMapCount == v.MipsExpected
	if !v.MipsOK && target.gtex.Type.IsCubemap() && info.MipMapCount == v.MipsExpected*6 {
		v.MipsOK = true
	}
	cube := info.Caps2&0x200 != 0
	cubeOK := cube == target.gtex.Type.IsCubemap()
	v.Compatible = v.FormatOK && v.DimsOK && v.MipsOK && cubeOK
	if !v.Compatible {
		v.Errors = append(v.Errors,
			"DDS incompatível com a imagem alvo (DX/dimensões/mipmaps)")
	}
	if _, err := prepareImageMips(target, dds); err != nil {
		v.Compatible = false
		v.Errors = append(v.Errors, err.Error())
	}
}

// imageItemRoot devolve a pasta base do DDS do item.
func imageItemRoot(part string, item dto.ImageValidateItem) string {
	if root := strings.TrimSpace(item.Root); root != "" {
		return root
	}
	if v, err := normalizeImageVariant(part, item.Variant); err == nil && v != "" {
		return TranslatedImagesRootVariant(part, v)
	}
	return TranslatedImagesRoot(part)
}

// readDataOnlyFile lê um caminho interno SOMENTE de data/partN.
func readDataOnlyFile(part, rel string) ([]byte, error) {
	dir, err := config.PartRoot("data", part)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
}

func containerMissingMessage(container string) string {
	return fmt.Sprintf(
		"%s: container não encontrado em data/partN — extraia pelo menu de contexto do filelist e importe de novo",
		container)
}

func imageMissingMessage(name, container string) string {
	return fmt.Sprintf(
		"imagem %q não encontrada no container %s (data/partN)", name, container)
}
