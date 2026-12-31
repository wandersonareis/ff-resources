package appcore

// Import de TEXTO APONTADO do appmenu (/w/#text-import) para o FFX: um
// binário avulso + o texto compatível (json/strings/csv/xlsx/po), gravando em
// imported/ ao lado do binário. O pareamento é por basename/kind/versão,
// filtrando linhas gtk1 por plataforma/versão; artefatos multi-escopo são
// aceitos (múltiplas versões/plataformas são só informação).

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"ffresources/internal/families/ffx/builders"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/service"
	formatters "ffresources/internal/shared/artifact"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/textkey"
)

var ffxTextBinaryExts = map[string]bool{
	".bin":  true,
	".dcp":  true,
	".sps2": true,
	".msb":  true,
}

var ffxTextKinds = map[string]bool{
	services.KindEvents:     true,
	services.KindObjects:    true,
	services.KindMacro:      true,
	services.KindLockit:     true,
	services.KindHelp:       true,
	services.KindBattleText: true,
	services.KindCloud:      true,
	services.KindTutorial:   true,
	services.KindMenuMain:   true,
}

func isFFXTextKind(kind string) bool { return ffxTextKinds[kind] }

func isFFXArtifactExt(path string) bool {
	switch strings.ToLower(strings.TrimPrefix(filepath.Ext(path), ".")) {
	case "json", "strings", "csv", "xlsx", "po":
		return true
	default:
		return false
	}
}

func ffxArtifactFormat(path string) string {
	return strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
}

func ffxNormalizePlatform(p string) string {
	p = strings.ToLower(strings.TrimSpace(p))
	switch p {
	case "win32", "pc", "windows":
		return "steam"
	default:
		return p
	}
}

func ffxPlatformFromPath(path string) string {
	for _, seg := range strings.Split(filepath.ToSlash(path), "/") {
		switch strings.ToLower(strings.TrimSpace(seg)) {
		case "steam", "win32", "pc", "windows":
			return "steam"
		case "ps3":
			return "ps3"
		case "ps4":
			return "ps4"
		case "nsw":
			return "nsw"
		}
	}
	return ""
}

func skipFFXScanDir(name string) bool {
	return strings.HasPrefix(name, ".") || strings.EqualFold(name, "imported")
}

// ---- binário apontado -----------------------------------------------------

type ffxBinaryInfo struct {
	Path      string
	Name      string
	Size      int64
	Kind      string
	Format    string
	Version   common.GameVersion
	VersionOK bool
	Platform  string
	Locale    string
	Det       Detection
}

func detectFFXBinary(path string) (*ffxBinaryInfo, error) {
	clean := strings.TrimSpace(path)
	if clean == "" {
		return nil, fmt.Errorf("binário não informado")
	}
	abs, err := filepath.Abs(clean)
	if err != nil {
		return nil, fmt.Errorf("caminho inválido: %w", err)
	}
	st, err := os.Stat(abs)
	if err != nil {
		return nil, fmt.Errorf("binário não encontrado: %w", err)
	}
	if st.IsDir() {
		return nil, fmt.Errorf("%s é uma pasta, não um binário", clean)
	}
	ext := strings.ToLower(filepath.Ext(abs))
	if !ffxTextBinaryExts[ext] {
		return nil, fmt.Errorf("extensão %s não é de binário de texto do FFX (use .bin, .dcp, .sps2 ou .msb)", ext)
	}
	det, err := DetectFile(abs)
	if err != nil {
		return nil, err
	}
	if !isFFXTextKind(det.Kind) {
		return nil, Incompatible(abs, "binário de texto", det.Kind, "binário não é de texto")
	}
	return &ffxBinaryInfo{
		Path:      abs,
		Name:      filepath.Base(abs),
		Size:      st.Size(),
		Kind:      det.Kind,
		Format:    det.Kind,
		Version:   det.Version,
		VersionOK: det.VersionKnown,
		Platform:  ffxPlatformFromPath(abs),
		Locale:    detectFileLanguage(abs),
		Det:       det,
	}, nil
}

func ffxBinaryVersionStr(b *ffxBinaryInfo) string {
	if b == nil || !b.VersionOK {
		return ""
	}
	return common.VersionPathName(b.Version)
}

// ---- artefato de texto ----------------------------------------------------

type ffxArtifactRow struct {
	Index      int
	Name       string
	Target     string
	Platform   string
	Version    common.GameVersion
	VersionOK  bool
	GTK        *textkey.Key
}

type ffxArtifactEntry struct {
	Key         string
	ID          string
	MetadataKey string
	GTKPath     string
	FileName    string
	Version     common.GameVersion
	VersionOK   bool
	Kind        string
	Rows        []ffxArtifactRow
	Legacy      bool
}

type ffxArtifact struct {
	Path           string
	Name           string
	Format         string
	Size           int64
	FormatVersion  int
	SourceLang     string
	TargetLang     string
	Platform       string
	Entries        []ffxArtifactEntry
	ByName         map[string][]int
	ByMacro        []int
	ModTime        time.Time
}

func firstSegment(key string) string {
	clean := strings.TrimPrefix(filepath.ToSlash(strings.TrimSpace(key)), "/")
	if i := strings.IndexByte(clean, '/'); i >= 0 {
		return clean[:i]
	}
	return clean
}

func ffxRowGTKScope(rows []dto.TextRow) (path, version, platform string, ok bool) {
	for _, row := range rows {
		k, err := textkey.Parse(strings.TrimSpace(row.Key))
		if err != nil {
			continue
		}
		return k.Path, k.Version, ffxNormalizePlatform(k.Platform), true
	}
	return "", "", "", false
}

