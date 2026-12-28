package images

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	imgbcore "ffresources/internal/families/white/codecs/imgb/core"
	"ffresources/internal/families/white/imagery"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/shared/dto"
)

// ddsHeaderSize é o tamanho do header DDS clássico (4 + 124).
const ddsHeaderSize = 128

// imageImportTarget é o registro que receberá os bytes do DDS.
type imageImportTarget struct {
	ref          core.ImageRef
	containerRel string
	// containerRaw são os bytes da tabela lida na resolução. O import não a
	// modifica, mas a entrega em mods/ leva o PAR inteiro (tabela + .imgb)
	// para o destino ficar auto contido sem presumir um container pristine.
	containerRaw []byte
	payloadRel   string
	payload      []byte
	gtex         *imgbcore.GTEX
	mips         []imgbcore.MipInfo
	platform     imgbcore.Platform
	swizzled     bool
}

// imageNodeMatches diz se o nó do container é o registro pedido. O nome do
// arquivo é o nome exibido na árvore (nome.ext no WPD, N.tipo no TRB); para
// TRB também aceitamos só o índice N.
func imageNodeMatches(node common.ImageNode, name string) bool {
	name = strings.TrimSpace(name)
	if name == "" {
		return false
	}
	if strings.EqualFold(node.Name, name) || strings.EqualFold(sanitizeImageName(node.Name), name) {
		return true
	}
	if after, ok := strings.CutPrefix(node.Path, "trb:"); ok {
		idx := after
		if idx == name {
			return true
		}
		if strings.HasPrefix(strings.ToLower(node.Name), strings.ToLower(name)+".") {
			return true
		}
	}
	return false
}

// resolveImageImportTargetSource aceita o baseline "data" (bulk: somente
// data/partN) ou "filelist" (nó do editor). Sem fonte explícita tenta data e
// cai no filelist (registro que só existe depois de um insert em mods).
func resolveImageImportTargetSource(env *common.Env, part, containerDir, recordName, source string, variants ...string) (*imageImportTarget, error) {
	if source == dto.ValidationSourceFilelist {
		return resolveImageImportTargetBaseline(env, part, containerDir, recordName, variants...)
	}
	target, dataErr := resolveImageImportTargetData(env, part, containerDir, recordName)
	if dataErr == nil || source == dto.ValidationSourceData {
		return target, dataErr
	}
	baseline, baseErr := resolveImageImportTargetBaseline(env, part, containerDir, recordName, variants...)
	if baseErr == nil {
		return baseline, nil
	}
	// Os dois falharam: o erro mais específico é o de data, exceto quando o
	// container nem existe em data/partN — aí o filelist é o caminho certo.
	if isContainerOutsideData(dataErr) {
		return nil, baseErr
	}
	return nil, dataErr
}

// containerOutsideData marca a falha em que o container não é legível em
// data/partN. É o único caso em que o erro do filelist é o mais informativo.
type containerOutsideData struct{ msg string }

func (e containerOutsideData) Error() string { return e.msg }

func isContainerOutsideData(err error) bool {
	var target containerOutsideData
	return errors.As(err, &target)
}

