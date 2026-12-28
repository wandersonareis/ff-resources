package images

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/shared/dto"
	logging "ffresources/internal/shared/logging"
	loggingService "ffresources/internal/shared/logging"
	"ffresources/internal/shared/progress"
)

// SaveImage grava .dds ou .png no caminho escolhido.
func (ImageService) SaveImage(part, ref, format, destPath string) (retErr error) {
	op := logging.StartLongOperation("image.export", core.TextOperationFields(part, "image", format, "single", nil))
	defer func() {
		written := 0
		if retErr == nil {
			written = 1
		}
		op.Finish(retErr, logging.Counts{Total: 1, Processed: 1, Written: written})
	}()
	return (ImageService{}).saveImage(part, ref, format, destPath)
}

// ExtractImageFiles é o "Extrair binário" da imagem: copia o arquivo REAL do
// filelist/white bin (payload .imgb para uma imagem; o container inteiro
// quando o nó é um container) para destRoot/<caminho interno>. O Read da
// fonte já descomprime o zlib do white bin. Existente = pulado, salvo force.
//
// Só aceita refs com Source == "filelist": data/ não tem o que extrair.
func (ImageService) ExtractImageFiles(part string, refs []string, destRoot string, force bool) (res dto.BatchResult, retErr error) {
	env := ImageService{}.env()
	part = common.NormalizePartID(part)
	op := logging.StartLongOperation("image.extract", core.TextOperationFields(part, "image", "binary", "files", nil))
	defer func() { op.Finish(retErr, core.CountsFromBatchResult(res)) }()
	res = dto.BatchResult{Done: []string{}, Failed: []string{}, Skipped: []string{}, Total: len(refs)}
	dest := strings.TrimSpace(destRoot)
	if dest == "" {
		d, err := env.PartRoot("data", part)
		if err != nil {
			return res, err
		}
		dest = d
	}
	for _, raw := range refs {
		r, err := core.DecodeImageRef(raw)
		if err != nil {
			res.Failed = append(res.Failed, raw+": "+err.Error())
			continue
		}
		if gerr := EnsureImageWritable(r); gerr != nil {
			res.Failed = append(res.Failed, r.Path+": "+gerr.Error())
			continue
		}
		if r.Source != "filelist" {
			res.Failed = append(res.Failed, r.Path+": Extrair só vale para itens do filelist")
			continue
		}
		var f core.ImageFile
		var rel string
		if r.Entry != "" {
			// Imagem dentro de container: o arquivo é o payload .imgb.
			_, table, serr := ImageSection(env, part, r)
			if serr != nil {
				res.Failed = append(res.Failed, r.Path+": "+serr.Error())
				continue
			}
			pf, perr := filelist.ResolveImagePayload(env, part, r, table.Rel)
			if perr != nil {
				res.Failed = append(res.Failed, r.Path+": "+perr.Error())
				continue
			}
			f, rel = pf, pf.Rel
		} else {
			// Arquivo direto ou container inteiro.
			ff, ferr := filelist.ResolveImageFile(env, part, r)
			if ferr != nil {
				res.Failed = append(res.Failed, r.Path+": "+ferr.Error())
				continue
			}
			f, rel = ff, canonicalImageRel(env, part, r)
		}
		if rel == "" || strings.Contains(rel, "..") {
			res.Failed = append(res.Failed, r.Path+": caminho interno inválido")
			continue
		}
		dst := filepath.Join(dest, filepath.FromSlash(rel))
		if !force {
			if _, serr := os.Stat(dst); serr == nil {
				res.Skipped = append(res.Skipped, dst)
				continue
			}
		}
		data, rerr := f.Read()
		if rerr != nil {
			res.Failed = append(res.Failed, rel+": "+rerr.Error())
			continue
		}
		if merr := os.MkdirAll(filepath.Dir(dst), 0o755); merr != nil {
			res.Failed = append(res.Failed, rel+": "+merr.Error())
			continue
		}
		if werr := os.WriteFile(dst, data, 0o644); werr != nil {
			res.Failed = append(res.Failed, rel+": "+werr.Error())
			continue
		}
		res.Done = append(res.Done, dst)
	}
	return res, nil
}

