package appcore

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/service"
	jsonfmt "ffresources/internal/shared/artifact/json"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/textkey"
)

func ffxTestGtk(platform, version, path string, order uint64, raw string) *textkey.Key {
	src, dst := "us", "br"
	k := textkey.Key{
		Title:    version,
		Version:  version,
		Platform: platform,
		Locale:   "us",
		Path:     path,
		Order:    order,
		XXH64:    textkey.ContentHash("hello"),
		Raw:      raw,
		Src:      &src,
		Dst:      &dst,
	}
	return &k
}

func TestMatchFFXMultiVersionPlatformFilter(t *testing.T) {
	bin := &ffxBinaryInfo{
		Path:      "/tmp/mods/steam/ffx/event/obj_ps3/az/azit0000/azit0000.bin",
		Name:      "azit0000.bin",
		Kind:      services.KindEvents,
		Version:   common.GameVersionFFX,
		VersionOK: true,
		Platform:  "steam",
	}
	path := "ffx/event/obj_ps3/az/azit0000/azit0000.bin"
	art := &ffxArtifact{
		Name:          "event_azit0000.json",
		Format:        "json",
		FormatVersion: 4,
		Entries: []ffxArtifactEntry{
			{
				Key:         "azit0000",
				ID:          "azit0000",
				MetadataKey: path,
				FileName:    "azit0000.bin",
				Version:     common.GameVersionFFX,
				VersionOK:   true,
				Kind:        services.KindEvents,
				Rows: []ffxArtifactRow{
					{Index: 0, Name: "f0", Target: "Common", Platform: "common", Version: common.GameVersionFFX, VersionOK: true, GTK: ffxTestGtk("common", "ffx", path, 0, "f0")},
					{Index: 0, Name: "f0", Target: "Steam", Platform: "steam", Version: common.GameVersionFFX, VersionOK: true, GTK: ffxTestGtk("steam", "ffx", path, 0, "f0")},
					{Index: 0, Name: "f0", Target: "PS3", Platform: "ps3", Version: common.GameVersionFFX, VersionOK: true, GTK: ffxTestGtk("ps3", "ffx", path, 0, "f0")},
					{Index: 0, Name: "f0", Target: "FFX2", Platform: "steam", Version: common.GameVersionFFX2, VersionOK: true, GTK: ffxTestGtk("steam", "ffx2", path, 0, "f0")},
				},
			},
		},
	}
	art.ByName = map[string][]int{"azit0000.bin": {0}}
	art.ByMacro = []int{}

	m := matchFFXBinaryArtifact(bin, art)
	if !m.Compatible {
		t.Fatalf("deveria casar: %s", m.Reason)
	}
	if m.Rows != 1 {
		t.Fatalf("rows=%d, esperado 1 (steam vence common e descarta ps3/ffx2)", m.Rows)
	}
	if m.Version != common.GameVersionFFX {
		t.Fatalf("version=%v", m.Version)
	}
	entry, ok := m.Filtered["azit0000"]
	if !ok || len(entry.Rows) != 1 {
		t.Fatalf("filtered inesperado: %+v", m.Filtered)
	}
	if entry.Rows[0].Target != "Steam" {
		t.Fatalf("target=%q, esperado Steam", entry.Rows[0].Target)
	}
	if _, err := textkey.Parse(entry.Rows[0].Key); err != nil {
		t.Fatalf("chave gtk1 não preservada: %q (%v)", entry.Rows[0].Key, err)
	}

	// binário PS3 usa a linha PS3
	binPS3 := *bin
	binPS3.Platform = "ps3"
	m2 := matchFFXBinaryArtifact(&binPS3, art)
	if !m2.Compatible || m2.Filtered["azit0000"].Rows[0].Target != "PS3" {
		t.Fatalf("PS3 deveria usar linha ps3: %+v", m2)
	}
}

