package images

import (
	"bytes"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"

	imgbcore "ffresources/internal/families/white/codecs/imgb/core"
	"ffresources/internal/families/white/codecs/wpd"
	"ffresources/internal/families/white/imagery"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/shared/dto"
)

// GetImageEntry devolve a prévia PNG + metadados da imagem/ref.
func (ImageService) GetImageEntry(part, ref string) (dto.ImageEntry, error) {
	env := ImageService{}.env()
	part = common.NormalizePartID(part)
	r, err := core.DecodeImageRef(ref)
	if err != nil {
		return dto.ImageEntry{}, err
	}
	writable := EnsureImageWritable(r) == nil

	// Arquivo direto .dds/.png.
	if r.Entry == "" && !core.IsContainerExt(r.Path) {
		f, ferr := filelist.ResolveImageFile(env, part, r)
		if ferr != nil {
			return dto.ImageEntry{}, ferr
		}
		raw, rerr := f.Read()
		if rerr != nil {
			return dto.ImageEntry{}, rerr
		}
		if core.IsResidentFaceImage(r.Path) {
			dds, info, ferr := core.ResidentFaceDDS(raw)
			if ferr != nil {
				return dto.ImageEntry{}, ferr
			}
			png, perr := imagery.DDSToPNG(dds)
			if perr != nil {
				return dto.ImageEntry{}, perr
			}
			return dto.ImageEntry{
				Metadata:  imageSourceLabel(part, r),
				AssetPath: r.Path,
				Source:    "imgb",
				Format:    info.Format,
				Width:     info.Width,
				Height:    info.Height,
				PNGData:   core.ImageDataURL("image/png", png),
				Flipped:   false,
				Modded:    imageFileInMods(env, part, f.Rel, r.Variant),
				Writable:  writable,
			}, nil
		}
		ext := strings.ToLower(filepath.Ext(r.Path))
		switch ext {
		case ".dds":
			png, perr := imagery.DDSToPNG(raw)
			if perr != nil {
				return dto.ImageEntry{}, perr
			}
			info, _ := imagery.InfoDDS(raw)
			return dto.ImageEntry{
				Metadata:  imageSourceLabel(part, r),
				AssetPath: r.Path,
				Source:    "dds",
				Format:    info.Format,
				Width:     info.Width,
				Height:    info.Height,
				PNGData:   core.ImageDataURL("image/png", png),
				Flipped:   false,
				Modded:    imageFileInMods(env, part, f.Rel, r.Variant),
				Writable:  writable,
			}, nil
		case ".png":
			cfg, _, derr := image.DecodeConfig(bytes.NewReader(raw))
			if derr != nil {
				cfg.Width, cfg.Height = 0, 0
			}
			return dto.ImageEntry{
				Metadata:  imageSourceLabel(part, r),
				AssetPath: r.Path,
				Source:    "png",
				Format:    "PNG",
				Width:     uint32(cfg.Width),
				Height:    uint32(cfg.Height),
				PNGData:   core.ImageDataURL("image/png", raw),
				Flipped:   false,
				Modded:    imageFileInMods(env, part, f.Rel, r.Variant),
				Writable:  writable,
			}, nil
		}
		return dto.ImageEntry{}, fmt.Errorf("imagem: extensão não suportada (%s)", ext)
	}

	dds, info, derr := DecodeImageDDS(env, part, r, false)
	if derr != nil {
		return dto.ImageEntry{}, derr
	}
	png, perr := imagery.DDSToPNG(dds)
	if perr != nil {
		return dto.ImageEntry{}, perr
	}
	return dto.ImageEntry{
		Metadata:       imageSourceLabel(part, r),
		AssetPath:      r.Path,
		Source:         "imgb",
		Format:         info.Format,
		Width:          info.Width,
		Height:         info.Height,
		MipmapCount:    info.MipmapCount,
		MaxMipmapLevel: info.MipmapCount,
		PNGData:        core.ImageDataURL("image/png", png),
		Flipped:        false,
		Modded:         imageRecordInMods(env, part, r),
		Duplicates:     nil,
		Writable:       writable,
	}, nil
}

// ImageExists responde se a ref ainda resolve.
func (ImageService) ImageExists(part, ref string) (bool, error) {
	env := ImageService{}.env()
	r, err := core.DecodeImageRef(ref)
	if err != nil {
		return false, nil
	}
	if r.Entry == "" && !core.IsContainerExt(r.Path) {
		f, ferr := filelist.ResolveImageFile(env, common.NormalizePartID(part), r)
		return ferr == nil && f.Exists(), nil
	}
	if _, _, err := ImageSection(env, common.NormalizePartID(part), r); err != nil {
		return false, nil
	}
	return true, nil
}

