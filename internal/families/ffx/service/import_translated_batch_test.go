package services

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/interactions"
	"ffresources/internal/shared/dto"
	"ffresources/testdata/ffx/tempdir"
)

// setupTranslatedRoot aponta o TranslateLocation para um tmp e devolve a raiz
// (sem a subpasta text/).
func setupTranslatedRoot(t *testing.T, version common.GameVersion) string {
	t.Helper()
	tmp := tempdir.TempDir(t)
	root := filepath.Join(tmp, "translated")
	cfg := interactions.NewAppConfig()
	cfg.SetGameVersion(version)
	cfg.SetLocation("TranslateLocation", root)
	interactions.NewInteractionServiceWithConfig(cfg)
	return root
}

func writeTextFile(t *testing.T, path string, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestWalkTranslatedCandidatesAllFormatsShallow: a varredura do lote aceita os
// 5 formatos e ignora subpastas.
func TestWalkTranslatedCandidatesAllFormatsShallow(t *testing.T) {
	root := tempdir.TempDir(t)
	for _, name := range []string{"a.json", "b.strings", "c.csv", "d.xlsx", "e.po"} {
		writeTextFile(t, filepath.Join(root, name), "{}")
	}
	writeTextFile(t, filepath.Join(root, "sub", "f.json"), "{}")

	for _, tc := range []struct {
		format string
		want   string
	}{
		{"json", "a.json"},
		{"strings", "b.strings"},
		{"csv", "c.csv"},
		{"xlsx", "d.xlsx"},
		{"po", "e.po"},
	} {
		files, err := walkTranslatedCandidates(root, tc.format)
		if err != nil {
			t.Fatalf("walkTranslatedCandidates(%s): %v", tc.format, err)
		}
		if len(files) != 1 || files[0] != tc.want {
			t.Fatalf("%s = %v, esperado [%s] e sem sub/", tc.format, files, tc.want)
		}
	}
	files, err := walkTranslatedCandidates(root, "")
	if err != nil || len(files) != 0 {
		t.Fatalf("formato vazio = %v, %v; esperado nenhum arquivo", files, err)
	}
}

// TestDetectTranslatedFormatsShallow: detecta só a raiz text/, ignora
// subpastas.
func TestDetectTranslatedFormatsShallow(t *testing.T) {
	root := setupTranslatedRoot(t, common.GameVersionFFX)
	writeTextFile(t, filepath.Join(root, "text", "a.json"), "{}")
	writeTextFile(t, filepath.Join(root, "text", "b.po"), "msgid \"\"\nmsgstr \"\"\n")
	writeTextFile(t, filepath.Join(root, "text", "sub", "c.json"), "{}")

	formats, err := detectTranslatedFormats()
	if err != nil {
		t.Fatalf("detectTranslatedFormats: %v", err)
	}
	if len(formats) != 2 || formats[0].Format != "json" || formats[1].Format != "po" {
		t.Fatalf("formatos = %+v, esperado json+po", formats)
	}
	if formats[0].Files != 1 || formats[1].Files != 1 {
		t.Fatalf("contagem = %+v, esperado 1 json + 1 po (sub/ ignorada)", formats)
	}
}

// TestEnsureTranslatedDirsCreatesOnlyTextAndImages: cria text/ e images/,
// idempotente, sem subpastas por versão.
func TestEnsureTranslatedDirsCreatesOnlyTextAndImages(t *testing.T) {
	root := setupTranslatedRoot(t, common.GameVersionFFX)
	textDir := filepath.Join(root, "text")
	imageDir := filepath.Join(root, "images")
	if _, err := os.Stat(textDir); !os.IsNotExist(err) {
		t.Fatalf("text/ já existia: %v", err)
	}
	if err := EnsureTranslatedDirs(); err != nil {
		t.Fatalf("EnsureTranslatedDirs: %v", err)
	}
	if err := EnsureTranslatedDirs(); err != nil {
		t.Fatalf("EnsureTranslatedDirs (idempotente): %v", err)
	}
	if st, err := os.Stat(textDir); err != nil || !st.IsDir() {
		t.Fatalf("text/ não criado: %v", err)
	}
	if st, err := os.Stat(imageDir); err != nil || !st.IsDir() {
		t.Fatalf("images/ não criado: %v", err)
	}
}

// TestPreviewWithoutFormatOnlyDetects: sem formato, o preview não valida
// texto; devolve os formatos e o ImportTranslated exige a escolha.
func TestPreviewWithoutFormatOnlyDetects(t *testing.T) {
	root := setupTranslatedRoot(t, common.GameVersionFFX)
	writeTextFile(t, filepath.Join(root, "text", "a.json"), "{}")
	writeTextFile(t, filepath.Join(root, "text", "b.po"), "msgid \"\"\nmsgstr \"\"\n")

	svc := &MetadataService{}
	batch, err := svc.PreviewImportTranslated(common.GameVersionFFX, []string{"event"}, "")
	if err != nil {
		t.Fatalf("PreviewImportTranslated sem formato: %v", err)
	}
	if len(batch.AvailableFormats) != 2 {
		t.Fatalf("available_formats = %+v", batch.AvailableFormats)
	}
	if len(batch.Files) != 0 || batch.EntryCount != 0 || batch.ChangedTexts != 0 {
		t.Fatalf("preview sem formato não pode validar texto: %+v", batch)
	}
	if _, err := svc.ImportTranslated(common.GameVersionFFX, []string{"event"}, ""); err == nil {
		t.Fatal("ImportTranslated sem formato deveria falhar")
	}
}

// TestPreviewTranslatedPlatformMismatchErrors: no lote a regra de plataforma
// vale igual — artefato só com linhas steam, ativo ps3, vira erro do arquivo
// (nunca aplica outra plataforma por ausência).
func TestPreviewTranslatedPlatformMismatchErrors(t *testing.T) {
	root := setupTranslatedRoot(t, common.GameVersionFFX)
	prevRoot, prevMods := common.GameFilesRoot, common.ModsRoot()
	t.Cleanup(func() {
		common.SetGameFilesRoot(prevRoot)
		common.SetModsRoot(prevMods)
	})
	common.SetGameFilesRoot(tempdir.TempDir(t))
	common.SetModsRoot(filepath.Join(t.TempDir(), "mods"))

	prevPlatform := common.CurrentPlatform()
	t.Cleanup(func() { common.SetCurrentPlatform(prevPlatform) })

	seedEventsSynthetic(common.GameVersionFFX, "azit0000", []string{"Hello"})
	ensureEventSource(t, common.GameVersionFFX, "azit0000")

	// O artefato é gerado como se a plataforma de origem fosse steam...
	common.SetCurrentPlatform(common.PlatformSteam)
	writeTranslatedArtifact(t, filepath.Join(root, "text", "steam.json"),
		translatedTestCollection("Ola"), common.ArtifactOptions(nil))
	// ...e a ativa na hora do import é ps3: nenhuma linha ps3/common.
	common.SetCurrentPlatform(common.PlatformPS3)

	batch, err := NewMetadataService(nil).PreviewImportTranslated(
		common.GameVersionFFX, []string{"events"}, "json")
	if err != nil {
		t.Fatalf("PreviewImportTranslated: %v", err)
	}
	joined := strings.Join(batch.Errors, "\n")
	for _, want := range []string{"ps3", "steam"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("erro do lote sem %q: %s", want, joined)
		}
	}
	if batch.ChangedTexts != 0 {
		t.Fatalf("changed=%d, queria 0 (nada de outra plataforma)", batch.ChangedTexts)
	}
}