// resolveImageImportTargetBaseline resolve o alvo pela visão de baseline
// (backup pristine ou estado atual, por caminho). É o fluxo do lote por
// caminho; o import por ref/nó continua usando a ref viva. A variante opcional
// escolhe o filelist de áudio.
func resolveImageImportTargetBaseline(env *common.Env, part, containerDir, recordName string, variants ...string) (*imageImportTarget, error) {
	variant := ""
	if len(variants) > 0 {
		variant, _ = core.NormalizeImageVariant(env, part, variants[0])
	}
	containerRel, ok := filelist.BaselineImageContainerRelVariant(env, part, containerDir, variant)
	if !ok {
		return nil, fmt.Errorf(
			"container %q não encontrado no filelist da part %s (o diretório precisa ser o caminho do container relativo a data/%s)",
			containerDir, part, part)
	}
	raw, err := filelist.ReadBaselineFilelistBytesVariant(env, part, containerRel, variant)
	if err != nil {
		return nil, err
	}
	ref := core.ImageRef{Source: "filelist", Path: containerRel, Platform: core.ImagePlatformOf(containerRel), Variant: variant}
	nodes, err := core.ListContainerNodes(part, ref, raw)
	if err != nil {
		return nil, err
	}
	var found *common.ImageNode
	for i := range nodes {
		if imageNodeMatches(nodes[i], recordName) {
			found = &nodes[i]
			break
		}
	}
	if found == nil {
		return nil, fmt.Errorf(
			"a imagem %q não existe no container %s — o arquivo precisa ter o nome original do registro (nome.ext no WPD, N.tipo no TRB) seguido de .dds; registros: %s",
			recordName, containerRel, imageRecordNames(nodes))
	}
	nodeRef, err := core.DecodeImageRef(found.ImageRef)
	if err != nil {
		return nil, err
	}
	sec, err := core.ImageRecordSection(core.ContainerKind(containerRel, raw), raw, nodeRef.Entry)
	if err != nil {
		return nil, err
	}
	target, err := imageTargetFromSection(nodeRef, sec)
	if err != nil {
		return nil, err
	}
	target.containerRel = containerRel
	target.containerRaw = raw
	target.payloadRel = found.Pair
	if found.Pair != "" {
		payload, perr := filelist.ReadBaselineFilelistBytes(env, part, found.Pair)
		if perr != nil {
			return nil, fmt.Errorf("payload %s não encontrado no filelist", found.Pair)
		}
		target.payload = payload
	}
	return target, nil
}

// resolveImageImportTargetData resolve o alvo SOMENTE em data/partN.
func resolveImageImportTargetData(env *common.Env, part, containerDir, recordName string) (*imageImportTarget, error) {
	containerRel := normalizeTranslatedRel(containerDir)
	if containerRel == "" || containerRel == "." {
		return nil, fmt.Errorf("arquivo solto: o .dds precisa estar dentro da pasta do container")
	}
	raw, err := core.ReadDataOnlyFile(env, part, containerRel)
	if err != nil {
		return nil, containerOutsideData{msg: containerMissingMessage(env, containerRel, part)}
	}
	ref := core.ImageRef{Source: "data", Path: containerRel, Platform: core.ImagePlatformOf(containerRel)}
	nodes, err := core.ListContainerNodes(part, ref, raw)
	if err != nil {
		return nil, err
	}
	var found *common.ImageNode
	for i := range nodes {
		if imageNodeMatches(nodes[i], recordName) {
			found = &nodes[i]
			break
		}
	}
	if found == nil {
		return nil, fmt.Errorf("%s; registros: %s", imageMissingMessage(recordName, containerRel), imageRecordNames(nodes))
	}
	nodeRef, err := core.DecodeImageRef(found.ImageRef)
	if err != nil {
		return nil, err
	}
	sec, err := core.ImageRecordSection(core.ContainerKind(containerRel, raw), raw, nodeRef.Entry)
	if err != nil {
		return nil, err
	}
	target, err := imageTargetFromSection(nodeRef, sec)
	if err != nil {
		return nil, err
	}
	target.containerRel = containerRel
	target.containerRaw = raw
	target.payloadRel = found.Pair
	if strings.TrimSpace(found.Pair) != "" {
		payload, perr := core.ReadDataOnlyFile(env, part, found.Pair)
		if perr != nil {
			return nil, fmt.Errorf("payload %s não encontrado em %s", found.Pair,
				common.AppDataDir(env.Platform(), part))
		}
		target.payload = payload
	}
	return target, nil
}

// imageImportTargetFromRef monta o alvo a partir de uma ImageRef que já
// aponta para o registro (usado pelo import avulso, onde a imagem aberta é o
// alvo e o nome do arquivo escolhido não importa).
func imageImportTargetFromRef(env *common.Env, part string, ref core.ImageRef) (*imageImportTarget, error) {
	sec, table, raw, err := ImageSectionRaw(env, part, ref)
	if err != nil {
		return nil, err
	}
	target, err := imageTargetFromSection(ref, sec)
	if err != nil {
		return nil, err
	}
	payloadFile, err := filelist.ResolveImagePayload(env, part, ref, table.Rel)
	if err != nil {
		return nil, err
	}
	payload, err := payloadFile.Read()
	if err != nil {
		return nil, err
	}
	target.containerRel = canonicalImageRel(env, part, ref)
	target.containerRaw = raw
	target.payloadRel = payloadFile.Rel
	target.payload = payload
	return target, nil
}