func readFFXArtifact(path string) (*ffxArtifact, error) {
	clean := strings.TrimSpace(path)
	if clean == "" {
		return nil, fmt.Errorf("texto não informado")
	}
	abs, err := filepath.Abs(clean)
	if err != nil {
		return nil, fmt.Errorf("caminho inválido: %w", err)
	}
	st, err := os.Stat(abs)
	if err != nil {
		return nil, fmt.Errorf("texto não encontrado: %w", err)
	}
	if st.IsDir() {
		return nil, fmt.Errorf("%s é uma pasta, não um arquivo de texto", clean)
	}
	if !isFFXArtifactExt(abs) {
		return nil, fmt.Errorf("formato %q não suportado (use .json, .strings, .csv, .xlsx ou .po)", filepath.Ext(abs))
	}
	format := ffxArtifactFormat(abs)
	det, err := DetectFile(abs)
	if err != nil {
		return nil, err
	}
	regKey := det.Format.artifactRegistryKey()
	if regKey == "" {
		return nil, Incompatible(abs, "artefato de texto", det.Format.String(), "arquivo não é .json, .strings, .csv, .xlsx nem .po")
	}
	raw, err := os.ReadFile(abs)
	if err != nil {
		return nil, err
	}
	f, ok := formatters.Get(regKey)
	if !ok {
		return nil, fmt.Errorf("formatter %s não registrado", regKey)
	}
	c, info, err := formatters.UnmarshalInfo(f, raw, formatters.DefaultOptions())
	if err != nil {
		return nil, fmt.Errorf("falha ao analisar %s: %w", format, err)
	}
	out := &ffxArtifact{
		Path:          abs,
		Name:          filepath.Base(abs),
		Format:        format,
		Size:          st.Size(),
		FormatVersion: info.FormatVersion,
		SourceLang:    info.SourceLang,
		TargetLang:    info.TargetLang,
		Platform:      ffxNormalizePlatform(info.Platform),
		ByName:        map[string][]int{},
		ModTime:       st.ModTime(),
	}
	if out.FormatVersion <= 0 {
		out.FormatVersion = 1
	}
	if out.SourceLang == "" {
		out.SourceLang = "us"
	}
	if out.TargetLang == "" {
		out.TargetLang = "br"
	}

	for _, key := range c.SortedKeys() {
		entry := c[key]
		mk := strings.TrimSpace(filepath.ToSlash(entry.Metadata.Key))
		id := strings.TrimSpace(entry.Metadata.ID)
		if id == "" {
			id = strings.TrimSpace(key)
		}
		gtkPath, gtkVersionRaw, _, hasGTK := ffxRowGTKScope(entry.Rows)
		var entryVer common.GameVersion
		entryVerOK := false
		if hasGTK && gtkVersionRaw != "" {
			if gv, verr := common.ParseGameVersionStrict(gtkVersionRaw); verr == nil {
				entryVer, entryVerOK = gv, true
			}
		}
		mkParsed, mkOK := dto.ParseKey(mk)
		if !entryVerOK && mkOK {
			if gv, verr := common.ParseGameVersionStrict(mkParsed.Version); verr == nil {
				entryVer, entryVerOK = gv, true
			}
		}
		fileName := ""
		if gtkPath != "" {
			fileName = filepath.Base(strings.ReplaceAll(gtkPath, "\\", "/"))
		} else if mkOK {
			fileName = mkParsed.FileName
		} else {
			fileName = filepath.Base(strings.ReplaceAll(mk, "\\", "/"))
		}
		// kindKey: precisa da versão no prefixo para o kindFromKey/lista de skip.
		kindKey := ""
		if mkOK {
			if gv, verr := common.ParseGameVersionStrict(mkParsed.Version); verr == nil {
				kindKey = mk
				_ = gv
			} else {
				kindKey = mkParsed.LocalizationPattern
			}
		}
		if kindKey == "" {
			if gtkPath != "" {
				kindKey = strings.TrimPrefix(strings.ReplaceAll(gtkPath, "\\", "/"), "/")
			} else {
				kindKey = mk
			}
		}
		kindVer := entryVer
		if !entryVerOK {
			kindVer = common.GameVersionFFX
		}
		if fs := firstSegment(kindKey); fs != "" {
			if gv, verr := common.ParseGameVersionStrict(fs); verr == nil {
				kindVer = gv
			}
		}
		kind := services.KindFromKey(kindKey, kindVer)
		fe := ffxArtifactEntry{
			Key:         key,
			ID:          id,
			MetadataKey: mk,
			GTKPath:     gtkPath,
			FileName:    fileName,
			Version:     entryVer,
			VersionOK:   entryVerOK,
			Kind:        kind,
			Legacy:      true,
		}
		for _, row := range entry.Rows {
			target := row.Target
			if target == "" {
				continue
			}
			name := strings.TrimSpace(row.Name)
			if name == "" {
				name = strings.TrimSpace(row.Key)
			}
			if name == "" {
				continue
			}
			ar := ffxArtifactRow{Index: row.Index, Name: name, Target: target}
			if k, kerr := textkey.Parse(strings.TrimSpace(row.Key)); kerr == nil {
				ar.Platform = ffxNormalizePlatform(k.Platform)
				if gv, verr := common.ParseGameVersionStrict(k.Version); verr == nil {
					ar.Version, ar.VersionOK = gv, true
				}
				ar.GTK = &k
				fe.Legacy = false
			}
			fe.Rows = append(fe.Rows, ar)
		}
		idx := len(out.Entries)
		out.Entries = append(out.Entries, fe)
		if fileName != "" {
			lower := strings.ToLower(fileName)
			out.ByName[lower] = append(out.ByName[lower], idx)
		}
		if fe.Kind == services.KindMacro {
			out.ByMacro = append(out.ByMacro, idx)
		}
	}
	return out, nil
}

