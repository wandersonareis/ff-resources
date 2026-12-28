package images

import (
	"encoding/binary"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"

	"ffresources/internal/families/white/codecs/wpd"
	"ffresources/internal/families/white/codecs/ykd"
	"ffresources/internal/families/white/imagery"
	"ffresources/internal/families/white/profile/parts"
	logging "ffresources/internal/shared/logging"
)

// Preview de TELA de um arquivo .ykd: o grafo de blocos + sprites + texturas
// decodificadas. O ykd não tem animação de texto nem o conteúdo dos textos;
// o preview desenha o layout estático (transform base) e placeholders de
// texto.

const (
	ykdCanvasWidth  = 1280
	ykdCanvasHeight = 720

	// Faixa aceita para o tamanho de fonte (px) de blocos tipo 5. Blocos
	// tipo 6 guardam ID/estilo nesse campo, não pixels (ver ApplyYkdText).
	ykdMinFontSize = 4
	ykdMaxFontSize = 128
)

type ykdTextureLocation struct {
	Rel  string
	Name string
	Ext  string
}

type ykdState struct {
	mu       sync.Mutex
	index    map[string]map[string]ykdTextureLocation
	textures map[string]common.YkdTexture
}

func ykdStateFor(env *common.Env) *ykdState {
	return common.StoreFor(env, "white.images.ykd", func() *ykdState {
		return &ykdState{
			index:    map[string]map[string]ykdTextureLocation{},
			textures: map[string]common.YkdTexture{},
		}
	})
}

// GetYkdScreen lê o registro .ykd da ref e devolve o preview da tela.
func (ImageService) GetYkdScreen(part, ref string) (common.YkdScreen, error) {
	env := ImageService{}.env()
	part = common.NormalizePartID(part)
	r, err := core.DecodeImageRef(ref)
	if err != nil {
		return common.YkdScreen{}, err
	}
	if strings.TrimSpace(r.Entry) == "" {
		return common.YkdScreen{}, fmt.Errorf("ykd: a referência não aponta para um registro")
	}

	data, table, err := ImageSection(env, part, r)
	if err != nil {
		return common.YkdScreen{}, err
	}
	file, err := ykd.Parse(data)
	if err != nil {
		return common.YkdScreen{}, fmt.Errorf("ykd: %w", err)
	}

	raw, err := table.Read()
	if err != nil {
		return common.YkdScreen{}, err
	}
	container, err := wpd.Read(raw)
	if err != nil {
		return common.YkdScreen{}, err
	}

	localTextures := make(map[string]wpd.Record)
	for _, record := range container.Header.Records {
		if core.IsImageRecordExt(record.Extension) {
			key := strings.ToLower(record.Name)
			if _, exists := localTextures[key]; !exists {
				localTextures[key] = record
			}
		}
	}

	recordName, recordExt := core.SplitImageRecordKey(r.Entry)
	pristine := ykdPristineTextParams(env, part, table.Rel, recordName, recordExt)

	screen := common.YkdScreen{
		CanvasWidth:  ykdCanvasWidth,
		CanvasHeight: ykdCanvasHeight,
		Textures:     make(map[string]common.YkdTexture),
		Header: common.YkdHeader{
			Unknown1: file.Header.Unknown1,
			U2:       int(file.Header.U2),
			U3:       int(file.Header.U3),
			U4:       int(file.Header.U4),
			U5:       int(file.Header.U5),
		},
	}

	// Seletor rápido: todas as telas do mesmo container WPD.
	for _, record := range container.Header.Records {
		if !strings.EqualFold(record.Extension, "ykd") {
			continue
		}
		siblingRef := core.ImageRef{
			Source:   r.Source,
			Root:     r.Root,
			Path:     r.Path,
			Entry:    fmt.Sprintf("rec:%s.%s", record.Name, record.Extension),
			Payload:  r.Payload,
			Platform: r.Platform,
		}
		screen.Siblings = append(screen.Siblings, common.YkdScreenRef{
			Name: record.Name + "." + record.Extension,
			Ref:  core.EncodeImageRef(siblingRef),
		})
	}
	sort.Slice(screen.Siblings, func(i, j int) bool { return screen.Siblings[i].Name < screen.Siblings[j].Name })

	resources := make(map[int32]*common.YkdResource, len(file.Resources))
	resourcePositions := make(map[int32]int, len(file.Resources))
	globalTextures := textureIndexFor(env, part)
	missing := make(map[string]bool)

	for i := range file.Resources {
		source := &file.Resources[i]
		resource := common.YkdResource{
			Index:        source.Index,
			Type:         source.Type,
			TypeName:     ykdResourceTypeName(source.Type),
			Name:         source.Name,
			SourceX:      source.SourceX,
			SourceY:      source.SourceY,
			SourceWidth:  source.SourceWidth,
			SourceHeight: source.SourceHeight,
			ViewWidth:    source.ViewWidth,
			ViewHeight:   source.ViewHeight,
			Flags:        source.Flags,
			Colors:       source.Colors,
		}

		key := strings.TrimSpace(source.Name)
		if source.Type == 1 || key == "" {
			resource.Missing = source.Type != 1
		} else if texture, ok := resolveYkdTexture(env, part, r, key, localTextures, globalTextures); ok {
			screen.Textures[key] = texture
			resource.Texture = key
		} else {
			resource.Missing = true
			missing[key] = true
		}

		resourcePositions[source.Index] = len(screen.Resources)
		screen.Resources = append(screen.Resources, resource)
	}

	for index, position := range resourcePositions {
		resources[index] = &screen.Resources[position]
	}

	// Recursos Full/Empty não trazem recorte: completam com o tamanho real da
	// textura decodificada.
	for i := range screen.Resources {
		resource := &screen.Resources[i]
		if resource.Texture == "" {
			continue
		}
		texture := screen.Textures[resource.Texture]
		if resource.SourceWidth == 0 {
			resource.SourceWidth = int32(texture.Width)
		}
		if resource.SourceHeight == 0 {
			resource.SourceHeight = int32(texture.Height)
		}
		if resource.ViewWidth == 0 {
			resource.ViewWidth = int32(texture.Width)
		}
		if resource.ViewHeight == 0 {
			resource.ViewHeight = int32(texture.Height)
		}
	}

	byIndex := make(map[uint32]*ykd.Block, len(file.Blocks))
	for i := range file.Blocks {
		byIndex[file.Blocks[i].Index] = &file.Blocks[i]
	}
	if _, exists := byIndex[file.Background.Index]; !exists {
		byIndex[file.Background.Index] = &file.Background
	}

	screen.NowLoading = detectYkdNowLoading(r, file)

	for i := range file.Blocks {
		screen.Blocks = append(screen.Blocks, ykdBlockDTO(&file.Blocks[i]))
	}

	for i := range file.Blocks {
		block := &file.Blocks[i]
		world := ykdWorldOf(block, byIndex)

		switch block.Type {
		case 0, 4:
			for refIndex, ref := range block.Tail.ResourceRefs {
				resource := resources[ref.ResourceIndex]
				if resource == nil || resource.Type == 1 {
					continue
				}
				item := common.YkdItem{
					Kind:          "sprite",
					BlockIndex:    i,
					RefIndex:      refIndex,
					BlockType:     block.Type,
					NodeIndex:     block.Index,
					X:             world.X,
					Y:             world.Y,
					ScaleX:        world.ScaleX,
					ScaleY:        world.ScaleY,
					Rotation:      world.Rotation,
					PivotX:        block.Pivot[0],
					PivotY:        block.Pivot[1],
					FlipX:         world.FlipX,
					FlipY:         world.FlipY,
					ResourceIndex: ref.ResourceIndex,
					Texture:       resource.Texture,
					Missing:       resource.Missing,
					SourceX:       resource.SourceX,
					SourceY:       resource.SourceY,
					SourceWidth:   resource.SourceWidth,
					SourceHeight:  resource.SourceHeight,
					ViewWidth:     resource.ViewWidth,
					ViewHeight:    resource.ViewHeight,
					Flags:         resource.Flags,
				}
				screen.Items = append(screen.Items, item)
			}

		case 5, 6:
			if block.Tail.Text == nil {
				continue
			}
			text := block.Tail.Text
			originalWidth, originalHeight, originalFontSize :=
				text.Width, text.Height, text.FontSize
			if params, ok := pristine[i]; ok {
				originalWidth = params.Width
				originalHeight = params.Height
				originalFontSize = params.FontSize
			}
			maxWidth := ykdMaxTextWidth(originalWidth, text.Width, world.X-block.Pivot[0])
			screen.Items = append(screen.Items, common.YkdItem{
				Kind:       "text",
				BlockIndex: i,
				BlockType:  block.Type,
				NodeIndex:  block.Index,
				X:          world.X,
				Y:          world.Y,
				ScaleX:     world.ScaleX,
				ScaleY:     world.ScaleY,
				Rotation:   world.Rotation,
				PivotX:     block.Pivot[0],
				PivotY:     block.Pivot[1],
				Text: &common.YkdText{
					Width:            text.Width,
					Height:           text.Height,
					FontSize:         text.FontSize,
					Flags:            text.Flags,
					Color1:           text.Color1,
					Color2:           text.Color2,
					Color3:           text.Color3,
					Mode:             text.Mode,
					OriginalWidth:    originalWidth,
					OriginalHeight:   originalHeight,
					OriginalFontSize: originalFontSize,
					MaxWidth:         maxWidth,
				},
			})
			screen.Stats.TextNodes++
		}
	}

	for name := range missing {
		screen.MissingTextures = appendMissing(screen.MissingTextures, name)
	}
	sort.Strings(screen.MissingTextures)

	screen.Stats.Blocks = len(screen.Blocks)
	screen.Stats.Resources = len(screen.Resources)
	screen.Stats.Items = len(screen.Items)
	screen.Stats.Textures = len(screen.Textures)
	screen.Stats.MissingTextures = len(screen.MissingTextures)
	for _, item := range screen.Items {
		if item.Kind == "sprite" {
			if item.Texture != "" {
				screen.Stats.TexturedItems++
			}
		}
	}

	return screen, nil
}