// imageTargetFromSection lê GTEX/tabela de mips do registro. Não lê o payload:
// a validação só precisa de formato/dimensões/mipmaps.
func imageTargetFromSection(ref core.ImageRef, sec []byte) (*imageImportTarget, error) {
	if ref.Entry == "" {
		return nil, fmt.Errorf("a referência não aponta para uma imagem dentro de container")
	}
	gtex, err := imgbcore.SectionGTEX(sec)
	if err != nil {
		return nil, fmt.Errorf("lendo GTEX: %w", err)
	}
	mips, err := imgbcore.ParseMipInfoTable(sec, gtex)
	if err != nil {
		return nil, fmt.Errorf("lendo mipmaps: %w", err)
	}
	if len(mips) == 0 {
		return nil, fmt.Errorf("textura sem mipmaps")
	}
	platform := imgbcore.PlatformWin32
	switch strings.ToLower(ref.Platform) {
	case "ps3":
		platform = imgbcore.PlatformPS3
	case "x360":
		platform = imgbcore.PlatformX360
	}
	swizzled := platform == imgbcore.PlatformPS3 &&
		gtex.Format == imgbcore.GTEXFormatRGBA &&
		gtex.Type == imgbcore.GTEXTypeClassicConsole
	return &imageImportTarget{
		ref:          ref,
		gtex:         gtex,
		mips:         mips,
		platform:     platform,
		swizzled:     swizzled,
		containerRel: ref.Path,
	}, nil
}

// imageMismatchError formata as divergências encontradas.
func imageMismatchError(diffs []string) error {
	return fmt.Errorf("incompatível — %s", strings.Join(diffs, "; "))
}

// prepareImageMips valida o DDS contra o GTEX/tabela do container e devolve
// os bytes de cada mip no layout que o .imgb espera.
func prepareImageMips(target *imageImportTarget, dds []byte) ([][]byte, error) {
	info, err := imagery.ParseDDSHeader(dds)
	if err != nil {
		return nil, err
	}
	var diffs []string
	if info.Width != uint32(target.gtex.Width) || info.Height != uint32(target.gtex.Height) {
		diffs = append(diffs, fmt.Sprintf("dimensões: container %dx%d, arquivo %dx%d",
			target.gtex.Width, target.gtex.Height, info.Width, info.Height))
	}
	if want := core.GTEXDDSFormat(target.gtex.Format); info.Format != want {
		diffs = append(diffs, fmt.Sprintf("formato: container %s, arquivo %s",
			imgbcore.FormatName(target.gtex.Format), info.Format))
	}
	wantMips := uint32(target.gtex.MipCount)
	mipsMatch := info.MipMapCount == wantMips
	// O export do app grava DwMipMapCount com o total de LAYERS do cubemap
	// (6 × mips por face); aceitamos também essa contagem para o round-trip.
	if !mipsMatch && target.gtex.Type.IsCubemap() && info.MipMapCount == wantMips*6 {
		mipsMatch = true
	}
	if !mipsMatch {
		diffs = append(diffs, fmt.Sprintf("mipmaps: container %d, arquivo %d",
			target.gtex.MipCount, info.MipMapCount))
	}
	ddsCubemap := info.Caps2&0x200 != 0
	if ddsCubemap != target.gtex.Type.IsCubemap() {
		ddsTipo := "2D"
		if ddsCubemap {
			ddsTipo = "cubemap"
		}
		contTipo := "2D"
		if target.gtex.Type.IsCubemap() {
			contTipo = "cubemap"
		}
		diffs = append(diffs, fmt.Sprintf("tipo: container %s, arquivo %s", contTipo, ddsTipo))
	}
	if len(diffs) > 0 {
		return nil, imageMismatchError(diffs)
	}
	if target.swizzled {
		return nil, fmt.Errorf("textura PS3 swizzled (A8R8G8B8 classic-console) não é suportada no import")
	}
	if target.platform == imgbcore.PlatformX360 {
		if err := x360Convertible(target.gtex); err != nil {
			return nil, err
		}
	}

	expected := 0
	for _, m := range target.mips {
		expected += int(m.Size)
	}
	payload := dds[ddsHeaderSize:]
	if len(payload) != expected {
		return nil, imageMismatchError([]string{fmt.Sprintf(
			"tamanho do payload: container %d bytes, arquivo %d bytes", expected, len(payload))})
	}
	chunks := make([][]byte, len(target.mips))
	acc := 0
	for i, m := range target.mips {
		size := int(m.Size)
		chunk := make([]byte, size)
		copy(chunk, payload[acc:acc+size])
		acc += size
		// BuildDDS aplica ColorAsBGRA nos formatos não comprimidos do PS3;
		// a involução desfaz exatamente na importação.
		if target.platform == imgbcore.PlatformPS3 && !target.gtex.Format.IsCompressed() {
			chunk = imgbcore.ColorAsBGRA(chunk)
		}
		// X360: o DDS que a UI entrega vem LINEAR (foi até ela pelo untile do
		// export). Aqui devolvemos o mip ao layout tiled do Xenos — é a
		// involução exata de ProcessX360ImageData — e voltamos o endian para
		// big-endian. Fora do regime suportado o TileX360 repassa intacto, e o
		// guard de cima (imageTargetFromSection) já barrou.
		if target.platform == imgbcore.PlatformX360 {
			w, h := imgbcore.MipDimensions(target.gtex, i)
			chunk = imgbcore.RestoreX360ImageData(target.gtex, w, h, chunk)
		}
		chunks[i] = chunk
	}
	return chunks, nil
}

