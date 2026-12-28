package images

// Operações de imagem usadas pelo MENU NATIVO (sem frontend): apontar um
// container/arquivo, listar/exportar as imagens dele e aplicar um DDS num
// registro identificado pelo nome do arquivo.
//
// Exportar é "apontar e extrair": o arquivo apontado é lido de onde está,
// sem exigir hierarquia de pastas — o rel interno (usado no nome do export)
// é derivado do caminho canônico quando ele está em data/<part> ou
// mods/<part>, e do último segmento <partN>[_sigla] (ou só do nome do
// arquivo) quando está fora delas; nesse caso a ref carrega o caminho
// absoluto em Disk e o payload é o .imgb irmão do arquivo apontado.
//
// No import (par container + DDS) o contrato é o mesmo do fluxo
// translated/images: o diretório do container é relativo a data/partN e o
// registro é o nome do .dds sem a extensão (nome.ext no WPD, N.tipo no TRB).
// O par tabela + payload .imgb é validado antes de qualquer gravação.

import (
	"fmt"
	"path/filepath"
	"strings"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/shared/dto"
)

// ImageRefFromPath resolve um caminho apontado (container ou imagem direta)
// para a ref da imagem/container. Em data/<part> ou mods/<part> a ref é a
// canônica de sempre; fora delas (apontar e extrair) o rel interno é
// derivado do último segmento <partN>[_sigla>] do caminho — ou do nome do
// arquivo — e a ref carrega o absoluto em Disk para a leitura sair do
// arquivo apontado.
func (s *ImageService) ImageRefFromPath(part, path string) (string, error) {
	env := s.env()
	part = common.NormalizePartID(part)
	rel, variant, disk, err := imageRelVariantFromPath(env, part, path)
	if err != nil {
		return "", err
	}
	if kind, _ := core.ImageDataKind(rel); core.IsResidentFaceImage(rel) || kind == "file" || core.IsContainerExt(rel) {
		return core.EncodeImageRef(core.ImageRef{
			Source:   "data",
			Path:     rel,
			Platform: core.ImagePlatformOf(rel),
			Variant:  variant,
			Disk:     disk,
		}), nil
	}
	return "", fmt.Errorf("arquivo não é imagem nem container de imagem: %s", path)
}

// ListImageRefsFromPath devolve as imagens do container apontado (todos os
// registros de imagem) ou a própria imagem direta. Container sem imagens
// devolve lista vazia.
func (s *ImageService) ListImageRefsFromPath(part, path string) ([]string, error) {
	part = common.NormalizePartID(part)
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
	env := s.env()
	part = common.NormalizePartID(part)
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
		dest, derr := ImageExtractTarget(env, part, r, destRoot)
		if derr != nil {
			res.Failed = append(res.Failed, r.Path+": "+derr.Error())
			continue
		}
		rel, err := imageExportRelative(env, part, r)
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
	env := ImageService{}.env()
	part = common.NormalizePartID(part)
	if !strings.EqualFold(filepath.Ext(ddsPath), ".dds") {
		return "", fmt.Errorf("selecione um arquivo .dds")
	}
	rel, err := imageRelFromPath(env, part, containerPath)
	if err != nil {
		return "", err
	}
	if !core.IsContainerExt(rel) {
		return "", fmt.Errorf("aponte a tabela do container de imagem (.xgr/.xfv/.trb/.wpd/.bin), não o payload .imgb nem uma imagem direta")
	}

	record := strings.TrimSuffix(filepath.Base(ddsPath), filepath.Ext(ddsPath))
	target, err := resolveImageImportTargetSource(env, part, rel, record, dto.ValidationSourceData)
	if err != nil {
		return "", err
	}
	return core.EncodeImageRef(target.ref), nil
}

// imageRelFromPath devolve o caminho interno relativo a data/<part> ou
// mods/<part>[_sigla]; fora das raízes canônicas, deriva o rel do último
// segmento <partN>[_sigla>] do caminho apontado (ou só do nome do arquivo).
func imageRelFromPath(env *common.Env, part, path string) (string, error) {
	rel, _, _, err := imageRelVariantFromPath(env, part, path)
	return rel, err
}

// imageRelVariantFromPath é imageRelFromPath devolvendo também a variante
// detectada pelo segmento de pasta ("" = neutro) e, quando o caminho está
// fora das raízes canônicas, o caminho absoluto apontado em disco (disk).
func imageRelVariantFromPath(env *common.Env, part, path string) (rel, variant, disk string, err error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", "", "", fmt.Errorf("caminho vazio")
	}
	part = common.NormalizePartID(part)
	abs, aerr := filepath.Abs(path)
	if aerr == nil {
		path = abs
	}
	p := parts.Get(part)
	// data/: plataforma + common (common nunca tem dimensão de áudio).
	for _, root := range env.DataReadRoots(part) {
		base := root
		r, ferr := filepath.Rel(base, path)
		if ferr != nil {
			continue
		}
		r = filepath.ToSlash(r)
		if r != "." && r != ".." && !strings.HasPrefix(r, "../") {
			return r, "", "", nil
		}
	}
	if root, rerr := env.DataRoot("mods"); rerr == nil {
		variants := append([]string{core.SourceNeutral}, p.Siglas(env.Platform())...)
		for _, v := range variants {
			base := filepath.Join(root, part)
			if v != core.SourceNeutral {
				base += p.VariantSuffix(v, env.Platform())
			}
			r, ferr := filepath.Rel(base, path)
			if ferr != nil {
				continue
			}
			r = filepath.ToSlash(r)
			if r != "." && r != ".." && !strings.HasPrefix(r, "../") {
				if v == core.SourceNeutral {
					v = ""
				}
				return r, v, "", nil
			}
		}
	}
	// Apontar e extrair: fora das raízes canônicas, o rel sai do caminho
	// apontado e a leitura vai para o próprio arquivo (disk).
	rel, variant = relFromPointedPath(env, part, path)
	return rel, variant, path, nil
}

// relFromPointedPath deriva o rel interno de um caminho apontado fora das
// raízes canônicas: tudo depois do último segmento <partN>[_sigla>] (a
// sigla só é honrada quando o segmento é a part pedida); sem segmento de
// part, sobra só o nome do arquivo.
func relFromPointedPath(env *common.Env, part, abs string) (string, string) {
	segs := strings.Split(filepath.ToSlash(abs), "/")
	for i := len(segs) - 2; i >= 0; i-- {
		seg := strings.ToLower(segs[i])
		stem, sigla := seg, ""
		if j := strings.LastIndex(seg, "_"); j > 0 {
			stem, sigla = seg[:j], seg[j+1:]
		}
		switch stem {
		case "part1", "part2", "part3":
		default:
			continue
		}
		variant := ""
		if stem == part {
			for _, s := range parts.Get(stem).Siglas(env.Platform()) {
				if s == sigla {
					variant = s
				}
			}
		}
		return strings.Join(segs[i+1:], "/"), variant
	}
	return segs[len(segs)-1], ""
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