// expandImageSelectionRefs troca refs de CONTAINER (Entry vazio + extensão
// de container: .xgr/.xfv/.trb/.wpd…) pelas refs das folhas de imagem dele.
// Folha e arquivo direto passam intactos; container que não lista vira uma
// falha. A ordem é preservada e duplicatas são removidas (um container e
// suas folhas na mesma chamada não extraem em dobro).
func expandImageSelectionRefs(part string, refs []string) (leaves []string, failed []string) {
	seen := make(map[string]bool, len(refs))
	add := func(ref string) {
		if !seen[ref] {
			seen[ref] = true
			leaves = append(leaves, ref)
		}
	}
	for _, ref := range refs {
		r, err := core.DecodeImageRef(ref)
		if err != nil || r.Entry != "" || !core.IsContainerExt(r.Path) {
			add(ref)
			continue
		}
		nodes, lerr := (ImageService{}).ListImageContainer(part, ref)
		if lerr != nil {
			failed = append(failed, ref+": "+lerr.Error())
			continue
		}
		for _, node := range nodes {
			if node.Kind == "image" && node.ImageRef != "" {
				add(node.ImageRef)
			}
		}
	}
	return leaves, failed
}

// ExtractImageSelection grava DDS+PNG das refs em destRoot. Ref de container
// é expandida para as folhas dele antes de extrair (decodificar a ref do
// container direto falharia sempre: sem registro selecionado).
func (ImageService) ExtractImageSelection(part string, refs []string, destRoot string) (res dto.BatchResult, retErr error) {
	env := ImageService{}.env()
	part = common.NormalizePartID(part)
	op := logging.StartLongOperation("image.extract", core.TextOperationFields(part, "image", "dds+png", "selection", nil))
	defer func() { op.Finish(retErr, core.CountsFromBatchResult(res)) }()
	leaves, failed := expandImageSelectionRefs(part, refs)
	res = dto.BatchResult{Done: []string{}, Failed: failed, Total: len(leaves) + len(failed)}
	if res.Failed == nil {
		res.Failed = []string{}
	}
	for _, ref := range leaves {
		r, err := core.DecodeImageRef(ref)
		if err != nil {
			res.Failed = append(res.Failed, ref+": "+err.Error())
			continue
		}
		if gerr := EnsureImageWritable(r); gerr != nil {
			res.Failed = append(res.Failed, r.Path+": "+gerr.Error())
			continue
		}
		target, terr := ImageExtractTarget(env, part, r, destRoot)
		if terr != nil {
			res.Failed = append(res.Failed, ref+": "+terr.Error())
			continue
		}
		rel, rerr := imageExportRelative(env, part, r)
		if rerr != nil {
			res.Failed = append(res.Failed, ref+": "+rerr.Error())
			continue
		}
		dir := filepath.Join(target, filepath.Dir(filepath.FromSlash(rel)))
		name := filepath.Base(rel)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			res.Failed = append(res.Failed, ref+": "+err.Error())
			continue
		}
		ok := true
		for _, format := range []string{"dds", "png"} {
			if serr := (ImageService{}).saveImage(part, ref, format, filepath.Join(dir, name+"."+format)); serr != nil {
				res.Failed = append(res.Failed, ref+": "+serr.Error())
				ok = false
				break
			}
		}
		if ok {
			res.Done = append(res.Done, ref)
		}
	}
	return res, nil
}

// DeleteImages apaga as tabelas/pares/diretos no escopo escolhido
// (data, mods ou both). O default da UI é both.
func (ImageService) DeleteImages(part string, refs []string, scope string) (res dto.BatchResult, retErr error) {
	env := ImageService{}.env()
	part = common.NormalizePartID(part)
	op := logging.StartLongOperation("image.delete", core.TextOperationFields(part, "image", "binary", scope, nil))
	defer func() { op.Finish(retErr, core.CountsFromBatchResult(res)) }()
	scope = strings.ToLower(strings.TrimSpace(scope))
	if scope == "" {
		scope = "both"
	}
	switch scope {
	case "data", "mods", "both":
	default:
		return dto.BatchResult{}, fmt.Errorf("escopo %q inválido (data, mods ou both)", scope)
	}
	plans, err := (ImageService{}).ImageDeletePlans(part, refs)
	if err != nil {
		return dto.BatchResult{}, err
	}
	res = dto.BatchResult{Done: []string{}, Failed: []string{}, Total: len(refs)}
	for _, plan := range plans {
		ok := true
		for _, f := range plan.Files {
			if scope != "both" && f.Scope != scope {
				continue
			}
			if rerr := os.Remove(f.Path); rerr != nil && !os.IsNotExist(rerr) {
				res.Failed = append(res.Failed, f.Path+": "+rerr.Error())
				ok = false
			}
		}
		if ok {
			res.Done = append(res.Done, plan.ID)
		}
	}
	core.InvalidateCollection(env, part)
	filelist.InvalidateImageFileIndex(env, part)
	return res, nil
}

// DeleteImageSelection é o alias usado pelo contrato GameApi.
func (ImageService) DeleteImageSelection(part string, refs []string, scope string) (dto.BatchResult, error) {
	return (ImageService{}).DeleteImages(part, refs, scope)
}