// ApplyYkdText edita uma caixa de texto (Width, Height e FontSize de bloco
// tipo 5) e grava o container em mods/partN. A edição é in-place: os campos
// têm tamanho fixo, então offsets e tamanhos do WPD não mudam.
//
// Width/Height controlam a caixa exibida; em blocos tipo 5 FontSize é o
// tamanho do glifo em px. Em blocos tipo 6 o campo equivalente é um ID/estilo
// de fonte (não pixels), então FontSize é recusado para eles. Flags, cores e
// posição/pivô não são editados aqui.
func (ImageService) ApplyYkdText(part, ref string, patch common.YkdTextPatch) (screen common.YkdScreen, retErr error) {
	env := ImageService{}.env()
	part = common.NormalizePartID(part)
	op := logging.StartLongOperation("image.quads.apply", core.TextOperationFields(part, "ykd", "ykd", "text", nil))
	defer func() {
		written := 0
		if retErr == nil {
			written = 1
		}
		op.Finish(retErr, logging.Counts{Total: 1, Processed: 1, Written: written})
	}()
	r, err := core.DecodeImageRef(ref)
	if err != nil {
		return common.YkdScreen{}, err
	}
	ctx, err := loadYkdRecord(env, part, r)
	if err != nil {
		return common.YkdScreen{}, err
	}
	data := ctx.Data

	file, err := ykd.Parse(data)
	if err != nil {
		return common.YkdScreen{}, fmt.Errorf("ykd: %w", err)
	}
	if patch.BlockIndex < 0 || patch.BlockIndex >= len(file.Blocks) {
		return common.YkdScreen{}, fmt.Errorf("ykd: bloco %d inválido", patch.BlockIndex)
	}
	block := &file.Blocks[patch.BlockIndex]
	if block.Tail.Text == nil {
		return common.YkdScreen{}, fmt.Errorf("ykd: o bloco %d não é um nó de texto", patch.BlockIndex)
	}
	text := block.Tail.Text

	if text.ByteOffset+16+12 > len(data) {
		return common.YkdScreen{}, fmt.Errorf("ykd: campos fora do registro")
	}

	byIndex := make(map[uint32]*ykd.Block, len(file.Blocks))
	for i := range file.Blocks {
		byIndex[file.Blocks[i].Index] = &file.Blocks[i]
	}
	world := ykdWorldOf(block, byIndex)
	recordName, recordExt := core.SplitImageRecordKey(r.Entry)
	pristine := ykdPristineTextParams(env, part, ctx.Rel, recordName, recordExt)
	originalWidth := text.Width
	if params, ok := pristine[patch.BlockIndex]; ok {
		originalWidth = params.Width
	}
	maxWidth := ykdMaxTextWidth(originalWidth, text.Width, world.X-block.Pivot[0])
	if patch.Width < 1 || patch.Width > maxWidth {
		return common.YkdScreen{}, fmt.Errorf("ykd: largura %d fora do limite seguro (1..%d)", patch.Width, maxWidth)
	}
	if patch.Height != nil {
		if *patch.Height < 0 || *patch.Height > ykdCanvasHeight {
			return common.YkdScreen{}, fmt.Errorf(
				"ykd: altura %d fora do intervalo permitido (0..%d)", *patch.Height, ykdCanvasHeight)
		}
	}
	if patch.FontSize != nil {
		if block.Type != 5 {
			return common.YkdScreen{}, fmt.Errorf(
				"ykd: o bloco %d é tipo %d (o campo de fonte é um ID/estilo, não px)",
				patch.BlockIndex, block.Type)
		}
		if *patch.FontSize < ykdMinFontSize || *patch.FontSize > ykdMaxFontSize {
			return common.YkdScreen{}, fmt.Errorf(
				"ykd: fonte %d fora do intervalo permitido (%d..%d px)",
				*patch.FontSize, ykdMinFontSize, ykdMaxFontSize)
		}
	}

	putI32(data, text.ByteOffset+16, patch.Width)
	if patch.Height != nil {
		putI32(data, text.ByteOffset+20, *patch.Height)
	}
	if patch.FontSize != nil {
		putI32(data, text.ByteOffset+24, *patch.FontSize)
	}

	// Revalida o registro antes de gravar.
	if _, err := ykd.Parse(data); err != nil {
		return common.YkdScreen{}, fmt.Errorf("ykd: edição inválida: %w", err)
	}

	if err := writeYkdModsWithPair(env, part, r, ctx); err != nil {
		return common.YkdScreen{}, err
	}

	// A prévia recarrega do container recém-gravado (mods-first).
	return (ImageService{}).GetYkdScreen(part, ref)
}