// ImageDiagnostics devolve formato/dimensões sem decodificar a imagem.
func (ImageService) ImageDiagnostics(part, ref string) (imgbcore.ImageInfo, error) {
	env := ImageService{}.env()
	r, err := core.DecodeImageRef(ref)
	if err != nil {
		return imgbcore.ImageInfo{}, err
	}
	return Diagnostics(env, common.NormalizePartID(part), r)
}

// ImageExportPath devolve o caminho padrão de exportação em
// mods/exports/images: <part>/<container-rel>/<registro>.<fmt> para imagens
// de container (o mesmo caminho que o import de translated/images espera)
// e o layout antigo com o nome original para arquivos diretos. O rel é
// preservado sem marca de plataforma — o DDS é portátil entre plataformas.
func (ImageService) ImageExportPath(part, ref, format string) (string, error) {
	env := ImageService{}.env()
	r, err := core.DecodeImageRef(ref)
	if err != nil {
		return "", err
	}
	part = common.NormalizePartID(part)
	format = strings.ToLower(strings.TrimSpace(format))
	if format != "dds" && format != "png" {
		return "", fmt.Errorf("formato %q inválido (esperado dds ou png)", format)
	}
	root, err := env.ExportsRoot()
	if err != nil {
		return "", err
	}
	rel, err := imageExportRelative(env, part, r)
	if err != nil {
		return "", err
	}
	variant := core.ImageVariantOfRef(env, part, r)
	if variant != "" {
		return filepath.Join(root, "images", part+parts.Get(part).VariantSuffix(variant, env.Platform()), rel+"."+format), nil
	}
	// Sem variante (imagem legada): a base, nunca a pasta neutra <part>.
	return filepath.Join(root, "images", rel+"."+format), nil
}

// DeletePlanFor monta a lista de arquivos que o delete apagaria.
func (ImageService) ImageDeletePlans(part string, refs []string) ([]common.ImageDeletePlan, error) {
	env := ImageService{}.env()
	part = common.NormalizePartID(part)
	plans := make([]common.ImageDeletePlan, 0, len(refs))
	for _, ref := range refs {
		r, err := core.DecodeImageRef(ref)
		if err != nil {
			return nil, err
		}
		if r.Source == "filelist" {
			return nil, fmt.Errorf("delete de imagem disponível apenas na árvore de data/")
		}
		plan := common.ImageDeletePlan{ID: ref, Label: r.Path}
		var tableRel, pairRel string
		if r.Entry == "" && !core.IsContainerExt(r.Path) {
			tableRel = r.Path
		} else {
			table, terr := filelist.ResolveImageFile(env, part, r)
			if terr != nil {
				return nil, terr
			}
			tableRel = table.Rel
			pairRel = r.Payload
			if pairRel == "" {
				pairRel = core.ImagePairPath(tableRel)
			}
			// Conta registros para o aviso.
			if raw, rerr := table.Read(); rerr == nil {
				switch core.ContainerKind(r.Path, raw) {
				case "wpd":
					if wf, werr := wpd.Read(raw); werr == nil {
						plan.RecordCount = len(wf.Header.Records)
					}
				case "trb":
					if h, _, terr := imgbcore.ParseTRB(raw); terr == nil {
						plan.RecordCount = len(h.Entries)
					}
				}
			}
		}
		add := func(rel, kind string) {
			if rel == "" {
				return
			}
			if dataRoot := env.PlatformPartRoot(env.Platform().String(), "data", part); dataRoot != "" {
				disk := filepath.Join(dataRoot, filepath.FromSlash(rel))
				if st, serr := os.Stat(disk); serr == nil && !st.IsDir() {
					plan.Files = append(plan.Files, common.ImageDeleteFile{
						Path:  disk,
						Scope: "data",
						Kind:  kind,
						Size:  st.Size(),
					})
				}
			}
			// mods/: cada variante + o neutro legado, SEM criar nenhuma delas.
			for _, v := range append(append([]string{}, parts.Get(part).Siglas(env.Platform())...), core.SourceNeutral) {
				root, rerr := core.PartRootVariantPath(env, "mods", part, v)
				if rerr != nil {
					continue
				}
				disk := filepath.Join(root, filepath.FromSlash(rel))
				if st, serr := os.Stat(disk); serr == nil && !st.IsDir() {
					plan.Files = append(plan.Files, common.ImageDeleteFile{
						Path:  disk,
						Scope: "mods",
						Kind:  kind,
						Size:  st.Size(),
					})
				}
			}
		}
		add(tableRel, "container")
		add(pairRel, "payload")
		if plan.RecordCount > 1 {
			plan.Warning = fmt.Sprintf("o container tem %d registros; apagar esta imagem apaga todos", plan.RecordCount)
		}
		plans = append(plans, plan)
	}
	return plans, nil
}

