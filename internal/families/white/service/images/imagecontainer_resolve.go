package images

import (
	"bytes"
	imgbcore "ffresources/internal/families/white/codecs/imgb/core"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"fmt"
	"strings"
)

// ImageSection resolve a seção da imagem e o arquivo de conteúdo.
func ImageSection(part string, r core.ImageRef) ([]byte, core.ImageFile, error) {
	table, err := filelist.ResolveImageFile(part, r)
	if err != nil {
		return nil, core.ImageFile{}, err
	}
	raw, err := table.Read()
	if err != nil {
		return nil, core.ImageFile{}, err
	}
	kind := core.ContainerKind(r.Path, raw)
	if kind == "" {
		return nil, core.ImageFile{}, fmt.Errorf("imagem: container desconhecido (%s)", r.Path)
	}
	sec, err := core.ImageRecordSection(kind, raw, r.Entry)
	if err != nil {
		return nil, core.ImageFile{}, err
	}
	return sec, table, nil
}

// Diagnostics devolve formato/dimensões sem decodificar a imagem. É usado
// pela UI para decidir se o nó é imagem.
func Diagnostics(part string, r core.ImageRef) (imgbcore.ImageInfo, error) {
	sec, _, err := ImageSection(part, r)
	if err != nil {
		return imgbcore.ImageInfo{}, err
	}
	g, err := imgbcore.SectionGTEX(sec)
	if err != nil {
		return imgbcore.ImageInfo{}, err
	}
	return imgbcore.ImageInfo{
		Format:      imgbcore.FormatName(g.Format),
		Width:       uint32(g.Width),
		Height:      uint32(g.Height),
		MipmapCount: uint32(g.MipCount),
		Layers:      g.LayerCount(),
	}, nil
}

// DecodeImageDDS devolve o DDS completo/prévia e os metadados.
func DecodeImageDDS(part string, r core.ImageRef, allMips bool) ([]byte, imgbcore.ImageInfo, error) {
	var info imgbcore.ImageInfo
	sec, table, err := ImageSection(part, r)
	if err != nil {
		return nil, info, err
	}
	payload, err := filelist.ResolveImagePayload(part, r, table.Rel)
	if err != nil {
		return nil, info, err
	}
	content, err := payload.Read()
	if err != nil {
		return nil, info, err
	}
	platform := imgbcore.PlatformWin32
	switch strings.ToLower(r.Platform) {
	case "ps3":
		platform = imgbcore.PlatformPS3
	case "x360":
		platform = imgbcore.PlatformX360
	}
	if platform == imgbcore.PlatformX360 {
		// Recusa antes de montar o DDS: exportar dados crus seria pior que
		// explicar por que a textura não conversa.
		g, gerr := imgbcore.SectionGTEX(sec)
		if gerr != nil {
			return nil, info, gerr
		}
		if cerr := x360Convertible(g); cerr != nil {
			return nil, info, cerr
		}
	}
	return imgbcore.BuildDDS(sec, bytes.NewReader(content), platform, allMips)
}