// ---- info GTK (somente leitura) ------------------------------------------

func ptrStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func ffxGtkInfo(k textkey.Key) dto.PointedTextGtkInfo {
	info := dto.PointedTextGtkInfo{
		Title:    k.Title,
		Version:  k.Version,
		Platform: ffxNormalizePlatform(k.Platform),
		Part:     k.Part,
		Variant:  k.Variant,
		Src:      ptrStr(k.Src),
		Dst:      ptrStr(k.Dst),
	}
	if k.Locale != "" {
		info.Locales = []string{k.Locale}
	}
	info.Label = ffxGtkLabel(info)
	return info
}

func ffxGtkLabel(i dto.PointedTextGtkInfo) string {
	parts := make([]string, 0, 6)
	if i.Title != "" {
		parts = append(parts, i.Title)
	}
	if i.Version != "" && !strings.EqualFold(i.Version, i.Title) {
		parts = append(parts, i.Version)
	}
	if i.Platform != "" {
		parts = append(parts, i.Platform)
	}
	if i.Part != "" {
		parts = append(parts, i.Part)
	}
	if i.Variant != "" {
		parts = append(parts, i.Variant)
	}
	if i.Src != "" || i.Dst != "" {
		parts = append(parts, i.Src+"→"+i.Dst)
	}
	return strings.Join(parts, " · ")
}

func mergeFFXGtk(list []dto.PointedTextGtkInfo, seen map[string]int, infos ...dto.PointedTextGtkInfo) []dto.PointedTextGtkInfo {
	for _, in := range infos {
		if in.Label == "" && in.Version == "" && in.Platform == "" && in.Title == "" {
			continue
		}
		if len(in.Locales) > 0 {
			sort.Strings(in.Locales)
		}
		key := strings.Join([]string{in.Title, in.Version, in.Platform, in.Part, in.Variant, in.Src, in.Dst}, "|")
		if idx, ok := seen[key]; ok {
			if len(in.Locales) > 0 {
				list[idx].Locales = appendUniqueFFX(list[idx].Locales, in.Locales...)
			}
			continue
		}
		seen[key] = len(list)
		list = append(list, in)
	}
	return list
}

func appendUniqueFFX(base []string, add ...string) []string {
	seen := map[string]bool{}
	for _, s := range base {
		seen[s] = true
	}
	for _, s := range add {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		base = append(base, s)
	}
	sort.Strings(base)
	return base
}

func ffxLockitStem(name string) string {
	base := strings.ToLower(name)
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	if i := strings.LastIndexByte(stem, '_'); i > 0 {
		cand := stem[i+1:]
		if len(cand) == 2 {
			if _, ok := common.SupportedLanguages[cand]; ok {
				return stem[:i] + ext
			}
		}
	}
	return base
}

func ffxRowPriority(binaryPlatform string, row ffxArtifactRow) int {
	if row.GTK == nil || row.Platform == "" {
		return 2
	}
	if binaryPlatform == "" {
		return 2
	}
	if row.Platform == binaryPlatform {
		return 3
	}
	if row.Platform == "common" {
		return 1
	}
	return 0
}

// ---- pareamento -----------------------------------------------------------

type ffxMatch struct {
	Compatible bool
	Rows       int
	UnitKeys   []string
	Gtk        []dto.PointedTextGtkInfo
	Reason     string
	Kind       string
	Version    common.GameVersion
	Filtered   dto.Collection
}

func ffxEntryMetadataKey(e ffxArtifactEntry, versionPath string) string {
	if p, ok := dto.ParseKey(strings.TrimSpace(e.MetadataKey)); ok {
		if _, err := common.ParseGameVersionStrict(p.Version); err == nil {
			return strings.TrimSpace(e.MetadataKey)
		}
	}
	raw := strings.TrimPrefix(filepath.ToSlash(strings.TrimSpace(e.GTKPath)), "/")
	if raw != "" {
		if _, err := common.ParseGameVersionStrict(firstSegment(raw)); err == nil {
			return raw
		}
		return versionPath + "/" + raw
	}
	mk := strings.TrimPrefix(filepath.ToSlash(strings.TrimSpace(e.MetadataKey)), "/")
	if p, ok := dto.ParseKey(mk); ok {
		return versionPath + "/" + p.LocalizationPattern
	}
	return versionPath + "/" + mk
}