// payloadMatches diz se os bytes novos são idênticos ao payload efetivo
// (mods/, quando existe; senão o pristine).
func payloadMatches(target *imageImportTarget, chunks [][]byte) bool {
	for i, m := range target.mips {
		start := int(m.Offset)
		end := start + int(m.Size)
		if start < 0 || end > len(target.payload) {
			return false
		}
		if !bytes.Equal(target.payload[start:end], chunks[i]) {
			return false
		}
	}
	return true
}

// patchPayload devolve uma CÓPIA do payload com os mips novos nas posições
// da tabela. O container não é tocado: o header GTEX e a tabela de mips não
// mudam (mesmas dimensões, formato e mipmaps).
//
// base pode ser o payload pristine ou o acumulado do lote (várias imagens no
// MESMO .imgb): cada registro só sobrescreve os seus mips.
func patchPayload(base []byte, mips []imgbcore.MipInfo, chunks [][]byte) ([]byte, error) {
	patched := make([]byte, len(base))
	copy(patched, base)
	for i, m := range mips {
		start := int(m.Offset)
		end := start + int(m.Size)
		if i >= len(chunks) {
			return nil, fmt.Errorf("mip %d sem bytes para gravar", i)
		}
		if start < 0 || end > len(patched) {
			return nil, fmt.Errorf("mip %d fora do payload (offset %d, tamanho %d, payload %d)",
				i, start, m.Size, len(patched))
		}
		copy(patched[start:end], chunks[i])
	}
	return patched, nil
}

// normalizeImageImportOptions garante que uma importação sempre tem destino.
// A UI manda os dois flags explicitamente; chamadas antigas (sem opções)
// continuam gravando em mods/, o comportamento de antes.
func normalizeImageImportOptions(opts dto.ImageImportOptions) dto.ImageImportOptions {
	if !opts.WriteMods && !opts.InsertFilelist {
		opts.WriteMods = true
	}
	return opts
}

// pendingImage é o payload acumulado de um arquivo binário (o .imgb pode
// conter vários registros: um lote com duas imagens do MESMO container
// precisa aplicar as duas no mesmo buffer antes de gravar).
type pendingImage struct {
	rel      string
	variant  string
	data     []byte
	displays []string
}

// imageImportBatch acumula o que será entregue (mods e/ou filelist) no fim
// do lote. O par de cada imagem importada entra completo: o payload .imgb e a
// tabela/container, para mods/ ficar auto contido.
type imageImportBatch struct {
	env   *common.Env
	order []string
	byRel map[string]*pendingImage
	// Tabelas dos registros importados, por variant|rel. Várias imagens do
	// MESMO container repetem a mesma tabela: fica uma entrega só.
	tableOrder []string
	tables     map[string]*pendingImage
}

func NewImageImportBatch(env *common.Env) *imageImportBatch {
	return &imageImportBatch{
		env:    env,
		byRel:  map[string]*pendingImage{},
		tables: map[string]*pendingImage{},
	}
}