// ListImageContainer lista os filhos de uma tabela WPD/TRB. Imagens ganham
// ImageRef; os demais registros viram arquivos comuns.
func (ImageService) ListImageContainer(part, ref string) ([]common.ImageNode, error) {
	env := ImageService{}.env()
	r, err := core.DecodeImageRef(ref)
	if err != nil {
		return nil, err
	}
	if r.Entry != "" {
		return nil, fmt.Errorf("imagem: nó não é um container")
	}
	f, err := filelist.ResolveImageFile(env, common.NormalizePartID(part), r)
	if err != nil {
		return nil, err
	}
	raw, err := f.Read()
	if err != nil {
		return nil, err
	}
	return core.ListContainerNodes(part, r, raw)
}

// ListImageContainers lista os filhos de VÁRIOS containers numa chamada só —
// é o que o checkbox de grupo usa para marcar uma pasta de imagens sem pagar
// um IPC por WPD/TRB. Sequencial de propósito: o custo é leitura + parse
// local e a ordem das respostas acompanha a dos refs pedidos.
func (ImageService) ListImageContainers(part string, refs []string) []ImageContainerListing {
	out := make([]ImageContainerListing, 0, len(refs))
	for _, ref := range refs {
		nodes, err := (ImageService{}).ListImageContainer(part, ref)
		listing := ImageContainerListing{Ref: ref, Nodes: []common.ImageNode{}}
		if err != nil {
			listing.Error = err.Error()
			out = append(out, listing)
			continue
		}
		if nodes != nil {
			listing.Nodes = nodes
		}
		out = append(out, listing)
	}
	return out
}

// PreviewImportImages varre <mods>/translated/images/<part> e devolve o
// resumo do import: uma entrada por .dds, com erro de validação (container
// fora do filelist, registro inexistente, incompatibilidade) já embutido.
func (s *ImageService) PreviewImportImages(part string) (dto.ImageImportPreview, error) {
	return s.PreviewImportImagesVariant(part, "")
}

// PreviewImportImagesVariant varre a raiz de imagens de UMA variante de áudio
// ("" = neutro). O lote por variante usa esta entrada.
func (s *ImageService) PreviewImportImagesVariant(part, variant string) (dto.ImageImportPreview, error) {
	env := s.env()
	part = common.NormalizePartID(part)
	v, verr := core.NormalizeImageVariant(env, part, variant)
	if verr != nil {
		return dto.ImageImportPreview{}, verr
	}
	root := core.TranslatedImagesRootVariant(env, part, v)
	preview := dto.ImageImportPreview{
		Root:    root,
		Variant: v,
		Entries: []dto.ImageImportPreviewEntry{},
		Errors:  []string{},
	}
	files, err := WalkTranslatedDDS(root)
	if err != nil {
		return preview, err
	}
	preview.Max = len(files)
	for _, rel := range files {
		entry := buildImportPreviewEntry(env, part, root, rel, v)
		if entry.Conflict != nil && entry.Conflict.Changed {
			if preview.Conflict == nil {
				preview.Conflict = &dto.FilelistConflict{}
			}
			filelist.MergeFilelistConflict(preview.Conflict, *entry.Conflict)
		}
		if entry.ValidationError != "" {
			preview.Errors = append(preview.Errors,
				fmt.Sprintf("%s: %s", entry.DisplayPath, entry.ValidationError))
		} else if entry.Differs {
			preview.NewCount++
		} else {
			preview.IdenticalCount++
		}
		preview.Entries = append(preview.Entries, entry)
	}
	return preview, nil
}

func (s *ImageService) PreviewImportImageFile(part, ref, path string, opts dto.ImageImportOptions) (dto.ImageImportFileSummary, error) {
	v, err := s.ValidateImage(part, dto.ValidationSourceFilelist, dto.ImageValidateItem{
		Ref: ref, Path: path,
	})
	if err != nil {
		return dto.ImageImportFileSummary{}, err
	}
	out := dto.ImageImportFileSummary{
		Path: path, Ref: ref, SavesBinary: opts.WriteMods,
		FormatExpected: v.FormatExpected, FormatActual: v.FormatActual, FormatOK: v.FormatOK,
		WidthExpected: v.WidthExpected, HeightExpected: v.HeightExpected,
		WidthActual: v.WidthActual, HeightActual: v.HeightActual, DimsOK: v.DimsOK,
		MipsExpected: v.MipsExpected, MipsActual: v.MipsActual, MipsOK: v.MipsOK,
		Compatible: v.Compatible,
		Errors:     v.Errors,
		Warnings:   v.Warnings,
	}
	return out, nil
}