func matchFFXBinaryArtifact(b *ffxBinaryInfo, a *ffxArtifact) ffxMatch {
	if a == nil {
		return ffxMatch{Reason: "nenhum texto informado"}
	}
	base := strings.ToLower(b.Name)
	nameKeys := []string{base}
	if stripped := ffxLockitStem(base); stripped != base {
		nameKeys = append(nameKeys, stripped)
	}
	var candidateIdx []int
	seenIdx := map[int]bool{}
	addIdx := func(idx int) {
		if idx < 0 || idx >= len(a.Entries) || seenIdx[idx] {
			return
		}
		seenIdx[idx] = true
		candidateIdx = append(candidateIdx, idx)
	}
	if b.Kind == services.KindMacro {
		for _, idx := range a.ByMacro {
			addIdx(idx)
		}
		if len(candidateIdx) == 0 && len(a.Entries) == 1 && a.Entries[0].Legacy {
			addIdx(0)
		}
	} else {
		for _, k := range nameKeys {
			for _, idx := range a.ByName[k] {
				addIdx(idx)
			}
		}
	}
	if len(candidateIdx) == 0 {
		return ffxMatch{Reason: fmt.Sprintf("texto %s não tem entrada para o binário %s", a.Name, b.Name)}
	}

	binVersionPath := ffxBinaryVersionStr(b)
	hadKind := false
	var matchedEntries []int
	exactVersions := map[string]common.GameVersion{}
	for _, idx := range candidateIdx {
		e := a.Entries[idx]
		if !equalKind(b.Kind, e.Kind) {
			continue
		}
		hadKind = true
		entryVerPath := ""
		if e.VersionOK {
			entryVerPath = common.VersionPathName(e.Version)
		}
		if binVersionPath != "" && entryVerPath != "" && !strings.EqualFold(entryVerPath, binVersionPath) {
			continue
		}
		if entryVerPath == "" && !b.VersionOK {
			continue
		}
		if e.VersionOK {
			exactVersions[e.Version.String()] = e.Version
		}
		matchedEntries = append(matchedEntries, idx)
	}
	if len(matchedEntries) == 0 {
		if !hadKind {
			return ffxMatch{Reason: fmt.Sprintf("binário %s não corresponde ao formato do texto %s", b.Name, a.Name)}
		}
		return ffxMatch{Reason: fmt.Sprintf("entrada do texto %s é de outra versão para o binário %s", a.Name, b.Name)}
	}

	chosenVersion := common.GameVersion{}
	if b.VersionOK {
		chosenVersion = b.Version
	} else {
		if len(exactVersions) > 1 {
			return ffxMatch{Reason: fmt.Sprintf("texto %s mistura versões para o binário %s", a.Name, b.Name)}
		}
		for _, v := range exactVersions {
			chosenVersion = v
		}
	}
	versionPath := common.VersionPathName(chosenVersion)

	platformSet := map[string]bool{}
	for _, idx := range matchedEntries {
		for _, r := range a.Entries[idx].Rows {
			if r.GTK != nil && r.Platform != "" && r.Platform != "common" {
				platformSet[r.Platform] = true
			}
		}
	}
	effectivePlatform := b.Platform
	if effectivePlatform == "" && len(platformSet) == 1 {
		for p := range platformSet {
			effectivePlatform = p
		}
	}

	type chosenRow struct {
		row ffxArtifactRow
		pri int
	}
	merged := dto.Collection{}
	gtkList := []dto.PointedTextGtkInfo{}
	seenGtk := map[string]int{}
	unitKeys := map[string]bool{}
	rowsTotal := 0
	legacyScope := false

	for _, idx := range matchedEntries {
		e := a.Entries[idx]
		byKey := map[string]chosenRow{}
		order := []string{}
		for _, r := range e.Rows {
			if r.Target == "" || r.Name == "" {
				continue
			}
			if r.GTK != nil {
				if r.VersionOK && !strings.EqualFold(common.VersionPathName(r.Version), versionPath) {
					continue
				}
				if r.Platform != "" && r.Platform != "common" {
					if effectivePlatform == "" || !strings.EqualFold(r.Platform, effectivePlatform) {
						continue
					}
				}
			}
			rk := fmt.Sprintf("%d\x00%s", r.Index, r.Name)
			pri := ffxRowPriority(effectivePlatform, r)
			if existing, ok := byKey[rk]; ok {
				if existing.pri >= pri {
					continue
				}
				byKey[rk] = chosenRow{row: r, pri: pri}
				continue
			}
			byKey[rk] = chosenRow{row: r, pri: pri}
			order = append(order, rk)
		}
		if len(byKey) == 0 {
			continue
		}
		sort.Strings(order)
		entryKey := e.ID
		if entryKey == "" {
			entryKey = e.Key
		}
		fe, exists := merged[entryKey]
		if !exists {
			fe = dto.FileEntry{Metadata: dto.Metadata{
				Key: ffxEntryMetadataKey(e, versionPath),
				ID:  entryKey,
			}}
		}
		for _, rk := range order {
			cr := byKey[rk]
			row := dto.TextRow{Index: cr.row.Index, Name: cr.row.Name, Target: cr.row.Target}
			if cr.row.GTK != nil {
				row.Key = cr.row.GTK.String()
				gtkList = mergeFFXGtk(gtkList, seenGtk, ffxGtkInfo(*cr.row.GTK))
				legacyScope = false
			} else if e.Legacy || a.FormatVersion < 4 {
				legacyScope = true
			}
			fe.Rows = append(fe.Rows, row)
			rowsTotal++
		}
		fe.Metadata = fe.Metadata.WithRowCount(len(fe.Rows))
		merged[entryKey] = fe
		unitKeys[e.ID] = true
	}
	if rowsTotal == 0 {
		return ffxMatch{Reason: fmt.Sprintf("texto %s sem linha aplicável à plataforma/versão do binário %s", a.Name, b.Name)}
	}
	if legacyScope {
		li := dto.PointedTextGtkInfo{Version: chosenVersion.String(), Platform: a.Platform}
		li.Label = ffxGtkLabel(li)
		gtkList = mergeFFXGtk(gtkList, seenGtk, li)
	}
	keys := make([]string, 0, len(unitKeys))
	for k := range unitKeys {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return ffxMatch{
		Compatible: true,
		Rows:       rowsTotal,
		UnitKeys:   keys,
		Gtk:        gtkList,
		Kind:       b.Kind,
		Version:    chosenVersion,
		Filtered:   merged,
	}
}

// ---- DTO helpers ----------------------------------------------------------

func ffxBinaryToDTO(b *ffxBinaryInfo) dto.PointedTextImportBinary {
	if b == nil {
		return dto.PointedTextImportBinary{}
	}
	out := dto.PointedTextImportBinary{
		Path:     b.Path,
		Name:     b.Name,
		Size:     b.Size,
		Format:   b.Format,
		Platform: b.Platform,
		Locale:   b.Locale,
		Valid:    true,
	}
	if b.VersionOK {
		out.Version = common.VersionPathName(b.Version)
	}
	return out
}

func ffxBinaryDTOWithMatch(b *ffxBinaryInfo, art *ffxArtifact, m *ffxMatch) dto.PointedTextImportBinary {
	out := ffxBinaryToDTO(b)
	if art != nil && m != nil && m.Compatible {
		out.TextPath = art.Path
		out.TextName = art.Name
		out.TextFormat = art.Format
		out.FormatVersion = art.FormatVersion
		out.MatchedRows = m.Rows
		out.Gtk = m.Gtk
	}
	return out
}

func ffxArtifactToDTO(a *ffxArtifact, matchedBins, matchedUnits, matchedRows int, gtk []dto.PointedTextGtkInfo, compatible bool, reason string) dto.PointedTextImportText {
	if a == nil {
		return dto.PointedTextImportText{}
	}
	return dto.PointedTextImportText{
		Path:            a.Path,
		Name:            a.Name,
		Size:            a.Size,
		Format:          a.Format,
		FormatVersion:   a.FormatVersion,
		Compatible:      compatible,
		MatchedBinaries: matchedBins,
		MatchedUnits:    matchedUnits,
		MatchedRows:     matchedRows,
		Reason:          reason,
		Gtk:             gtk,
	}
}

func ffxGtkVersionsPlatforms(gtk []dto.PointedTextGtkInfo) (versions, platforms []string) {
	add := func(list *[]string, v string) {
		if v == "" {
			return
		}
		for _, x := range *list {
			if x == v {
				return
			}
		}
		*list = append(*list, v)
	}
	for _, g := range gtk {
		v := strings.ToLower(g.Version)
		if v == "" {
			v = strings.ToLower(g.Title)
		}
		add(&versions, v)
		add(&platforms, strings.ToLower(g.Platform))
	}
	return versions, platforms
}

// ---- sidecar ao lado do binário ------------------------------------------

func findLocalFFXText(b *ffxBinaryInfo) (string, []string) {
	dir := filepath.Dir(b.Path)
	stem := strings.TrimSuffix(b.Name, filepath.Ext(b.Name))
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", nil
	}
	type cand struct {
		path string
		mod  int64
	}
	var cands []cand
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !isFFXArtifactExt(name) {
			continue
		}
		if !strings.EqualFold(strings.TrimSuffix(name, filepath.Ext(name)), stem) {
			continue
		}
		info, ierr := e.Info()
		var mod int64
		if ierr == nil {
			mod = info.ModTime().UnixNano()
		}
		cands = append(cands, cand{path: filepath.Join(dir, name), mod: mod})
	}
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].mod != cands[j].mod {
			return cands[i].mod > cands[j].mod
		}
		return strings.ToLower(cands[i].path) < strings.ToLower(cands[j].path)
	})
	var warnings []string
	for _, c := range cands {
		art, err := readFFXArtifact(c.path)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("texto ao lado inválido (%s): %v", filepath.Base(c.path), err))
			continue
		}
		m := matchFFXBinaryArtifact(b, art)
		if m.Compatible {
			return c.path, warnings
		}
		warnings = append(warnings, fmt.Sprintf("texto ao lado sem par (%s): %s", filepath.Base(c.path), m.Reason))
	}
	return "", warnings
}

