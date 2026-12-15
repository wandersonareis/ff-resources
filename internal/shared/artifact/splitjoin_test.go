package formatters_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	formatters "ffresources/internal/shared/artifact"
	_ "ffresources/internal/shared/artifact/json"
	_ "ffresources/internal/shared/artifact/strings"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	"ffresources/testdata/ffx/tempdir"
)

// splitParamsFFX espelha os hooks do app FFX (events <-> event).
func splitParamsFFX(upgrade bool) formatters.SplitJoinParams {
	return formatters.SplitJoinParams{
		Upgrade: upgrade,
		SingularBase: func(base string) string {
			if base == "events" {
				return "event"
			}
			return strings.Replace(base, "_events", "_event", 1)
		},
		PluralBase: func(base string) string {
			if base == "event" {
				return "events"
			}
			return strings.Replace(base, "_event", "_events", 1)
		},
	}
}

// splitSample monta um _all de 3 entradas com a MESMA frase repetida.
func splitSample() dto.Collection {
	text := "Frase repetida entre entradas"
	h := hash.Sum64Hex(text)
	c := dto.Collection{}
	for _, id := range []string{"azit0000", "bzit0001", "czit0002"} {
		entry := dto.FileEntry{
			Metadata: dto.Metadata{Key: "ffx/event/obj_ps3/az/" + id + "/" + id + ".bin", ID: id},
			Rows: []dto.TextRow{
				{Index: 0, Text: map[string]string{"us": text}, Hash: map[string]string{"us": h}},
				{Index: 1, Text: map[string]string{"us": "só em " + id}, Hash: map[string]string{"us": hash.Sum64Hex("só em " + id)}},
			},
		}
		entry.Metadata = entry.Metadata.WithRowCount(len(entry.Rows))
		c[id] = entry
	}
	return c
}

func writeSplitArtifact(t *testing.T, path, format string, c dto.Collection, opts formatters.Options) string {
	t.Helper()
	f, ok := formatters.Get(format)
	if !ok {
		t.Fatalf("formatter %s não registrado", format)
	}
	if _, err := formatters.NewWriter(f, c, path, opts).Write(); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	return path
}

