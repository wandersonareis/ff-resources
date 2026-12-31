package pointedtext

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/white/codecs/wpd"
	"ffresources/internal/families/white/codecs/ztr"
	"ffresources/internal/families/white/service/core"
	formatters "ffresources/internal/shared/artifact"
	jsonfmt "ffresources/internal/shared/artifact/json"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/textkey"
)

func writeFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func makeZtr(t *testing.T, part, lang string, ids, lines []string) []byte {
	t.Helper()
	codec, err := core.TextCodecForLang(part, lang)
	if err != nil {
		t.Fatalf("codec %s/%s: %v", part, lang, err)
	}
	encoded, err := codec.EncodeLines(lines)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	raw, err := ztr.WriteFormat(&ztr.File{IDs: ids, Lines: encoded}, ztr.FormatBigEndianCompressed, ztr.Compressed, ztr.TieMinLast)
	if err != nil {
		t.Fatalf("ztr write: %v", err)
	}
	return raw
}

func readZtrLines(t *testing.T, path, part, lang string) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	zf, err := ztr.Read(raw)
	if err != nil {
		t.Fatalf("ztr read %s: %v", path, err)
	}
	codec, err := core.TextCodecForLang(part, lang)
	if err != nil {
		t.Fatalf("codec: %v", err)
	}
	texts, err := codec.DecodeLines(zf.Lines)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	out := map[string]string{}
	for i, id := range zf.IDs {
		if i < len(texts) {
			out[id] = texts[i]
		}
	}
	return out
}

func gtkRow(index int, id, source, target, unitPath, part, variant, platform, locale string) dto.TextRow {
	loc := locale
	if loc == "" {
		loc = "us"
	}
	src, dst := "us", "br"
	k := textkey.Key{
		Title:    "ff13",
		Version:  "hd",
		Platform: platform,
		Part:     part,
		Locale:   loc,
		Path:     unitPath,
		Variant:  variant,
		Order:    uint64(index),
		XXH64:    textkey.ContentHash(source),
		Raw:      id,
		Src:      &src,
		Dst:      &dst,
	}
	return dto.TextRow{
		Index:  index,
		Key:    k.String(),
		Name:   id,
		Source: source,
		Target: target,
		Text:   map[string]string{"us": source},
	}
}

func writeV4JSON(t *testing.T, path string, coll dto.Collection) {
	t.Helper()
	opts := formatters.Options{
		SourceLang: "us",
		TargetLang: "br",
		Identity:   dto.IdentityKey,
		App:        "ff13",
		Version:    "hd",
	}
	raw, err := jsonfmt.JSONFormatter{}.MarshalOptions(coll, opts)
	if err != nil {
		t.Fatalf("marshal v4: %v", err)
	}
	writeFile(t, path, raw)
}

func writeV2JSON(t *testing.T, path string, coll dto.Collection) {
	t.Helper()
	opts := formatters.Options{
		SourceLang:   "us",
		TargetLang:   "br",
		Identity:     dto.IdentityKey,
		WriteVersion: formatters.Version2,
		App:          "ff13",
		Version:      "hd",
	}
	raw, err := jsonfmt.JSONFormatter{}.MarshalOptions(coll, opts)
	if err != nil {
		t.Fatalf("marshal v2: %v", err)
	}
	writeFile(t, path, raw)
}

const unit1 = "zone/z002/txtres/ac/ac_test_001/txtres"
const unit2 = "zone/z002/txtres/ac/ac_test_002/txtres"

func unitEntry(unit, part, variant string, rows ...dto.TextRow) (string, dto.FileEntry) {
	key := part
	if variant != "" {
		key = part + "_" + variant
	}
	return unit, dto.FileEntry{
		Metadata: dto.Metadata{Key: key + "/" + unit, ID: unit},
		Rows:     rows,
	}
}