// ---- probe (aba Arquivo) --------------------------------------------------

func ProbePointedText(_ *common.Env, req dto.PointedTextImportProbeRequest) (dto.PointedTextImportProbe, error) {
	out := dto.PointedTextImportProbe{Warnings: []string{}, Errors: []string{}}
	b, err := detectFFXBinary(req.Binary)
	if err != nil {
		out.Binary = dto.PointedTextImportBinary{
			Path:  strings.TrimSpace(req.Binary),
			Name:  filepath.Base(strings.TrimSpace(req.Binary)),
			Valid: false,
			Error: err.Error(),
		}
		out.Errors = append(out.Errors, err.Error())
		return out, err
	}
	out.Binary = ffxBinaryToDTO(b)
	auto, sideWarnings := findLocalFFXText(b)
	out.Warnings = append(out.Warnings, sideWarnings...)
	out.AutoText = auto

	textPath := strings.TrimSpace(req.Text)
	if textPath == "" {
		textPath = auto
	}
	if textPath == "" {
		out.NeedsText = true
		return out, nil
	}
	art, aerr := readFFXArtifact(textPath)
	if aerr != nil {
		abs := textPath
		if p, perr := filepath.Abs(textPath); perr == nil {
			abs = p
		}
		out.Text = &dto.PointedTextImportText{
			Path:       abs,
			Name:       filepath.Base(textPath),
			Format:     ffxArtifactFormat(textPath),
			Compatible: false,
			Error:      aerr.Error(),
		}
		out.Errors = append(out.Errors, aerr.Error())
		return out, nil
	}
	m := matchFFXBinaryArtifact(b, art)
	txt := ffxArtifactToDTO(art, 0, len(m.UnitKeys), m.Rows, m.Gtk, m.Compatible, m.Reason)
	if m.Compatible {
		txt.MatchedBinaries = 1
	}
	out.Text = &txt
	out.Binary = ffxBinaryDTOWithMatch(b, art, &m)
	out.Gtk = m.Gtk
	if m.Compatible {
		out.Pair = &dto.PointedTextImportApplyPair{Binary: b.Path, Text: art.Path}
		out.CompatibleBinaries = 1
		out.CompatibleTexts = 1
	} else {
		out.Warnings = append(out.Warnings, m.Reason)
	}
	return out, nil
}

