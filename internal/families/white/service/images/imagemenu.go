package images

// Operações de imagem usadas pelo MENU NATIVO (sem frontend): apontar um
// container/arquivo, listar/exportar as imagens dele e aplicar um DDS num
// registro identificado pelo nome do arquivo.
//
// O contrato é o mesmo do fluxo translated/images: o diretório do container é
// relativo a data/partN e o registro é o nome do .dds sem a extensão (nome.ext
// no WPD, N.tipo no TRB). O par tabela + payload .imgb é validado antes de
// qualquer gravação.

import (
	"fmt"
	"path/filepath"
	"strings"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/shared/dto"
)

// ImageRefFromPath resolve um caminho apontado (container ou imagem direta)
// para a ref da imagem/container. O caminho precisa estar em data/<part> ou
// mods/<part>.
func (s *ImageService) ImageRefFromPath(part, path string) (string, error) {
	part = config.NormalizePart(part)
	rel, variant, err := imageRelVariantFromPath(part, path)
	if err != nil {
		return "", err
	}
	if kind, _ := core.ImageDataKind(rel); core.IsResidentFaceImage(rel) || kind == "file" || core.IsContainerExt(rel) {
		return core.EncodeImageRef(core.ImageRef{
			Source:   "data",
			Path:     rel,
			Platform: core.ImagePlatformOf(rel),
			Variant:  variant,
		}), nil
	}
	return "", fmt.Errorf("arquivo não é imagem nem container de imagem: %s", rel)
}

// ListImageRefsFromPath devolve as imagens do container apontado (todos os
// registros de imagem) ou a própria imagem direta. Container sem imagens
// devolve lista vazia.
func (s *ImageService) ListImageRefsFromPath(part, path string) ([]string, error) {
	part = config.NormalizePart(part)
	ref, err := s.ImageRefFromPath(part, path)
	if err != nil {
		return nil, err
	}
	r, err := core.DecodeImageRef(ref)
	if err != nil {
		return nil, err
	}
	if r.Entry == "" && !core.IsContainerExt(r.Path) {
		return []string{ref}, nil
	}
	nodes, err := (ImageService{}).ListImageContainer(part, ref)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(nodes))
	for _, node := range nodes {
		if node.Kind == "image" && node.ImageRef != "" {
			out = append(out, node.ImageRef)
		}
	}
	return out, nil
}

// ExportImages exporta as refs em UM formato ("dds" ou "png"). destRoot vazio
// usa o destino canônico mods/exports/images/<part>.
func (s *ImageService) ExportImages(part string, refs []string, format, destRoot string) (dto.BatchResult, error) {
	part = config.NormalizePart(part)
	format = strings.ToLower(strings.TrimSpace(format))
	if format != "dds" && format != "png" {
		return dto.BatchResult{}, fmt.Errorf("formato %q inválido (esperado dds ou png)", format)
	}

	res := dto.BatchResult{Done: []string{}, Failed: []string{}, Skipped: []string{}, Total: len(refs)}
	for _, ref := range refs {
		r, err := core.DecodeImageRef(ref)
		if err != nil {
			res.Failed = append(res.Failed, ref+": "+err.Error())
			continue
		}
		dest, derr := ImageExtractTarget(part, r, destRoot)
		if derr != nil {
			res.Failed = append(res.Failed, r.Path+": "+derr.Error())
			continue
		}
		rel, err := imageExportRelative(part, r)
		if err != nil {
			res.Failed = append(res.Failed, r.Path+": "+err.Error())
			continue
		}
		dir := filepath.Join(dest, filepath.Dir(filepath.FromSlash(rel)))
		name := filepath.Base(rel)
		target := filepath.Join(dir, name+"."+format)
		if err := (ImageService{}).saveImage(part, ref, format, target); err != nil {
			res.Failed = append(res.Failed, rel+": "+err.Error())
			continue
		}
		res.Done = append(res.Done, target)
	}
	return res, nil
}

// PreviewImportImagePair valida o container + DDS e devolve o resumo do import.
// O registro alvo é o nome do DDS sem extensão; o par tabela + .imgb precisa
// existir em data/partN ou no filelist configurado.
func (s *ImageService) PreviewImportImagePair(part, containerPath, ddsPath string, opts dto.ImageImportOptions) (dto.ImageImportFileSummary, error) {
	ref, err := (ImageService{}).imagePairRef(part, containerPath, ddsPath)
	if err != nil {
		return dto.ImageImportFileSummary{}, err
	}
	return s.PreviewImportImageFile(part, ref, ddsPath, opts)
}