// ApplyYkdResourceSource edita o retângulo de corte (SourceX/Y/W/H) de um
// recurso de sprite e grava o container em mods/partN. A edição é in-place:
// os campos têm tamanho fixo, então offsets e tamanhos do WPD não mudam.
//
// É o contraponto, no YKD, do editor de quads XFV/vanm: ajusta o retângulo
// que o jogo recorta da textura atlas (ex.: para acomodar texto traduzido com
// cedilha/acentos que extrapola a célula original).
func (ImageService) ApplyYkdResourceSource(part, ref string, patch common.YkdResourcePatch) (screen common.YkdScreen, retErr error) {
	env := ImageService{}.env()
	part = common.NormalizePartID(part)
	op := logging.StartLongOperation("image.ykd.apply", core.TextOperationFields(part, "ykd", "ykd", "source", nil))
	defer func() {
		written := 0
		if retErr == nil {
			written = 1
		}
		op.Finish(retErr, logging.Counts{Total: 1, Processed: 1, Written: written})
	}()
	r, err := core.DecodeImageRef(ref)
	if err != nil {
		return common.YkdScreen{}, err
	}
	ctx, err := loadYkdRecord(env, part, r)
	if err != nil {
		return common.YkdScreen{}, err
	}
	data := ctx.Data

	file, err := ykd.Parse(data)
	if err != nil {
		return common.YkdScreen{}, fmt.Errorf("ykd: %w", err)
	}
	resourceIndex := -1
	for i := range file.Resources {
		if file.Resources[i].Index == patch.ResourceIndex {
			resourceIndex = i
			break
		}
	}
	if resourceIndex < 0 {
		return common.YkdScreen{}, fmt.Errorf("ykd: recurso %d não existe", patch.ResourceIndex)
	}
	resource := &file.Resources[resourceIndex]

	// O retângulo tem de caber na textura resolvida (quando existe): o jogo
	// recorta da atlas, então um corte fora dela leria pixels indevidos.
	localTextures := make(map[string]wpd.Record)
	for _, record := range ctx.Container.Header.Records {
		if core.IsImageRecordExt(record.Extension) {
			key := strings.ToLower(record.Name)
			if _, exists := localTextures[key]; !exists {
				localTextures[key] = record
			}
		}
	}
	if texture, ok := resolveYkdTexture(env, part, r, resource.Name, localTextures, textureIndexFor(env, part)); ok {
		if patch.SourceX < 0 || patch.SourceY < 0 || patch.SourceWidth < 1 || patch.SourceHeight < 1 ||
			int(patch.SourceX)+int(patch.SourceWidth) > texture.Width ||
			int(patch.SourceY)+int(patch.SourceHeight) > texture.Height {
			return common.YkdScreen{}, fmt.Errorf(
				"ykd: retângulo %d,%d %dx%d fora da textura %dx%d",
				patch.SourceX, patch.SourceY, patch.SourceWidth, patch.SourceHeight,
				texture.Width, texture.Height)
		}
	}

	if err := ykd.WriteSourceRect(data, resource, patch.SourceX, patch.SourceY, patch.SourceWidth, patch.SourceHeight); err != nil {
		return common.YkdScreen{}, err
	}

	// Revalida o registro antes de gravar.
	if _, err := ykd.Parse(data); err != nil {
		return common.YkdScreen{}, fmt.Errorf("ykd: edição inválida: %w", err)
	}
	if err := writeYkdModsWithPair(env, part, r, ctx); err != nil {
		return common.YkdScreen{}, err
	}
	return (ImageService{}).GetYkdScreen(part, ref)
}

// ApplyYkdResourceRef reordena o vínculo de uma ocorrência de sprite para
// outro recurso JÁ EXISTENTE do mesmo YKD, in-place (4 bytes na cauda do
// bloco). É o que permite mudar quais posições repetem recurso sem criar nem
// apagar recursos.
func (ImageService) ApplyYkdResourceRef(part, ref string, patch common.YkdResourceRefPatch) (screen common.YkdScreen, retErr error) {
	env := ImageService{}.env()
	part = common.NormalizePartID(part)
	op := logging.StartLongOperation("image.ykd.apply", core.TextOperationFields(part, "ykd", "ykd", "ref", nil))
	defer func() {
		written := 0
		if retErr == nil {
			written = 1
		}
		op.Finish(retErr, logging.Counts{Total: 1, Processed: 1, Written: written})
	}()
	r, err := core.DecodeImageRef(ref)
	if err != nil {
		return common.YkdScreen{}, err
	}
	ctx, err := loadYkdRecord(env, part, r)
	if err != nil {
		return common.YkdScreen{}, err
	}
	data := ctx.Data
	file, err := ykd.Parse(data)
	if err != nil {
		return common.YkdScreen{}, fmt.Errorf("ykd: %w", err)
	}
	if patch.BlockIndex < 0 || patch.BlockIndex >= len(file.Blocks) {
		return common.YkdScreen{}, fmt.Errorf("ykd: bloco %d inválido", patch.BlockIndex)
	}
	block := &file.Blocks[patch.BlockIndex]
	if block.Type != 0 && block.Type != 4 {
		return common.YkdScreen{}, fmt.Errorf("ykd: o bloco %d não é um nó de sprite", patch.BlockIndex)
	}
	if patch.RefIndex < 0 || patch.RefIndex >= len(block.Tail.ResourceRefs) {
		return common.YkdScreen{}, fmt.Errorf("ykd: ref %d inválida no bloco %d", patch.RefIndex, patch.BlockIndex)
	}
	found := false
	for i := range file.Resources {
		if file.Resources[i].Index == patch.ResourceIndex {
			found = true
			break
		}
	}
	if !found {
		return common.YkdScreen{}, fmt.Errorf("ykd: recurso %d não existe", patch.ResourceIndex)
	}
	if err := ykd.WriteResourceRef(data, &block.Tail.ResourceRefs[patch.RefIndex], patch.ResourceIndex); err != nil {
		return common.YkdScreen{}, err
	}
	if _, err := ykd.Parse(data); err != nil {
		return common.YkdScreen{}, fmt.Errorf("ykd: edição inválida: %w", err)
	}
	if err := writeYkdModsWithPair(env, part, r, ctx); err != nil {
		return common.YkdScreen{}, err
	}
	return (ImageService{}).GetYkdScreen(part, ref)
}

