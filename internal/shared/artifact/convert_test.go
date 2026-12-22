package formatters_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	formatters "ffresources/internal/shared/artifact"
	_ "ffresources/internal/shared/artifact/po"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	"ffresources/internal/shared/textkey"
	"ffresources/testdata/ffx/tempdir"
)

// writeSampleArtifact grava o sample como JSON v4 (a escrita atual) e
// devolve o caminho — ponto de partida dos testes de conversão.
func writeSampleArtifact(t *testing.T, dir string) string {
	t.Helper()
	f, ok := formatters.Get("json")
	if !ok {
		t.Fatal("formatter json não registrado")
	}
	path := filepath.Join(dir, "events.json")
	if _, err := formatters.NewWriter(f, artifactSample(), path, nil).Write(); err != nil {
		t.Fatalf("write sample: %v", err)
	}
	return path
}

func hasWarning(plan formatters.ConvertPlan, substr string) bool {
	for _, w := range plan.Warnings {
		if strings.Contains(w, substr) {
			return true
		}
	}
	return false
}

func TestConvertJSONToCSVPlanAndRoundTrip(t *testing.T) {
	dir := tempdir.TempDir(t)
	src := writeSampleArtifact(t, dir)

	plan, err := formatters.ProbeConvertFile(src, "csv", formatters.DefaultOptions())
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if plan.FromFormat != "json" || plan.FromVersion != 4 || plan.ToFormat != "csv" || plan.ToVersion != 4 {
		t.Fatalf("versões do plano: %+v", plan)
	}
	if plan.Entries != 1 || plan.Rows != 2 {
		t.Fatalf("contagens: entries=%d rows=%d", plan.Entries, plan.Rows)
	}
	if strings.Join(plan.Languages, ",") != "jp,us" {
		t.Fatalf("idiomas: %v", plan.Languages)
	}
	if filepath.Ext(plan.Output) != ".csv" || plan.Overwritten {
		t.Fatalf("destino: %+v", plan)
	}
	// A origem já é v4: todas as rows têm gtk1, sem aviso de upgrade.
	if hasWarning(plan, "sem gtk1") {
		t.Fatalf("não esperado aviso de gtk1 para origem v4: %v", plan.Warnings)
	}

	res, err := formatters.ConvertFile(src, "csv", formatters.DefaultOptions(), false)
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	if res.Plan.Output != plan.Output {
		t.Fatalf("saída: %q != %q", res.Plan.Output, plan.Output)
	}
	cf, _ := formatters.Get("csv")
	got, err := formatters.NewReader(cf, res.Plan.Output).Read()
	if err != nil {
		t.Fatalf("read csv convertido: %v", err)
	}
	entry := got["azit0000"]
	if len(entry.Rows) != 2 || entry.Rows[1].Text["us"] != "Frase com, vírgula e \"aspas\"" {
		t.Fatalf("rows do CSV convertido: %+v", entry.Rows)
	}
}

func TestConvertSameVersionSameFormatBlocked(t *testing.T) {
	dir := tempdir.TempDir(t)
	src := writeSampleArtifact(t, dir)
	before, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}

	// Mesma versão (v3) + mesmo formato não é conversão: probe e escrita
	// recusam, e o arquivo fica intacto mesmo com overwrite=true.
	if _, err := formatters.ProbeConvertFile(src, "json", formatters.DefaultOptions()); err == nil || !strings.Contains(err.Error(), "nada para converter") {
		t.Fatalf("probe v3->v3 deveria bloquear, veio: %v", err)
	}
	if _, err := formatters.ConvertFile(src, "json", formatters.DefaultOptions(), true); err == nil || !strings.Contains(err.Error(), "nada para converter") {
		t.Fatalf("convert v3->v3 deveria bloquear, veio: %v", err)
	}
	raw, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != string(before) {
		t.Fatal("arquivo foi alterado num bloqueio que deveria ser puro")
	}
}

