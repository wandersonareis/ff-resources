package service

import (
	"ffresources/internal/families/white/profile/common"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
	formatters "ffresources/internal/shared/artifact"
)

// ListImportSources devolve as fontes realmente detectadas no modo/formato.
// É read-only: não cria diretórios.
func (s *Service) ListImportSources(part, mode, format string, includeEdits bool) ([]common.ImportSource, error) {
	part = config.NormalizePart(part)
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
				Targets: TargetVariantsForSource(part, variant),
			}
			by[variant] = src
		}
		src.Count += files + images
		src.Images += images
		src.Formats = mergeStrings(src.Formats, formats...)
	}

	if mode != BulkModeBinary {
		for _, variant := range append([]string{sourceNeutral}, p.Siglas()...) {
			root := TranslatedTextRootVariant(part, variant)
			if root == "" {
				continue
			}
			files, formats, err := textSourceFiles(root, format)
			if err != nil {
				return nil, err
			}
			add(variant, root, files, formats, 0)
		}
		if includeEdits {
			if mods, err := config.DataRoot("mods"); err == nil {
				root := filepath.Join(mods, "edits")
				files, formats, err := textSourceFiles(root, format)
				if err != nil {
					return nil, err
				}
				add(sourceNeutral, TranslatedTextRootVariant(part, sourceNeutral), files, formats, 0)
			}
		}

		// Imagens: cada variante tem a sua raiz translated/images e, com
		// IncludeEdits, também edits/images. Uma fonte só de imagens precisa
		// aparecer para o lote poder selecioná-la.
		for _, variant := range append([]string{sourceNeutral}, p.Siglas()...) {
			root := TranslatedImagesRootVariant(part, variant)
			images := 0
			if rels, ierr := walkTranslatedDDS(root); ierr == nil {
				images += len(rels)
			}
			if includeEdits {
				if edits, eerr := ImageExportRootVariant(part, variant); eerr == nil {
					if rels, ierr := walkTranslatedDDS(edits); ierr == nil {
						images += len(rels)
					}
				}
			}
			add(variant, root, 0, nil, images)
		}
	}

	if mode == BulkModeBinary || mode == BulkModeDefault {
		for _, variant := range append([]string{sourceNeutral}, p.Siglas()...) {
			root, err := partRootVariantPath("mods", part, variant)
			if err != nil {
				return nil, err
			}
			binaries, err := scanBulkBinariesVariant(part, variant)
			if err != nil {
				return nil, err
			}
			if len(binaries) > 0 {
				add(variant, root, len(binaries), nil, 0)
			}
		}
	}

	out := make([]common.ImportSource, 0, len(by))
	order := map[string]int{sourceNeutral: 0}
	for i, sigla := range p.Siglas() {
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

// SourceVariantForPath infere a fonte pelo diretório pai. Nunca usa o sufixo
// do nome do arquivo (que é idioma do texto, não áudio).
func SourceVariantForPath(part, path string) string {
	part = config.NormalizePart(part)
	p := parts.Get(part)
	variants := append([]string{sourceNeutral}, p.Siglas()...)
	for _, variant := range variants {
		root := TranslatedTextRootVariant(part, variant)
		if root != "" && isUnderRoot(root, path) {
			return variant
		}
		modsRoot, err := partRootVariantPath("mods", part, variant)
		if err == nil && isUnderRoot(modsRoot, path) {
			return variant
		}
	}
	return sourceNeutral
}

func isUnderRoot(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	rel = filepath.ToSlash(rel)
	return rel != ".." && !strings.HasPrefix(rel, "../")
}