// ImportImagePair aplica o DDS no registro identificado pelo par
// container + nome do DDS.
func (s *ImageService) ImportImagePair(part, containerPath, ddsPath string, opts dto.ImageImportOptions) (dto.ImageImportFileSummary, error) {
	ref, err := (ImageService{}).imagePairRef(part, containerPath, ddsPath)
	if err != nil {
		return dto.ImageImportFileSummary{}, err
	}
	summary, err := s.PreviewImportImageFile(part, ref, ddsPath, opts)
	if err != nil {
		return summary, err
	}
	if !summary.Compatible {
		return summary, fmt.Errorf("imagem incompatível")
	}
	if err := s.ImportImage(part, ref, ddsPath, opts); err != nil {
		return summary, err
	}
	return summary, nil
}

// imagePairRef resolve a ref do registro a partir do container e do nome do
// DDS. Imagem direta (.dds/.png/face .imgb) usa o próprio arquivo.
func (ImageService) imagePairRef(part, containerPath, ddsPath string) (string, error) {
	part = config.NormalizePart(part)
	if !strings.EqualFold(filepath.Ext(ddsPath), ".dds") {
		return "", fmt.Errorf("selecione um arquivo .dds")
	}
	rel, err := imageRelFromPath(part, containerPath)
	if err != nil {
		return "", err
	}
	if !core.IsContainerExt(rel) {
		return "", fmt.Errorf("aponte a tabela do container de imagem (.xgr/.trb/.wpd/.bin), não o payload .imgb nem uma imagem direta")
	}

	record := strings.TrimSuffix(filepath.Base(ddsPath), filepath.Ext(ddsPath))
	target, err := resolveImageImportTargetSource(part, rel, record, dto.ValidationSourceData)
	if err != nil {
		return "", err
	}
	return core.EncodeImageRef(target.ref), nil
}

// imageRelFromPath devolve o caminho interno relativo a data/<part> ou
// mods/<part>[_<sigla>]. Caminho fora dessas raízes é recusado.
func imageRelFromPath(part, path string) (string, error) {
	rel, _, err := imageRelVariantFromPath(part, path)
	return rel, err
}

// imageRelVariantFromPath é imageRelFromPath devolvendo também a variante
// detectada pelo segmento de pasta ("" = neutro).
func imageRelVariantFromPath(part, path string) (string, string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", "", fmt.Errorf("caminho vazio")
	}
	part = config.NormalizePart(part)
	abs, err := filepath.Abs(path)
	if err == nil {
		path = abs
	}
	p := parts.Get(part)
	for _, kind := range []string{"data", "mods"} {
		root, err := config.DataRoot(kind)
		if err != nil {
			continue
		}
		variants := []string{core.SourceNeutral}
		if kind == "mods" {
			variants = append(variants, p.Siglas()...)
		}
		for _, variant := range variants {
			base := filepath.Join(root, part)
			if variant != core.SourceNeutral {
				base += p.VariantSuffix(variant)
			}
			rel, rerr := filepath.Rel(base, path)
			if rerr != nil {
				continue
			}
			rel = filepath.ToSlash(rel)
			if rel != "." && rel != ".." && !strings.HasPrefix(rel, "../") {
				if variant == core.SourceNeutral {
					variant = ""
				}
				return rel, variant, nil
			}
		}
	}
	return "", "", fmt.Errorf("aponte um arquivo dentro de %s (ou %s[_sigla])",
		common.AppDataDir(part), common.AppModsDir(part))
}

// imageRecordNames lista os registros de imagem do container para a mensagem
// de erro (máximo 12, com contagem do restante).
func imageRecordNames(nodes []common.ImageNode) string {
	names := make([]string, 0, len(nodes))
	for _, node := range nodes {
		if node.Kind == "image" && strings.TrimSpace(node.Name) != "" {
			names = append(names, node.Name)
		}
	}
	if len(names) == 0 {
		return "nenhum registro de imagem"
	}
	const max = 12
	if len(names) > max {
		return strings.Join(names[:max], ", ") + fmt.Sprintf(" … e mais %d", len(names)-max)
	}
	return strings.Join(names, ", ")
}