func imageBatchKey(variant, rel string) string {
	return core.VariantRelKey(variant, rel)
}

// addPatch aplica os mips de UM registro sobre o payload já acumulado do
// arquivo (ou sobre o pristine, na primeira vez). O mesmo rel em variantes
// diferentes é acumulado separadamente.
func (b *imageImportBatch) addPatch(variant, rel string, base []byte, mips []imgbcore.MipInfo, chunks [][]byte, display string) error {
	if rel == "" || strings.Contains(rel, "..") {
		return fmt.Errorf("caminho do payload inválido: %s", rel)
	}
	key := imageBatchKey(variant, rel)
	if prev, ok := b.byRel[key]; ok {
		base = prev.data
	}
	patched, err := patchPayload(base, mips, chunks)
	if err != nil {
		return err
	}
	b.put(variant, rel, patched, display)
	return nil
}

// addDirect registra um arquivo que já é o binário final (imagem direta).
func (b *imageImportBatch) addDirect(variant, rel string, blob []byte, display string) error {
	if rel == "" || strings.Contains(rel, "..") {
		return fmt.Errorf("caminho da imagem inválido: %s", rel)
	}
	b.put(variant, rel, blob, display)
	return nil
}

func (b *imageImportBatch) put(variant, rel string, data []byte, display string) {
	key := imageBatchKey(variant, rel)
	p, ok := b.byRel[key]
	if !ok {
		p = &pendingImage{rel: rel, variant: strings.ToLower(strings.TrimSpace(variant))}
		b.order = append(b.order, key)
		b.byRel[key] = p
	}
	p.data = data
	if display != "" && !containsString(p.displays, display) {
		p.displays = append(p.displays, display)
	}
}

// addTable acumula a tabela/container do registro importado. Ela não é
// modificada pelo import, mas é entregue junto do payload (par completo) para
// mods/ ficar auto contido; o dedupe fica no InsertBlobs, quando há insert.
func (b *imageImportBatch) addTable(variant, rel string, raw []byte) {
	if rel == "" || len(raw) == 0 {
		return
	}
	key := imageBatchKey(variant, rel)
	if _, ok := b.tables[key]; ok {
		return
	}
	b.tables[key] = &pendingImage{
		rel:     rel,
		variant: strings.ToLower(strings.TrimSpace(variant)),
		data:    raw,
	}
	b.tableOrder = append(b.tableOrder, key)
}

func containsString(list []string, s string) bool {
	return slices.Contains(list, s)
}