func TestSplitJoinRoundTrip(t *testing.T) {
	dir := tempdir.TempDir(t)
	src := writeSplitArtifact(t,
		filepath.Join(dir, "events_all_localizations_US_BR_ffx_ps3.json"),
		"json", splitSample(), formatters.DefaultOptions())

	plan, err := formatters.ProbeSplitArtifacts([]string{src}, formatters.DefaultOptions(), splitParamsFFX(false))
	if err != nil {
		t.Fatalf("probe split: %v", err)
	}
	if len(plan.Items) != 1 || plan.Items[0].Status != formatters.SplitItemReady {
		t.Fatalf("plano inesperado: %+v", plan.Items)
	}
	item := plan.Items[0]
	wantDir := filepath.Join(dir, "events_all_localizations_US_BR_ffx_ps3")
	if item.OutputDir != wantDir {
		t.Fatalf("output_dir = %q, want %q", item.OutputDir, wantDir)
	}
	if len(item.Outputs) != 3 {
		t.Fatalf("outputs = %d, want 3", len(item.Outputs))
	}
	for _, w := range item.Warnings {
		if strings.Contains(w, "regravada como") {
			t.Fatalf("aviso de conversão vazou para o split: %q", w)
		}
	}
	for _, o := range item.Outputs {
		want := "event_" + o.EntryID + "_all_localizations_US_BR_ffx_ps3.json"
		if filepath.Base(o.Path) != want {
			t.Fatalf("nome separado = %q, want %q", filepath.Base(o.Path), want)
		}
	}

	done, err := formatters.SplitArtifacts([]string{src}, formatters.DefaultOptions(), splitParamsFFX(false), false)
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	for _, o := range done.Items[0].Outputs {
		if o.Status != formatters.SplitItemWritten {
			t.Fatalf("saída %s status=%s erro=%s", o.EntryID, o.Status, o.Error)
		}
		if _, err := os.Stat(o.Path); err != nil {
			t.Fatalf("arquivo separado ausente: %v", err)
		}
	}

	// Segunda leitura: tudo já separado igual -> already por item.
	again, err := formatters.ProbeSplitArtifacts([]string{src}, formatters.DefaultOptions(), splitParamsFFX(false))
	if err != nil {
		t.Fatalf("probe split 2: %v", err)
	}
	if again.Items[0].Status != formatters.SplitItemAlready {
		t.Fatalf("segundo probe status=%s, want already", again.Items[0].Status)
	}

	// Unir de volta (o _all original sai do caminho para a escrita ser real).
	if err := os.Remove(src); err != nil {
		t.Fatal(err)
	}
	var parts []string
	for _, o := range done.Items[0].Outputs {
		parts = append(parts, o.Path)
	}
	jp, err := formatters.ProbeJoinArtifacts(parts, formatters.DefaultOptions(), splitParamsFFX(false), "")
	if err != nil {
		t.Fatalf("probe join: %v", err)
	}
	if jp.Status != formatters.JoinStatusReady {
		t.Fatalf("join status=%s detalhe=%s", jp.Status, jp.Detail)
	}
	if filepath.Base(jp.Output) != "events_all_localizations_US_BR_ffx_ps3.json" {
		t.Fatalf("destino do join = %q", jp.Output)
	}
	if filepath.Dir(jp.Output) != dir {
		t.Fatalf("join deveria voltar para a pasta pai: %q", jp.Output)
	}
	if jp.Entries != 3 || jp.Rows != 6 {
		t.Fatalf("contagens do join: entries=%d rows=%d", jp.Entries, jp.Rows)
	}
	jr, err := formatters.JoinArtifacts(parts, formatters.DefaultOptions(), splitParamsFFX(false), "", false)
	if err != nil {
		t.Fatalf("join: %v", err)
	}
	if jr.Status != formatters.JoinStatusWritten {
		t.Fatalf("join resultado status=%s detalhe=%s", jr.Status, jr.Detail)
	}
	jf, _ := formatters.Get("json")
	got, _, err := formatters.ReadInfo(jf, jr.Output, formatters.DefaultOptions())
	if err != nil {
		t.Fatalf("lendo join: %v", err)
	}
	if len(got) != 3 || len(got["bzit0001"].Rows) != 2 {
		t.Fatalf("coleção reunida inesperada: %d entradas", len(got))
	}
}

func TestSplitDedupScope(t *testing.T) {
	dir := tempdir.TempDir(t)
	text := "Texto repetido para dedup"
	h := hash.Sum64Hex(text)
	entry := func(id string, rows int) dto.FileEntry {
		e := dto.FileEntry{Metadata: dto.Metadata{Key: "ffx/event/" + id, ID: id}}
		for i := 0; i < rows; i++ {
			e.Rows = append(e.Rows, dto.TextRow{
				Index: i,
				Text:  map[string]string{"us": text},
				Hash:  map[string]string{"us": h},
			})
		}
		return e
	}
	c := dto.Collection{"aaa0000": entry("aaa0000", 2), "bbb0001": entry("bbb0001", 1)}
	src := writeSplitArtifact(t, filepath.Join(dir, "events_all_localizations_US_BR_ffx_ps3.strings"),
		"strings", c, formatters.DefaultOptions())

	params := splitParamsFFX(false)
	done, err := formatters.SplitArtifacts([]string{src}, formatters.DefaultOptions(), params, false)
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	byID := map[string]string{}
	for _, o := range done.Items[0].Outputs {
		byID[o.EntryID] = o.Path
	}
	rawA, _ := os.ReadFile(byID["aaa0000"])
	rawB, _ := os.ReadFile(byID["bbb0001"])
	ref := "= $" + h
	// Separado: dedup só dentro do arquivo (aaa repete; bbb não precisa de ref).
	if !strings.Contains(string(rawA), ref) {
		t.Fatalf("arquivo aaa deveria ter ref interna:\n%s", rawA)
	}
	if strings.Contains(string(rawB), ref) {
		t.Fatalf("arquivo bbb não deveria ter ref cruzada:\n%s", rawB)
	}

	// Unindo com dedup: a repetição entre arquivos vira ref no destino único.
	jp, err := formatters.ProbeJoinArtifacts(
		[]string{byID["aaa0000"], byID["bbb0001"]},
		formatters.DefaultOptions(), params, "")
	if err != nil {
		t.Fatalf("probe join: %v", err)
	}
	if jp.Status != formatters.JoinStatusReady && jp.Status != formatters.JoinStatusAlready {
		t.Fatalf("join status=%s detalhe=%s", jp.Status, jp.Detail)
	}
	jr, err := formatters.JoinArtifacts(
		[]string{byID["aaa0000"], byID["bbb0001"]},
		formatters.DefaultOptions(), params, "", true)
	if err != nil {
		t.Fatalf("join: %v", err)
	}
	rawJ, _ := os.ReadFile(jr.Output)
	if !strings.Contains(string(rawJ), ref) {
		t.Fatalf("join dedupado deveria ter refs entre arquivos:\n%s", rawJ)
	}
}