func TestProbeSidecarAndManualFallback(t *testing.T) {
	dir := t.TempDir()
	binDir := filepath.Join(dir, "mods", "steam", "part1", "zone", "z002", "txtres", "ac", "ac_test_001")
	binPath := filepath.Join(binDir, "txtres_us.ztr")
	writeFile(t, binPath, makeZtr(t, "part1", "us", []string{"0", "1"}, []string{"Hello", "World"}))

	// sem sidecar → NeedsText
	probe, err := Probe(dto.PointedTextImportProbeRequest{Binary: binPath})
	if err != nil {
		t.Fatalf("probe sem sidecar: %v", err)
	}
	if !probe.Binary.Valid || !probe.NeedsText || probe.AutoText != "" {
		t.Fatalf("esperava binário válido e NeedsText, veio valid=%v needs=%v auto=%q", probe.Binary.Valid, probe.NeedsText, probe.AutoText)
	}
	if probe.Binary.Platform != "steam" || probe.Binary.Part != "part1" || probe.Binary.Unit != unit1 {
		t.Fatalf("metadata do binário errada: %+v", probe.Binary)
	}

	// sidecar compatível ao lado
	sidecar := filepath.Join(binDir, "txtres_us.json")
	_, e := unitEntry(unit1, "part1", "", gtkRow(0, "0", "Hello", "Olá", unit1, "part1", "", "steam", "us"))
	writeV4JSON(t, sidecar, dto.Collection{unit1: e})
	probe, err = Probe(dto.PointedTextImportProbeRequest{Binary: binPath})
	if err != nil {
		t.Fatalf("probe com sidecar: %v", err)
	}
	if probe.AutoText != sidecar || probe.NeedsText || probe.Pair == nil {
		t.Fatalf("sidecar não foi detectado: auto=%q needs=%v pair=%v", probe.AutoText, probe.NeedsText, probe.Pair)
	}
	if probe.Text == nil || !probe.Text.Compatible || probe.Binary.MatchedRows != 1 {
		t.Fatalf("pareamento inválido: text=%+v rows=%d", probe.Text, probe.Binary.MatchedRows)
	}
	if len(probe.Gtk) == 0 || probe.Gtk[0].Platform != "steam" || probe.Gtk[0].Part != "part1" {
		t.Fatalf("info gtk esperada: %+v", probe.Gtk)
	}

	// sem sidecar, texto manual em outra pasta
	other := filepath.Join(dir, "other.json")
	_, e2 := unitEntry(unit1, "part1", "u", gtkRow(0, "1", "World", "Mundo", unit1, "part1", "u", "common", "us"))
	writeV4JSON(t, other, dto.Collection{unit1: e2})
	probe, err = Probe(dto.PointedTextImportProbeRequest{Binary: binPath, Text: other})
	if err != nil {
		t.Fatalf("probe com texto manual: %v", err)
	}
	if probe.Pair == nil || !probe.Text.Compatible || probe.Text.MatchedUnits != 1 {
		t.Fatalf("texto manual deveria casar: %+v", probe.Text)
	}

	// texto incompatível
	wrong := filepath.Join(dir, "wrong.json")
	_, we := unitEntry("zone/z999/txtres/ac/other/txtres", "part1", "", gtkRow(0, "0", "Hello", "Olá", "zone/z999/txtres/ac/other/txtres", "part1", "", "steam", "us"))
	writeV4JSON(t, wrong, dto.Collection{"other": we})
	probe, err = Probe(dto.PointedTextImportProbeRequest{Binary: binPath, Text: wrong})
	if err != nil {
		t.Fatalf("probe texto errado: %v", err)
	}
	if probe.Pair != nil || probe.Text == nil || probe.Text.Compatible {
		t.Fatalf("texto errado não deveria casar: pair=%v text=%+v", probe.Pair, probe.Text)
	}
}