// ---- scatter (aba Pasta) --------------------------------------------------

const maxFFXScanList = 500

type ffxScanCandidate struct {
	art   *ffxArtifact
	match ffxMatch
	local bool
}

type ffxScanResult struct {
	dto      dto.PointedTextImportScan
	binaries []*ffxBinaryInfo
	chosen   map[string]*ffxScanCandidate
}

type ffxScanCache struct {
	art map[string]*ffxArtifact
	err map[string]error
}

func (c *ffxScanCache) get(path string) (*ffxArtifact, error) {
	if a, ok := c.art[path]; ok {
		return a, c.err[path]
	}
	a, err := readFFXArtifact(path)
	c.art[path] = a
	c.err[path] = err
	return a, err
}

func ScanPointedText(_ *common.Env, req dto.PointedTextImportScanRequest) (dto.PointedTextImportScan, error) {
	res, err := ffxScanInternal(req.Directory, req.TextDirectory)
	if err != nil {
		return dto.PointedTextImportScan{
			Directory:     req.Directory,
			TextDirectory: req.TextDirectory,
			Binaries:      []dto.PointedTextImportBinary{},
			Texts:         []dto.PointedTextImportText{},
			Warnings:      []string{},
			Errors:        []string{err.Error()},
		}, err
	}
	return res.dto, nil
}