func TestJoinConflictBlocksAll(t *testing.T) {
	dir := tempdir.TempDir(t)
	mk := func(name, text string) string {
		c := dto.Collection{"azit0000": {
			Metadata: dto.Metadata{Key: "ffx/event/azit0000", ID: "azit0000"},
			Rows:     []dto.TextRow{{Index: 0, Text: map[string]string{"us": text}, Hash: map[string]string{"us": hash.Sum64Hex(text)}}},
		}}
		return writeSplitArtifact(t, filepath.Join(dir, name), "json", c, formatters.DefaultOptions())
	}
	a := mk("event_azit0000_all_localizations_US_BR_ffx_ps3.json", "texto um")
	bDir := filepath.Join(dir, "outro")
	if err := os.MkdirAll(bDir, 0o755); err != nil {
		t.Fatal(err)
	}
	c2 := dto.Collection{"azit0000": {
		Metadata: dto.Metadata{Key: "ffx/event/azit0000", ID: "azit0000"},
		Rows:     []dto.TextRow{{Index: 0, Text: map[string]string{"us": "texto dois"}, Hash: map[string]string{"us": hash.Sum64Hex("texto dois")}}},
	}}
	b := writeSplitArtifact(t, filepath.Join(bDir, "event_azit0000_all_localizations_US_BR_ffx_ps3.json"),
		"json", c2, formatters.DefaultOptions())

	plan, err := formatters.ProbeJoinArtifacts([]string{a, b}, formatters.DefaultOptions(), splitParamsFFX(false), "")
	if err != nil {
		t.Fatalf("probe join: %v", err)
	}
	if plan.Status != formatters.JoinStatusConflict {
		t.Fatalf("status=%s, want conflict (detalhe=%s)", plan.Status, plan.Detail)
	}
	res, err := formatters.JoinArtifacts([]string{a, b}, formatters.DefaultOptions(), splitParamsFFX(false), "", true)
	if err != nil {
		t.Fatalf("join: %v", err)
	}
	if res.Status != formatters.JoinStatusConflict {
		t.Fatalf("resultado status=%s, want conflict", res.Status)
	}
	if _, err := os.Stat(res.Output); err == nil {
		t.Fatalf("conflito não deveria gravar: %s", res.Output)
	}
}

