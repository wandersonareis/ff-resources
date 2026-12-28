package services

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

// Matriz do casamento por CHAVE (formato v3): o artefato pode vir de outra
// plataforma/revisão, onde o índice das rows não é o mesmo.
//
//	k1  chave move a row para a coordenada do pristine (índice é só dica),
//	k2  ocorrência (#0/#1) desempata texto repetido,
//	k3  chave ausente no pristine → Skipped, nunca posicional,
//	k4  row sem chave segue posicional,
//	k5  sem pristine o casamento por chave fica desativado (warning),
//	k6  o nome faz parte da chave (campo 'desc' não casa com 'name').

// keyRow é uma row de binário (store/pristine).
func pristineRow(index int, name, text string) dto.TextRow {
	return dto.TextRow{
		Index: index,
		Name:  name,
		Hash:  map[string]string{common.DefaultLocalization: hash.Sum64Hex(text)},
		Text:  map[string]string{common.DefaultLocalization: text},
	}
}

// keyArt é uma row de artefato v3: chave + referência + tradução.
func foreignRow(index int, name, key, source, target string) dto.TextRow {
	return dto.TextRow{
		Index:  index,
		Name:   name,
		Key:    key,
		Source: source,
		Target: target,
		Hash:   map[string]string{common.DefaultLocalization: hash.Sum64Hex(source)},
		Text:   map[string]string{common.DefaultLocalization: source},
	}
}

func hTestPristine() dto.FileEntry {
	return dto.FileEntry{
		Metadata: hTestMeta(),
		Rows: []dto.TextRow{
			pristineRow(0, "", "Alpha line"),
			pristineRow(1, "", "Bravo line"),
			pristineRow(2, "", "Repeated line"),
			pristineRow(3, "", "Repeated line"),
			pristineRow(4, "desc", "Field text"),
		},
	}
}

func TestReconcileImportEntryKeysMovesToPristineCoordinate(t *testing.T) {
	pristine := hTestPristine()
	// Artefato da OUTRA plataforma: uma linha que só existe lá abre o
	// arquivo e empurra todos os índices em 1.
	art := dto.FileEntry{Metadata: hTestMeta(), Rows: []dto.TextRow{
		foreignRow(0, "", common.SourceKeyBase("Only on Steam")+"#0", "Only on Steam", "Só no Steam"),
		foreignRow(1, "", common.SourceKeyBase("Bravo line")+"#0", "Bravo line", "Bravo traduzido"),
		foreignRow(2, "", common.SourceKeyBase("Alpha line")+"#0", "Alpha line", "Alpha traduzido"),
	}}

	out, missing, ok := reconcileImportEntryKeys(art, &pristine)
	if !ok {
		t.Fatal("reconcile devia ter rodado")
	}
	// A chave que só existe no Steam não é aplicada em lugar nenhum.
	if len(missing) != 1 || missing[0].Source != "Only on Steam" {
		t.Fatalf("missing=%+v", missing)
	}
	if len(out.Rows) != 2 {
		t.Fatalf("rows=%d, queria 2 (a órfã sai do lote)", len(out.Rows))
	}
	want := map[int]string{0: "Alpha traduzido", 1: "Bravo traduzido"}
	for _, r := range out.Rows {
		if r.Target != want[r.Index] {
			t.Errorf("index %d: target=%q, queria %q (coordenada do pristine)", r.Index, r.Target, want[r.Index])
		}
		// A referência é a do pristine daqui (é o que o matchRows compara).
		if wantSource := pristine.Rows[r.Index].Text[common.DefaultLocalization]; r.Source != wantSource {
			t.Errorf("index %d: source=%q, queria %q (referência do pristine)", r.Index, r.Source, wantSource)
		}
		if got, wantHash := r.Hash[common.DefaultLocalization], hash.Sum64Hex(r.Source); got != wantHash {
			t.Errorf("index %d: hash=%q, queria %q", r.Index, got, wantHash)
		}
	}
}