func TestConvertLegacySameFormatUpgradesInPlace(t *testing.T) {
	dir := tempdir.TempDir(t)
	src := filepath.Join(dir, "legacy.json")
	v1 := `{"ev":{"metadata":{"key":"k","row_count":1,"id":"ev"},"rows":[{"index":0,"text":{"us":"Hello"},"hash":{"us":"abc"}}]}}`
	if err := os.WriteFile(src, []byte(v1), 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := formatters.ConvertFile(src, "json", formatters.DefaultOptions(), true)
	if err != nil {
		t.Fatalf("upgrade v1 no lugar: %v", err)
	}
	if res.Plan.Output != src || res.Plan.FromVersion != 1 {
		t.Fatalf("plano: %+v", res.Plan)
	}
	if !hasWarning(res.Plan, "regravada como v4 (origem v1)") {
		t.Fatalf("esperado aviso de upgrade: %v", res.Plan.Warnings)
	}
	raw, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"format_version": 4`) {
		t.Fatalf("v1 deveria virar v3 no mesmo arquivo: %.200s", raw)
	}
}

func TestConvertOverwriteGuard(t *testing.T) {
	dir := tempdir.TempDir(t)
	src := writeSampleArtifact(t, dir)

	if _, err := formatters.ConvertFile(src, "csv", formatters.DefaultOptions(), false); err != nil {
		t.Fatalf("primeira conversão: %v", err)
	}
	_, err := formatters.ConvertFile(src, "csv", formatters.DefaultOptions(), false)
	if !errors.Is(err, formatters.ErrConvertOutputExists) {
		t.Fatalf("esperado ErrConvertOutputExists, veio: %v", err)
	}
	if _, err := formatters.ConvertFile(src, "csv", formatters.DefaultOptions(), true); err != nil {
		t.Fatalf("com confirmação: %v", err)
	}
	plan, err := formatters.ProbeConvertFile(src, "csv", formatters.DefaultOptions())
	if err != nil || !plan.Overwritten {
		t.Fatalf("probe deveria marcar overwritten: %+v %v", plan, err)
	}
}

func TestConvertToPOWarnsExtraLanguages(t *testing.T) {
	dir := tempdir.TempDir(t)
	src := writeSampleArtifact(t, dir)

	plan, err := formatters.ProbeConvertFile(src, "po", formatters.DefaultOptions())
	if err != nil {
		t.Fatalf("probe po: %v", err)
	}
	if !hasWarning(plan, "PO traduz só o par") {
		t.Fatalf("esperado aviso de PO: %v", plan.Warnings)
	}
	if _, err := formatters.ConvertFile(src, "po", formatters.DefaultOptions(), false); err != nil {
		t.Fatalf("convert po: %v", err)
	}
}

func TestConvertLegacyV1JSON(t *testing.T) {
	dir := tempdir.TempDir(t)
	src := filepath.Join(dir, "legacy.json")
	v1 := `{"ev":{"metadata":{"key":"k","row_count":1,"id":"ev"},"rows":[{"index":0,"text":{"us":"Hello"},"hash":{"us":"abc"}}]}}`
	if err := os.WriteFile(src, []byte(v1), 0o644); err != nil {
		t.Fatalf("fixture v1: %v", err)
	}

	plan, err := formatters.ProbeConvertFile(src, "strings", formatters.DefaultOptions())
	if err != nil {
		t.Fatalf("probe v1: %v", err)
	}
	if plan.FromVersion != 1 {
		t.Fatalf("detector deveria reportar v1, veio %d", plan.FromVersion)
	}
	if !hasWarning(plan, "origem legada v1") {
		t.Fatalf("esperado aviso de legado: %v", plan.Warnings)
	}
	res, err := formatters.ConvertFile(src, "strings", formatters.DefaultOptions(), false)
	if err != nil {
		t.Fatalf("convert v1->strings: %v", err)
	}
	if filepath.Ext(res.Plan.Output) != ".strings" {
		t.Fatalf("destino: %q", res.Plan.Output)
	}
}

func TestConvertStringsV2ToV4InPlace(t *testing.T) {
	dir := tempdir.TempDir(t)
	src := filepath.Join(dir, "ev001.strings")
	// Artefato .strings v2 escrito à mão: header version=2 com par
	// declarado, linhas us (fonte) e br (alvo).
	raw := "/*key=ffx/events/ev001/ev001.bin row_count=1 version=2 source=us target=br*/\n" +
		"ev001:0:us║$" + hash.Sum64Hex("Hello") + " = Hello\n" +
		"ev001:0:br║$" + hash.Sum64Hex("Ola") + " = Ola\n"
	if err := os.WriteFile(src, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}

	// Versão anterior no mesmo formato PODE converter: upgrade no lugar.
	plan, err := formatters.ProbeConvertFile(src, "strings", formatters.DefaultOptions())
	if err != nil {
		t.Fatalf("probe strings v2: %v", err)
	}
	if plan.FromVersion != 2 {
		t.Fatalf("detector deveria reportar v2, veio %d", plan.FromVersion)
	}
	if plan.Output != src || !plan.Overwritten {
		t.Fatalf("upgrade no lugar deveria mirar o próprio arquivo: %+v", plan)
	}
	if !hasWarning(plan, "regravada como v4 (origem v2)") {
		t.Fatalf("esperado aviso de upgrade: %v", plan.Warnings)
	}
	if _, err := formatters.ConvertFile(src, "strings", formatters.DefaultOptions(), false); !errors.Is(err, formatters.ErrConvertOutputExists) {
		t.Fatalf("sem confirmação deveria recusar, veio: %v", err)
	}

	if _, err := formatters.ConvertFile(src, "strings", formatters.DefaultOptions(), true); err != nil {
		t.Fatalf("upgrade v2->v3: %v", err)
	}
	out, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "version=4") {
		t.Fatalf("arquivo deveria ter virado v4 no lugar:\n%.300s", out)
	}
}

func TestConvertCSVV1VersionDetected(t *testing.T) {
	dir := tempdir.TempDir(t)
	src := filepath.Join(dir, "legacy.csv")
	// Header v1 (source/target como texto no meio) + uma row us.
	csv := "key,id,name,index,lang,hash,text,source,target,divergent\n" +
		"k,ev,,0,us,$abc123,Hello,Hello,,false\n"
	if err := os.WriteFile(src, []byte(csv), 0o644); err != nil {
		t.Fatal(err)
	}

	plan, err := formatters.ProbeConvertFile(src, "json", formatters.DefaultOptions())
	if err != nil {
		t.Fatalf("probe csv v1: %v", err)
	}
	if plan.FromVersion != 1 {
		t.Fatalf("detector CSV deveria reportar v1, veio %d", plan.FromVersion)
	}
	if !hasWarning(plan, "origem legada v1") {
		t.Fatalf("esperado aviso de legado: %v", plan.Warnings)
	}
	res, err := formatters.ConvertFile(src, "json", formatters.DefaultOptions(), false)
	if err != nil {
		t.Fatalf("convert csv v1->json: %v", err)
	}
	if filepath.Ext(res.Plan.Output) != ".json" {
		t.Fatalf("destino: %q", res.Plan.Output)
	}
}

// writePOV1 grava um PO legado (v1): header sem X-Format-Version, com o
// par us->br declarado e uma entrada.
func writePOV1(t *testing.T, path string) {
	t.Helper()
	raw := "msgid \"\"\n" +
		"msgstr \"\"\n" +
		"\"X-Source-Language: us\\n\"\n" +
		"\"X-Target-Language: br\\n\"\n" +
		"\n" +
		"#. import: {\"file\":\"ffx/events/ev001/ev001.bin\",\"name\":\"ev001\",\"index\":0,\"lang\":\"us\",\"hash\":\"$abc\"}\n" +
		"#: ffx/events/ev001/ev001.bin:0\n" +
		"msgid \"Hello\"\n" +
		"msgstr \"Ola\"\n"
	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestConvertPOV1ToV4InPlace(t *testing.T) {
	dir := tempdir.TempDir(t)
	src := filepath.Join(dir, "battletext.po")
	writePOV1(t, src)

	// Mesmo formato, versão anterior: upgrade no lugar para PO v3.
	plan, err := formatters.ProbeConvertFile(src, "po", formatters.DefaultOptions())
	if err != nil {
		t.Fatalf("probe po v1: %v", err)
	}
	if plan.FromVersion != 1 {
		t.Fatalf("PO sem X-Format-Version deveria detectar v1, veio %d", plan.FromVersion)
	}
	if plan.Output != src || !plan.Overwritten {
		t.Fatalf("destino deveria ser o próprio .po: %+v", plan)
	}
	if !hasWarning(plan, "regravada como v4 (origem v1)") {
		t.Fatalf("esperado aviso de upgrade: %v", plan.Warnings)
	}

	res, err := formatters.ConvertFile(src, "po", formatters.DefaultOptions(), true)
	if err != nil {
		t.Fatalf("upgrade po v1->v3: %v", err)
	}
	if res.Plan.Output != src {
		t.Fatalf("saída: %q", res.Plan.Output)
	}
	out, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "X-Format-Version: 4") {
		t.Fatalf("arquivo deveria ter virado PO v3 no lugar:\n%.300s", out)
	}
}

func TestConvertCanonicalNameAddsPairAndPlatform(t *testing.T) {
	dir := tempdir.TempDir(t)
	src := filepath.Join(dir, "battletext_all_localizations_ffx.po")
	writePOV1(t, src)
	opts := formatters.DefaultOptions()
	opts.Platform = "win32" // normaliza para steam na convenção

	plan, err := formatters.ProbeConvertFile(src, "po", opts)
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	want := filepath.Join(dir, "battletext_all_localizations_US_BR_ffx_steam.po")
	if plan.Output != want {
		t.Fatalf("nome canônico v3: %q != %q", plan.Output, want)
	}
	if plan.Overwritten {
		t.Fatal("destino canônico ainda não existe; não deveria marcar overwritten")
	}

	res, err := formatters.ConvertFile(src, "po", opts, false)
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	out, err := os.ReadFile(res.Plan.Output)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "X-Format-Version: 4") {
		t.Fatalf("destino canônico deveria ser PO v4:\n%.300s", out)
	}
	// O legado fica intacto ao lado do canônico.
	legacy, _ := os.ReadFile(src)
	if strings.Contains(string(legacy), "X-Format-Version") {
		t.Fatal("arquivo legado foi alterado na conversão para o nome canônico")
	}

	// Cross-format com nome canônico: par + plataforma do perfil.
	plan2, err := formatters.ProbeConvertFile(src, "strings", func() formatters.Options {
		o := formatters.DefaultOptions()
		o.Platform = "ps3"
		return o
	}())
	if err != nil {
		t.Fatalf("probe cross: %v", err)
	}
	if want2 := filepath.Join(dir, "battletext_all_localizations_US_BR_ffx_ps3.strings"); plan2.Output != want2 {
		t.Fatalf("nome canônico cross-format: %q != %q", plan2.Output, want2)
	}
}

func TestConvertPlatformOverrideWins(t *testing.T) {
	dir := tempdir.TempDir(t)
	src := filepath.Join(dir, "battletext_all_localizations_ffx.po")
	writePOV1(t, src)

	// PO não declara plataforma: o perfil (aba ativa) daria ps3.
	opts := formatters.DefaultOptions()
	opts.Platform = "ps3"
	plan, err := formatters.ProbeConvertFile(src, "po", opts)
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if !strings.HasSuffix(plan.Output, "_ps3.po") || plan.Platform != "ps3" {
		t.Fatalf("perfil deveria dar ps3: %+v", plan)
	}

	// Escolha do usuário no select vence o perfil.
	opts.PlatformOverride = "steam"
	plan, err = formatters.ProbeConvertFile(src, "po", opts)
	if err != nil {
		t.Fatalf("probe override: %v", err)
	}
	if !strings.HasSuffix(plan.Output, "_steam.po") {
		t.Fatalf("override deveria dar steam: %q", plan.Output)
	}
	if plan.Platform != "steam" {
		t.Fatalf("plano deveria reportar a plataforma efetiva: %+v", plan)
	}

	// E vence também a declarada no documento.
	jsonSrc := writeSampleArtifact(t, dir)
	opts = formatters.DefaultOptions()
	opts.PlatformOverride = "nsw"
	plan, err = formatters.ProbeConvertFile(jsonSrc, "csv", opts)
	if err != nil {
		t.Fatalf("probe json: %v", err)
	}
	if plan.Platform != "nsw" {
		t.Fatalf("override deveria vencer a declarada: %+v", plan)
	}
}

func TestConvertCanonicalNameIdempotentInPlace(t *testing.T) {
	dir := tempdir.TempDir(t)
	src := filepath.Join(dir, "battletext_all_localizations_US_BR_ffx_steam.po")
	writePOV1(t, src)
	opts := formatters.DefaultOptions()
	opts.Platform = "steam"

	plan, err := formatters.ProbeConvertFile(src, "po", opts)
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if plan.Output != src {
		t.Fatalf("nome já canônico deveria ficar no lugar: %q != %q", plan.Output, src)
	}
	if !plan.Overwritten {
		t.Fatal("upgrade no lugar deveria marcar overwritten")
	}
}

func TestConvertRejectsBadFormats(t *testing.T) {
	dir := tempdir.TempDir(t)
	src := writeSampleArtifact(t, dir)

	if _, err := formatters.ProbeConvertFile(src, "yaml", formatters.DefaultOptions()); err == nil {
		t.Fatal("destino yaml deveria falhar")
	}
	txt := filepath.Join(dir, "nota.txt")
	if err := os.WriteFile(txt, []byte("oi"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := formatters.ProbeConvertFile(txt, "json", formatters.DefaultOptions()); err == nil {
		t.Fatal("origem .txt deveria falhar")
	}
	if _, err := formatters.ProbeConvertFile(filepath.Join(dir, "missing.json"), "csv", formatters.DefaultOptions()); err == nil {
		t.Fatal("arquivo ausente deveria falhar")
	}
}

// --- lote ---

// batchItem busca o item de um input no plano/resultado.
func batchItem(items []formatters.ConvertBatchItem, input string) (formatters.ConvertBatchItem, bool) {
	for _, it := range items {
		if it.Input == input {
			return it, true
		}
	}
	return formatters.ConvertBatchItem{}, false
}

// writeV1JSONBatch grava um JSON v1 mínimo com um texto us.
func writeV1JSONBatch(t *testing.T, path, text string) {
	t.Helper()
	v1 := `{"ev":{"metadata":{"key":"k","row_count":1,"id":"ev"},"rows":[{"index":0,"text":{"us":"` + text + `"},"hash":{"us":"abc"}}]}}`
	if err := os.WriteFile(path, []byte(v1), 0o644); err != nil {
		t.Fatal(err)
	}
}

// writeCSVBatch grava um CSV v4 (escrita atual) com um texto us.
func writeCSVBatch(t *testing.T, path, text string) {
	t.Helper()
	f, ok := formatters.Get("csv")
	if !ok {
		t.Fatal("formatter csv não registrado")
	}
	c := dto.Collection{
		"ev": {
			Metadata: dto.Metadata{Key: "k", ID: "ev"},
			Rows: []dto.TextRow{
				{Index: 0, Source: text, Text: map[string]string{"us": text}},
			},
		},
	}
	c["ev"] = dto.FileEntry{Metadata: c["ev"].Metadata.WithRowCount(1), Rows: c["ev"].Rows}
	if _, err := formatters.NewWriter(f, c, path, formatters.DefaultOptions()).Write(); err != nil {
		t.Fatalf("write csv: %v", err)
	}
}

func TestConvertBatchDistinctOutputsAndDuplicateInput(t *testing.T) {
	dir := tempdir.TempDir(t)
	a := filepath.Join(dir, "a.json")
	b := filepath.Join(dir, "b.json")
	writeV1JSONBatch(t, a, "Hello")
	writeV1JSONBatch(t, b, "Other")

	res, err := formatters.ConvertBatch([]string{a, b, a}, "csv", formatters.DefaultOptions(), false)
	if err != nil {
		t.Fatalf("convert batch: %v", err)
	}
	if len(res.Items) != 2 {
		t.Fatalf("entrada duplicada deveria entrar uma vez: %+v", res.Items)
	}
	for _, p := range []string{a, b} {
		it, ok := batchItem(res.Items, p)
		if !ok || it.Status != formatters.ConvertItemConverted {
			t.Fatalf("item %s: %+v", p, it)
		}
		if _, err := os.Stat(it.Output); err != nil {
			t.Fatalf("saída ausente: %v", err)
		}
	}
}

func TestConvertBatchIdenticalContentDifferentFormatsDedupes(t *testing.T) {
	dir := tempdir.TempDir(t)
	js := filepath.Join(dir, "dup.json")
	cs := filepath.Join(dir, "dup.csv")
	writeV1JSONBatch(t, js, "Hello")
	writeCSVBatch(t, cs, "Hello")

	plan, err := formatters.ProbeConvertBatch([]string{js, cs}, "po", formatters.DefaultOptions())
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	converted, dup := 0, 0
	for _, it := range plan.Items {
		switch it.Status {
		case formatters.ConvertItemReady:
			converted++
		case formatters.ConvertItemDuplicate:
			dup++
		}
	}
	if converted != 1 || dup != 1 {
		t.Fatalf("esperado 1 ready + 1 duplicate: %+v", plan.Items)
	}

	res, err := formatters.ConvertBatch([]string{js, cs}, "po", formatters.DefaultOptions(), false)
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "dup.po")); err != nil {
		t.Fatalf("dup.po deveria existir uma vez: %v", err)
	}
	statuses := map[string]int{}
	for _, it := range res.Items {
		statuses[it.Status]++
	}
	if statuses[formatters.ConvertItemConverted] != 1 || statuses[formatters.ConvertItemDuplicate] != 1 {
		t.Fatalf("desfecho: %+v", res.Items)
	}
}

func TestConvertBatchConflictBlocksGroupOnly(t *testing.T) {
	dir := tempdir.TempDir(t)
	js := filepath.Join(dir, "dup.json")
	cs := filepath.Join(dir, "dup.csv")
	solo := filepath.Join(dir, "solo.json")
	writeV1JSONBatch(t, js, "Hello")
	writeCSVBatch(t, cs, "Different")
	writeV1JSONBatch(t, solo, "Solo")

	res, err := formatters.ConvertBatch([]string{js, cs, solo}, "po", formatters.DefaultOptions(), false)
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	for _, p := range []string{js, cs} {
		it, _ := batchItem(res.Items, p)
		if it.Status != formatters.ConvertItemConflict {
			t.Fatalf("esperado conflict para %s: %+v", p, it)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "dup.po")); !os.IsNotExist(err) {
		t.Fatalf("grupo em conflito não deveria gravar, stat: %v", err)
	}
	it, _ := batchItem(res.Items, solo)
	if it.Status != formatters.ConvertItemConverted {
		t.Fatalf("solo deveria converter apesar do conflito alheio: %+v", it)
	}
}

func TestConvertBatchBlockedCurrentAndUpgradesLegacy(t *testing.T) {
	dirA := tempdir.TempDir(t)
	dirB := tempdir.TempDir(t)
	current := writeSampleArtifact(t, dirA) // events.json v3
	legacy := filepath.Join(dirB, "legacy.json")
	writeV1JSONBatch(t, legacy, "Hello")
	before, _ := os.ReadFile(current)

	res, err := formatters.ConvertBatch([]string{current, legacy}, "json", formatters.DefaultOptions(), true)
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	it, _ := batchItem(res.Items, current)
	if it.Status != formatters.ConvertItemBlocked {
		t.Fatalf("v3 mesmo formato deveria bloquear por item: %+v", it)
	}
	it, _ = batchItem(res.Items, legacy)
	if it.Status != formatters.ConvertItemConverted {
		t.Fatalf("v1 mesmo formato deveria upgradar no lugar: %+v", it)
	}
	raw, _ := os.ReadFile(current)
	if string(raw) != string(before) {
		t.Fatal("arquivo bloqueado foi alterado")
	}
	raw, _ = os.ReadFile(legacy)
	if !strings.Contains(string(raw), `"format_version": 4`) {
		t.Fatalf("legado deveria ter virado v4: %.200s", raw)
	}
}

func TestConvertBatchDestAlreadyIdenticalSkips(t *testing.T) {
	dir := tempdir.TempDir(t)
	src := filepath.Join(dir, "src.json")
	dst := filepath.Join(dir, "src.csv")
	writeV1JSONBatch(t, src, "Hello")
	writeCSVBatch(t, dst, "Hello")
	before, _ := os.ReadFile(dst)

	plan, err := formatters.ProbeConvertBatch([]string{src}, "csv", formatters.DefaultOptions())
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	it, _ := batchItem(plan.Items, src)
	if it.Status != formatters.ConvertItemAlready {
		t.Fatalf("destino idêntico deveria ser already: %+v", it)
	}
	res, err := formatters.ConvertBatch([]string{src}, "csv", formatters.DefaultOptions(), false)
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	it, _ = batchItem(res.Items, src)
	if it.Status != formatters.ConvertItemAlready {
		t.Fatalf("desfecho: %+v", it)
	}
	raw, _ := os.ReadFile(dst)
	if string(raw) != string(before) {
		t.Fatal("destino idêntico foi regravado")
	}
}

func TestConvertBatchDestDifferentNeedsOverwrite(t *testing.T) {
	dir := tempdir.TempDir(t)
	src := filepath.Join(dir, "src.json")
	dst := filepath.Join(dir, "src.csv")
	writeV1JSONBatch(t, src, "Hello")
	writeCSVBatch(t, dst, "Different")
	before, _ := os.ReadFile(dst)

	res, err := formatters.ConvertBatch([]string{src}, "csv", formatters.DefaultOptions(), false)
	if err != nil {
		t.Fatalf("convert sem confirmação: %v", err)
	}
	it, _ := batchItem(res.Items, src)
	if it.Status != formatters.ConvertItemError || !strings.Contains(it.Error, "destino já existe") {
		t.Fatalf("esperado erro de destino existente: %+v", it)
	}
	raw, _ := os.ReadFile(dst)
	if string(raw) != string(before) {
		t.Fatal("destino foi alterado sem confirmação")
	}

	res, err = formatters.ConvertBatch([]string{src}, "csv", formatters.DefaultOptions(), true)
	if err != nil {
		t.Fatalf("convert com confirmação: %v", err)
	}
	it, _ = batchItem(res.Items, src)
	if it.Status != formatters.ConvertItemConverted {
		t.Fatalf("com confirmação deveria converter: %+v", it)
	}
}

// --- v4 ---

// v4SampleKey monta uma chave gtk1 válida para os testes de conversão.
func v4SampleKey(t *testing.T, locale, path string, order uint64) string {
	t.Helper()
	k := textkey.Key{
		Title: "FFX", Version: "ffx", Platform: "steam",
		Locale: textkey.CanonicalLocale(locale),
		Path:   path, Order: order,
		XXH64: hash.Sum64Hex("Hello"),
	}
	if err := k.Validate(); err != nil {
		t.Fatalf("chave do fixture: %v", err)
	}
	return k.String()
}

// v3 com SourceKey converte para v4 no mesmo formato: a chave antiga
// desaparece e a nova é gtk1.
func TestConvertV3ToV4DropsSourceKey(t *testing.T) {
	dir := tempdir.TempDir(t)
	src := filepath.Join(dir, "events.json")
	legacyKey := "0a75a91375b27d44#1|azit0000"
	c := dto.Collection{
		"azit0000": {
			Metadata: dto.Metadata{Key: "ffx/event/ev001.bin", ID: "azit0000"},
			Rows: []dto.TextRow{{
				Index: 0, Key: legacyKey,
				Text: map[string]string{"us": "Hello"},
				Hash: map[string]string{"us": hash.Sum64Hex("Hello")},
			}},
		},
	}
	f, _ := formatters.Get("json")
	v3opts := formatters.DefaultOptions()
	v3opts.WriteVersion = formatters.Version3
	if _, err := formatters.NewWriter(f, c, src, v3opts).Write(); err != nil {
		t.Fatalf("write v3: %v", err)
	}

	plan, err := formatters.ProbeConvertFile(src, "json", formatters.DefaultOptions())
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if plan.FromVersion != 3 || plan.ToVersion != 4 {
		t.Fatalf("plano: %+v", plan)
	}
	if _, err := formatters.ConvertFile(src, "json", formatters.DefaultOptions(), true); err != nil {
		t.Fatalf("convert: %v", err)
	}
	raw, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), legacyKey) {
		t.Fatalf("SourceKey antiga não pode sobreviver na v4:\n%s", raw)
	}
	if !strings.Contains(string(raw), `"format_version": 4`) || !strings.Contains(string(raw), "gtk1|") {
		t.Fatalf("saída deveria ser v4 com gtk1:\n%s", raw)
	}
	back, err := formatters.NewReader(f, src).Read()
	if err != nil {
		t.Fatalf("read v4: %v", err)
	}
	if _, err := textkey.Parse(back["azit0000"].Rows[0].Key); err != nil {
		t.Fatalf("chave relida não é gtk1: %q (%v)", back["azit0000"].Rows[0].Key, err)
	}
}

// O hook Options.RowKey decide a chave na conversão de origem legada.
func TestConvertV1ToV4WithRowKeyHook(t *testing.T) {
	dir := tempdir.TempDir(t)
	src := filepath.Join(dir, "legacy.json")
	writeV1JSONBatch(t, src, "Hello")
	custom := v4SampleKey(t, "us", "custom/hook.bin", 9)
	opts := formatters.DefaultOptions()
	opts.App = "FFX"
	opts.Version = "ffx"
	opts.RowKey = func(dto.FileEntry, dto.TextRow, string) (string, error) { return custom, nil }

	plan, err := formatters.ProbeConvertFile(src, "json", opts)
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if !hasWarning(plan, "hook RowKey do app") {
		t.Fatalf("esperado aviso do hook: %v", plan.Warnings)
	}
	if _, err := formatters.ConvertFile(src, "json", opts, true); err != nil {
		t.Fatalf("convert: %v", err)
	}
	raw, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"key": "`+custom+`"`) {
		t.Fatalf("hook não aplicado:\n%s", raw)
	}
}