// deliver grava os payloads acumulados nos destinos escolhidos. Os dois
// destinos são independentes; um item que não existe no filelist vira aviso
// quando o mods também foi gravado (a importação não ficou sem destino) e
// erro quando "Inserir" era o único destino.
//
// Em mods/ o par vai completo e sem dedupe: a tabela do container também é
// entregue (uma vez por arquivo), para o destino ficar auto contido sem
// presumir um xfv pristine. A deduplicação é serviço do InsertBlobs no
// filelist.
func (b *imageImportBatch) deliver(part string, opts dto.ImageImportOptions) (updated, failed, warnings []string) {
	env := b.env
	updated = []string{}
	failed = []string{}
	warnings = []string{}
	if len(b.order) == 0 {
		return updated, failed, warnings
	}

	okRels := map[string]bool{}
	wroteMods := map[string]bool{}
	var insertItems []filelist.InsertItem
	for _, key := range b.order {
		p := b.byRel[key]
		rel := p.rel
		variant := p.variant
		if variant == "" {
			variant = opts.Variant
		}
		v, verr := core.RequireImageVariant(env, part, variant)
		if verr != nil {
			failed = append(failed, rel+": "+verr.Error())
			continue
		}
		if opts.WriteMods {
			// Falha ao gravar em mods/ não impede o destino independente:
			// o "Inserir" ainda é tentado para este arquivo.
			if err := WriteModsFileVariant(env, part, v, rel, p.data); err != nil {
				failed = append(failed, rel+": "+err.Error())
			} else {
				okRels[core.VariantRelKey(v, rel)] = true
				wroteMods[core.VariantRelKey(v, rel)] = true
			}
		}
		if opts.InsertFilelist {
			insertItems = append(insertItems, filelist.InsertItem{RelPath: rel, Data: p.data, Variant: v})
		}
	}

	// A tabela do par: não é modificada pelo import, mas acompanha o payload
	// em mods/ (auto contido) e no insert, onde o InsertBlobs deduplica o que
	// já está no white bin.
	if opts.WriteMods {
		for _, key := range b.tableOrder {
			p := b.tables[key]
			variant := p.variant
			if variant == "" {
				variant = opts.Variant
			}
			v, verr := core.RequireImageVariant(env, part, variant)
			if verr != nil {
				failed = append(failed, p.rel+": "+verr.Error())
				continue
			}
			if err := WriteModsFileVariant(env, part, v, p.rel, p.data); err != nil {
				failed = append(failed, p.rel+": "+err.Error())
			} else {
				wroteMods[core.VariantRelKey(v, p.rel)] = true
			}
		}
	}
	if opts.InsertFilelist {
		for _, key := range b.tableOrder {
			p := b.tables[key]
			variant := p.variant
			if variant == "" {
				variant = opts.Variant
			}
			if v, verr := core.RequireImageVariant(env, part, variant); verr == nil {
				insertItems = append(insertItems, filelist.InsertItem{RelPath: p.rel, Data: p.data, Variant: v})
			}
		}
	}

	if opts.InsertFilelist && len(insertItems) > 0 {
		outcomes, err := (&filelist.FilelistService{}).InsertBlobs(part, insertItems, opts.FilelistConflictResolution)
		if err != nil {
			failed = append(failed, "filelist: "+err.Error())
		}
		for _, o := range outcomes {
			key := core.VariantRelKey(o.Variant, o.RelPath)
			if o.Inserted {
				okRels[key] = true
				continue
			}
			msg := o.RelPath + ": " + o.Reason
			if wroteMods[key] {
				warnings = append(warnings, msg)
			} else {
				failed = append(failed, msg)
			}
		}
	}

	for _, key := range b.order {
		if !okRels[key] {
			continue
		}
		updated = append(updated, b.byRel[key].displays...)
	}
	return updated, failed, warnings
}

// normalizeTranslatedRel normaliza o caminho relativo à raiz traduzida.
func normalizeTranslatedRel(s string) string {
	s = strings.ReplaceAll(strings.TrimSpace(s), "\\", "/")
	s = strings.TrimPrefix(s, "/")
	if s == "" || strings.Contains(s, "..") || filepath.IsAbs(filepath.FromSlash(s)) {
		return ""
	}
	return s
}

// WalkTranslatedDDS devolve os .dds da raiz, relativos a ela (barras "/").
func WalkTranslatedDDS(root string) ([]string, error) {
	if strings.TrimSpace(root) == "" {
		return nil, nil
	}
	if _, err := os.Stat(root); err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d == nil || d.IsDir() {
			return nil
		}
		if !strings.EqualFold(filepath.Ext(d.Name()), ".dds") {
			return nil
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			return nil
		}
		out = append(out, filepath.ToSlash(rel))
		return nil
	})
	sort.Strings(out)
	return out, err
}

// buildImportPreviewEntry valida UM arquivo .dds da pasta traduzida.
func buildImportPreviewEntry(env *common.Env, part, root, displayPath, variant string) dto.ImageImportPreviewEntry {
	displayPath = normalizeTranslatedRel(displayPath)
	entry := dto.ImageImportPreviewEntry{ID: displayPath, DisplayPath: displayPath}
	if displayPath == "" {
		entry.ValidationError = "caminho inválido"
		return entry
	}
	dir := filepath.ToSlash(filepath.Dir(filepath.FromSlash(displayPath)))
	base := filepath.Base(displayPath)
	record := strings.TrimSuffix(base, filepath.Ext(base))
	// Caminho rápido: se o container já está em data/, não precisa montar a
	// visão do filelist só para o preview. O conflito de filelist é checado
	// no apply (InsertBlobs), onde a inserção realmente acontece.
	target, err := resolveImageImportTargetSource(env, part, dir, record, "", variant)
	if err != nil {
		entry.ValidationError = err.Error()
		return entry
	}
	if man, _, _ := filelist.LoadInsertManifest(env, part); man != nil {
		if c := filelist.CheckFilelistConflictVariant(env, part, []string{target.containerRel, target.payloadRel}, variant); c.Changed {
			entry.Conflict = &c
		}
	}
	dds, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(displayPath)))
	if err != nil {
		entry.ValidationError = fmt.Sprintf("erro de leitura (IO): %v", err)
		return entry
	}
	chunks, err := prepareImageMips(target, dds)
	if err != nil {
		entry.ValidationError = err.Error()
		return entry
	}
	entry.Differs = !payloadMatches(target, chunks)
	entry.Selected = entry.Differs
	return entry
}

