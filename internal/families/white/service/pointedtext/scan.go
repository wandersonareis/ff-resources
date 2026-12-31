package pointedtext

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/families/white/codecs/wpd"
	"ffresources/internal/shared/dto"
)

const maxScanList = 500

// scanBinary é um binário compatível encontrado na varredura da pasta (sem
// decodificar o .ztr; só a metadata de caminho/registros WPD).
type scanBinary struct {
	path     string
	name     string
	format   string
	size     int64
	part     string
	variant  string
	platform string
	locale   string
	unit     string
	records  []binaryRecord
}

func (sb *scanBinary) info() *binaryInfo {
	return &binaryInfo{
		Path:     sb.path,
		Name:     sb.name,
		Size:     sb.size,
		Format:   sb.format,
		Part:     sb.part,
		Variant:  sb.variant,
		Platform: sb.platform,
		Locale:   sb.locale,
		Unit:     sb.unit,
		Records:  sb.records,
	}
}

type artifactEntry struct {
	path string
	info *artifactInfo
	err  error
}

type artifactStore struct {
	byPath map[string]*artifactEntry
	order  []string
}

func newArtifactStore() *artifactStore {
	return &artifactStore{byPath: map[string]*artifactEntry{}}
}

func (s *artifactStore) get(path string) *artifactEntry {
	if e, ok := s.byPath[path]; ok {
		return e
	}
	info, err := readArtifact(path)
	e := &artifactEntry{path: path, info: info, err: err}
	s.byPath[path] = e
	s.order = append(s.order, path)
	return e
}

func (s *artifactStore) sortOrder() {
	sort.SliceStable(s.order, func(i, j int) bool {
		return strings.ToLower(s.order[i]) < strings.ToLower(s.order[j])
	})
}

type scanCandidate struct {
	art   *artifactInfo
	match matchResult
	local bool
}

type scanResult struct {
	dto      dto.PointedTextImportScan
	binaries []*scanBinary
	chosen   map[string]*scanCandidate
	store    *artifactStore
}

func skipScanDir(name string) bool {
	if strings.HasPrefix(name, ".") {
		return true
	}
	return strings.EqualFold(name, "imported")
}

// ScanFolder varre a pasta dos binários (recursivo) e procura textos
// compatíveis ao lado de cada binário; com textDirectory, varre também a pasta
// de textos e casa pelo conteúdo (gtk1/metadata). Sem texto local e sem
// textDirectory, marca NeedsTextFolder.
func ScanFolder(directory, textDirectory string) (dto.PointedTextImportScan, error) {
	res, err := scanInternal(directory, textDirectory)
	if err != nil {
		return dto.PointedTextImportScan{
			Directory: directory,
			TextDirectory: textDirectory,
			Binaries:  []dto.PointedTextImportBinary{},
			Texts:     []dto.PointedTextImportText{},
			Warnings:  []string{},
			Errors:    []string{err.Error()},
		}, err
	}
	return res.dto, nil
}