func TestGuardIncompatibleIgnored(t *testing.T) {
	dir := tempdir.TempDir(t)
	opts := formatters.DefaultOptions()
	opts.ArtifactKeyPrefixes = []string{"ffx", "ffx2", "lastmiss", "eternalcalm"}

	// Artefato do FF13 (chaves part1/...) num app FFX: ignorado sem detalhe.
	cFF13 := dto.Collection{"unit": {
		Metadata: dto.Metadata{Key: "part1/unit", ID: "unit"},
		Rows:     []dto.TextRow{{Index: 0, Key: "k0", Text: map[string]string{"us": "x"}}},
	}}
	foreign := writeSplitArtifact(t, filepath.Join(dir, "resident_all_localizations_US_BR_part1_x360.json"),
		"json", cFF13, formatters.DefaultOptions())
	plan, err := formatters.ProbeSplitArtifacts([]string{foreign}, opts, splitParamsFFX(false))
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if plan.Items[0].Status != formatters.SplitItemIncompatible {
		t.Fatalf("status=%s, want incompatible", plan.Items[0].Status)
	}
	done, err := formatters.SplitArtifacts([]string{foreign}, opts, splitParamsFFX(false), false)
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	if len(done.Items[0].Outputs) != 0 {
		t.Fatalf("incompatível não deveria produzir saídas: %+v", done.Items[0].Outputs)
	}

	// E o próprio (ffx/...) passa na guarda.
	mine := writeSplitArtifact(t, filepath.Join(dir, "events_all_localizations_US_BR_ffx_ps3.json"),
		"json", splitSample(), formatters.DefaultOptions())
	planMine, err := formatters.ProbeSplitArtifacts([]string{mine}, opts, splitParamsFFX(false))
	if err != nil {
		t.Fatalf("probe próprio: %v", err)
	}
	if planMine.Items[0].Status != formatters.SplitItemReady {
		t.Fatalf("status próprio=%s, want ready", planMine.Items[0].Status)
	}

	if !formatters.CollectionCompatible(cFF13, nil) {
		t.Fatal("sem prefixos declarados não há guarda")
	}
	if formatters.CollectionCompatible(cFF13, []string{"ffx"}) {
		t.Fatal("part1/ não casa com ffx/")
	}
	vazia := dto.Collection{"x": {Metadata: dto.Metadata{ID: "x"}}}
	if formatters.CollectionCompatible(vazia, []string{"ffx"}) {
		t.Fatal("chave vazia reprova na guarda estrita")
	}
}

func TestSplitVersionPolicy(t *testing.T) {
	dir := tempdir.TempDir(t)
	name := "events_all_localizations_US_BR_ffx_ps3.json"

	// v2 mantido (sem upgrade): saída detectada como v2.
	v2opts := formatters.DefaultOptions()
	v2opts.WriteVersion = 2
	srcV2 := writeSplitArtifact(t, filepath.Join(dir, name), "json", splitSample(), v2opts)
	plan, err := formatters.ProbeSplitArtifacts([]string{srcV2}, formatters.DefaultOptions(), splitParamsFFX(false))
	if err != nil {
		t.Fatalf("probe v2: %v", err)
	}
	if plan.Items[0].FromVersion != 2 || plan.Items[0].ToVersion != 2 {
		t.Fatalf("v2 mantido: from=%d to=%d", plan.Items[0].FromVersion, plan.Items[0].ToVersion)
	}
	done, err := formatters.SplitArtifacts([]string{srcV2}, formatters.DefaultOptions(), splitParamsFFX(false), false)
	if err != nil {
		t.Fatalf("split v2: %v", err)
	}
	jf, _ := formatters.Get("json")
	_, info, err := formatters.ReadInfo(jf, done.Items[0].Outputs[0].Path, formatters.DefaultOptions())
	if err != nil {
		t.Fatalf("relendo saída v2: %v", err)
	}
	if info.FormatVersion != 2 {
		t.Fatalf("saída deveria ser v2 mantida, detectada v%d", info.FormatVersion)
	}

	// Com upgrade: v2 sobe para a atual.
	planUp, err := formatters.ProbeSplitArtifacts([]string{srcV2}, formatters.DefaultOptions(), splitParamsFFX(true))
	if err != nil {
		t.Fatalf("probe upgrade: %v", err)
	}
	if planUp.Items[0].ToVersion != 3 {
		t.Fatalf("upgrade to=%d, want 3", planUp.Items[0].ToVersion)
	}
}