// pathInside diz se path está dentro de root (defesa contra "../").
func pathInside(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// importImageRefs é o miolo do import avulso/grupo: resolve cada ref, separa
// os registros de container dos arquivos diretos, acumula os patches por
// ARQUIVO binário e entrega uma vez em cada destino escolhido.
func (s *ImageService) importImageRefs(part string, refs []string, ddsPath string, opts dto.ImageImportOptions) (dto.ImageImportResult, error) {
	env := s.env()
	part = common.NormalizePartID(part)
	opts = normalizeImageImportOptions(opts)
	fallbackVariant, _ := core.NormalizeImageVariant(env, part, opts.Variant)
	res := dto.ImageImportResult{Updated: []string{}, Failed: []string{}, Warnings: []string{}, Total: len(refs)}
	if len(refs) == 0 {
		return res, nil
	}
	dds, err := os.ReadFile(ddsPath)
	if err != nil {
		return res, fmt.Errorf("lendo %s: %w", filepath.Base(ddsPath), err)
	}

	acc := NewImageImportBatch(env)
	for _, ref := range refs {
		if strings.TrimSpace(ref) == "" {
			continue
		}
		r, derr := core.DecodeImageRef(ref)
		if derr != nil {
			res.Failed = append(res.Failed, ref+": "+derr.Error())
			continue
		}
		variant := core.ImageVariantOfRef(env, part, r)
		if variant == "" {
			variant = fallbackVariant
		}
		if variant == "" && (opts.WriteMods || opts.InsertFilelist) {
			res.Failed = append(res.Failed, ref+": "+core.ErrNeutralReadOnly.Error())
			continue
		}
		if r.Entry == "" && !core.IsContainerExt(r.Path) {
			rel, blob, perr := prepareDirectImage(env, part, r, dds)
			if perr != nil {
				res.Failed = append(res.Failed, ref+": "+perr.Error())
				continue
			}
			if aerr := acc.addDirect(variant, rel, blob, ref); aerr != nil {
				res.Failed = append(res.Failed, ref+": "+aerr.Error())
			}
			continue
		}
		if r.Entry == "" {
			res.Failed = append(res.Failed, ref+": selecione uma imagem dentro do container")
			continue
		}
		target, terr := imageImportTargetFromRef(env, part, r)
		if terr != nil {
			res.Failed = append(res.Failed, ref+": "+terr.Error())
			continue
		}
		chunks, cerr := prepareImageMips(target, dds)
		if cerr != nil {
			res.Failed = append(res.Failed, ref+": "+cerr.Error())
			continue
		}
		if aerr := acc.addPatch(variant, target.payloadRel, target.payload, target.mips, chunks, ref); aerr != nil {
			res.Failed = append(res.Failed, ref+": "+aerr.Error())
		} else {
			acc.addTable(variant, target.containerRel, target.containerRaw)
		}
	}

	updated, failed, warnings := acc.deliver(part, opts)
	res.Updated = append(res.Updated, updated...)
	res.Failed = append(res.Failed, failed...)
	res.Warnings = append(res.Warnings, warnings...)
	filelist.InvalidateImageFileIndex(env, part)
	filelist.InvalidateImageContainerIndex(env, part)
	core.InvalidateCollection(env, part)
	return res, nil
}

// prepareDirectImage cobre as imagens que não estão dentro de um container:
// .dds/.png diretos e as faces residentes (.imgb sem tabela). Devolve o
// caminho interno e o binário que será entregue em mods/ e/ou no filelist.
func prepareDirectImage(env *common.Env, part string, r core.ImageRef, dds []byte) (string, []byte, error) {
	rel := canonicalImageRel(env, part, r)
	if rel == "" {
		return "", nil, fmt.Errorf("caminho da imagem vazio")
	}
	if core.IsResidentFaceImage(r.Path) {
		info, err := imagery.ParseDDSHeader(dds)
		if err != nil {
			return "", nil, err
		}
		var diffs []string
		if info.Width != core.ResidentFaceWidth || info.Height != core.ResidentFaceHeight {
			diffs = append(diffs, fmt.Sprintf("dimensões: container %dx%d, arquivo %dx%d",
				core.ResidentFaceWidth, core.ResidentFaceHeight, info.Width, info.Height))
		}
		if info.Format != imagery.DDSFormatDXT1 {
			diffs = append(diffs, fmt.Sprintf("formato: container DXT1, arquivo %s", info.Format))
		}
		if info.MipMapCount != 1 {
			diffs = append(diffs, fmt.Sprintf("mipmaps: container 1, arquivo %d", info.MipMapCount))
		}
		if len(diffs) > 0 {
			return "", nil, imageMismatchError(diffs)
		}
		if len(dds) != ddsHeaderSize+core.ResidentFaceRawSize {
			return "", nil, imageMismatchError([]string{fmt.Sprintf(
				"tamanho do payload: container %d bytes, arquivo %d bytes",
				core.ResidentFaceRawSize, len(dds)-ddsHeaderSize)})
		}
		return rel, dds[ddsHeaderSize:], nil
	}

	ext := strings.ToLower(filepath.Ext(r.Path))
	info, err := imagery.ParseDDSHeader(dds)
	if err != nil {
		return "", nil, err
	}
	switch ext {
	case ".dds":
		cur, rerr := (ImageService{}).readImageBytes(part, r)
		if rerr != nil {
			return "", nil, rerr
		}
		curInfo, cerr := imagery.ParseDDSHeader(cur)
		if cerr != nil {
			return "", nil, fmt.Errorf("imagem atual: %w", cerr)
		}
		var diffs []string
		if info.Width != curInfo.Width || info.Height != curInfo.Height {
			diffs = append(diffs, fmt.Sprintf("dimensões: container %dx%d, arquivo %dx%d",
				curInfo.Width, curInfo.Height, info.Width, info.Height))
		}
		if info.Format != curInfo.Format {
			diffs = append(diffs, fmt.Sprintf("formato: container %s, arquivo %s",
				curInfo.Format, info.Format))
		}
		if info.MipMapCount != curInfo.MipMapCount {
			diffs = append(diffs, fmt.Sprintf("mipmaps: container %d, arquivo %d",
				curInfo.MipMapCount, info.MipMapCount))
		}
		if len(diffs) > 0 {
			return "", nil, imageMismatchError(diffs)
		}
		return rel, dds, nil
	case ".png":
		cur, rerr := (ImageService{}).readImageBytes(part, r)
		if rerr != nil {
			return "", nil, rerr
		}
		cfg, _, derr := image.DecodeConfig(bytes.NewReader(cur))
		if derr != nil {
			return "", nil, fmt.Errorf("imagem atual: %w", derr)
		}
		if uint32(cfg.Width) != info.Width || uint32(cfg.Height) != info.Height {
			return "", nil, imageMismatchError([]string{fmt.Sprintf(
				"dimensões: container %dx%d, arquivo %dx%d",
				cfg.Width, cfg.Height, info.Width, info.Height)})
		}
		png, perr := imagery.DDSToPNG(dds)
		if perr != nil {
			return "", nil, perr
		}
		return rel, png, nil
	default:
		return "", nil, fmt.Errorf("import de imagem: extensão não suportada (%s)", ext)
	}
}

// readImageBytes lê a fonte efetiva da imagem (mods-first quando ligado).
func (ImageService) readImageBytes(part string, r core.ImageRef) ([]byte, error) {
	env := ImageService{}.env()
	f, err := filelist.ResolveImageFile(env, part, r)
	if err != nil {
		return nil, err
	}
	return f.Read()
}

func WriteModsFileVariant(env *common.Env, part, variant, rel string, raw []byte) error {
	if rel == "" || strings.Contains(rel, "..") || filepath.IsAbs(filepath.FromSlash(rel)) {
		return fmt.Errorf("caminho interno inválido: %q", rel)
	}
	v, err := core.RequireImageVariant(env, part, variant)
	if err != nil {
		return err
	}
	mods, err := core.PartRootVariant(env, "mods", part, v)
	if err != nil {
		return err
	}
	dst := filepath.Join(mods, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dst, raw, 0o644)
}
