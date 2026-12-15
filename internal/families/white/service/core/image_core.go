package core

import (
	imgbcore "ffresources/internal/families/white/codecs/imgb/core"
	"ffresources/internal/families/white/codecs/wpd"
	"ffresources/internal/families/white/profile/common"
	"fmt"
	"strings"
)

// ListContainerNodes lista os registros de um container já lido. Usado pelo
// ListImageContainer e pela validação em lote (que lê o container UMA vez).
func ListContainerNodes(part string, r ImageRef, raw []byte) ([]common.ImageNode, error) {
	kind := ContainerKind(r.Path, raw)
	if kind == "" {
		return nil, fmt.Errorf("imagem: formato de container desconhecido (%s)", r.Path)
	}
	pairRel := r.Payload
	if pairRel == "" {
		pairRel = ImagePairPath(r.Path)
	}

	nodes := make([]common.ImageNode, 0, 32)
	switch kind {
	case "wpd":
		wf, err := wpd.Read(raw)
		if err != nil {
			return nil, err
		}
		for _, rec := range wf.Header.Records {
			entry := fmt.Sprintf("rec:%s.%s", rec.Name, rec.Extension)
			node := common.ImageNode{
				ID:   EncodeImageRef(ImageRef{Source: r.Source, Root: r.Root, Path: r.Path, Entry: entry, Payload: pairRel, Platform: ImagePlatformOf(r.Path), Variant: r.Variant, Disk: r.Disk}),
				Name: rec.Name + "." + rec.Extension,
				Path: entry,
				Size: rec.Size,
				Kind: "file",
				Pair: pairRel,
			}
			if IsImageRecordExt(rec.Extension) {
				if sec, ok := wf.ExtractRecord(rec.Name, rec.Extension); ok {
					if _, gerr := imgbcore.SectionGTEX(sec); gerr == nil {
						node.Kind = "image"
						node.ImageRef = node.ID
						node.Container = "wpd"
					}
				}
			} else if strings.EqualFold(rec.Extension, "ykd") {
				// Tela de UI: o registro abre o preview de layout (não é imagem).
				node.Kind = "ykd"
				node.ImageRef = node.ID
				node.Container = "wpd"
			}
			nodes = append(nodes, node)
		}
	case "trb":
		h, entries, err := imgbcore.ParseTRB(raw)
		if err != nil {
			return nil, err
		}
		for i, e := range entries {
			sec, serr := h.SectionData(raw, e)
			name := fmt.Sprintf("%d", i)
			if serr == nil {
				if sh, herr := imgbcore.ParseSectionHeader(sec); herr == nil {
					name = fmt.Sprintf("%d.%s", i, sh.TypeName())
				}
			}
			entry := fmt.Sprintf("trb:%d", i)
			node := common.ImageNode{
				ID:   EncodeImageRef(ImageRef{Source: r.Source, Root: r.Root, Path: r.Path, Entry: entry, Payload: pairRel, Platform: ImagePlatformOf(r.Path), Variant: r.Variant, Disk: r.Disk}),
				Name: name,
				Path: entry,
				Size: e.Length,
				Kind: "file",
				Pair: pairRel,
			}
			if serr == nil {
				if _, gerr := imgbcore.SectionGTEX(sec); gerr == nil {
					node.Kind = "image"
					node.ImageRef = node.ID
					node.Container = "trb"
				}
			}
			nodes = append(nodes, node)
		}
	}
	return nodes, nil
}