func TestVariantKeyHelpers(t *testing.T) {
	cases := []struct {
		key       string
		canonical string
		part      string
		variant   string
	}{
		{"part1/txtres", "part1/txtres", "part1", ""},
		{"part1_u/txtres", "part1/txtres", "part1", "u"},
		{"part3_v/db/ai", "part3/db/ai", "part3", "v"},
		{"ffx/event/x", "ffx/event/x", "ffx", ""},
		{"ffx2/event/x", "ffx2/event/x", "ffx2", ""},
		{"macro_dictionary/x", "macro_dictionary/x", "macro_dictionary", ""},
	}
	for _, c := range cases {
		canonical, part, variant := dto.VariantOfKey(c.key)
		if canonical != c.canonical || part != c.part || variant != c.variant {
			t.Errorf("VariantOfKey(%q) = (%q,%q,%q), want (%q,%q,%q)",
				c.key, canonical, part, variant, c.canonical, c.part, c.variant)
		}
	}
	if got := dto.WithVariantPrefix("part1_c/x", "u"); got != "part1_u/x" {
		t.Errorf("WithVariantPrefix troca: %q", got)
	}
	if got := dto.WithVariantPrefix("part1/x", ""); got != "part1/x" {
		t.Errorf("WithVariantPrefix neutro: %q", got)
	}
}

func TestSplitStampsVariant(t *testing.T) {
	dir := tempdir.TempDir(t)
	mk := func(id string) dto.FileEntry {
		return dto.FileEntry{
			Metadata: dto.Metadata{Key: "part1/" + id, ID: id},
			Rows:     []dto.TextRow{{Index: 0, Text: map[string]string{"us": "texto " + id}}},
		}
	}
	c := dto.Collection{"a28": mk("a28"), "b29": mk("b29")}
	opts := formatters.DefaultOptions()
	opts.SourceLang = "us"
	opts.TargetLang = "br"
	src := writeSplitArtifact(t,
		filepath.Join(dir, "resident_all_localizations_US_BR_part1_steam.json"),
		"json", c, opts)

	// Sem variante declarada: o resolver do perfil carimba "c".
	optsC := formatters.DefaultOptions()
	optsC.SourceLang = "us"
	optsC.TargetLang = "br"
	optsC.VariantFor = func(part string) string {
		if part == "part1" {
			return "c"
		}
		return ""
	}
	params := splitParamsFFX(false)
	done, err := formatters.SplitArtifacts([]string{src}, optsC, params, true)
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	for _, o := range done.Items[0].Outputs {
		jf, _ := formatters.Get("json")
		got, _, err := formatters.ReadInfo(jf, o.Path, formatters.DefaultOptions())
		if err != nil {
			t.Fatalf("relendo %s: %v", o.Path, err)
		}
		for _, entry := range got {
			if !strings.HasPrefix(entry.Metadata.Key, "part1_c/") {
				t.Fatalf("saída sem carimbo de variante: %q", entry.Metadata.Key)
			}
		}
	}
}

func TestJoinMixedVariantsBlocked(t *testing.T) {
	dir := tempdir.TempDir(t)
	mk := func(key string) string {
		c := dto.Collection{"unit": {
			Metadata: dto.Metadata{Key: key, ID: "unit"},
			Rows:     []dto.TextRow{{Index: 0, Text: map[string]string{"us": "mesmo texto"}}},
		}}
		name := "resident_" + strings.ReplaceAll(key[:7], "/", "_") + "_all_localizations_US_BR_part1.json"
		return writeSplitArtifact(t, filepath.Join(dir, name), "json", c, formatters.DefaultOptions())
	}
	// Textos IDÊNTICOS nas duas variantes: sem o bloqueio por variante, o
	// join fundiria como duplicata e perderia a proveniência.
	a := mk("part1_u/unit")
	b := mk("part1_c/unit")
	plan, err := formatters.ProbeJoinArtifacts([]string{a, b}, formatters.DefaultOptions(), splitParamsFFX(false), "")
	if err != nil {
		t.Fatalf("probe join: %v", err)
	}
	if plan.Status != formatters.JoinStatusBlocked || !strings.Contains(plan.Detail, "variantes diferentes") {
		t.Fatalf("esperado bloqueio por variantes: status=%s detalhe=%s", plan.Status, plan.Detail)
	}
}