func scanInternal(directory, textDirectory string) (*scanResult, error) {
	dir := strings.TrimSpace(directory)
	if dir == "" {
		return nil, fmt.Errorf("pasta de binários não informada")
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("caminho inválido: %w", err)
	}
	st, err := os.Stat(absDir)
	if err != nil || !st.IsDir() {
		return nil, fmt.Errorf("%s não é uma pasta", directory)
	}
	textDir := ""
	if strings.TrimSpace(textDirectory) != "" {
		absText, terr := filepath.Abs(strings.TrimSpace(textDirectory))
		if terr != nil {
			return nil, fmt.Errorf("pasta de textos inválida: %w", terr)
		}
		tst, serr := os.Stat(absText)
		if serr != nil || !tst.IsDir() {
			return nil, fmt.Errorf("%s não é uma pasta de textos", textDirectory)
		}
		td, derr := filepath.EvalSymlinks(absText)
		if derr == nil {
			absText = td
		}
		textDir = absText
	}

	binaries, err := walkScanBinaries(absDir)
	if err != nil {
		return nil, err
	}
	store := newArtifactStore()
	dirEntries := map[string][]os.DirEntry{}

	candidatesByBin := map[string][]*scanCandidate{}
	localCandidatePaths := map[string]bool{}

	chosen := map[string]*scanCandidate{}
	pairedSet := map[string]bool{}
	matchedTextCount := 0 // pares binário↔unidade de texto (1 por texto casado)
	type artStats struct {
		binaries map[string]bool
		units    map[string]bool
		rows     int
		gtk      []dto.PointedTextGtkInfo
		seen     map[string]int
	}
	stats := map[string]*artStats{}
	statsFor := func(p string) *artStats {
		s := stats[p]
		if s == nil {
			s = &artStats{binaries: map[string]bool{}, units: map[string]bool{}, seen: map[string]int{}}
			stats[p] = s
		}
		return s
	}

	addCandidate := func(sb *scanBinary, art *artifactInfo, m matchResult, local bool) {
		if !m.Compatible {
			return
		}
		c := &scanCandidate{art: art, match: m, local: local}
		candidatesByBin[sb.path] = append(candidatesByBin[sb.path], c)
		if local {
			localCandidatePaths[art.Path] = true
		}
		matchedTextCount += len(m.UnitKeys)
		st := statsFor(art.Path)
		st.binaries[sb.path] = true
		for _, uk := range m.UnitKeys {
			st.units[uk] = true
		}
		st.rows += m.Rows
		st.gtk = mergeGtkInfo(st.gtk, st.seen, m.Gtk...)
	}

	// 1) textos ao lado do binário (mesma pasta, mesmo nome-base).
	for _, sb := range binaries {
		bd := filepath.Dir(sb.path)
		entries, ok := dirEntries[bd]
		if !ok {
			entries, _ = os.ReadDir(bd)
			dirEntries[bd] = entries
		}
		stem := strings.TrimSuffix(sb.name, filepath.Ext(sb.name))
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			name := e.Name()
			if !isTextArtifactExt(name) {
				continue
			}
			if !strings.EqualFold(strings.TrimSuffix(name, filepath.Ext(name)), stem) {
				continue
			}
			entry := store.get(filepath.Join(bd, name))
			if entry.err != nil || entry.info == nil {
				continue
			}
			m := matchBinaryArtifact(sb.info(), entry.info)
			addCandidate(sb, entry.info, m, true)
		}
	}

	// 2) pasta de textos (fallback/override): índice unidade → (artefato, unidade).
	if textDir != "" {
		paths, werr := walkTextArtifacts(textDir)
		if werr != nil {
			return nil, werr
		}
		index := map[string][]indexedUnit{}
		for _, p := range paths {
			entry := store.get(p)
			if entry.err != nil || entry.info == nil {
				continue
			}
			for _, u := range entry.info.Units {
				k := unitKey(u.Unit)
				index[k] = append(index[k], indexedUnit{art: entry.info, unit: u})
			}
		}
		for _, sb := range binaries {
			perArt := map[string][]artifactUnit{}
			for _, rec := range sb.records {
				for _, iu := range index[unitKey(rec.Unit)] {
					perArt[iu.art.Path] = append(perArt[iu.art.Path], iu.unit)
				}
			}
			for _, artPath := range sortedMapKeys(perArt) {
				entry := store.byPath[artPath]
				if entry == nil || entry.err != nil || entry.info == nil {
					continue
				}
				units := perArt[artPath]
				m := matchUnits(sb.info(), entry.info, units)
				addCandidate(sb, entry.info, m, false)
			}
		}
	}

	// 3) escolha determinística por binário: local > mtime mais novo > caminho.
	for _, sb := range binaries {
		cs := candidatesByBin[sb.path]
		var best *scanCandidate
		for _, c := range cs {
			if best == nil || candidateBetter(c, best) {
				best = c
			}
		}
		if best != nil {
			chosen[sb.path] = best
			pairedSet[sb.path] = true
		}
	}

	store.sortOrder()

	scan := dto.PointedTextImportScan{
		Directory:      absDir,
		TextDirectory:  textDir,
		Binaries:       []dto.PointedTextImportBinary{},
		Texts:          []dto.PointedTextImportText{},
		Warnings:       []string{},
		Errors:         []string{},
	}
	seenGtk := map[string]int{}
	for i, sb := range binaries {
		bdto := dto.PointedTextImportBinary{
			Path:     sb.path,
			Name:     sb.name,
			Size:     sb.size,
			Format:   sb.format,
			Version:  sb.part,
			Platform: sb.platform,
			Part:     sb.part,
			Variant:  sb.variant,
			Locale:   sb.locale,
			Unit:     sb.unit,
			Valid:    true,
		}
		if c := chosen[sb.path]; c != nil {
			bdto.TextPath = c.art.Path
			bdto.TextName = c.art.Name
			bdto.TextFormat = c.art.Format
			bdto.FormatVersion = c.art.FormatVersion
			bdto.MatchedRows = c.match.Rows
			bdto.Gtk = c.match.Gtk
			scan.Gtk = mergeGtkInfo(scan.Gtk, seenGtk, c.match.Gtk...)
		}
		if i < maxScanList {
			scan.Binaries = append(scan.Binaries, bdto)
		} else {
			scan.BinariesTruncated = true
		}
	}

	invalidTexts := 0
	invalidSamples := []string{}
	for _, p := range store.order {
		entry := store.byPath[p]
		if entry.err != nil {
			invalidTexts++
			if len(invalidSamples) < 3 {
				invalidSamples = append(invalidSamples, filepath.Base(p))
			}
			if len(scan.Texts) < maxScanList {
				scan.Texts = append(scan.Texts, dto.PointedTextImportText{
					Path:       p,
					Name:       filepath.Base(p),
					Format:     artifactFormat(p),
					Compatible: false,
					Error:      entry.err.Error(),
				})
			} else {
				scan.TextsTruncated = true
			}
			continue
		}
		if entry.info == nil {
			continue
		}
		st := stats[entry.info.Path]
		matchedBins, matchedUnits, matchedRows := 0, 0, 0
		var gtk []dto.PointedTextGtkInfo
		if st != nil {
			matchedBins = len(st.binaries)
			matchedUnits = len(st.units)
			matchedRows = st.rows
			gtk = st.gtk
		}
		reason := ""
		if matchedUnits == 0 {
			reason = "nenhuma unidade casou com os binários encontrados"
		}
		tdto := artifactInfoToDTO(entry.info, matchedBins, matchedUnits, matchedRows, gtk, matchedUnits > 0, reason)
		if len(scan.Texts) < maxScanList {
			scan.Texts = append(scan.Texts, tdto)
		} else {
			scan.TextsTruncated = true
		}
	}

	scan.CompatibleBinaries = len(binaries)
	scan.CompatibleTexts = matchedTextCount
	scan.PairedBinaries = len(pairedSet)
	scan.TextFoundLocally = len(localCandidatePaths) > 0
	scan.NeedsTextFolder = textDir == "" && !scan.TextFoundLocally && len(binaries) > 0
	scan.Versions, scan.Platforms = gtkVersionsPlatforms(scan.Gtk)

	if len(binaries) == 0 {
		scan.Warnings = append(scan.Warnings, fmt.Sprintf("Nenhum binário compatível encontrado em %s.", directory))
	} else if scan.NeedsTextFolder {
		scan.Warnings = append(scan.Warnings, "Nenhum texto compatível ao lado dos binários — aponte a pasta que contém os textos.")
	}
	if invalidTexts > 0 {
		scan.Warnings = append(scan.Warnings, fmt.Sprintf(
			"%d arquivo(s) de texto ignorado(s) por formato inválido: %s%s",
			invalidTexts, strings.Join(invalidSamples, ", "), sampleSuffix(invalidTexts, len(invalidSamples))))
	}
	multi := 0
	for _, sb := range binaries {
		if len(candidatesByBin[sb.path]) > 1 {
			multi++
		}
	}
	if multi > 0 {
		scan.Warnings = append(scan.Warnings, fmt.Sprintf(
			"%d binário(s) têm mais de um texto compatível (usado o local/mais recente).", multi))
	}
	if scan.PairedBinaries < len(binaries) && !scan.NeedsTextFolder {
		missing := len(binaries) - scan.PairedBinaries
		scan.Warnings = append(scan.Warnings, fmt.Sprintf("%d binário(s) sem texto compatível.", missing))
	}

	res := &scanResult{
		dto:      scan,
		binaries: binaries,
		chosen:   chosen,
		store:    store,
	}
	return res, nil
}