func TestScanFolderNeedsTextFolderThenCountsAndGtkInfo(t *testing.T) {
	dir := t.TempDir()
	mods := filepath.Join(dir, "mods")
	b1 := filepath.Join(mods, "steam", "part1", "zone", "z002", "txtres", "ac", "ac_test_001", "txtres_us.ztr")
	b2 := filepath.Join(mods, "steam", "part1", "zone", "z002", "txtres", "ac", "ac_test_002", "txtres_us.ztr")
	writeFile(t, b1, makeZtr(t, "part1", "us", []string{"0"}, []string{"Hello"}))
	writeFile(t, b2, makeZtr(t, "part1", "us", []string{"0"}, []string{"Hello2"}))

	// só binários: nenhum texto ao lado → pede pasta de textos
	scan, err := ScanFolder(mods, "")
	if err != nil {
		t.Fatalf("scan sem textos: %v", err)
	}
	if scan.CompatibleBinaries != 2 || scan.CompatibleTexts != 0 || !scan.NeedsTextFolder || scan.TextFoundLocally {
		t.Fatalf("scan inesperado: N=%d M=%d needs=%v local=%v", scan.CompatibleBinaries, scan.CompatibleTexts, scan.NeedsTextFolder, scan.TextFoundLocally)
	}

	// pasta de textos multi-escopo cobrindo as duas unidades (common + steam)
	textDir := filepath.Join(mods, "translated", "text")
	_, e1 := unitEntry(unit1, "part1", "", gtkRow(0, "0", "Hello", "Olá", unit1, "part1", "", "common", "us"))
	_, e2 := unitEntry(unit2, "part1", "", gtkRow(0, "0", "Hello2", "Olá 2", unit2, "part1", "", "steam", "us"))
	multi := filepath.Join(textDir, "ac_all.json")
	writeV4JSON(t, multi, dto.Collection{unit1: e1, unit2: e2})

	scan, err = ScanFolder(mods, textDir)
	if err != nil {
		t.Fatalf("scan com pasta de textos: %v", err)
	}
	if scan.CompatibleBinaries != 2 || scan.CompatibleTexts != 2 || scan.PairedBinaries != 2 {
		t.Fatalf("contagens erradas: N=%d M=%d paired=%d warnings=%v", scan.CompatibleBinaries, scan.CompatibleTexts, scan.PairedBinaries, scan.Warnings)
	}
	if scan.NeedsTextFolder || !strings.EqualFold(scan.TextDirectory, textDir) {
		t.Fatalf("não deveria pedir pasta de textos: needs=%v textDir=%q", scan.NeedsTextFolder, scan.TextDirectory)
	}
	if len(scan.Gtk) == 0 {
		t.Fatal("esperava info GTK das chaves casadas")
	}
	hasSteam, hasCommon := false, false
	for _, g := range scan.Gtk {
		if g.Platform == "steam" {
			hasSteam = true
		}
		if g.Platform == "common" {
			hasCommon = true
		}
	}
	if !hasSteam || !hasCommon {
		t.Fatalf("info GTK deveria mostrar plataformas casadas (steam/common): %+v", scan.Gtk)
	}
	if len(scan.Versions) != 1 || scan.Versions[0] != "part1" {
		t.Fatalf("versões (part) info: %v", scan.Versions)
	}
	if len(scan.Texts) != 1 || !scan.Texts[0].Compatible || scan.Texts[0].MatchedUnits != 2 {
		t.Fatalf("texto DTO inesperado: %+v", scan.Texts)
	}
}

func TestLegacyV2ArtifactWithoutGTK(t *testing.T) {
	dir := t.TempDir()
	binPath := filepath.Join(dir, "steam", "part1", "zone", "z002", "txtres", "ac", "ac_test_001", "txtres_us.ztr")
	writeFile(t, binPath, makeZtr(t, "part1", "us", []string{"0"}, []string{"Hello"}))
	// intrínseco da unidade difere para o legado? o import avulso casa pela
	// unidade do metadata.key (part1/<unit>)
	_, e := unitEntry(unit1, "part1", "", dto.TextRow{
		Index:  0,
		Name:   "0",
		Text:   map[string]string{"us": "Hello"},
		Target: "Olá",
	})
	artPath := filepath.Join(dir, "legacy.json")
	writeV2JSON(t, artPath, dto.Collection{unit1: e})

	art, err := readArtifact(artPath)
	if err != nil {
		t.Fatalf("readArtifact v2: %v", err)
	}
	if art.FormatVersion != 2 {
		t.Fatalf("format_version=%d, esperado 2", art.FormatVersion)
	}
	bin, err := decodeBinary(binPath)
	if err != nil {
		t.Fatalf("decodeBinary: %v", err)
	}
	m := matchBinaryArtifact(bin, art)
	if !m.Compatible || m.Rows != 1 {
		t.Fatalf("v2 deveria casar: %+v", m)
	}

	out, err := ApplyFile(binPath, artPath)
	if err != nil {
		t.Fatalf("ApplyFile: %v", err)
	}
	if len(out.Done) != 1 {
		t.Fatalf("done=%v", out.Done)
	}
	got := readZtrLines(t, out.Done[0], "part1", "us")
	if got["0"] != "Olá" {
		t.Fatalf("texto aplicado=%q, esperado Olá", got["0"])
	}
}