func TestReconcileImportEntryKeysOccurrence(t *testing.T) {
	pristine := hTestPristine()
	base := common.SourceKeyBase("Repeated line")
	// A ordem do artefato não importa: a ocorrência diz QUAL das duas rows
	// repetidas recebe cada tradução.
	art := dto.FileEntry{Metadata: hTestMeta(), Rows: []dto.TextRow{
		foreignRow(0, "", base+"#1", "Repeated line", "Segunda ocorrência"),
		foreignRow(1, "", base+"#0", "Repeated line", "Primeira ocorrência"),
	}}

	out, missing, ok := reconcileImportEntryKeys(art, &pristine)
	if !ok || len(missing) != 0 {
		t.Fatalf("ok=%v missing=%+v", ok, missing)
	}
	got := map[int]string{}
	for _, r := range out.Rows {
		got[r.Index] = r.Target
	}
	if got[2] != "Primeira ocorrência" || got[3] != "Segunda ocorrência" {
		t.Fatalf("ocorrência errada: %+v", got)
	}
}

func TestReconcileImportEntryKeysKeepsRowsWithoutKey(t *testing.T) {
	pristine := hTestPristine()
	art := dto.FileEntry{Metadata: hTestMeta(), Rows: []dto.TextRow{
		foreignRow(2, "", common.SourceKeyBase("Alpha line")+"#0", "Alpha line", "Alpha traduzido"),
		// v1/v2: sem chave, segue posicional (índice 4).
		hEditRow(4, "desc", "Field text", "Campo traduzido"),
	}}

	out, missing, ok := reconcileImportEntryKeys(art, &pristine)
	if !ok || len(missing) != 0 {
		t.Fatalf("ok=%v missing=%+v", ok, missing)
	}
	if len(out.Rows) != 2 {
		t.Fatalf("rows=%d", len(out.Rows))
	}
	if out.Rows[1].Index != 4 || out.Rows[1].Target != "Campo traduzido" {
		t.Fatalf("row sem chave foi mexida: %+v", out.Rows[1])
	}
	if out.Rows[0].Index != 0 {
		t.Fatalf("row com chave não foi para a coordenada do pristine: %+v", out.Rows[0])
	}
}

func TestReconcileImportEntryKeysNameIsPartOfKey(t *testing.T) {
	pristine := hTestPristine()
	base := common.SourceKeyBase("Field text")
	// A mesma frase em OUTRO campo não é a mesma row: o name compõe a chave.
	art := dto.FileEntry{Metadata: hTestMeta(), Rows: []dto.TextRow{
		foreignRow(0, "name", base+"#0|name", "Field text", "Nome do campo"),
	}}

	if _, missing, ok := reconcileImportEntryKeys(art, &pristine); !ok || len(missing) != 1 {
		t.Fatalf("ok=%v missing=%+v (queria a órfã do campo 'name')", ok, missing)
	}
	// O name do pristine casa.
	art.Rows[0].Key = base + "#0|desc"
	out, missing, ok := reconcileImportEntryKeys(art, &pristine)
	if !ok || len(missing) != 0 || len(out.Rows) != 1 || out.Rows[0].Index != 4 || out.Rows[0].Name != "desc" {
		t.Fatalf("ok=%v missing=%+v rows=%+v", ok, missing, out.Rows)
	}
}

func TestReconcileImportEntryKeysWithoutPristineOrKeys(t *testing.T) {
	art := dto.FileEntry{Metadata: hTestMeta(), Rows: []dto.TextRow{
		foreignRow(0, "", common.SourceKeyBase("Alpha line")+"#0", "Alpha line", "Alpha traduzido"),
	}}
	if out, missing, ok := reconcileImportEntryKeys(art, nil); ok || missing != nil || len(out.Rows) != 1 {
		t.Fatalf("sem pristine: ok=%v missing=%+v", ok, missing)
	}
	noKeys := dto.FileEntry{Metadata: hTestMeta(), Rows: []dto.TextRow{
		hEditRow(0, "", "Alpha line", "Alpha traduzido"),
	}}
	pristine := hTestPristine()
	if _, _, ok := reconcileImportEntryKeys(noKeys, &pristine); ok {
		t.Fatal("sem chave não há o que reconciliar")
	}
}