func (ImageService) RefreshImageDuplicates(part string) {}

// ImageContainerListing é UMA entrada da carga em lote: o ref pedido, os
// filhos (quando deu certo) ou o erro daquele container. O erro é por item
// para um container corrompido não derrubar o lote inteiro.
type ImageContainerListing struct {
	Ref   string             `json:"ref"`
	Nodes []common.ImageNode `json:"nodes"`
	Error string             `json:"error,omitempty"`
}

// ImportImages aplica a seleção do modal: só as entradas marcadas são
// gravadas. Cada arquivo é revalidado na hora da gravação (o disco pode ter
// mudado desde o preview).
func (s *ImageService) ImportImages(part string, selection dto.ImageImportSelection) (res dto.ImageImportResult, retErr error) {
	env := s.env()
	part = common.NormalizePartID(part)
	op := loggingService.StartLongOperation("image.import", core.TextOperationFields(part, "images", "dds.phyre", "translated", nil))
	defer func() { op.Finish(retErr, core.CountsFromImageImportResult(res)) }()
	targetVariant, verr := core.NormalizeImageVariant(env, part, selection.Variant)
	if verr != nil {
		return res, verr
	}
	root := core.TranslatedImagesRootVariant(env, part, targetVariant)
	if strings.TrimSpace(selection.Root) != "" {
		root = selection.Root
	}
	opts := normalizeImageImportOptions(dto.ImageImportOptions{
		WriteMods:                  selection.WriteMods,
		InsertFilelist:             selection.InsertFilelist,
		Variant:                    targetVariant,
		FilelistConflictResolution: selection.FilelistConflictResolution,
	})
	res = dto.ImageImportResult{Updated: []string{}, Failed: []string{}, Warnings: []string{}}
	for _, e := range selection.Entries {
		if e.ID != "" && e.Image {
			res.Total++
		}
	}
	if res.Total == 0 {
		return res, nil
	}

	batch := s.progress.NewBatch("Importando imagens traduzidas…")
	step := batch.Step("Imagens")
	if step == nil {
		step = &progress.Step{}
	}
	step.Begin("Imagens", res.Total)

	acc := NewImageImportBatch(env)
	for _, e := range selection.Entries {
		if e.ID == "" || !e.Image {
			continue
		}
		display := normalizeTranslatedRel(e.ID)
		fail := func(reason string) {
			res.Failed = append(res.Failed, display+": "+reason)
			step.Issue(display, reason)
		}
		if display == "" {
			fail("caminho inválido")
			continue
		}
		src := filepath.Join(root, filepath.FromSlash(display))
		if !pathInside(root, src) {
			fail("caminho fora da pasta traduzida")
			continue
		}
		dds, err := os.ReadFile(src)
		if err != nil {
			fail(fmt.Sprintf("erro de leitura (IO): %v", err))
			continue
		}
		dir := filepath.ToSlash(filepath.Dir(filepath.FromSlash(display)))
		base := filepath.Base(display)
		record := strings.TrimSuffix(base, filepath.Ext(base))
		target, err := resolveImageImportTargetSource(env, part, dir, record, selection.Source, targetVariant)
		if err != nil {
			fail(err.Error())
			continue
		}
		chunks, err := prepareImageMips(target, dds)
		if err != nil {
			fail(err.Error())
			continue
		}
		if err := acc.addPatch(targetVariant, target.payloadRel, target.payload, target.mips, chunks, display); err != nil {
			fail(err.Error())
			continue
		}
		// O par vai junto: a tabela não muda, mas acompanha o payload em mods/
		// (auto contido) e no insert (o InsertBlobs deduplica).
		acc.addTable(targetVariant, target.containerRel, target.containerRaw)
		step.Step(display)
	}

	// A entrega (mods e/ou filelist) é feita uma vez por ARQUIVO binário:
	// várias imagens do mesmo .imgb não se sobrescrevem.
	updated, failed, warnings := acc.deliver(part, opts)
	res.Updated = updated
	res.Failed = append(res.Failed, failed...)
	res.Warnings = append(res.Warnings, warnings...)

	step.End()
	batch.SetSummary(len(res.Updated), root)
	batch.End()
	filelist.InvalidateImageFileIndex(env, part)
	filelist.InvalidateImageContainerIndex(env, part)
	core.InvalidateCollection(env, part)
	return res, nil
}