// TestCandidateMatchesVersion: artefato de outra versão é identificado para o
// filtro do lote (não é erro).
func TestCandidateMatchesVersion(t *testing.T) {
	ffx := translatedTestCollection("Ola")
	if !candidateMatchesVersion(ffx, common.GameVersionFFX) {
		t.Fatal("ffx deveria casar com FFX")
	}
	if candidateMatchesVersion(ffx, common.GameVersionFFX2) {
		t.Fatal("ffx não deveria casar com FFX-2")
	}
	ffx2 := dto.Collection{
		"azit0000": {
			Metadata: dto.Metadata{Key: "ffx2/event/obj_ps3/az/azit0000/azit0000.bin", ID: "azit0000"},
		},
	}
	if !candidateMatchesVersion(ffx2, common.GameVersionFFX2) {
		t.Fatal("ffx2 deveria casar com FFX-2")
	}
	if candidateMatchesVersion(ffx2, common.GameVersionFFX) {
		t.Fatal("ffx2 não deveria casar com FFX")
	}
}

// TestFilterCandidatesByVersion: o lote ignora artefatos das outras 3 versões.
func TestFilterCandidatesByVersion(t *testing.T) {
	ffx2 := dto.Collection{
		"azit0000": {
			Metadata: dto.Metadata{Key: "ffx2/event/obj_ps3/az/azit0000/azit0000.bin", ID: "azit0000"},
		},
	}
	candidates := []translatedArtifactCandidate{
		{Name: "ffx.json", Collection: translatedTestCollection("Ola")},
		{Name: "ffx2.json", Collection: ffx2},
	}
	kept, skipped := filterCandidatesByVersion(candidates, common.GameVersionFFX)
	if len(kept) != 1 || kept[0].Name != "ffx.json" || skipped != 1 {
		t.Fatalf("kept=%v skipped=%d, esperado só ffx.json e 1 ignorado", kept, skipped)
	}
}