// ApplyYkdNowLoading traduz o gr_now_loading conhecido (part1/part2):
// redesenha as duas camadas de letras em btl_number02 com a palavra pedida,
// usando os 9 recortes e as 13 posições existentes (sem criar recursos nem
// mudar tamanho do arquivo), redistribui X/Y dos blocos para o novo
// espaçamento e opcionalmente oculta as camadas pré-renderizadas em nlfont.
func (ImageService) ApplyYkdNowLoading(part, ref string, patch common.YkdNowLoadingPatch) (screen common.YkdScreen, retErr error) {
	env := ImageService{}.env()
	part = common.NormalizePartID(part)
	op := logging.StartLongOperation("image.ykd.apply", core.TextOperationFields(part, "ykd", "ykd", "nowloading", nil))
	defer func() {
		written := 0
		if retErr == nil {
			written = 1
		}
		op.Finish(retErr, logging.Counts{Total: 1, Processed: 1, Written: written})
	}()
	r, err := core.DecodeImageRef(ref)
	if err != nil {
		return common.YkdScreen{}, err
	}
	ctx, err := loadYkdRecord(env, part, r)
	if err != nil {
		return common.YkdScreen{}, err
	}
	data := ctx.Data
	file, err := ykd.Parse(data)
	if err != nil {
		return common.YkdScreen{}, fmt.Errorf("ykd: %w", err)
	}
	info := detectYkdNowLoading(r, file)
	if info == nil {
		return common.YkdScreen{}, fmt.Errorf("ykd: este gr_now_loading não tem o layout conhecido (grade de letras part1/part2)")
	}
	text, err := normalizeYkdNowLoadingText(patch.Text)
	if err != nil {
		return common.YkdScreen{}, err
	}
	for _, layer := range info.Layers {
		plan, perr := planYkdNowLoadingLayer(file, layer, text)
		if perr != nil {
			return common.YkdScreen{}, perr
		}
		if aerr := applyYkdNowLoadingLayerPlan(data, file, plan); aerr != nil {
			return common.YkdScreen{}, aerr
		}
	}
	hide := info.PreRenderedHidden
	if patch.HidePreRendered != nil {
		hide = *patch.HidePreRendered
	}
	if err := applyYkdNowLoadingNlFont(data, file, hide); err != nil {
		return common.YkdScreen{}, err
	}
	if _, err := ykd.Parse(data); err != nil {
		return common.YkdScreen{}, fmt.Errorf("ykd: edição inválida: %w", err)
	}
	if err := writeYkdModsWithPair(env, part, r, ctx); err != nil {
		return common.YkdScreen{}, err
	}
	return (ImageService{}).GetYkdScreen(part, ref)
}

// ykdRecordContext é o registro .ykd carregado junto do container que o
// envolve, para edição in-place e gravação em mods/.
type ykdRecordContext struct {
	Data      []byte // o segmento .ykd (editado in-place)
	Raw       []byte // o container completo
	Container *wpd.File
	Rel       string // caminho relativo do container
}

// loadYkdRecord resolve a ref e isola o dado do registro .ykd no container.
func loadYkdRecord(env *common.Env, part string, r core.ImageRef) (ykdRecordContext, error) {
	var ctx ykdRecordContext
	if strings.TrimSpace(r.Entry) == "" {
		return ctx, fmt.Errorf("ykd: a referência não aponta para um registro")
	}
	_, table, err := ImageSection(env, part, r)
	if err != nil {
		return ctx, err
	}
	raw, err := table.Read()
	if err != nil {
		return ctx, err
	}
	container, err := wpd.Read(raw)
	if err != nil {
		return ctx, err
	}
	name, ext := core.SplitImageRecordKey(r.Entry)
	for _, record := range container.Header.Records {
		if !strings.EqualFold(record.Name, name) || !strings.EqualFold(record.Extension, ext) {
			continue
		}
		start := int(record.Offset)
		end := start + int(record.Size)
		if start < 0 || end > len(raw) {
			return ctx, fmt.Errorf("ykd: registro fora do container")
		}
		ctx.Data = raw[start:end]
		ctx.Raw = raw
		ctx.Container = container
		ctx.Rel = table.Rel
		return ctx, nil
	}
	return ctx, fmt.Errorf("ykd: registro %s não encontrado", r.Entry)
}

// writeYkdModsWithPair garante o par .imgb em mods/ antes de gravar o .xgr
// editado. O jogo lê o container pela dupla xgr+imgb; mesmo quando os pixels
// não foram tocados, o imgb precisa existir em mods/ junto do xgr. Um imgb já
// existente em mods/ é preservado (pode conter edições de textura do usuário).
func writeYkdModsWithPair(env *common.Env, part string, r core.ImageRef, ctx ykdRecordContext) error {
	variant := core.ImageVariantOfRef(env, part, r)
	if variant == "" {
		return core.ErrNeutralReadOnly
	}
	if err := ensureYkdPayloadMods(env, part, r, ctx.Rel, variant); err != nil {
		return err
	}
	return writeYkdMods(env, part, ctx.Rel, ctx.Raw, variant)
}