type indexedUnit struct {
	art  *artifactInfo
	unit artifactUnit
}

func candidateBetter(a, b *scanCandidate) bool {
	if a.local != b.local {
		return a.local
	}
	if !a.art.ModTime.Equal(b.art.ModTime) {
		return a.art.ModTime.After(b.art.ModTime)
	}
	la, lb := strings.ToLower(a.art.Path), strings.ToLower(b.art.Path)
	if la != lb {
		return la < lb
	}
	ka, kb := "", ""
	if len(a.match.UnitKeys) > 0 {
		ka = strings.ToLower(a.match.UnitKeys[0])
	}
	if len(b.match.UnitKeys) > 0 {
		kb = strings.ToLower(b.match.UnitKeys[0])
	}
	return ka < kb
}

func sortedMapKeys(m map[string][]artifactUnit) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func sampleSuffix(total, shown int) string {
	if total <= shown {
		return ""
	}
	return fmt.Sprintf(" (+%d)", total-shown)
}

func walkScanBinaries(root string) ([]*scanBinary, error) {
	out := []*scanBinary{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if path == root {
				return walkErr
			}
			return nil
		}
		if d.IsDir() {
			if path != root && skipScanDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") || !isTextBinaryExt(path) {
			return nil
		}
		abs, aerr := filepath.Abs(path)
		if aerr != nil {
			abs = path
		}
		part, variant, platform, unit, locale := parseBinaryPath(abs)
		ext := strings.ToLower(filepath.Ext(abs))
		sb := &scanBinary{
			path:     abs,
			name:     filepath.Base(abs),
			format:   strings.TrimPrefix(ext, "."),
			part:     part,
			variant:  variant,
			platform: platform,
			locale:   locale,
			unit:     unit,
			records:  []binaryRecord{{Unit: unit, Lang: locale}},
		}
		if st, serr := d.Info(); serr == nil {
			sb.size = st.Size()
		}
		if ext == ".wpd" || ext == ".bin" {
			if raw, rerr := os.ReadFile(abs); rerr == nil {
				if wf, werr := wpd.Read(raw); werr == nil {
					recs := make([]binaryRecord, 0, len(wf.Header.Records))
					for _, rec := range wf.Header.Records {
						if !strings.EqualFold(strings.TrimSpace(rec.Extension), "ztr") {
							continue
						}
						if int(rec.Offset)+int(rec.Size) > len(wf.RawData) {
							continue
						}
						blob := wf.RawData[rec.Offset : rec.Offset+rec.Size]
						rbase, rlang := coreParseUnitFileName(rec.Name + "." + rec.Extension)
						if rlang == "" {
							rlang = locale
						}
						if verr := validateZtr(part, rlang, blob); verr != nil {
							continue
						}
						recs = append(recs, binaryRecord{Unit: cleanUnit(rbase), Lang: rlang})
					}
					if len(recs) > 0 {
						sb.format = "wpd"
						sb.records = recs
						if len(recs) == 1 {
							sb.unit = recs[0].Unit
							sb.locale = recs[0].Lang
						}
					}
				}
			}
		}
		out = append(out, sb)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.SliceStable(out, func(i, j int) bool {
		return strings.ToLower(out[i].path) < strings.ToLower(out[j].path)
	})
	return out, nil
}

func walkTextArtifacts(root string) ([]string, error) {
	out := []string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if path == root {
				return walkErr
			}
			return nil
		}
		if d.IsDir() {
			if path != root && skipScanDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") || !isTextArtifactExt(path) {
			return nil
		}
		abs, aerr := filepath.Abs(path)
		if aerr != nil {
			abs = path
		}
		out = append(out, abs)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.SliceStable(out, func(i, j int) bool {
		return strings.ToLower(out[i]) < strings.ToLower(out[j])
	})
	return out, nil
}