// gtk1ArtRow é uma row de artefato v4: a chave gtk1 no locale pedido, com o
// XXH64 do TEXTO-FONTE (o lado alvo usa o mesmo hash do source).
func gtk1ArtRow(index int, name, locale, source, target string) dto.TextRow {
	src, dst := "us", "br"
	k := textkey.Key{
		Title:    "ffx",
		Version:  "ffx2",
		Platform: "ps3",
		Locale:   textkey.CanonicalLocale(locale),
		Path:     "ffx2/event/obj_ps3/ze/zev001/zev001.bin",
		Order:    uint64(index),
		XXH64:    textkey.ContentHash(source),
		Raw:      name,
		Src:      &src,
		Dst:      &dst,
	}
	return foreignRow(index, name, k.String(), source, target)
}

func TestReconcileImportEntryGTK1(t *testing.T) {
	pristine := hTestPristine()
	// Artefato de OUTRA plataforma: a linha extra no topo desloca o índice, e
	// o lado alvo (locale br) carrega o hash do source.
	art := dto.FileEntry{Metadata: hTestMeta(), Rows: []dto.TextRow{
		gtk1ArtRow(0, "", "us", "Only elsewhere", "Só lá"),
		gtk1ArtRow(1, "", "br", "Bravo line", "Bravo traduzido"),
		gtk1ArtRow(2, "", "us", "Alpha line", "Alpha traduzido"),
	}}

	out, missing, ok := reconcileImportEntryKeys(art, &pristine)
	if !ok {
		t.Fatal("reconcile gtk1 devia ter rodado")
	}
	if len(missing) != 1 || missing[0].Target != "Só lá" {
		t.Fatalf("missing=%+v", missing)
	}
	if len(out.Rows) != 2 {
		t.Fatalf("rows=%d, queria 2 (a órfã sai do lote)", len(out.Rows))
	}
	want := map[int]string{0: "Alpha traduzido", 1: "Bravo traduzido"}
	for _, r := range out.Rows {
		if r.Target != want[r.Index] {
			t.Errorf("index %d: target=%q, queria %q", r.Index, r.Target, want[r.Index])
		}
		if wantSource := pristine.Rows[r.Index].Text[common.DefaultLocalization]; r.Source != wantSource {
			t.Errorf("index %d: source=%q, queria %q", r.Index, r.Source, wantSource)
		}
	}
}

func TestReconcileImportEntryGTK1OccurrenceByOrder(t *testing.T) {
	pristine := hTestPristine()
	// Duas cópias de "Repeated line" no pristine (índices 2 e 3). O artefato
	// vem embaralhado: a Order da chave decide qual tradução é de qual cópia.
	art := dto.FileEntry{Metadata: hTestMeta(), Rows: []dto.TextRow{
		gtk1ArtRow(4, "", "us", "Repeated line", "Segunda ocorrência"),
		gtk1ArtRow(2, "", "us", "Repeated line", "Primeira ocorrência"),
	}}

	out, missing, ok := reconcileImportEntryKeys(art, &pristine)
	if !ok || len(missing) != 0 {
		t.Fatalf("ok=%v missing=%+v", ok, missing)
	}
	got := map[int]string{}
	for _, r := range out.Rows {
		got[r.Index] = r.Target
	}
	if got[2] != "Primeira ocorrência" || got[3] != "Segunda ocorrência" {
		t.Fatalf("ocorrência errada: %+v", got)
	}
}

func TestReconcileImportEntryGTK1WithoutSourceStaysPositional(t *testing.T) {
	pristine := hTestPristine()
	// Row só de tradução (sem texto-fonte): segue posicional, como na v3.
	row := gtk1ArtRow(4, "desc", "br", "", "Campo traduzido")
	art := dto.FileEntry{Metadata: hTestMeta(), Rows: []dto.TextRow{row}}

	out, missing, ok := reconcileImportEntryKeys(art, &pristine)
	if !ok || len(missing) != 0 {
		t.Fatalf("ok=%v missing=%+v", ok, missing)
	}
	if len(out.Rows) != 1 || out.Rows[0].Index != 4 {
		t.Fatalf("row sem source foi mexida: %+v", out.Rows)
	}
}