// TestPreviewTranslatedIgnoresOtherTabsSilently: artefatos de outra versão e
// de expansão (Eternal Calm/Last Mission) são ignorados em silêncio — nada no
// quadro de avisos; o artefato da aba ativa continua no lote.
func TestPreviewTranslatedIgnoresOtherTabsSilently(t *testing.T) {
	root := setupTranslatedRoot(t, common.GameVersionFFX)
	prevRoot, prevMods := common.GameFilesRoot, common.ModsRoot()
	t.Cleanup(func() {
		common.SetGameFilesRoot(prevRoot)
		common.SetModsRoot(prevMods)
	})
	common.SetGameFilesRoot(tempdir.TempDir(t))
	common.SetModsRoot(filepath.Join(t.TempDir(), "mods"))

	seedEventsSynthetic(common.GameVersionFFX, "azit0000", []string{"Hello"})
	ensureEventSource(t, common.GameVersionFFX, "azit0000")
	writeTranslatedArtifact(t, filepath.Join(root, "text", "normal.json"),
		translatedTestCollection("Ola"), common.ArtifactOptions(nil))

	exp := translatedTestCollection("Ola")
	delete(exp, "azit0000")
	exp["scene1"] = dto.FileEntry{
		Metadata: dto.Metadata{Key: "ffx/event/obj_ps3/sc/scene1/scene1.bin", ID: "scene1"},
		Rows:     []dto.TextRow{{Index: 0, Source: "Hello", Target: "Ola"}},
	}
	writeTranslatedArtifact(t, filepath.Join(root, "text", "eternalcalm.json"),
		exp, common.ArtifactOptions(nil))

	other := dto.Collection{
		"azit0000": {
			Metadata: dto.Metadata{Key: "ffx2/event/obj_ps3/az/azit0000/azit0000.bin", ID: "azit0000"},
			Rows:     []dto.TextRow{{Index: 0, Source: "Hello", Target: "Ola"}},
		},
	}
	writeTranslatedArtifact(t, filepath.Join(root, "text", "ffx2.json"),
		other, common.ArtifactOptions(nil))

	batch, err := NewMetadataService(nil).PreviewImportTranslated(
		common.GameVersionFFX, []string{"events"}, "json")
	if err != nil {
		t.Fatalf("PreviewImportTranslated: %v", err)
	}
	if len(batch.Files) != 1 || batch.Files[0] != "normal.json" {
		t.Fatalf("files = %v, esperado só normal.json", batch.Files)
	}
	for _, w := range batch.Warnings {
		if strings.Contains(w, "outra versão") || strings.Contains(w, "Eternal Calm") {
			t.Fatalf("aviso de outra aba não deveria aparecer: %q", w)
		}
	}
}