func ensureYkdPayloadMods(env *common.Env, part string, r core.ImageRef, tableRel, variant string) error {
	pairRel := strings.TrimSpace(r.Payload)
	if pairRel == "" {
		pairRel = core.ImagePairPath(tableRel)
	}
	pairRel = core.NormalizeImageRel(pairRel)
	if pairRel == "" {
		return fmt.Errorf("ykd: container sem .imgb pareado")
	}
	modsRoot, err := core.PartRootVariant(env, "mods", part, variant)
	if err != nil {
		return err
	}
	target := filepath.Join(modsRoot, filepath.FromSlash(pairRel))
	if st, serr := os.Stat(target); serr == nil && !st.IsDir() {
		return nil
	}
	payload, err := filelist.ResolveImagePayload(env, part, r, tableRel)
	if err != nil {
		return fmt.Errorf("ykd: par .imgb do container não encontrado: %w", err)
	}
	raw, err := payload.Read()
	if err != nil {
		return fmt.Errorf("ykd: lendo par .imgb: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(target, raw, 0o644); err != nil {
		return err
	}
	return nil
}

// writeYkdMods grava o container completo em mods/<part>_<sigla> (o overlay lê
// com prioridade sobre data/). O neutro é somente leitura de legado.
func writeYkdMods(env *common.Env, part, rel string, raw []byte, variant string) error {
	modsRoot, err := core.PartRootVariant(env, "mods", part, variant)
	if err != nil {
		return err
	}
	target := filepath.Join(modsRoot, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, raw, 0o644)
}

func putI32(data []byte, offset int, value int32) {
	binary.LittleEndian.PutUint32(data[offset:offset+4], uint32(value))
}

// ykdPristineText são os parâmetros ORIGINAIS (data/, sem mods) de uma caixa
// de texto do mesmo registro. É a base estável do limite de crescimento (um
// mod salvo não aumenta o teto) e do botão "restaurar".
type ykdPristineText struct {
	Width    int32
	Height   int32
	FontSize int32
}

// ykdPristineTextParams lê os valores originais das caixas de texto do mesmo
// registro no container pristine (data/, sem mods).
func ykdPristineTextParams(env *common.Env, part, tableRel, recordName, recordExt string) map[int]ykdPristineText {
	if tableRel == "" || recordName == "" {
		return nil
	}
	pristine, ok := filelist.ResolveRelFilePristine(env, part, tableRel)
	if !ok {
		return nil
	}
	raw, err := pristine.Read()
	if err != nil {
		return nil
	}
	container, err := wpd.Read(raw)
	if err != nil {
		return nil
	}
	for _, record := range container.Header.Records {
		if !strings.EqualFold(record.Name, recordName) || !strings.EqualFold(record.Extension, recordExt) {
			continue
		}
		start := int(record.Offset)
		end := start + int(record.Size)
		if start < 0 || end > len(raw) {
			return nil
		}
		file, perr := ykd.Parse(raw[start:end])
		if perr != nil {
			return nil
		}
		params := make(map[int]ykdPristineText)
		for i := range file.Blocks {
			if text := file.Blocks[i].Tail.Text; text != nil {
				params[i] = ykdPristineText{
					Width:    text.Width,
					Height:   text.Height,
					FontSize: text.FontSize,
				}
			}
		}
		return params
	}
	return nil
}

// ykdMaxTextWidth é o teto de largura de uma caixa de texto:
//   - no máximo 2× a largura ORIGINAL (ou original+64 em caixas pequenas);
//   - nunca além da borda direita da tela (left + width <= 1280);
//   - nunca abaixo da largura já salva (não força “encolher” um mod).
func ykdMaxTextWidth(original, current int32, left float32) int32 {
	if original <= 0 {
		original = current
	}
	if original <= 0 {
		return 1
	}
	limit := max(original*2, original+64)
	screen := int32(ykdCanvasWidth)
	if left > 0 {
		screen -= int32(left)
	}
	if screen < 1 {
		screen = 1
	}
	if limit > screen {
		limit = screen
	}
	if limit < current {
		limit = current
	}
	return limit
}

// resolveYkdTexture procura a textura no MESMO container e, se não achar, no
// índice global de containers de GUI da part. Devolve o PNG já decodificado.
func resolveYkdTexture(env *common.Env, part string, base core.ImageRef, name string, local map[string]wpd.Record,
	global map[string]ykdTextureLocation) (common.YkdTexture, bool) {
	lower := strings.ToLower(strings.TrimSpace(name))

	if record, ok := local[lower]; ok {
		ref := core.ImageRef{
			Source:   base.Source,
			Root:     base.Root,
			Path:     base.Path,
			Entry:    fmt.Sprintf("rec:%s.%s", record.Name, record.Extension),
			Payload:  base.Payload,
			Platform: base.Platform,
		}
		if texture, err := decodeYkdTexture(env, part, ref); err == nil {
			return texture, true
		}
	}

	if location, ok := global[lower]; ok {
		ref := core.ImageRef{
			Source:   "data",
			Path:     location.Rel,
			Entry:    fmt.Sprintf("rec:%s.%s", location.Name, location.Ext),
			Payload:  core.ImagePairPath(location.Rel),
			Platform: core.ImagePlatformOf(location.Rel),
		}
		if texture, err := decodeYkdTexture(env, part, ref); err == nil {
			return texture, true
		}
	}

	return common.YkdTexture{}, false
}

// decodeYkdTexture decodifica um registro WPD de textura para PNG (data URL),
// com cache por ref. Diferente de GetImageEntry, não calcula duplicatas nem
// o estado de mods: é só preview.
func decodeYkdTexture(env *common.Env, part string, ref core.ImageRef) (common.YkdTexture, error) {
	st := ykdStateFor(env)
	key := core.EncodeImageRef(ref)
	st.mu.Lock()
	if cached, ok := st.textures[key]; ok {
		st.mu.Unlock()
		return cached, nil
	}
	st.mu.Unlock()

	dds, info, err := DecodeImageDDS(env, part, ref, false)
	if err != nil {
		return common.YkdTexture{}, err
	}
	png, err := imagery.DDSToPNG(dds)
	if err != nil {
		return common.YkdTexture{}, err
	}

	texture := common.YkdTexture{
		PNGData: core.ImageDataURL("image/png", png),
		Width:   int(info.Width),
		Height:  int(info.Height),
		Source:  ref.Entry,
	}
	st.mu.Lock()
	st.textures[key] = texture
	st.mu.Unlock()
	return texture, nil
}

// textureIndexFor monta (uma vez por part) um índice nome -> container de
// textura para os .xgr de GUI. É o fallback para recursos que referenciam
// texturas de outro pacote (ex.: review usa btl_number01 de system).
func textureIndexFor(env *common.Env, part string) map[string]ykdTextureLocation {
	part = common.NormalizePartID(part)
	st := ykdStateFor(env)
	st.mu.Lock()
	if cached, ok := st.index[part]; ok {
		st.mu.Unlock()
		return cached
	}
	st.mu.Unlock()

	st.mu.Lock()
	defer st.mu.Unlock()
	if cached, ok := st.index[part]; ok {
		return cached
	}

	index := make(map[string]ykdTextureLocation)
	for rel, file := range filelist.ImageFileIndexFor(env, parts.Get(part)) {
		lower := strings.ToLower(rel)
		if !(strings.HasPrefix(lower, "gui/") || strings.Contains(lower, "/gui/")) ||
			!strings.HasSuffix(lower, ".win32.xgr") {
			continue
		}
		var raw []byte
		var err error
		if resolved, ok := filelist.ResolveRelFile(env, part, rel); ok {
			raw, err = resolved.Read()
		} else {
			raw, err = file.Read()
		}
		if err != nil {
			continue
		}
		header, err := wpd.ReadTable(raw)
		if err != nil {
			continue
		}
		for _, record := range header.Records {
			if !core.IsImageRecordExt(record.Extension) {
				continue
			}
			key := strings.ToLower(record.Name)
			if _, exists := index[key]; exists {
				continue
			}
			index[key] = ykdTextureLocation{Rel: file.Rel, Name: record.Name, Ext: record.Extension}
		}
	}

	st.index[part] = index
	return index
}

// InvalidateYkdCaches descarta o índice de texturas e as texturas decodificadas
// da part (chamado quando data/mods mudam).
func InvalidateYkdCaches(env *common.Env, part string) {
	if env != nil {
		env.ResetStores()
	}
}

func ykdBlockDTO(block *ykd.Block) common.YkdBlock {
	result := common.YkdBlock{
		Type:        block.Type,
		Index:       block.Index,
		ParentIndex: block.AssociatedIndex,
		Unknown:     block.Unknown,
		Scale:       block.Scale,
		Rotation:    block.Rotation,
		Position:    block.Position,
		Pivot:       block.Pivot,
		Extra:       block.Extra,
	}
	for _, ref := range block.Tail.ResourceRefs {
		result.ResourceIndexes = append(result.ResourceIndexes, ref.ResourceIndex)
	}
	if block.Tail.Text != nil {
		text := block.Tail.Text
		result.Text = &common.YkdText{
			Width:    text.Width,
			Height:   text.Height,
			FontSize: text.FontSize,
			Flags:    text.Flags,
			Color1:   text.Color1,
			Color2:   text.Color2,
			Color3:   text.Color3,
			Mode:     text.Mode,
		}
	}
	for _, entry := range block.Entries {
		result.Entries = append(result.Entries, entry.Name)
	}
	return result
}

type ykdWorld struct {
	X, Y     float32
	ScaleX   float32
	ScaleY   float32
	Rotation float32
	FlipX    bool
	FlipY    bool
}

// maxBlockAncestryDepth é o teto de ancestrais seguidos na cadeia
// AssociatedIndex de um bloco: hierarquias reais de tela são rasas, então
// 32 ancestrais cortam cadeias corruptas/cíclicas sem afetar telas válidas
// (o mapa seen ainda quebra ciclos antes disso).
const maxBlockAncestryDepth = 32

// ykdWorldOf acumula a posição/escala/rotação dos pais. É uma aproximação:
// posições de filhos são somadas no espaço local (a maioria dos nós usa
// escala 1) e a rotação 2D usa o eixo Z. Os eixos X/Y em π viram flip.
func ykdWorldOf(block *ykd.Block, byIndex map[uint32]*ykd.Block) ykdWorld {
	world := ykdWorld{
		X:        block.Position[0],
		Y:        block.Position[1],
		ScaleX:   block.Scale[0],
		ScaleY:   block.Scale[1],
		Rotation: block.Rotation[2],
	}
	if isHalfTurn(block.Rotation[0]) {
		world.FlipX = !world.FlipX
	}
	if isHalfTurn(block.Rotation[1]) {
		world.FlipY = !world.FlipY
	}

	seen := map[uint32]bool{block.Index: true}
	parent := block.AssociatedIndex
	for depth := 0; depth < maxBlockAncestryDepth && parent != 0xFFFFFFFF; depth++ {
		node, ok := byIndex[parent]
		if !ok || seen[parent] {
			break
		}
		seen[parent] = true
		world.X += node.Position[0]
		world.Y += node.Position[1]
		world.ScaleX *= node.Scale[0]
		world.ScaleY *= node.Scale[1]
		world.Rotation += node.Rotation[2]
		if isHalfTurn(node.Rotation[0]) {
			world.FlipX = !world.FlipX
		}
		if isHalfTurn(node.Rotation[1]) {
			world.FlipY = !world.FlipY
		}
		parent = node.AssociatedIndex
	}
	return world
}

func isHalfTurn(value float32) bool {
	return math.Abs(float64(value)-math.Pi) < 0.01
}

func ykdResourceTypeName(value int32) string {
	switch value {
	case 0:
		return "Fragment"
	case 1:
		return "Empty"
	case 3:
		return "Full"
	case 5:
		return "Extra"
	default:
		return "Unknown"
	}
}

// ---------------------------------------------------------------------------
// gr_now_loading conhecido (part1/part2): detecção barata por caminho+nome e
// validação estrutural; edição direta de palavra respeitando os 9 recortes e
// as 13 posições existentes por camada.

var ykdNowLoadingRefsA = []int32{24, 25, 26, 27, 25, 28, 29, 30, 24, 32, 40, 40, 40}
var ykdNowLoadingRefsB = []int32{52, 53, 54, 55, 53, 56, 57, 58, 52, 59, 60, 60, 60}
var ykdNowLoadingResA = []int32{24, 25, 26, 27, 28, 29, 30, 32, 40}
var ykdNowLoadingResB = []int32{52, 53, 54, 55, 56, 57, 58, 59, 60}
var ykdNowLoadingSlotsA = []int{23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35}
var ykdNowLoadingSlotsB = []int{37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49}
var ykdNowLoadingNlFont = []int32{33, 34, 35, 36, 37, 38}

const (
	ykdNowLoadingMaxGlyphs = 13
	ykdTransparentX        = 0
	ykdTransparentY        = 0
	ykdNlFontTransparentX  = 4
	ykdNlFontTransparentY  = 0
)

type ykdGlyphRect struct {
	X, Y, W, H int32
}

var ykdNlFontDefaultRects = map[int32]ykdGlyphRect{
	33: {1, 1, 60, 16},
	34: {1, 18, 126, 17},
	35: {1, 36, 58, 12},
	36: {61, 44, 18, 4},
	37: {1, 50, 123, 12},
	38: {62, 10, 21, 7},
}

var ykdGlyphsLarge = map[rune]ykdGlyphRect{
	'0': {1, 26, 24, 18}, '1': {27, 26, 12, 17}, '2': {43, 26, 22, 18},
	'3': {69, 26, 22, 18}, '4': {94, 26, 23, 17}, '5': {120, 26, 23, 18},
	'6': {146, 26, 23, 18}, '7': {173, 26, 22, 17}, '8': {199, 26, 22, 18},
	'9': {225, 26, 23, 18},
	'A': {251, 26, 24, 17}, 'B': {279, 26, 23, 18}, 'C': {305, 26, 23, 18},
	'D': {331, 26, 23, 18}, 'E': {357, 26, 23, 18}, 'F': {383, 26, 23, 18},
	'G': {409, 26, 23, 18}, 'H': {435, 26, 24, 18}, 'I': {461, 26, 10, 18},
	'J': {474, 26, 23, 18},
	'K': {1, 44, 21, 17}, 'L': {27, 44, 22, 18}, 'M': {53, 44, 24, 18},
	'N': {80, 44, 23, 17}, 'O': {106, 44, 23, 18}, 'P': {132, 44, 22, 17},
	'Q': {158, 44, 23, 18}, 'R': {183, 44, 24, 17}, 'S': {209, 44, 22, 18},
	'T': {234, 44, 23, 17}, 'U': {261, 44, 23, 18}, 'V': {288, 44, 21, 17},
	'W': {313, 44, 24, 17}, 'X': {341, 44, 20, 17}, 'Y': {367, 44, 20, 17},
	'Z': {393, 44, 22, 18},
	'%': {418, 44, 23, 18}, '!': {444, 44, 9, 18}, '?': {457, 44, 23, 18},
	'+': {482, 45, 20, 17}, '.': {64, 72, 7, 7},
}

var ykdGlyphsSmall = map[rune]ykdGlyphRect{
	'0': {4, 82, 18, 12}, '1': {29, 82, 8, 12}, '2': {45, 82, 18, 12},
	'3': {71, 82, 18, 12}, '4': {97, 82, 18, 12}, '5': {123, 82, 18, 12},
	'6': {149, 82, 18, 12}, '7': {175, 82, 18, 12}, '8': {201, 82, 18, 12},
	'9': {227, 82, 18, 12},
	'A': {253, 82, 21, 12}, 'B': {282, 82, 18, 12}, 'C': {308, 82, 18, 12},
	'D': {334, 82, 18, 12}, 'E': {360, 82, 18, 12}, 'F': {386, 82, 18, 12},
	'G': {412, 82, 18, 12}, 'H': {438, 82, 18, 12}, 'I': {464, 82, 4, 12},
	'J': {476, 82, 18, 12},
	'K': {4, 98, 16, 12}, 'L': {29, 98, 18, 12}, 'M': {55, 98, 19, 12},
	'N': {82, 98, 18, 12}, 'O': {108, 98, 18, 12}, 'P': {134, 98, 18, 12},
	'Q': {160, 98, 18, 12}, 'R': {186, 98, 18, 12}, 'S': {212, 98, 17, 12},
	'T': {237, 98, 17, 12}, 'U': {263, 98, 18, 12}, 'V': {290, 98, 18, 12},
	'W': {316, 98, 18, 12}, 'X': {342, 98, 18, 12}, 'Y': {368, 98, 18, 12},
	'Z': {395, 98, 17, 12},
	'%': {420, 98, 18, 12}, '!': {447, 98, 4, 12}, '?': {459, 98, 18, 12},
	'+': {485, 98, 14, 12}, '.': {66, 123, 3, 3},
}

var ykdGlyphReverseLarge = reverseYkdGlyphs(ykdGlyphsLarge)
var ykdGlyphReverseSmall = reverseYkdGlyphs(ykdGlyphsSmall)

func reverseYkdGlyphs(src map[rune]ykdGlyphRect) map[ykdGlyphRect]rune {
	out := make(map[ykdGlyphRect]rune, len(src))
	for ch, rect := range src {
		out[rect] = ch
	}
	return out
}

func ykdGlyphTable(style string) map[rune]ykdGlyphRect {
	if style == "small" {
		return ykdGlyphsSmall
	}
	return ykdGlyphsLarge
}

func isYkdNowLoadingPath(path string) bool {
	p := strings.ToLower(filepath.ToSlash(strings.TrimSpace(path)))
	if !strings.HasPrefix(p, "gui/resident/system") || !strings.HasSuffix(p, ".win32.xgr") {
		return false
	}
	stem := strings.TrimSuffix(strings.TrimPrefix(p, "gui/resident/"), ".win32.xgr")
	return stem == "system" || strings.HasPrefix(stem, "system_")
}

func findYkdResource(file *ykd.File, index int32) *ykd.Resource {
	for i := range file.Resources {
		if file.Resources[i].Index == index {
			return &file.Resources[i]
		}
	}
	return nil
}

func detectYkdNowLoading(r core.ImageRef, file *ykd.File) *common.YkdNowLoadingInfo {
	if !isYkdNowLoadingPath(r.Path) {
		return nil
	}
	name, ext := core.SplitImageRecordKey(r.Entry)
	if !strings.EqualFold(name, "gr_now_loading") || !strings.EqualFold(strings.TrimPrefix(ext, "."), "ykd") {
		return nil
	}
	if len(file.Blocks) != 58 || len(file.Resources) != 33 {
		return nil
	}
	validateLayer := func(slots []int) bool {
		for _, ordinal := range slots {
			b := &file.Blocks[ordinal]
			if b.Type != 0 || len(b.Tail.ResourceRefs) != 1 {
				return false
			}
			res := findYkdResource(file, b.Tail.ResourceRefs[0].ResourceIndex)
			if res == nil || res.Type != 0 || !strings.EqualFold(res.Name, "btl_number02") {
				return false
			}
		}
		return true
	}
	validateLayerResources := func(resIndexes []int32) bool {
		for _, idx := range resIndexes {
			res := findYkdResource(file, idx)
			if res == nil || res.Type != 0 || !strings.EqualFold(res.Name, "btl_number02") {
				return false
			}
		}
		return true
	}
	if !validateLayer(ykdNowLoadingSlotsA) || !validateLayer(ykdNowLoadingSlotsB) ||
		!validateLayerResources(ykdNowLoadingResA) || !validateLayerResources(ykdNowLoadingResB) {
		return nil
	}
	for _, idx := range ykdNowLoadingNlFont {
		res := findYkdResource(file, idx)
		if res == nil || res.Type != 0 || !strings.EqualFold(res.Name, "nlfont") {
			return nil
		}
	}
	preHidden := true
	for _, idx := range ykdNowLoadingNlFont {
		res := findYkdResource(file, idx)
		if res.SourceX != ykdNlFontTransparentX || res.SourceY != ykdNlFontTransparentY ||
			res.SourceWidth != 1 || res.SourceHeight != 1 {
			preHidden = false
			break
		}
	}
	layers := []common.YkdNowLoadingLayer{
		{
			Key:             "large",
			Label:           "Camada A (fonte grande)",
			Style:           "large",
			FontTexture:     "btl_number02",
			SlotBlocks:      append([]int(nil), ykdNowLoadingSlotsA...),
			ResourceIndexes: append([]int32(nil), ykdNowLoadingResA...),
		},
		{
			Key:             "small",
			Label:           "Camada B (fonte pequena)",
			Style:           "small",
			FontTexture:     "btl_number02",
			SlotBlocks:      append([]int(nil), ykdNowLoadingSlotsB...),
			ResourceIndexes: append([]int32(nil), ykdNowLoadingResB...),
		},
	}
	return &common.YkdNowLoadingInfo{
		Layers:               layers,
		PreRenderedResources: append([]int32(nil), ykdNowLoadingNlFont...),
		PreRenderedHidden:    preHidden,
		MaxGlyphs:            ykdNowLoadingMaxGlyphs,
		CurrentText:          decodeYkdNowLoadingText(file),
	}
}

func normalizeYkdNowLoadingText(raw string) (string, error) {
	text := strings.ToUpper(strings.TrimSpace(raw))
	var b strings.Builder
	lastSpace := false
	for _, r := range text {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			if b.Len() > 0 && !lastSpace {
				b.WriteByte(' ')
				lastSpace = true
			}
			continue
		}
		b.WriteRune(r)
		lastSpace = false
	}
	out := strings.TrimSpace(b.String())
	if out == "" {
		return "", fmt.Errorf("ykd: texto vazio")
	}
	return out, nil
}