// TestImportE2EKeyMovesRowsAcrossPlatforms fecha o ciclo no pipeline real:
// artefato exportado por outra plataforma (índice deslocado por uma linha a
// mais) importa nas células certas, e a row que o pristine daqui não tem vai
// para Skipped com o motivo da chave.
func TestImportE2EKeyMovesRowsAcrossPlatforms(t *testing.T) {
	env := seedEventsTempRoot(t)
	if err := ensureVersionReady(env, common.GameVersionFFX2); err != nil {
		t.Fatalf("prepare version: %v", err)
	}
	clearDedupViewCache(env)
	t.Cleanup(func() { clearDedupViewCache(env) })
	event.ClearAllEvents(env)
	t.Cleanup(func() { event.ClearAllEvents(env) })

	const id = "zev001"
	writeEventBinary(t, env, common.GameVersionFFX2, false, id,
		[]string{"Primeira frase do evento", "Segunda frase do evento", "Terceira frase do evento"})

	// O "artefato da outra plataforma": linhas na ordem STEAM, com uma linha
	// extra no topo (o PS3 não a tem). As chaves são as do arquivo de lá.
	raw, err := NewMetadataServiceForEnv(env, nil).GetCollection(KindEvents, common.GameVersionFFX2, nil, nil)
	if err != nil {
		t.Fatalf("collection: %v", err)
	}
	foreign := raw[id]
	if len(foreign.Rows) != 3 {
		t.Fatalf("pré-condição: 3 rows, tem %d", len(foreign.Rows))
	}
	foreign.Rows = []dto.TextRow{
		foreignRow(0, "", common.SourceKeyBase("Linha que só o Steam tem")+"#0",
			"Linha que só o Steam tem", "Tradução da linha extra"),
		foreignRow(1, "", common.SourceKeyBase("Primeira frase do evento")+"#0",
			"Primeira frase do evento", "Primeira traduzida"),
		foreignRow(2, "", common.SourceKeyBase("Segunda frase do evento")+"#0",
			"Segunda frase do evento", "Segunda traduzida"),
		foreignRow(3, "", common.SourceKeyBase("Terceira frase do evento")+"#0",
			"Terceira frase do evento", "Terceira traduzida"),
	}
	foreign.Metadata = foreign.Metadata.WithRowCount(len(foreign.Rows))
	out := marshalV4FFX(t, common.GameVersionFFX2, dto.Collection{id: foreign})
	impPath := filepath.Join(tempdir.TempDir(t), "foreign.json")
	if err := os.WriteFile(impPath, out, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	svc := NewMetadataServiceForEnv(env, nil)
	summary, err := svc.PreviewImport(impPath, common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if len(summary.Errors) != 0 {
		t.Fatalf("erros no resumo: %v", summary.Errors)
	}
	if summary.ChangedTexts != 3 {
		t.Fatalf("changed=%d, queria 3 (as três linhas comuns)", summary.ChangedTexts)
	}
	if len(summary.Skipped) != 1 || summary.Skipped[0].Reason != reasonKeyMissing {
		t.Fatalf("skipped=%+v, queria só a linha extra com %q", summary.Skipped, reasonKeyMissing)
	}
	if summary.Entries[0].IndexCount != 4 || summary.Entries[0].SkippedRows != 1 {
		t.Fatalf("entry info: %+v", summary.Entries[0])
	}

	if _, err := svc.ImportFile(impPath, common.GameVersionFFX2); err != nil {
		t.Fatalf("import: %v", err)
	}
	strs, err := event.ReadLocalizedEventStringsFrom(env, id, common.GameVersionFFX2, common.SourceMods)
	if err != nil {
		t.Fatalf("reler mods/: %v", err)
	}
	want := []string{"Primeira traduzida", "Segunda traduzida", "Terceira traduzida"}
	if len(strs) != len(want) {
		t.Fatalf("mods/ rows=%d, queria %d", len(strs), len(want))
	}
	for i, w := range want {
		if got := strs[i].GetLocalizedString(common.DefaultLocalization); got != w {
			t.Fatalf("mods/ row %d = %q, queria %q", i, got, w)
		}
	}
}

// TestImportE2EKeyDuplicateCountDivergence cobre o limite conhecido da chave
// por conteúdo: quando a plataforma de origem tem MAIS cópias de um texto
// repetido do que o pristine daqui, as ocorrências casam em ordem e a cópia
// excedente vai para Skipped (nunca cai no índice). Nada é aplicado na linha
// errada: a 1ª e a 2ª cópias recebem as traduções #0/#1.
func TestImportE2EKeyDuplicateCountDivergence(t *testing.T) {
	env := seedEventsTempRoot(t)
	if err := ensureVersionReady(env, common.GameVersionFFX2); err != nil {
		t.Fatalf("prepare version: %v", err)
	}
	clearDedupViewCache(env)
	t.Cleanup(func() { clearDedupViewCache(env) })
	event.ClearAllEvents(env)
	t.Cleanup(func() { event.ClearAllEvents(env) })

	const id = "zev001"
	// Pristine daqui: DUAS cópias de "Same line" (índices 1 e 3).
	writeEventBinary(t, env, common.GameVersionFFX2, false, id,
		[]string{"First line", "Same line", "Other line", "Same line"})

	raw, err := NewMetadataServiceForEnv(env, nil).GetCollection(KindEvents, common.GameVersionFFX2, nil, nil)
	if err != nil {
		t.Fatalf("collection: %v", err)
	}
	foreign := raw[id]
	base := common.SourceKeyBase("Same line")
	// Artefato da OUTRA plataforma: TRÊS cópias (a terceira não existe aqui).
	foreign.Rows = []dto.TextRow{
		foreignRow(0, "", common.SourceKeyBase("First line")+"#0", "First line", "First PT"),
		foreignRow(1, "", base+"#0", "Same line", "Same #0 PT"),
		foreignRow(2, "", common.SourceKeyBase("Other line")+"#0", "Other line", "Other PT"),
		foreignRow(3, "", base+"#1", "Same line", "Same #1 PT"),
		foreignRow(4, "", base+"#2", "Same line", "Same #2 PT"),
	}
	foreign.Metadata = foreign.Metadata.WithRowCount(len(foreign.Rows))
	out := marshalV4FFX(t, common.GameVersionFFX2, dto.Collection{id: foreign})
	impPath := filepath.Join(tempdir.TempDir(t), "dups.json")
	if err := os.WriteFile(impPath, out, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	svc := NewMetadataServiceForEnv(env, nil)
	summary, err := svc.PreviewImport(impPath, common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if len(summary.Errors) != 0 {
		t.Fatalf("erros no resumo: %v", summary.Errors)
	}
	if summary.ChangedTexts != 4 {
		t.Fatalf("changed=%d, queria 4 (first/other + as 2 cópias comuns)", summary.ChangedTexts)
	}
	if len(summary.Skipped) != 1 {
		t.Fatalf("skipped=%+v, queria só a 3ª cópia", summary.Skipped)
	}
	if got := summary.Skipped[0]; got.Reason != reasonKeyMissing || !strings.Contains(got.Text, "Same #2") {
		t.Fatalf("skipped=%+v, queria a cópia #2 com %q", got, reasonKeyMissing)
	}

	if _, err := svc.ImportFile(impPath, common.GameVersionFFX2); err != nil {
		t.Fatalf("import: %v", err)
	}
	strs, err := event.ReadLocalizedEventStringsFrom(env, id, common.GameVersionFFX2, common.SourceMods)
	if err != nil {
		t.Fatalf("reler mods/: %v", err)
	}
	if len(strs) != 4 {
		t.Fatalf("mods/ rows=%d, queria 4", len(strs))
	}
	if got := strs[0].GetLocalizedString(common.DefaultLocalization); got != "First PT" {
		t.Fatalf("mods/ row 0 = %q", got)
	}
	if got := strs[2].GetLocalizedString(common.DefaultLocalization); got != "Other PT" {
		t.Fatalf("mods/ row 2 = %q", got)
	}
	// As duas cópias do MESMO texto-fonte recebem a MESMA tradução: o apply é
	// por grupo de texto idêntico (dedup), não por cópia — duas traduções
	// diferentes para a mesma frase colapsam na última aplicada. É o limite
	// conhecido da chave por conteúdo, não um erro de casamento.
	copy1 := strs[1].GetLocalizedString(common.DefaultLocalization)
	copy2 := strs[3].GetLocalizedString(common.DefaultLocalization)
	if copy1 != copy2 {
		t.Fatalf("cópias do mesmo texto divergiram: %q vs %q", copy1, copy2)
	}
	if copy1 != "Same #0 PT" && copy1 != "Same #1 PT" {
		t.Fatalf("cópias sem tradução aplicada: %q", copy1)
	}
}

// TestReconcileImportEntryKeysExtraOccurrenceInPristine é o espelho do caso
// acima no reconciliador: o pristine tem mais cópias que o artefato, então as
// linhas ausentes do artefato simplesmente não são tocadas.
func TestReconcileImportEntryKeysExtraOccurrenceInPristine(t *testing.T) {
	pristine := hTestPristine()
	base := common.SourceKeyBase("Repeated line")
	art := dto.FileEntry{Metadata: hTestMeta(), Rows: []dto.TextRow{
		foreignRow(0, "", base+"#0", "Repeated line", "Primeira"),
	}}

	out, missing, ok := reconcileImportEntryKeys(art, &pristine)
	if !ok || len(missing) != 0 {
		t.Fatalf("ok=%v missing=%+v", ok, missing)
	}
	if len(out.Rows) != 1 || out.Rows[0].Index != 2 || out.Rows[0].Target != "Primeira" {
		t.Fatalf("row: %+v", out.Rows)
	}
}

// ordem → import. A chave do próprio artefato exportado põe cada tradução na
// row certa do binário.
func TestImportE2EKeyAppliesTargetsInOrder(t *testing.T) {
	env := seedEventsTempRoot(t)
	if err := ensureVersionReady(env, common.GameVersionFFX2); err != nil {
		t.Fatalf("prepare version: %v", err)
	}
	clearDedupViewCache(env)
	t.Cleanup(func() { clearDedupViewCache(env) })
	event.ClearAllEvents(env)
	t.Cleanup(func() { event.ClearAllEvents(env) })

	const id = "zev001"
	writeEventBinary(t, env, common.GameVersionFFX2, false, id,
		[]string{"Primeira frase do evento", "Segunda frase do evento"})

	svc := NewMetadataServiceForEnv(env, nil)
	paths, err := svc.ExportArtifactBatch(
		[]ExportPlanItem{{Kind: KindEvents, IDs: []string{id}}},
		common.GameVersionFFX2, nil, "json")
	if err != nil || len(paths) != 1 {
		t.Fatalf("export: %v (%v)", err, paths)
	}
	raw, err := os.ReadFile(paths[0])
	if err != nil {
		t.Fatal(err)
	}
	c, err := jsonfmt.JSONFormatter{}.Unmarshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	entry := c[id]
	if len(entry.Rows) != 2 || entry.Rows[0].Key == "" {
		t.Fatalf("artefato exportado sem chave: %+v", entry.Rows)
	}
	entry.Rows[0].Target = "Primeira traduzida"
	entry.Rows[1].Target = "Segunda traduzida"
	// A ordem do arquivo não importa: a chave é a identidade.
	entry.Rows[0], entry.Rows[1] = entry.Rows[1], entry.Rows[0]

	out, err := jsonfmt.JSONFormatter{}.Marshal(dto.Collection{id: entry})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	impPath := filepath.Join(tempdir.TempDir(t), "keys.json")
	if err := os.WriteFile(impPath, out, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	summary, err := svc.PreviewImport(impPath, common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if summary.ChangedTexts != 2 || len(summary.Skipped) != 0 {
		t.Fatalf("changed=%d skipped=%+v", summary.ChangedTexts, summary.Skipped)
	}
	if _, err := svc.ImportFile(impPath, common.GameVersionFFX2); err != nil {
		t.Fatalf("import: %v", err)
	}
	strs, err := event.ReadLocalizedEventStringsFrom(env, id, common.GameVersionFFX2, common.SourceMods)
	if err != nil {
		t.Fatalf("reler mods/: %v", err)
	}
	if got := strs[0].GetLocalizedString(common.DefaultLocalization); got != "Primeira traduzida" {
		t.Fatalf("mods/ row 0 = %q", got)
	}
	if got := strs[1].GetLocalizedString(common.DefaultLocalization); got != "Segunda traduzida" {
		t.Fatalf("mods/ row 1 = %q", got)
	}
}