func ffxScanInternal(directory, textDirectory string) (*ffxScanResult, error) {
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
		textDir = absText
	}

	binaries, ignoredBins, ignoredSamples := walkFFXScanBinaries(absDir)
	cache := &ffxScanCache{art: map[string]*ffxArtifact{}, err: map[string]error{}}
	dirEntries := map[string][]os.DirEntry{}

	candidatesByBin := map[string][]*ffxScanCandidate{}
	localArtPaths := map[string]bool{}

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
	matchedTextCount := 0
	addCandidate := func(b *ffxBinaryInfo, art *ffxArtifact, m ffxMatch, local bool) {
		if !m.Compatible {
			return
		}
		c := &ffxScanCandidate{art: art, match: m, local: local}
		candidatesByBin[b.Path] = append(candidatesByBin[b.Path], c)
		if local {
			localArtPaths[art.Path] = true
		}
		st := statsFor(art.Path)
		st.binaries[b.Path] = true
		st.rows += m.Rows
		st.gtk = mergeFFXGtk(st.gtk, st.seen, m.Gtk...)
		for _, uk := range m.UnitKeys {
			st.units[uk] = true
		}
		matchedTextCount += len(m.UnitKeys)
	}

	// 1) textos ao lado do binário
	for _, b := range binaries {
		bd := filepath.Dir(b.Path)
		entries, ok := dirEntries[bd]
		if !ok {
			entries, _ = os.ReadDir(bd)
			dirEntries[bd] = entries
		}
		stem := strings.TrimSuffix(b.Name, filepath.Ext(b.Name))
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			name := e.Name()
			if !isFFXArtifactExt(name) {
				continue
			}
			if !strings.EqualFold(strings.TrimSuffix(name, filepath.Ext(name)), stem) {
				continue
			}
			artPath := filepath.Join(bd, name)
			art, aerr := cache.get(artPath)
			if aerr != nil || art == nil {
				continue
			}
			m := matchFFXBinaryArtifact(b, art)
			addCandidate(b, art, m, true)
		}
	}

	// 2) pasta de textos (fallback/override)
	if textDir != "" {
		textPaths, werr := walkFFXTextArtifacts(textDir)
		if werr != nil {
			return nil, werr
		}
		byName := map[string]map[string]bool{}
		macroArts := map[string]bool{}
		for _, p := range textPaths {
			art, aerr := cache.get(p)
			if aerr != nil || art == nil {
				continue
			}
			for _, e := range art.Entries {
				if e.FileName != "" {
					lower := strings.ToLower(e.FileName)
					if byName[lower] == nil {
						byName[lower] = map[string]bool{}
					}
					byName[lower][art.Path] = true
				}
				if e.Kind == services.KindMacro {
					macroArts[art.Path] = true
				}
			}
		}
		for _, b := range binaries {
			base := strings.ToLower(b.Name)
			arts := map[string]bool{}
			for _, k := range []string{base, ffxLockitStem(base)} {
				for p := range byName[k] {
					arts[p] = true
				}
			}
			if b.Kind == services.KindMacro {
				for p := range macroArts {
					arts[p] = true
				}
			}
			arterPaths := make([]string, 0, len(arts))
			for p := range arts {
				arterPaths = append(arterPaths, p)
			}
			sort.Strings(arterPaths)
			for _, p := range arterPaths {
				art := cache.art[p]
				if art == nil {
					continue
				}
				m := matchFFXBinaryArtifact(b, art)
				addCandidate(b, art, m, false)
			}
		}
	}

	chosen := map[string]*ffxScanCandidate{}
	paired := map[string]bool{}
	for _, b := range binaries {
		var best *ffxScanCandidate
		for _, c := range candidatesByBin[b.Path] {
			if best == nil || ffxCandidateBetter(c, best) {
				best = c
			}
		}
		if best != nil {
			chosen[b.Path] = best
			paired[b.Path] = true
		}
	}

	allArtPaths := make([]string, 0, len(cache.art))
	for p := range cache.art {
		allArtPaths = append(allArtPaths, p)
	}
	sort.SliceStable(allArtPaths, func(i, j int) bool {
		return strings.ToLower(allArtPaths[i]) < strings.ToLower(allArtPaths[j])
	})

	scan := dto.PointedTextImportScan{
		Directory:     absDir,
		TextDirectory: textDir,
		Binaries:      []dto.PointedTextImportBinary{},
		Texts:         []dto.PointedTextImportText{},
		Warnings:      []string{},
		Errors:        []string{},
	}
	seenGtk := map[string]int{}
	for i, b := range binaries {
		bdto := ffxBinaryToDTO(b)
		if c := chosen[b.Path]; c != nil {
			bdto = ffxBinaryDTOWithMatch(b, c.art, &c.match)
			scan.Gtk = mergeFFXGtk(scan.Gtk, seenGtk, c.match.Gtk...)
		}
		if i < maxFFXScanList {
			scan.Binaries = append(scan.Binaries, bdto)
		} else {
			scan.BinariesTruncated = true
		}
	}

	invalidTexts := 0
	invalidSamples := []string{}
	for _, p := range allArtPaths {
		art := cache.art[p]
		aerr := cache.err[p]
		if aerr != nil || art == nil {
			invalidTexts++
			if len(invalidSamples) < 3 {
				invalidSamples = append(invalidSamples, filepath.Base(p))
			}
			if len(scan.Texts) < maxFFXScanList {
				errMsg := ""
				if aerr != nil {
					errMsg = aerr.Error()
				}
				scan.Texts = append(scan.Texts, dto.PointedTextImportText{
					Path:       p,
					Name:       filepath.Base(p),
					Format:     ffxArtifactFormat(p),
					Compatible: false,
					Error:      errMsg,
				})
			} else {
				scan.TextsTruncated = true
			}
			continue
		}
		st := stats[art.Path]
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
		tdto := ffxArtifactToDTO(art, matchedBins, matchedUnits, matchedRows, gtk, matchedUnits > 0, reason)
		if len(scan.Texts) < maxFFXScanList {
			scan.Texts = append(scan.Texts, tdto)
		} else {
			scan.TextsTruncated = true
		}
	}

	scan.CompatibleBinaries = len(binaries)
	scan.CompatibleTexts = matchedTextCount
	scan.PairedBinaries = len(paired)
	scan.TextFoundLocally = len(localArtPaths) > 0
	scan.NeedsTextFolder = textDir == "" && !scan.TextFoundLocally && len(binaries) > 0
	scan.Versions, scan.Platforms = ffxGtkVersionsPlatforms(scan.Gtk)

	if len(binaries) == 0 {
		scan.Warnings = append(scan.Warnings, fmt.Sprintf("Nenhum binário compatível encontrado em %s.", directory))
	} else if scan.NeedsTextFolder {
		scan.Warnings = append(scan.Warnings, "Nenhum texto compatível ao lado dos binários — aponte a pasta que contém os textos.")
	}
	if ignoredBins > 0 {
		scan.Warnings = append(scan.Warnings, fmt.Sprintf(
			"%d arquivo(s) ignorado(s) por não serem binário de texto compatível: %s%s",
			ignoredBins, strings.Join(ignoredSamples, ", "), ffxSampleSuffix(ignoredBins, len(ignoredSamples))))
	}
	if invalidTexts > 0 {
		scan.Warnings = append(scan.Warnings, fmt.Sprintf(
			"%d arquivo(s) de texto ignorado(s) por formato inválido: %s%s",
			invalidTexts, strings.Join(invalidSamples, ", "), ffxSampleSuffix(invalidTexts, len(invalidSamples))))
	}
	multi := 0
	for _, b := range binaries {
		if len(candidatesByBin[b.Path]) > 1 {
			multi++
		}
	}
	if multi > 0 {
		scan.Warnings = append(scan.Warnings, fmt.Sprintf(
			"%d binário(s) têm mais de um texto compatível (usado o local/mais recente).", multi))
	}
	if scan.PairedBinaries < len(binaries) && !scan.NeedsTextFolder {
		scan.Warnings = append(scan.Warnings,
			fmt.Sprintf("%d binário(s) sem texto compatível.", len(binaries)-scan.PairedBinaries))
	}
	return &ffxScanResult{dto: scan, binaries: binaries, chosen: chosen}, nil
}

func ffxSampleSuffix(total, shown int) string {
	if total <= shown {
		return ""
	}
	return fmt.Sprintf(" (+%d)", total-shown)
}