// ImportImage aplica UM .dds na imagem ABERTA. O nome/caminho do arquivo não
// é usado para localizar nada: o alvo é a própria ref.
func (s *ImageService) ImportImage(part, ref, ddsPath string, opts dto.ImageImportOptions) (retErr error) {
	op := loggingService.StartLongOperation("image.import", core.TextOperationFields(part, "image", "dds", "single", nil))
	defer func() { op.Finish(retErr, loggingService.Counts{Total: 1, Processed: 1}) }()
	res, err := s.importImageRefs(part, []string{ref}, ddsPath, opts)
	if err != nil {
		return err
	}
	if len(res.Failed) > 0 {
		return fmt.Errorf("%s", res.Failed[0])
	}
	if len(res.Warnings) > 0 {
		loggingService.Warn("import de imagem concluído com %d aviso(s)", len(res.Warnings))
	}
	return nil
}

// ImportImageGroup aplica o mesmo .dds na imagem e nos alvos extras. No FF13
// ainda não há índice de duplicatas, então a UI não abre o diálogo de
// alcance; a função fica pronta para quando o índice existir.
func (s *ImageService) ImportImageGroup(part, ref, ddsPath string, targets []string, opts dto.ImageImportOptions) (res dto.ImageImportResult, retErr error) {
	op := loggingService.StartLongOperation("image.import", core.TextOperationFields(part, "image", "dds", "group", nil))
	defer func() { op.Finish(retErr, core.CountsFromImageImportResult(res)) }()
	all := make([]string, 0, len(targets)+1)
	if strings.TrimSpace(ref) != "" {
		all = append(all, ref)
	}
	all = append(all, targets...)
	return s.importImageRefs(part, all, ddsPath, opts)
}

// ImportImageNodeBinary aplica o DDS ou o PAR de binário pronto (tabela +
// payload .imgb) no alvo da ref. O binário é sempre o par completo: o par é
// revalidado na gravação (o disco pode ter mudado desde o preview) e os dois
// arquivos seguem para os destinos — a inserção no filelist passa pelo
// InsertBlobs, que não reanexa bytes idênticos aos que o white bin já tem.
func (s *ImageService) ImportImageNodeBinary(part, ref, path string, opts dto.ImageImportOptions) (dto.ImageImportFileSummary, error) {
	env := s.env()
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
	refDecoded, err := core.DecodeImageRef(ref)
	if err != nil {
		return summary, err
	}
	variant := core.ImageVariantOfRef(env, part, refDecoded)
	if variant == "" {
		if v, verr := core.RequireImageVariant(env, part, opts.Variant); verr == nil {
			variant = v
		}
	}
	if (opts.WriteMods || opts.InsertFilelist) && variant == "" {
		return summary, core.ErrNeutralReadOnly
	}
	// PAR completo: as duas metades são lidas no disco e gravadas juntas nas
	// entradas homônimas da pasta do nó (o nome do par apontado define o
	// alvo; o nó dá o índice e a pasta).
	tablePath, payloadPath, tableRel, payloadRel, perr := importPairForNode(env, part, refDecoded, path)
	if perr != nil {
		return summary, perr
	}
	tableRaw, terr := os.ReadFile(tablePath)
	if terr != nil {
		return summary, terr
	}
	payloadRaw, perr2 := os.ReadFile(payloadPath)
	if perr2 != nil {
		return summary, perr2
	}
	if tableRel == "" || payloadRel == "" {
		return summary, fmt.Errorf("caminho do alvo vazio")
	}
	if opts.WriteMods {
		if err := WriteModsFileVariant(env, part, variant, tableRel, tableRaw); err != nil {
			return summary, err
		}
		if err := WriteModsFileVariant(env, part, variant, payloadRel, payloadRaw); err != nil {
			return summary, err
		}
	}
	if opts.InsertFilelist {
		out, ierr := (&filelist.FilelistService{}).InsertBlobs(part, []filelist.InsertItem{
			{RelPath: tableRel, Data: tableRaw, Variant: variant},
			{RelPath: payloadRel, Data: payloadRaw, Variant: variant},
		}, opts.FilelistConflictResolution)
		if ierr != nil {
			return summary, ierr
		}
		for _, o := range out {
			if !o.Inserted {
				reason := strings.TrimSpace(o.Reason)
				if reason == "" {
					reason = "não indexado no filelist"
				}
				return summary, fmt.Errorf("%s: %s", o.RelPath, reason)
			}
		}
	}
	core.InvalidateCollection(env, part)
	filelist.InvalidateImageFileIndex(env, part)
	return summary, nil
}

// ImportImageFile aplica o DDS na imagem vista (a ref), sem comparar nome.
func (s *ImageService) ImportImageFile(part, ref, path string, opts dto.ImageImportOptions) (dto.ImageImportFileSummary, error) {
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