func TestPointedFFXProbeScanApplyWithFixture(t *testing.T) {
	env, _ := useFFXRoot(t)
	ctx := context.Background()
	dir := t.TempDir()
	artDir := filepath.Join(dir, "art")
	if err := os.MkdirAll(artDir, 0o755); err != nil {
		t.Fatal(err)
	}

	src := ffxFixture(t, "event/obj_ps3/az/azit0000/azit0000.bin")
	res, err := ExportText(ctx, env, ExportRequest{
		Inputs:  []string{src},
		Kind:    services.KindEvents,
		Format:  FormatJSON,
		Version: VersionRequest{Known: true, V: common.GameVersionFFX},
		OutDir:  artDir,
	})
	if err != nil || len(res.Outcomes) != 1 || res.Outcomes[0].Status != StatusWritten {
		t.Fatalf("export: %+v err=%v", res.Outcomes, err)
	}
	artifact := res.Outcomes[0].Output

	// edita os targets do artefato
	raw, err := os.ReadFile(artifact)
	if err != nil {
		t.Fatal(err)
	}
	c, err := jsonfmt.JSONFormatter{}.Unmarshal(raw)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	edited := map[string]string{}
	for _, id := range c.SortedKeys() {
		entry := c[id]
		for i := range entry.Rows {
			want := "POINTED " + strings.ToUpper(id) + " " + itoa(i)
			entry.Rows[i].Target = want
			edited[itoa(int(entry.Rows[i].Index))] = want
		}
		c[id] = entry
	}
	editedRaw, err := jsonfmt.JSONFormatter{}.MarshalLangs(c, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(artifact, editedRaw, 0o644); err != nil {
		t.Fatal(err)
	}

	// pasta de binários avulsa (sem texto ao lado)
	binDir := filepath.Join(dir, "avulso")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	avulso := filepath.Join(binDir, "azit0000.bin")
	if err := copyFile(src, avulso); err != nil {
		t.Fatal(err)
	}

	probe, err := ProbePointedText(env, dto.PointedTextImportProbeRequest{Binary: avulso})
	if err != nil || !probe.NeedsText || probe.AutoText != "" {
		t.Fatalf("probe sem sidecar: err=%v needs=%v auto=%q", err, probe.NeedsText, probe.AutoText)
	}
	if probe.Binary.Format != services.KindEvents {
		t.Fatalf("binary format/kind=%q", probe.Binary.Format)
	}
	probe, err = ProbePointedText(env, dto.PointedTextImportProbeRequest{Binary: avulso, Text: artifact})
	if err != nil || probe.Pair == nil || probe.Text == nil || !probe.Text.Compatible {
		t.Fatalf("probe com texto: err=%v pair=%v text=%+v", err, probe.Pair, probe.Text)
	}
	if len(probe.Gtk) == 0 {
		t.Fatal("esperava info GTK no probe")
	}

	scan, err := ScanPointedText(env, dto.PointedTextImportScanRequest{Directory: binDir})
	if err != nil {
		t.Fatalf("scan sem textos: %v", err)
	}
	if scan.CompatibleBinaries != 1 || scan.CompatibleTexts != 0 || !scan.NeedsTextFolder {
		t.Fatalf("scan sem textos inesperado: N=%d M=%d needs=%v", scan.CompatibleBinaries, scan.CompatibleTexts, scan.NeedsTextFolder)
	}
	scan, err = ScanPointedText(env, dto.PointedTextImportScanRequest{Directory: binDir, TextDirectory: artDir})
	if err != nil {
		t.Fatalf("scan com pasta de textos: %v", err)
	}
	if scan.CompatibleBinaries != 1 || scan.CompatibleTexts != 1 || scan.PairedBinaries != 1 || scan.NeedsTextFolder {
		t.Fatalf("scan com textos inesperado: %+v", scan)
	}
	if len(scan.Versions) == 0 || len(scan.Platforms) == 0 {
		t.Fatalf("info de versões/plataformas ausente: v=%v p=%v", scan.Versions, scan.Platforms)
	}

	// sidecar ao lado: o mesmo artefato com o nome do binário
	sidecar := filepath.Join(binDir, "azit0000.json")
	if err := os.WriteFile(sidecar, editedRaw, 0o644); err != nil {
		t.Fatal(err)
	}
	probe, err = ProbePointedText(env, dto.PointedTextImportProbeRequest{Binary: avulso})
	if err != nil || probe.AutoText != sidecar || probe.Pair == nil {
		t.Fatalf("sidecar não detectado: err=%v auto=%q pair=%v", err, probe.AutoText, probe.Pair)
	}

	// aplica (grava em imported/ ao lado do binário; original intacto)
	before, _ := os.ReadFile(avulso)
	batch, err := ApplyPointedText(ctx, env, dto.PointedTextImportApplyRequest{Binary: avulso}, "")
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if batch.Total != 1 || len(batch.Done) != 1 || len(batch.Failed) != 0 {
		t.Fatalf("batch inesperado: %+v", batch)
	}
	wantOut := filepath.Join(binDir, ImportDir, "azit0000.bin")
	if batch.Done[0] != wantOut {
		t.Fatalf("done=%v, esperado %s", batch.Done, wantOut)
	}
	after, _ := os.ReadFile(avulso)
	if string(before) != string(after) {
		t.Fatal("o binário apontado não pode ser alterado")
	}
	rebuilt, err := os.ReadFile(wantOut)
	if err != nil {
		t.Fatal(err)
	}
	d := Detection{Format: FormatEvent, Kind: services.KindEvents}
	decoded, err := decodeAvulso(env, d, common.GameVersionFFX, wantOut, rebuilt, "us")
	if err != nil {
		t.Fatalf("decode da saída: %v", err)
	}
	entry, ok := decoded["azit0000"]
	if !ok || len(entry.Rows) != len(edited) {
		t.Fatalf("saída inesperada: ok=%v rows=%d", ok, len(entry.Rows))
	}
	for _, row := range entry.Rows {
		want, ok := edited[itoa(int(row.Index))]
		if !ok || row.Text["us"] != want {
			t.Fatalf("row %d text=%q, esperado %q", row.Index, row.Text["us"], want)
		}
	}
}