func TestSplitV1ForcedUpgradeWithWarning(t *testing.T) {
	dir := tempdir.TempDir(t)
	// Fixture v1 escrita na mão: FileEntry cru (text/hash + source/target).
	raw := dto.Collection{"azit0000": {
		Metadata: dto.Metadata{Key: "ffx/event/azit0000", ID: "azit0000"},
		Rows: []dto.TextRow{{
			Index:  0,
			Text:   map[string]string{"us": "Frase antiga"},
			Hash:   map[string]string{"us": hash.Sum64Hex("Frase antiga")},
			Source: "Frase antiga",
			Target: "Frase traduzida",
		}},
	}}
	data, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(dir, "events_all_localizations_US_BR_ffx_ps3.json")
	if err := os.WriteFile(src, data, 0o644); err != nil {
		t.Fatal(err)
	}
	plan, err := formatters.ProbeSplitArtifacts([]string{src}, formatters.DefaultOptions(), splitParamsFFX(false))
	if err != nil {
		t.Fatalf("probe v1: %v", err)
	}
	item := plan.Items[0]
	if item.FromVersion != 1 || item.ToVersion != 3 {
		t.Fatalf("v1: from=%d to=%d, want 1->3 forçado", item.FromVersion, item.ToVersion)
	}
	found := false
	for _, w := range item.Warnings {
		if strings.Contains(w, "v1 sem gravador") {
			found = true
		}
	}
	if !found {
		t.Fatalf("esperado aviso de v1 forçado: %v", item.Warnings)
	}
	done, err := formatters.SplitArtifacts([]string{src}, formatters.DefaultOptions(), splitParamsFFX(false), false)
	if err != nil {
		t.Fatalf("split v1: %v", err)
	}
	jf, _ := formatters.Get("json")
	_, info, err := formatters.ReadInfo(jf, done.Items[0].Outputs[0].Path, formatters.DefaultOptions())
	if err != nil {
		t.Fatalf("relendo saída v1: %v", err)
	}
	if info.FormatVersion != 3 {
		t.Fatalf("saída v1 deveria ser v3, detectada v%d", info.FormatVersion)
	}
}

func TestJoinMixedVersionsBlockedUnlessUpgrade(t *testing.T) {
	dir := tempdir.TempDir(t)
	cA := dto.Collection{"aaa0000": {
		Metadata: dto.Metadata{Key: "ffx/event/aaa0000", ID: "aaa0000"},
		Rows:     []dto.TextRow{{Index: 0, Text: map[string]string{"us": "um"}}},
	}}
	cB := dto.Collection{"bbb0001": {
		Metadata: dto.Metadata{Key: "ffx/event/bbb0001", ID: "bbb0001"},
		Rows:     []dto.TextRow{{Index: 0, Text: map[string]string{"us": "dois"}}},
	}}
	v2opts := formatters.DefaultOptions()
	v2opts.WriteVersion = 2
	a := writeSplitArtifact(t, filepath.Join(dir, "event_aaa0000_all_localizations_US_BR_ffx_ps3.json"),
		"json", cA, v2opts)
	b := writeSplitArtifact(t, filepath.Join(dir, "event_bbb0001_all_localizations_US_BR_ffx_ps3.json"),
		"json", cB, formatters.DefaultOptions())

	plan, err := formatters.ProbeJoinArtifacts([]string{a, b}, formatters.DefaultOptions(), splitParamsFFX(false), "")
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if plan.Status != formatters.JoinStatusBlocked || !strings.Contains(plan.Detail, "versões de entrada mistas") {
		t.Fatalf("esperado blocked por versões mistas: status=%s detalhe=%s", plan.Status, plan.Detail)
	}
	planUp, err := formatters.ProbeJoinArtifacts([]string{a, b}, formatters.DefaultOptions(), splitParamsFFX(true), "")
	if err != nil {
		t.Fatalf("probe upgrade: %v", err)
	}
	if planUp.Status != formatters.JoinStatusReady || planUp.ToVersion != 3 {
		t.Fatalf("upgrade deveria liberar em v3: status=%s to=%d detalhe=%s", planUp.Status, planUp.ToVersion, planUp.Detail)
	}
}
