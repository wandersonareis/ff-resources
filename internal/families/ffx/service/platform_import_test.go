package services

// Regras de PLATAFORMA no import v4 do FFX: a plataforma ativa manda, common
// só aplica com identidade+hash no pristine daqui e a cobertura por
// plataforma vai para o ImportSummary.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/codecs/event"
	"ffresources/internal/families/ffx/profile/common"
	jsonfmt "ffresources/internal/shared/artifact/json"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	"ffresources/internal/shared/textkey"
	"ffresources/testdata/ffx/tempdir"
)

// platformRow é uma row de artefato v4 com a chave gtk1 completa.
func platformRow(version common.GameVersion, metadataKey string, index int, name, platform, locale, source, target string) dto.TextRow {
	src, dst := "us", "br"
	k := textkey.Key{
		Title:    common.VersionPathName(version),
		Version:  version.String(),
		Platform: platform,
		Locale:   textkey.CanonicalLocale(locale),
		Path:     metadataKey,
		Order:    uint64(index),
		XXH64:    textkey.ContentHash(source),
		Raw:      name,
		Src:      &src,
		Dst:      &dst,
	}
	return dto.TextRow{
		Index:  index,
		Name:   name,
		Key:    k.String(),
		Source: source,
		Target: target,
		Hash:   map[string]string{common.DefaultLocalization: hash.Sum64Hex(source)},
		Text:   map[string]string{common.DefaultLocalization: source},
	}
}

// seedPlatformImport prepara events sintéticos + pristine em disco para a
// plataforma ativa pedida e devolve o serviço e a Metadata.Key canônica.
func seedPlatformImport(t *testing.T, active common.Platform, version common.GameVersion, id string, pristine []string) (*MetadataService, string) {
	t.Helper()
	env := seedEventsTempRoot(t)
	cfg := env.Config()
	cfg.Platform = active
	cfg.Version = version
	env = common.NewEnv(cfg)
	clearEventsForTest(t, env)

	seedEventsSynthetic(env, version, id, pristine)
	writeEventBinary(t, env, version, false, id, pristine)

	svc := NewMetadataServiceForEnv(env, nil)
	raw, err := svc.GetCollection(KindEvents, version, []string{id}, nil)
	if err != nil {
		t.Fatalf("collection: %v", err)
	}
	entry, ok := raw[id]
	if !ok {
		t.Fatalf("entrada %s ausente da store", id)
	}
	return svc, entry.Metadata.Key
}

// writePlatformArtifact grava o artefato v4 no disco (metadata.platform pode
// ser qualquer coisa: o import não confia nela).
func writePlatformArtifact(t *testing.T, version common.GameVersion, c dto.Collection, metaPlatform string) string {
	t.Helper()
	opts := testTextArtifactOptions(version)
	if metaPlatform != "" {
		opts.Platform = metaPlatform
	}
	raw, err := jsonfmt.JSONFormatter{}.MarshalOptions(c, opts)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	path := filepath.Join(tempdir.TempDir(t), "platform.json")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	return path
}

// coverageOf procura a cobertura de uma plataforma no resumo.
func coverageOf(summary dto.ImportSummary, platform string) (dto.ImportPlatformCoverage, bool) {
	for _, c := range summary.Platforms {
		if c.Platform == platform {
			return c, true
		}
	}
	return dto.ImportPlatformCoverage{}, false
}

func TestImportPlatformMixedVersionsErrors(t *testing.T) {
	c := dto.Collection{
		"ffx_entry": dto.FileEntry{
			Metadata: dto.Metadata{Key: "ffx/event/obj_ps3/aa/aa0000/aa0000.bin", ID: "ffx_entry"},
			Rows: []dto.TextRow{
				platformRow(common.GameVersionFFX, "ffx/event/obj_ps3/aa/aa0000/aa0000.bin", 0, "", "steam", "us", "Alpha", "Alfa"),
			},
		},
		"ffx2_entry": dto.FileEntry{
			Metadata: dto.Metadata{Key: "ffx2/event/obj_ps3/bb/bb0000/bb0000.bin", ID: "ffx2_entry"},
			Rows: []dto.TextRow{
				platformRow(common.GameVersionFFX2, "ffx2/event/obj_ps3/bb/bb0000/bb0000.bin", 0, "", "steam", "us", "Bravo", "Bravos"),
			},
		},
	}
	path := writePlatformArtifact(t, common.GameVersionFFX2, c, "")
	env := newSvcTestEnv("", common.PlatformSteam, common.GameVersionFFX2, true)
	if _, err := NewMetadataServiceForEnv(env, nil).PreviewImport(path, common.GameVersionFFX2); err == nil ||
		!strings.Contains(err.Error(), "escopos incompatíveis") {
		t.Fatalf("mistura ffx/ffx2 deveria falhar com escopos incompatíveis, veio %v", err)
	}
}