type ykdNowLoadingLayerPlan struct {
	resourceRects map[int32]ykdGlyphRect
	blockRefs     map[int]int32
	blockPos      map[int][2]float32
}

func planYkdNowLoadingLayer(file *ykd.File, layer common.YkdNowLoadingLayer, text string) (ykdNowLoadingLayerPlan, error) {
	plan := ykdNowLoadingLayerPlan{
		resourceRects: map[int32]ykdGlyphRect{},
		blockRefs:     map[int]int32{},
		blockPos:      map[int][2]float32{},
	}
	glyphs := ykdGlyphTable(layer.Style)
	type token struct {
		space bool
		ch    rune
		rect  ykdGlyphRect
	}
	var tokens []token
	var distinct []rune
	seen := map[rune]bool{}
	glyphCount := 0
	for _, r := range text {
		if r == ' ' {
			tokens = append(tokens, token{space: true})
			continue
		}
		rect, ok := glyphs[r]
		if !ok {
			return plan, fmt.Errorf("ykd: o caractere %q não existe na atlas btl_number02", string(r))
		}
		tokens = append(tokens, token{ch: r, rect: rect})
		glyphCount++
		if !seen[r] {
			seen[r] = true
			distinct = append(distinct, r)
		}
	}
	if glyphCount == 0 {
		return plan, fmt.Errorf("ykd: o texto precisa de ao menos um glifo")
	}
	if glyphCount > ykdNowLoadingMaxGlyphs {
		return plan, fmt.Errorf("ykd: o texto tem %d glifos; o limite é %d posições", glyphCount, ykdNowLoadingMaxGlyphs)
	}
	needBlank := glyphCount < len(layer.SlotBlocks)
	if len(distinct)+boolInt(needBlank) > len(layer.ResourceIndexes) {
		extra := ""
		if needBlank {
			extra = " (+1 recurso transparente para as posições que sobram)"
		}
		return plan, fmt.Errorf(
			"ykd: o texto usa %d glifos diferentes%s, mas a camada tem só %d recortes",
			len(distinct), extra, len(layer.ResourceIndexes))
	}
	charRes := make(map[rune]int32, len(distinct))
	for i, ch := range distinct {
		resIdx := layer.ResourceIndexes[i]
		charRes[ch] = resIdx
		plan.resourceRects[resIdx] = glyphs[ch]
	}
	var blankRes int32
	if needBlank {
		blankRes = layer.ResourceIndexes[len(distinct)]
		plan.resourceRects[blankRes] = ykdGlyphRect{ykdTransparentX, ykdTransparentY, 1, 1}
	}
	startX := float32(0)
	if len(layer.SlotBlocks) > 0 {
		startX = file.Blocks[layer.SlotBlocks[0]].Position[0]
	}
	tracking := float32(1)
	spaceAdvance := float32(10)
	baseline := int32(18)
	if layer.Style == "small" {
		spaceAdvance = 7
		baseline = 12
	}
	cursor := startX
	slot := 0
	for _, tk := range tokens {
		if tk.space {
			cursor += spaceAdvance
			continue
		}
		if slot >= len(layer.SlotBlocks) {
			return plan, fmt.Errorf("ykd: texto excede as posições da camada")
		}
		ordinal := layer.SlotBlocks[slot]
		plan.blockRefs[ordinal] = charRes[tk.ch]
		plan.blockPos[ordinal] = [2]float32{cursor, float32(baseline - tk.rect.H)}
		cursor += float32(tk.rect.W) + tracking
		slot++
	}
	for ; slot < len(layer.SlotBlocks); slot++ {
		ordinal := layer.SlotBlocks[slot]
		plan.blockRefs[ordinal] = blankRes
	}
	return plan, nil
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func applyYkdNowLoadingLayerPlan(data []byte, file *ykd.File, plan ykdNowLoadingLayerPlan) error {
	for resIdx, rect := range plan.resourceRects {
		res := findYkdResource(file, resIdx)
		if res == nil {
			return fmt.Errorf("ykd: recurso %d não existe", resIdx)
		}
		if err := ykd.WriteSourceRect(data, res, rect.X, rect.Y, rect.W, rect.H); err != nil {
			return err
		}
		if err := ykd.WriteResourceView(data, res, rect.W, rect.H); err != nil {
			return err
		}
	}
	for ordinal, resIdx := range plan.blockRefs {
		if ordinal < 0 || ordinal >= len(file.Blocks) {
			return fmt.Errorf("ykd: bloco %d inválido", ordinal)
		}
		block := &file.Blocks[ordinal]
		if len(block.Tail.ResourceRefs) == 0 {
			return fmt.Errorf("ykd: bloco %d sem recursos", ordinal)
		}
		if err := ykd.WriteResourceRef(data, &block.Tail.ResourceRefs[0], resIdx); err != nil {
			return err
		}
		if pos, ok := plan.blockPos[ordinal]; ok {
			if err := ykd.WriteBlockPosition(data, block, pos[0], pos[1]); err != nil {
				return err
			}
		}
	}
	return nil
}

func applyYkdNowLoadingNlFont(data []byte, file *ykd.File, hide bool) error {
	for _, idx := range ykdNowLoadingNlFont {
		res := findYkdResource(file, idx)
		if res == nil {
			return fmt.Errorf("ykd: recurso %d não existe", idx)
		}
		var rect ykdGlyphRect
		if hide {
			rect = ykdGlyphRect{ykdNlFontTransparentX, ykdNlFontTransparentY, 1, 1}
		} else {
			var ok bool
			rect, ok = ykdNlFontDefaultRects[idx]
			if !ok {
				return fmt.Errorf("ykd: recurso nlfont %d desconhecido", idx)
			}
		}
		if err := ykd.WriteSourceRect(data, res, rect.X, rect.Y, rect.W, rect.H); err != nil {
			return err
		}
	}
	return nil
}

func decodeYkdNowLoadingText(file *ykd.File) string {
	if len(file.Blocks) <= 35 || len(file.Resources) == 0 {
		return ""
	}
	matchesOriginal := true
	for j, want := range ykdNowLoadingRefsA {
		if file.Blocks[ykdNowLoadingSlotsA[j]].Tail.ResourceRefs[0].ResourceIndex != want {
			matchesOriginal = false
			break
		}
	}
	if matchesOriginal {
		return "NOW LOADING..."
	}
	var b strings.Builder
	var lastX, lastW float32
	had := false
	for _, ordinal := range ykdNowLoadingSlotsA {
		block := &file.Blocks[ordinal]
		if len(block.Tail.ResourceRefs) == 0 {
			continue
		}
		res := findYkdResource(file, block.Tail.ResourceRefs[0].ResourceIndex)
		if res == nil {
			continue
		}
		rect := ykdGlyphRect{res.SourceX, res.SourceY, res.SourceWidth, res.SourceHeight}
		ch, ok := ykdGlyphReverseLarge[rect]
		if !ok {
			continue
		}
		if had {
			extra := block.Position[0] - lastX - lastW - 1
			for extra >= 6 {
				b.WriteByte(' ')
				extra -= 10
			}
		}
		b.WriteRune(ch)
		lastX = block.Position[0]
		lastW = float32(rect.W)
		had = true
	}
	return strings.TrimSpace(b.String())
}

func appendMissing(list []string, name string) []string {
	name = strings.TrimSpace(name)
	if name == "" {
		return list
	}
	if slices.Contains(list, name) {
		return list
	}
	return append(list, name)
}