// PreviewImportImageNodeBinary é o import do CONTEXTO DA ÁRVORE de um nó de
// imagem: aceita DDS (nome não importa) ou o PAR de binário pronto (tabela +
// payload .imgb). O binário é sempre o par completo e o NOME do par apontado
// define as entradas alvo dentro da pasta do nó (mesmo nome, extensão
// trocada): o usuário aponta uma metade, a irmã é resolvida ao lado dela e o
// alvo é o par homônimo no índice do nó. Falta qualquer metade ou entrada =>
// erro nomeando o caminho esperado. O view da imagem continua usando
// PreviewImportImageFile.
func (s *ImageService) PreviewImportImageNodeBinary(part, ref, path string, opts dto.ImageImportOptions) (dto.ImageImportFileSummary, error) {
	env := s.env()
	opts = normalizeImageImportOptions(opts)
	refDecoded, err := core.DecodeImageRef(ref)
	if err != nil {
		return dto.ImageImportFileSummary{}, err
	}
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".dds":
		return s.PreviewImportImageFile(part, ref, path, opts)
	}

	out := dto.ImageImportFileSummary{
		Path: path, Ref: ref, Binary: true, SavesBinary: opts.WriteMods,
		Errors: []string{}, Warnings: []string{}, Compatible: true,
	}
	fail := func(msg string) (dto.ImageImportFileSummary, error) {
		out.Compatible = false
		out.Errors = append(out.Errors, msg)
		return out, nil
	}

	// O par completo no disco (mesmo nome, extensão trocada) e as entradas
	// alvo pelo nome do par na pasta do nó.
	tablePath, payloadPath, tableRel, payloadRel, perr := importPairForNode(env, part, refDecoded, path)
	if perr != nil {
		return fail(perr.Error())
	}
	if refDecoded.Source == "filelist" && strings.TrimSpace(refDecoded.Root) != "" {
		if !filelistIndexHasRel(env, part, refDecoded, tableRel) {
			return fail(fmt.Sprintf("%s: entrada do par não existe no filelist desta pasta (o nome do arquivo apontado define o alvo)", tableRel))
		}
		if !filelistIndexHasRel(env, part, refDecoded, payloadRel) {
			return fail(fmt.Sprintf("%s: entrada do payload não existe no filelist desta pasta (o nome do arquivo apontado define o alvo)", payloadRel))
		}
	}
	tableCandidate, terr := os.ReadFile(tablePath)
	if terr != nil {
		return fail(terr.Error())
	}
	payloadCandidate, perr2 := os.ReadFile(payloadPath)
	if perr2 != nil {
		return fail(perr2.Error())
	}

	// O alvo é o par homônimo na pasta do nó (o nó pode ser um placeholder
	// vazio da árvore: quem manda é o nome do par apontado).
	targetRef := refDecoded
	targetRef.Path = tableRel
	targetRef.Payload = payloadRel
	targetRef.Entry = ""
	targetRef.Disk = ""
	tableFile, terr := filelist.ResolveImageFile(env, part, targetRef)
	if terr != nil {
		return fail(fmt.Sprintf("%s: %v", tableRel, terr))
	}
	targetRaw, terr := tableFile.Read()
	if terr != nil {
		return fail(fmt.Sprintf("%s: %v", tableRel, terr))
	}

	// 1) registros do container (nome + GTEX) contra o alvo.
	report, verr := core.ValidateImageContainer(part, tableRel, targetRaw, tableCandidate)
	if verr != nil {
		return fail(verr.Error())
	}
	out.Warnings, out.Errors = core.ImageSetIssues(report)
	out.Compatible = len(out.Errors) == 0

	// 2) tamanho do payload .imgb contra o do alvo (fallback: a tabela de
	// mips do container).
	var targetPayload []byte
	if pf, pferr := filelist.ResolveImagePayload(env, part, targetRef, tableRel); pferr == nil {
		targetPayload, _ = pf.Read()
	}
	preport, pverr := core.ValidateImagePayload(part, tableRel, targetRaw, targetPayload, payloadCandidate)
	if pverr != nil {
		return fail(pverr.Error())
	}
	if !preport.Compatible {
		return fail(fmt.Sprintf(
			"payload incompatível (esperado %d bytes, importado %d)", preport.Expected, preport.Actual))
	}
	return out, nil
}