func ffxCandidateBetter(a, b *ffxScanCandidate) bool {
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

func walkFFXScanBinaries(root string) ([]*ffxBinaryInfo, int, []string) {
	out := []*ffxBinaryInfo{}
	ignored := 0
	samples := []string{}
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if path == root {
				return nil
			}
			return nil
		}
		if d.IsDir() {
			if path != root && skipFFXScanDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") {
			return nil
		}
		if !ffxTextBinaryExts[strings.ToLower(filepath.Ext(path))] {
			return nil
		}
		abs, aerr := filepath.Abs(path)
		if aerr != nil {
			abs = path
		}
		b, berr := detectFFXBinary(abs)
		if berr != nil {
			ignored++
			if len(samples) < 3 {
				samples = append(samples, filepath.Base(path))
			}
			return nil
		}
		out = append(out, b)
		return nil
	})
	sort.SliceStable(out, func(i, j int) bool {
		return strings.ToLower(out[i].Path) < strings.ToLower(out[j].Path)
	})
	return out, ignored, samples
}

func walkFFXTextArtifacts(root string) ([]string, error) {
	out := []string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if path == root {
				return walkErr
			}
			return nil
		}
		if d.IsDir() {
			if path != root && skipFFXScanDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") || !isFFXArtifactExt(path) {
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

// ---- apply ---------------------------------------------------------------

func emptyFFXBatch() dto.BatchResult {
	return dto.BatchResult{Done: []string{}, Failed: []string{}, Skipped: []string{}}
}

func ApplyPointedText(ctx context.Context, env *common.Env, req dto.PointedTextImportApplyRequest, macrodicPath string) (dto.BatchResult, error) {
	if strings.TrimSpace(req.Binary) != "" {
		return applyFFXFile(ctx, env, req.Binary, req.Text, macrodicPath)
	}
	if strings.TrimSpace(req.BinaryFolder) != "" {
		return applyFFXFolder(ctx, env, req.BinaryFolder, req.TextFolder, macrodicPath)
	}
	return emptyFFXBatch(), fmt.Errorf("binário ou pasta de binários não informado")
}

func applyFFXFile(ctx context.Context, env *common.Env, binaryPath, textPath, macrodicPath string) (dto.BatchResult, error) {
	b, err := detectFFXBinary(binaryPath)
	if err != nil {
		return emptyFFXBatch(), err
	}
	tp := strings.TrimSpace(textPath)
	if tp == "" {
		auto, _ := findLocalFFXText(b)
		tp = auto
	}
	if tp == "" {
		return emptyFFXBatch(), fmt.Errorf("nenhum texto compatível ao lado do binário — selecione o arquivo de texto")
	}
	art, err := readFFXArtifact(tp)
	if err != nil {
		return emptyFFXBatch(), err
	}
	m := matchFFXBinaryArtifact(b, art)
	if !m.Compatible {
		return emptyFFXBatch(), fmt.Errorf("%s: %s", art.Name, m.Reason)
	}
	out := emptyFFXBatch()
	out.Total = 1
	if _, rerr := prepareTextRuntime(env, m.Version, m.Kind, macrodicPath); rerr != nil {
		return out, rerr
	}
	oc := importOne(env, ImportRequest{
		Text:         art.Path,
		Binaries:     []string{b.Path},
		Kind:         m.Kind,
		Version:      VersionRequest{Known: true, V: m.Version},
		Collision:    CollisionOverwrite,
		MacrodicPath: macrodicPath,
	}, builders.ApplyTargetAsText(m.Filtered), m.Kind, m.Version, b.Path)
	switch oc.Status {
	case StatusWritten, StatusOverwritten:
		out.Done = append(out.Done, oc.Output)
	default:
		reason := oc.Reason
		if reason == "" {
			reason = oc.Status.String()
		}
		out.Failed = append(out.Failed, b.Name+": "+reason)
	}
	return out, nil
}

func applyFFXFolder(ctx context.Context, env *common.Env, binaryFolder, textFolder, macrodicPath string) (dto.BatchResult, error) {
	res, err := ffxScanInternal(binaryFolder, textFolder)
	if err != nil {
		return emptyFFXBatch(), err
	}
	out := emptyFFXBatch()
	runtimeReady := map[string]error{}
	for _, b := range res.binaries {
		c := res.chosen[b.Path]
		if c == nil {
			out.Skipped = append(out.Skipped, b.Name)
			continue
		}
		out.Total++
		key := c.match.Kind + "|" + c.match.Version.String()
		rerr, cached := runtimeReady[key]
		if !cached {
			_, rerr = prepareTextRuntime(env, c.match.Version, c.match.Kind, macrodicPath)
			runtimeReady[key] = rerr
		}
		if rerr != nil {
			out.Failed = append(out.Failed, b.Name+": "+rerr.Error())
			continue
		}
		oc := importOne(env, ImportRequest{
			Text:         c.art.Path,
			Binaries:     []string{b.Path},
			Kind:         c.match.Kind,
			Version:      VersionRequest{Known: true, V: c.match.Version},
			Collision:    CollisionOverwrite,
			MacrodicPath: macrodicPath,
		}, builders.ApplyTargetAsText(c.match.Filtered), c.match.Kind, c.match.Version, b.Path)
		switch oc.Status {
		case StatusWritten, StatusOverwritten:
			out.Done = append(out.Done, oc.Output)
		default:
			reason := oc.Reason
			if reason == "" {
				reason = oc.Status.String()
			}
			out.Failed = append(out.Failed, b.Name+": "+reason)
		}
	}
	if out.Total == 0 {
		return out, fmt.Errorf("nenhum par binário↔texto compatível para importar")
	}
	return out, nil
}
