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
	"ffresources/internal/families/white/profile/config"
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

var (
	ykdTextureIndexMu    sync.Mutex
	ykdTextureIndexCache sync.Map // part -> map[string]ykdTextureLocation
	ykdTextureCache      sync.Map // ref -> common.YkdTexture
)

// GetYkdScreen lê o registro .ykd da ref e devolve o preview da tela.
func (ImageService) GetYkdScreen(part, ref string) (common.YkdScreen, error) {
	part = config.NormalizePart(part)
	r, err := core.DecodeImageRef(ref)
	if err != nil {
		return common.YkdScreen{}, err
	}
	if strings.TrimSpace(r.Entry) == "" {
		return common.YkdScreen{}, fmt.Errorf("ykd: a referência não aponta para um registro")
	}

	data, table, err := ImageSection(part, r)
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
	pristine := ykdPristineTextParams(part, table.Rel, recordName, recordExt)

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
	globalTextures := textureIndexFor(part)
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
		} else if texture, ok := resolveYkdTexture(part, r, key, localTextures, globalTextures); ok {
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

	for i := range file.Blocks {
		screen.Blocks = append(screen.Blocks, ykdBlockDTO(&file.Blocks[i]))
	}

	for i := range file.Blocks {
		block := &file.Blocks[i]
		world := ykdWorldOf(block, byIndex)

		switch block.Type {
		case 0, 4:
			for _, ref := range block.Tail.ResourceRefs {
				resource := resources[ref.ResourceIndex]
				if resource == nil || resource.Type == 1 {
					continue
				}
				item := common.YkdItem{
					Kind:          "sprite",
					BlockIndex:    i,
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
	part = config.NormalizePart(part)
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
	ctx, err := loadYkdRecord(part, r)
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
	pristine := ykdPristineTextParams(part, ctx.Rel, recordName, recordExt)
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

	if err := writeYkdMods(part, ctx.Rel, ctx.Raw); err != nil {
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
	part = config.NormalizePart(part)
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
	ctx, err := loadYkdRecord(part, r)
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
	if texture, ok := resolveYkdTexture(part, r, resource.Name, localTextures, textureIndexFor(part)); ok {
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
	if err := writeYkdMods(part, ctx.Rel, ctx.Raw); err != nil {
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
func loadYkdRecord(part string, r core.ImageRef) (ykdRecordContext, error) {
	var ctx ykdRecordContext
	if strings.TrimSpace(r.Entry) == "" {
		return ctx, fmt.Errorf("ykd: a referência não aponta para um registro")
	}
	_, table, err := ImageSection(part, r)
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

// writeYkdMods grava o container completo em mods/<part> (o overlay lê com
// prioridade sobre data/).
func writeYkdMods(part, rel string, raw []byte) error {
	modsRoot, err := config.PartRoot("mods", part)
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
func ykdPristineTextParams(part, tableRel, recordName, recordExt string) map[int]ykdPristineText {
	if tableRel == "" || recordName == "" {
		return nil
	}
	pristine, ok := filelist.ResolveRelFilePristine(part, tableRel)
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
func resolveYkdTexture(part string, base core.ImageRef, name string, local map[string]wpd.Record,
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
		if texture, err := decodeYkdTexture(part, ref); err == nil {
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
		if texture, err := decodeYkdTexture(part, ref); err == nil {
			return texture, true
		}
	}

	return common.YkdTexture{}, false
}

// decodeYkdTexture decodifica um registro WPD de textura para PNG (data URL),
// com cache por ref. Diferente de GetImageEntry, não calcula duplicatas nem
// o estado de mods: é só preview.
func decodeYkdTexture(part string, ref core.ImageRef) (common.YkdTexture, error) {
	key := core.EncodeImageRef(ref)
	if cached, ok := ykdTextureCache.Load(key); ok {
		return cached.(common.YkdTexture), nil
	}

	dds, info, err := DecodeImageDDS(part, ref, false)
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
	ykdTextureCache.Store(key, texture)
	return texture, nil
}

// textureIndexFor monta (uma vez por part) um índice nome -> container de
// textura para os .xgr de GUI. É o fallback para recursos que referenciam
// texturas de outro pacote (ex.: review usa btl_number01 de system).
func textureIndexFor(part string) map[string]ykdTextureLocation {
	part = config.NormalizePart(part)
	if cached, ok := ykdTextureIndexCache.Load(part); ok {
		return cached.(map[string]ykdTextureLocation)
	}

	ykdTextureIndexMu.Lock()
	defer ykdTextureIndexMu.Unlock()
	if cached, ok := ykdTextureIndexCache.Load(part); ok {
		return cached.(map[string]ykdTextureLocation)
	}

	index := make(map[string]ykdTextureLocation)
	for rel, file := range filelist.ImageFileIndexFor(parts.Get(part)) {
		lower := strings.ToLower(rel)
		if !(strings.HasPrefix(lower, "gui/") || strings.Contains(lower, "/gui/")) ||
			!strings.HasSuffix(lower, ".win32.xgr") {
			continue
		}
		var raw []byte
		var err error
		if resolved, ok := filelist.ResolveRelFile(part, rel); ok {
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

	ykdTextureIndexCache.Store(part, index)
	return index
}

func init() { core.OnInvalidateYkd(InvalidateYkdCaches) }

// InvalidateYkdCaches descarta o índice de texturas e as texturas decodificadas
// da part (chamado quando data/mods mudam).
func InvalidateYkdCaches(part string) {
	part = config.NormalizePart(part)
	ykdTextureIndexCache.Delete(part)
	ykdTextureCache.Range(func(key, _ any) bool {
		ykdTextureCache.Delete(key)
		return true
	})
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