// Formato DIFERENTE da origem mantém a política: a escrita é sempre a v4,
// qualquer que seja a versão lida.
func TestConvertV3JSONToCSVWritesV4(t *testing.T) {
	dir := tempdir.TempDir(t)
	src := filepath.Join(dir, "events.json")
	writeV3JSONFile(t, src)
	res, err := formatters.ConvertFile(src, "csv", formatters.DefaultOptions(), false)
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	if res.Plan.FromVersion != 3 || res.Plan.ToVersion != 4 {
		t.Fatalf("plano: %+v", res.Plan)
	}
	raw, err := os.ReadFile(res.Plan.Output)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(raw), "key,text,divergent") {
		t.Fatalf("CSV de destino deveria ser v4:\n%.200s", raw)
	}
}

// writeV3JSONFile grava um JSON v3 com uma row e SourceKey.
func writeV3JSONFile(t *testing.T, path string) {
	t.Helper()
	f, _ := formatters.Get("json")
	c := dto.Collection{
		"ev": {
			Metadata: dto.Metadata{Key: "ffx/event/ev001.bin", ID: "ev"},
			Rows: []dto.TextRow{{
				Index: 0, Key: "0a75a91375b27d44#0|ev",
				Text: map[string]string{"us": "Hello"},
				Hash: map[string]string{"us": hash.Sum64Hex("Hello")},
			}},
		},
	}
	opts := formatters.DefaultOptions()
	opts.WriteVersion = formatters.Version3
	if _, err := formatters.NewWriter(f, c, path, opts).Write(); err != nil {
		t.Fatalf("write v3: %v", err)
	}
}