func TestApplyWritesImportedAndKeepsOriginalAndPlatformPriority(t *testing.T) {
	dir := t.TempDir()
	binDir := filepath.Join(dir, "mods", "steam", "part1", "zone", "z002", "txtres", "ac", "ac_test_001")
	binPath := filepath.Join(binDir, "txtres_us.ztr")
	orig := makeZtr(t, "part1", "us", []string{"0", "1"}, []string{"Hello", "World"})
	writeFile(t, binPath, orig)

	// duas linhas para o mesmo ID: common primeiro, steam depois — steam vence
	commonRow := gtkRow(0, "0", "Hello", "Comum", unit1, "part1", "", "common", "us")
	steamRow := gtkRow(0, "0", "Hello", "Steam", unit1, "part1", "", "steam", "us")
	_, e := unitEntry(unit1, "part1", "", commonRow, steamRow)
	artPath := filepath.Join(dir, "texto.json")
	writeV4JSON(t, artPath, dto.Collection{unit1: e})

	before, _ := os.ReadFile(binPath)
	res, err := ApplyFile(binPath, artPath)
	if err != nil {
		t.Fatalf("ApplyFile: %v", err)
	}
	after, _ := os.ReadFile(binPath)
	if string(before) != string(after) {
		t.Fatal("o binário apontado não pode ser alterado")
	}
	target := filepath.Join(binDir, "imported", "txtres_us.ztr")
	if len(res.Done) != 1 || res.Done[0] != target {
		t.Fatalf("destino inesperado: %v (esperado %s)", res.Done, target)
	}
	got := readZtrLines(t, target, "part1", "us")
	if got["0"] != "Steam" || got["1"] != "World" {
		t.Fatalf("textos aplicados errados: %+v", got)
	}
}

func TestApplyFolderAndWpdPreservesOtherRecords(t *testing.T) {
	dir := t.TempDir()
	binDir := filepath.Join(dir, "mods", "steam", "part1", "zone", "z002", "txtres", "ac", "ac_test_001")
	zblob := makeZtr(t, "part1", "us", []string{"0"}, []string{"Hello"})
	// container WPD com um .ztr e um registro extra (.bin)
	extra := []byte{1, 2, 3, 4, 5}
	wpdRaw, err := wpd.WriteFromParts([]wpd.Part{
		{Name: "txtres_us", Extension: "ztr", Data: zblob},
		{Name: "extra", Extension: "bin", Data: extra},
	})
	if err != nil {
		t.Fatalf("wpd write: %v", err)
	}
	binPath := filepath.Join(binDir, "txtres_us.bin")
	writeFile(t, binPath, wpdRaw)
	const unitW = "txtres"
	_, e := unitEntry(unitW, "part1", "", gtkRow(0, "0", "Hello", "Olá WPD", unitW, "part1", "", "steam", "us"))
	artPath := filepath.Join(dir, "texto.json")
	writeV4JSON(t, artPath, dto.Collection{unitW: e})

	res, err := ApplyFolder(filepath.Join(dir, "mods"), "") // texto ao lado não existe: usa textFolder? o artefato está fora
	if err == nil {
		t.Fatalf("sem texto ao lado deveria ter Total=0/erro, veio %+v", res)
	}
	// agora o texto na pasta de textos
	artDir := filepath.Join(dir, "textos")
	writeV4JSON(t, filepath.Join(artDir, "texto.json"), dto.Collection{unitW: e})
	res, err = ApplyFolder(filepath.Join(dir, "mods"), artDir)
	if err != nil {
		t.Fatalf("ApplyFolder: %v", err)
	}
	if len(res.Done) != 1 || len(res.Failed) != 0 {
		t.Fatalf("batch inesperado: %+v", res)
	}
	outPath := filepath.Join(binDir, "imported", "txtres_us.bin")
	if res.Done[0] != outPath {
		t.Fatalf("done=%v, esperado %s", res.Done, outPath)
	}
	rebuilt, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read rebuilt: %v", err)
	}
	wf, err := wpd.Read(rebuilt)
	if err != nil {
		t.Fatalf("rebuilt wpd inválido: %v", err)
	}
	if gotExtra, ok := wf.ExtractRecord("extra", "bin"); !ok || string(gotExtra) != string(extra) {
		t.Fatalf("registro extra do WPD deveria ser preservado: ok=%v data=%v", ok, gotExtra)
	}
	gotZ, ok := wf.ExtractRecord("txtres_us", "ztr")
	if !ok {
		t.Fatal("registro ztr sumiu")
	}
	zf, err := ztr.Read(gotZ)
	if err != nil {
		t.Fatalf("ztr rebuilt: %v", err)
	}
	codec, _ := core.TextCodecForLang("part1", "us")
	texts, _ := codec.DecodeLines(zf.Lines)
	if len(texts) == 0 || texts[0] != "Olá WPD" {
		t.Fatalf("texto no ztr rebuild=%v", texts)
	}
}