func TestImportPlatformOnlyActiveApplies(t *testing.T) {
	const id = "zev001"
	svc, metaKey := seedPlatformImport(t, common.PlatformPS3, common.GameVersionFFX2, id,
		[]string{"Alpha line", "Bravo line"})

	c := dto.Collection{id: dto.FileEntry{
		Metadata: dto.Metadata{Key: metaKey, ID: id},
		Rows: []dto.TextRow{
			platformRow(common.GameVersionFFX2, metaKey, 0, "", "steam", "us", "Alpha line", "STEAM-A"),
			platformRow(common.GameVersionFFX2, metaKey, 0, "", "ps3", "us", "Alpha line", "PS3-A"),
			platformRow(common.GameVersionFFX2, metaKey, 1, "", "steam", "us", "Bravo line", "STEAM-B"),
			platformRow(common.GameVersionFFX2, metaKey, 1, "", "ps3", "us", "Bravo line", "PS3-B"),
		},
	}}
	path := writePlatformArtifact(t, common.GameVersionFFX2, c, "x360")

	summary, err := svc.PreviewImport(path, common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if len(summary.Errors) != 0 {
		t.Fatalf("erros: %v", summary.Errors)
	}
	if summary.Platform != "ps3" {
		t.Fatalf("Platform = %q, queria ps3", summary.Platform)
	}
	if summary.ChangedTexts != 2 {
		t.Fatalf("changed=%d, queria 2 (só as rows ps3)", summary.ChangedTexts)
	}
	if c, ok := coverageOf(summary, "steam"); !ok || c.Rows != 2 || c.Applied != 0 || c.Skipped != 2 {
		t.Fatalf("cobertura steam = %+v (ok=%v)", c, ok)
	}
	if c, ok := coverageOf(summary, "ps3"); !ok || c.Rows != 2 || c.Applied != 2 || c.Skipped != 0 {
		t.Fatalf("cobertura ps3 = %+v (ok=%v)", c, ok)
	}
	if _, ok := coverageOf(summary, "x360"); ok {
		t.Fatalf("x360 só no metadata não pode aparecer na cobertura: %+v", summary.Platforms)
	}

	env := envWithMods(t, svc.env(), true)
	svc = NewMetadataServiceForEnv(env, nil)
	if _, err := svc.ImportFile(path, common.GameVersionFFX2); err != nil {
		t.Fatalf("import: %v", err)
	}
	strs, err := event.ReadLocalizedEventStringsFrom(env, id, common.GameVersionFFX2, common.SourceMods)
	if err != nil {
		t.Fatalf("reler mods/: %v", err)
	}
	if got := strs[0].GetLocalizedString(common.DefaultLocalization); got != "PS3-A" {
		t.Fatalf("mods/ row 0 = %q, queria PS3-A", got)
	}
	if got := strs[1].GetLocalizedString(common.DefaultLocalization); got != "PS3-B" {
		t.Fatalf("mods/ row 1 = %q, queria PS3-B", got)
	}
}

func TestImportPlatformActiveWithoutRowsErrors(t *testing.T) {
	const id = "zev001"
	svc, metaKey := seedPlatformImport(t, common.PlatformPS3, common.GameVersionFFX2, id,
		[]string{"Alpha line"})

	cfg := svc.env().Config()
	cfg.Platform = common.PlatformNSW
	svcNSW := NewMetadataServiceForEnv(common.NewEnv(cfg), nil)

	c := dto.Collection{id: dto.FileEntry{
		Metadata: dto.Metadata{Key: metaKey, ID: id},
		Rows: []dto.TextRow{
			platformRow(common.GameVersionFFX2, metaKey, 0, "", "steam", "us", "Alpha line", "STEAM-A"),
			platformRow(common.GameVersionFFX2, metaKey, 0, "", "ps3", "us", "Alpha line", "PS3-A"),
		},
	}}
	path := writePlatformArtifact(t, common.GameVersionFFX2, c, "")

	summary, err := svcNSW.PreviewImport(path, common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if len(summary.Errors) != 1 {
		t.Fatalf("erros=%v, queria 1 (nenhuma linha x360)", summary.Errors)
	}
	msg := summary.Errors[0]
	if !strings.Contains(msg, "nsw") || !strings.Contains(msg, "steam") || !strings.Contains(msg, "ps3") {
		t.Fatalf("erro %q deveria listar a ativa e as plataformas presentes", msg)
	}
	if summary.ChangedTexts != 0 {
		t.Fatalf("changed=%d, queria 0", summary.ChangedTexts)
	}
}

func TestImportPlatformCommonAppliesWhenIdentityAndHashMatch(t *testing.T) {
	const id = "zev001"
	svc, metaKey := seedPlatformImport(t, common.PlatformPS3, common.GameVersionFFX2, id,
		[]string{"Alpha line"})

	c := dto.Collection{id: dto.FileEntry{
		Metadata: dto.Metadata{Key: metaKey, ID: id},
		Rows: []dto.TextRow{
			platformRow(common.GameVersionFFX2, metaKey, 0, "", PlatformCommon, "us", "Alpha line", "COMMON-A"),
		},
	}}
	path := writePlatformArtifact(t, common.GameVersionFFX2, c, "")

	summary, err := svc.PreviewImport(path, common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if len(summary.Errors) != 0 {
		t.Fatalf("erros: %v", summary.Errors)
	}
	if summary.ChangedTexts != 1 {
		t.Fatalf("changed=%d, queria 1", summary.ChangedTexts)
	}
	if c, ok := coverageOf(summary, PlatformCommon); !ok || !c.Common || c.Rows != 1 || c.Applied != 1 {
		t.Fatalf("cobertura common = %+v (ok=%v)", c, ok)
	}
}

func TestImportPlatformCommonHashConflict(t *testing.T) {
	const id = "zev001"
	svc, metaKey := seedPlatformImport(t, common.PlatformPS3, common.GameVersionFFX2, id,
		[]string{"Alpha line", "Bravo line"})

	conflict := platformRow(common.GameVersionFFX2, metaKey, 0, "", PlatformCommon, "us", "Alpha line", "COMMON-A")
	conflict.Key = strings.Replace(conflict.Key, textkey.ContentHash("Alpha line"), textkey.ContentHash("Outro texto"), 1)
	c := dto.Collection{id: dto.FileEntry{
		Metadata: dto.Metadata{Key: metaKey, ID: id},
		Rows: []dto.TextRow{
			conflict,
			platformRow(common.GameVersionFFX2, metaKey, 1, "", "ps3", "us", "Bravo line", "PS3-B"),
		},
	}}
	path := writePlatformArtifact(t, common.GameVersionFFX2, c, "")

	summary, err := svc.PreviewImport(path, common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	cov, ok := coverageOf(summary, PlatformCommon)
	if !ok || cov.Conflicts != 1 || cov.Applied != 0 {
		t.Fatalf("cobertura common = %+v (ok=%v)", cov, ok)
	}
	found := false
	for _, s := range summary.Skipped {
		if strings.Contains(s.Reason, "xxh64") {
			found = true
		}
	}
	if !found {
		t.Fatalf("conflito common não reportado: %+v", summary.Skipped)
	}
}

func TestImportPlatformCommonMissingIdentity(t *testing.T) {
	const id = "zev001"
	svc, metaKey := seedPlatformImport(t, common.PlatformPS3, common.GameVersionFFX2, id,
		[]string{"Alpha line", "Bravo line"})

	// Identidade que não existe no pristine: order 99.
	orphan := platformRow(common.GameVersionFFX2, metaKey, 99, "", PlatformCommon, "us", "Alpha line", "COMMON-A")
	c := dto.Collection{id: dto.FileEntry{
		Metadata: dto.Metadata{Key: metaKey, ID: id},
		Rows: []dto.TextRow{
			orphan,
			platformRow(common.GameVersionFFX2, metaKey, 1, "", "ps3", "us", "Bravo line", "PS3-B"),
		},
	}}
	path := writePlatformArtifact(t, common.GameVersionFFX2, c, "")

	summary, err := svc.PreviewImport(path, common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	cov, ok := coverageOf(summary, PlatformCommon)
	if !ok || cov.Skipped != 1 || cov.Applied != 0 {
		t.Fatalf("cobertura common = %+v (ok=%v)", cov, ok)
	}
	found := false
	for _, s := range summary.Skipped {
		if strings.Contains(s.Reason, "identidade ausente") {
			found = true
		}
	}
	if !found {
		t.Fatalf("pulo common não reportado: %+v", summary.Skipped)
	}
}

// common no artefato mas sem identidade no pristine: ignora com aviso, sem
// erro de escopo (não há linha da ativa, mas o artefato tem common que não
// casa nesta plataforma — não se escolhe outra plataforma).
func TestImportPlatformCommonMissingOnlyIgnored(t *testing.T) {
	const id = "zev001"
	svc, metaKey := seedPlatformImport(t, common.PlatformPS3, common.GameVersionFFX2, id,
		[]string{"Alpha line"})

	orphan := platformRow(common.GameVersionFFX2, metaKey, 99, "", PlatformCommon, "us", "Alpha line", "COMMON-A")
	c := dto.Collection{id: dto.FileEntry{
		Metadata: dto.Metadata{Key: metaKey, ID: id},
		Rows:     []dto.TextRow{orphan},
	}}
	path := writePlatformArtifact(t, common.GameVersionFFX2, c, "")

	summary, err := svc.PreviewImport(path, common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if len(summary.Errors) != 0 {
		t.Fatalf("common ausente não pode virar erro de escopo: %v", summary.Errors)
	}
	if summary.ChangedTexts != 0 {
		t.Fatalf("changed=%d, queria 0", summary.ChangedTexts)
	}
	if cov, ok := coverageOf(summary, PlatformCommon); !ok || cov.Skipped != 1 || cov.Applied != 0 {
		t.Fatalf("cobertura common = %+v (ok=%v)", cov, ok)
	}
	found := false
	for _, s := range summary.Skipped {
		if strings.Contains(s.Reason, "identidade ausente") {
			found = true
		}
	}
	if !found {
		t.Fatalf("pulo common não reportado: %+v", summary.Skipped)
	}
}
