package text

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/images"
	formatters "ffresources/internal/shared/artifact"
	"os"
	"sort"
	"strings"
)

// ListImportSources devolve as fontes realmente detectadas no modo/formato.
// É read-only: não cria diretórios.
func (s *TextService) ListImportSources(part, mode, format string, includeExports bool) ([]common.ImportSource, error) {
	env := s.env()
	part = common.NormalizePartID(part)
	p := parts.Get(part)
	mode = normalizeBulkMode(mode)
	format = normalizeBulkTextFormat(format)
	by := map[string]*common.ImportSource{}

	add := func(variant, root string, files int, formats []string, images int) {
		if files == 0 && images == 0 {
			return
		}
		src := by[variant]
		if src == nil {
			src = &common.ImportSource{
				Variant: variant,
				Root:    root,
				Count:   0,
				Targets: core.TargetVariantsForSource(env, part, variant),
				Legacy:  variant == core.SourceNeutral,
			}
			by[variant] = src
		}
		src.Count += files + images
		src.Images += images
		src.Formats = mergeStrings(src.Formats, formats...)
	}

	if mode != BulkModeBinary {
		for _, variant := range append([]string{core.SourceNeutral}, p.Siglas(env.Platform())...) {
			root := core.TranslatedTextRootVariant(env, part, variant)
			if root == "" {
				continue
			}
			files, formats, err := textSourceFiles(root, format)
			if err != nil {
				return nil, err
			}
			add(variant, root, files, formats, 0)
		}
		if includeExports {
			for _, root := range exportScanRoots(env) {
				files, formats, err := textSourceFiles(root, format)
				if err != nil {
					return nil, err
				}
				add(core.SourceNeutral, core.TranslatedTextRootVariant(env, part, core.SourceNeutral), files, formats, 0)
			}
		}

		// Imagens: cada variante tem a sua raiz translated/images e, com
		// IncludeExports, também exports/images (e a legada edits/images).
		// Uma fonte só de imagens precisa aparecer para o lote poder
		// selecioná-la.
		for _, variant := range append([]string{core.SourceNeutral}, p.Siglas(env.Platform())...) {
			root := core.TranslatedImagesRootVariant(env, part, variant)
			imageCount := 0
			if rels, ierr := images.WalkTranslatedDDS(root); ierr == nil {
				imageCount += len(rels)
			}
			if includeExports {
				for _, imgRoot := range []func() (string, error){
					func() (string, error) { return core.ImageExportRootVariant(env, part, variant) },
					func() (string, error) { return core.LegacyImageExportRootVariant(env, part, variant) },
				} {
					if exports, eerr := imgRoot(); eerr == nil {
						if rels, ierr := images.WalkTranslatedDDS(exports); ierr == nil {
							imageCount += len(rels)
						}
					}
				}
			}
			add(variant, root, 0, nil, imageCount)
		}
	}

	if mode == BulkModeBinary || mode == BulkModeDefault {
		for _, variant := range append([]string{core.SourceNeutral}, p.Siglas(env.Platform())...) {
			root, err := core.PartRootVariantPath(env, "mods", part, variant)
			if err != nil {
				return nil, err
			}
			binaries, err := scanBulkBinariesVariant(env, part, variant)
			if err != nil {
				return nil, err
			}
			if len(binaries) > 0 {
				add(variant, root, len(binaries), nil, 0)
			}
		}
	}

	out := make([]common.ImportSource, 0, len(by))
	order := map[string]int{core.SourceNeutral: 0}
	for i, sigla := range p.Siglas(env.Platform()) {
		order[sigla] = i + 1
	}
	for _, src := range by {
		out = append(out, *src)
	}
	sort.Slice(out, func(i, j int) bool {
		return order[out[i].Variant] < order[out[j].Variant]
	})
	return out, nil
}

func textSourceFiles(root, format string) (int, []string, error) {
	if root == "" {
		return 0, nil, nil
	}
	if st, err := os.Stat(root); err != nil || !st.IsDir() {
		if err != nil && !os.IsNotExist(err) {
			return 0, nil, err
		}
		return 0, nil, nil
	}
	formats, err := formatters.DetectTextFormats(root)
	if err != nil {
		return 0, nil, err
	}
	count := 0
	var present []string
	for _, f := range formats {
		if format != "" && !strings.EqualFold(f.Format, format) {
			continue
		}
		count += f.Files
		present = append(present, f.Format)
	}
	return count, present, nil
}

func mergeStrings(dst []string, values ...string) []string {
	seen := map[string]bool{}
	for _, v := range dst {
		seen[strings.ToLower(v)] = true
	}
	for _, v := range values {
		v = strings.ToLower(strings.TrimSpace(v))
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		dst = append(dst, v)
	}
	sort.Strings(dst)
	return dst
}
