package services

import (
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/ffx/codecs/encoding"
	"ffresources/internal/families/ffx/codecs/event"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
	"ffresources/internal/shared/textkey"
)

// displayRowIsRef: ref quando texto é "$h" e h == hash próprio da row.
func displayRowIsRef(r dto.TextRow) bool {
	bare, ok := hash.Strip(r.Text[common.DefaultLocalization])
	return ok && bare == r.Hash[common.DefaultLocalization]
}

// seedEventsMultiLang semeia um evento com texto em VÁRIOS idiomas ('us' +
// jp): é o caso que o editor abre-pela-ref precisa exibir na coluna de
// idiomas extras (RefLink.Originals).
func seedEventsMultiLang(env *common.Env, version common.GameVersion, id, usText, jpText string) {
	obj := event.NewLocalizedFieldStringObject()
	us := event.NewEmptyFieldString(env, ffxencoding.GetCharsetForLanguage(common.DefaultLocalization), version)
	us.SetRegularString(usText)
	obj.SetLocalizedContent(common.DefaultLocalization, us)
	jp := event.NewEmptyFieldString(env, ffxencoding.GetCharsetForLanguage("jp"), version)
	jp.SetRegularString(jpText)
	obj.SetLocalizedContent("jp", jp)
	event.SetEvent(env, version, id, &event.EventFile{
		ID: id, Version: version, Strings: []*event.LocalizedFieldStringObject{obj},
	})
}

const sharedOriginal = "Frase compartilhada entre eventos"

// seedDisplayRoot prepara o ambiente sintético comum aos testes de display.
func seedDisplayRoot(t *testing.T) (*MetadataService, *common.Env) {
	t.Helper()
	env := seedEventsTempRoot(t)
	event.ClearEvents(env, common.GameVersionFFX2)
	if err := ensureVersionReady(env, common.GameVersionFFX2); err != nil {
		t.Fatalf("prepare version: %v", err)
	}
	return NewMetadataServiceForEnv(env, nil), env
}

// seedEventsData grava o binário dos events no gamefiles e o espelha em
// data/ (o export vai sempre para mods/; data/ é a fonte do original).
func seedEventsData(t *testing.T, env *common.Env, version common.GameVersion, id string) {
	t.Helper()
	ensureEventSource(t, env, version, id)
	if err := event.ExportEventStringsToLocalizations(env, version, id); err != nil {
		t.Fatalf("export %s: %v", id, err)
	}
	rel, err := event.EventRelPath(id)
	if err != nil {
		t.Fatalf("relpath %s: %v", id, err)
	}
	ev := event.GetEvent(env, version, id)
	for loc := range common.SupportedLanguages {
		lroot := common.GetLocalizationRootForVersion(version, loc)
		modsPath := filepath.Join(env.ModsDirFor(), lroot, rel)
		dataPath := filepath.Join(env.Root(), lroot, rel)
		var b []byte
		if loc == common.DefaultLocalization {
			b, err = os.ReadFile(modsPath)
		} else {
			// O writer só grava `us`; o pristine dos outros idiomas é o
			// placeholder do MESMO codec (content vazio naquela localização).
			b, err = event.EncodeLocalizedStrings(env, ev.Strings, loc, version)
		}
		if err != nil {
			t.Fatalf("ler/gerar %s/%s: %v", loc, rel, err)
		}
		if err := os.MkdirAll(filepath.Dir(dataPath), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", dataPath, err)
		}
		if err := os.WriteFile(dataPath, b, 0o644); err != nil {
			t.Fatalf("gravar data %s: %v", dataPath, err)
		}
	}
}

// mutateStoreEvent troca o texto 'us' de strings[0] no STORE (sem gravar).
func mutateStoreEvent(t *testing.T, env *common.Env, version common.GameVersion, id, newText string) {
	t.Helper()
	ev := event.GetEvent(env, version, id)
	if ev == nil || len(ev.Strings) == 0 || ev.Strings[0] == nil {
		t.Fatalf("evento %s não semeado", id)
	}
	fs := ev.Strings[0].GetLocalizedContent(common.DefaultLocalization)
	if fs == nil {
		t.Fatalf("evento %s sem conteúdo 'us'", id)
	}
	fs.SetRegularString(newText)
}

// TestGetEntryDisplayPointerIsOriginalHash: def traduzida (mods) + twin não
// traduzida — o grupo estrutural sobrevive à tradução da def (ponteiro = o
// do ORIGINAL nos dois), mas a twin NÃO colapsa: dedupe é só de original
// para original, e gêmea em inglês é exibida em inglês.
func TestGetEntryDisplayPointerIsOriginalHash(t *testing.T) {
	svc, env := seedDisplayRoot(t)
	seedEventsSynthetic(env, common.GameVersionFFX2, "zev001", []string{sharedOriginal})
	seedEventsSynthetic(env, common.GameVersionFFX2, "zev002", []string{sharedOriginal})

	// data/ recebe o ORIGINAL pristine dos dois eventos.
	seedEventsData(t, env, common.GameVersionFFX2, "zev001")
	seedEventsData(t, env, common.GameVersionFFX2, "zev002")

	// zev001 é traduzido no store e gravado em mods/ (zev002 fica sem mods:
	// continua não traduzido, lendo o original de data/).
	const translation = "Tradução da frase compartilhada"
	mutateStoreEvent(t, env, common.GameVersionFFX2, "zev001", translation)
	if err := event.ExportEventStringsToLocalizations(env, common.GameVersionFFX2, "zev001"); err != nil {
		t.Fatalf("export pós-tradução: %v", err)
	}
	clearDedupViewCache(env)

	defEntry, err := svc.GetEntry(KindEvents, "zev001", common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("get def: %v", err)
	}
	wantPointer := hash.Sum64Hex(sharedOriginal)
	if got := defEntry.Rows[0].Hash[common.DefaultLocalization]; got != wantPointer {
		t.Fatalf("ponteiro da def deveria ser o do ORIGINAL: %q != %q", got, wantPointer)
	}
	if got := defEntry.Rows[0].Text[common.DefaultLocalization]; got != translation {
		t.Fatalf("def deveria carregar a tradução: %q", got)
	}
	if displayRowIsRef(defEntry.Rows[0]) {
		t.Fatal("def nunca deveria colapsar em ref")
	}

	after, err := svc.GetEntry(KindEvents, "zev002", common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("get twin: %v", err)
	}
	// Dedupe é só de original para original: com a def traduzida, a twin
	// ainda em inglês NÃO colapsa — fica célula própria, em inglês, e o
	// ponteiro dela continua sendo o do ORIGINAL (grupo estrutural intacto).
	if displayRowIsRef(after.Rows[0]) {
		t.Fatalf("twin não traduzida não pode colapsar sob def traduzida: %q", after.Rows[0].Text["us"])
	}
	if got := after.Rows[0].Hash[common.DefaultLocalization]; got != wantPointer {
		t.Fatalf("ponteiro da twin deveria continuar o do ORIGINAL: %q != %q", got, wantPointer)
	}
	if got := after.Rows[0].Text[common.DefaultLocalization]; got != sharedOriginal {
		t.Fatalf("twin deveria seguir em inglês (estado real do binário): %q", got)
	}
}

// TestGetEntryTranslatedTwinStaysLiteral: traduções divergentes NÃO
// colapsam — dupe sobre texto já traduzido é proibido por decisão.
func TestGetEntryTranslatedTwinStaysLiteral(t *testing.T) {
	svc, env := seedDisplayRoot(t)
	seedEventsSynthetic(env, common.GameVersionFFX2, "zev001", []string{sharedOriginal})
	seedEventsSynthetic(env, common.GameVersionFFX2, "zev002", []string{sharedOriginal})

	seedEventsData(t, env, common.GameVersionFFX2, "zev001")
	seedEventsData(t, env, common.GameVersionFFX2, "zev002")

	const a = "Tradução A da frase"
	const b = "Tradução B divergente"
	mutateStoreEvent(t, env, common.GameVersionFFX2, "zev001", a)
	if err := event.ExportEventStringsToLocalizations(env, common.GameVersionFFX2, "zev001"); err != nil {
		t.Fatalf("export zev001: %v", err)
	}
	mutateStoreEvent(t, env, common.GameVersionFFX2, "zev002", b)
	if err := event.ExportEventStringsToLocalizations(env, common.GameVersionFFX2, "zev002"); err != nil {
		t.Fatalf("export zev002: %v", err)
	}
	clearDedupViewCache(env)

	e1, err := svc.GetEntry(KindEvents, "zev001", common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("get zev001: %v", err)
	}
	e2, err := svc.GetEntry(KindEvents, "zev002", common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("get zev002: %v", err)
	}

	if displayRowIsRef(e1.Rows[0]) {
		t.Fatalf("tradução A deveria permanecer literal: %q", e1.Rows[0].Text["us"])
	}
	if displayRowIsRef(e2.Rows[0]) {
		t.Fatalf("tradução B divergente deveria permanecer literal: %q", e2.Rows[0].Text["us"])
	}
	if got := e1.Rows[0].Text[common.DefaultLocalization]; got != a {
		t.Fatalf("tradução A: %q", got)
	}
	if got := e2.Rows[0].Text[common.DefaultLocalization]; got != b {
		t.Fatalf("tradução B div: %q", got)
	}

	// E as duas compartilham o PONTEIRO do mesmo original: a identidade
	// estrutural sobrevive às traduções.
	wantPointer := hash.Sum64Hex(sharedOriginal)
	if got := e1.Rows[0].Hash[common.DefaultLocalization]; got != wantPointer {
		t.Fatalf("ponteiro A: %q != %q", got, wantPointer)
	}
	if got := e2.Rows[0].Hash[common.DefaultLocalization]; got != wantPointer {
		t.Fatalf("ponteiro B: %q != %q", got, wantPointer)
	}
}

// stripEventMods remove o binário de mods/ do evento: simula a entrada NÃO
// traduzida (pristine só em data/) — o cenário em que o HashOrder cru nasce
// sem a coluna Original para a def.
func stripEventMods(t *testing.T, env *common.Env, version common.GameVersion, id string) {
	t.Helper()
	rel, err := event.EventRelPath(id)
	if err != nil {
		t.Fatalf("relpath %s: %v", id, err)
	}
	for loc := range common.SupportedLanguages {
		lroot := common.GetLocalizationRootForVersion(version, loc)
		modsPath := filepath.Join(env.ModsDirFor(), lroot, rel)
		if err := os.Remove(modsPath); err != nil && !os.IsNotExist(err) {
			t.Fatalf("remover mods %s: %v", modsPath, err)
		}
	}
}

// TestGetEntryRefAnnotationCarriesDefOriginal: def NÃO traduzida (sem
// mods/, pristine só em data/) colapsa a twin em ref e a anotação de ref
// precisa carregar o Original da def — é o texto do tooltip "Repetição de:".
// Regressão: o HashOrder cru (normalizeCollection) só merge Original de
// entradas COM mods/, então a anotação da def não traduzida vinha vazia e o
// tooltip saía truncado ("Repetição de: " sem texto).
func TestGetEntryRefAnnotationCarriesDefOriginal(t *testing.T) {
	svc, env := seedDisplayRoot(t)
	seedEventsSynthetic(env, common.GameVersionFFX2, "zev001", []string{sharedOriginal})
	seedEventsSynthetic(env, common.GameVersionFFX2, "zev002", []string{sharedOriginal})

	seedEventsData(t, env, common.GameVersionFFX2, "zev001")
	seedEventsData(t, env, common.GameVersionFFX2, "zev002")
	// Def e twin sem mods/: nenhuma tradução — o caso comum do dedup.
	stripEventMods(t, env, common.GameVersionFFX2, "zev001")
	stripEventMods(t, env, common.GameVersionFFX2, "zev002")

	twin, err := svc.GetEntry(KindEvents, "zev002", common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("get twin: %v", err)
	}
	if !displayRowIsRef(twin.Rows[0]) {
		t.Fatalf("twin não traduzida deveria colapsar sob a def: %q", twin.Rows[0].Text["us"])
	}
	link, ok := twin.Refs[dto.RowKey(twin.Rows[0])]
	if !ok {
		t.Fatal("row de ref sem anotação Refs")
	}
	if link.SourceID != "zev001" {
		t.Fatalf("anotação deveria apontar para a def zev001: %q", link.SourceID)
	}
	if link.Original != sharedOriginal {
		t.Fatalf("Original da anotação deveria carregar o pristine da def: %q != %q",
			link.Original, sharedOriginal)
	}
}

// TestGetEntryRefAnnotationCarriesAllLangOriginals: a anotação de ref deve
// carregar o pristine da def em TODOS os idiomas (RefLink.Originals), não só
// 'us'. É o que o editor abre-pela-ref mostra na coluna de idiomas extras —
// sem o mapa, a ref cuja def vive em OUTRO arquivo perdia os extras e mostrava
// só 'us' (o Original acima é string única de 'us').
func TestGetEntryRefAnnotationCarriesAllLangOriginals(t *testing.T) {
	const jpOriginal = "共有フレーズ"
	svc, env := seedDisplayRoot(t)
	seedEventsMultiLang(env, common.GameVersionFFX2, "zev001", sharedOriginal, jpOriginal)
	seedEventsMultiLang(env, common.GameVersionFFX2, "zev002", sharedOriginal, jpOriginal)

	seedEventsData(t, env, common.GameVersionFFX2, "zev001")
	seedEventsData(t, env, common.GameVersionFFX2, "zev002")
	stripEventMods(t, env, common.GameVersionFFX2, "zev001")
	stripEventMods(t, env, common.GameVersionFFX2, "zev002")

	twin, err := svc.GetEntry(KindEvents, "zev002", common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("get twin: %v", err)
	}
	if !displayRowIsRef(twin.Rows[0]) {
		t.Fatalf("twin não traduzida deveria colapsar sob a def: %q", twin.Rows[0].Text["us"])
	}
	link, ok := twin.Refs[dto.RowKey(twin.Rows[0])]
	if !ok {
		t.Fatal("row de ref sem anotação Refs")
	}
	if link.SourceID != "zev001" {
		t.Fatalf("anotação deveria apontar para a def zev001: %q", link.SourceID)
	}
	if link.Originals == nil {
		t.Fatal("anotação deveria carregar o mapa de idiomas da def (Originals)")
	}
	if link.Originals[common.DefaultLocalization] != sharedOriginal {
		t.Fatalf("Originals['us'] = %q, esperado %q", link.Originals[common.DefaultLocalization], sharedOriginal)
	}
	if link.Originals["jp"] != jpOriginal {
		t.Fatalf("Originals['jp'] = %q, esperado %q — idioma extra perdido na ref", link.Originals["jp"], jpOriginal)
	}
}

// Divergir no editor gera o mesmo estado válido que uma edição externa:
// ao aplicar em binário, a def e as cópias normais recebem A, a cópia marcada
// recebe B; ao recarregar, A/B são traduções literais (não refs azuis).
func TestApplyDivergentCopyKeepsDefinitionGroupSeparate(t *testing.T) {
	svc, env := seedDisplayRoot(t)
	seedEventsSynthetic(env, common.GameVersionFFX2, "zev001", []string{sharedOriginal})
	seedEventsSynthetic(env, common.GameVersionFFX2, "zev002", []string{sharedOriginal})
	seedEventsSynthetic(env, common.GameVersionFFX2, "zev003", []string{sharedOriginal})
	for _, id := range []string{"zev001", "zev002", "zev003"} {
		seedEventsData(t, env, common.GameVersionFFX2, id)
		stripEventMods(t, env, common.GameVersionFFX2, id)
	}

	def, err := svc.GetEntry(KindEvents, "zev001", common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("get definition: %v", err)
	}
	copyEntry, err := svc.GetEntry(KindEvents, "zev002", common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("get copy: %v", err)
	}
	if !displayRowIsRef(copyEntry.Rows[0]) {
		t.Fatalf("pré-condição: copy deveria chegar como ref; got %q", copyEntry.Rows[0].Text["us"])
	}

	const translationA = "Translation A from definition"
	const translationB = "Translation B for this copy"
	def.Rows[0].Text[common.DefaultLocalization] = translationA
	copyEntry.Rows[0].Text[common.DefaultLocalization] = translationB
	copyEntry.Rows[0].Divergent = true

	if err := svc.ApplyTextCollection(KindEvents, common.GameVersionFFX2, dto.Collection{
		"zev001": def,
		"zev002": copyEntry,
	}); err != nil {
		t.Fatalf("apply translations: %v", err)
	}

	for id, want := range map[string]string{
		"zev001": translationA,
		"zev002": translationB,
		"zev003": translationA,
	} {
		got := event.GetEvent(env, common.GameVersionFFX2, id).Strings[0].GetLocalizedContent(common.DefaultLocalization).GetRegularString()
		if got != want {
			t.Errorf("binary %s = %q, esperado %q", id, got, want)
		}
	}

	for id, want := range map[string]string{"zev002": translationB, "zev003": translationA} {
		entry, err := svc.GetEntry(KindEvents, id, common.GameVersionFFX2)
		if err != nil {
			t.Fatalf("reload %s: %v", id, err)
		}
		if displayRowIsRef(entry.Rows[0]) {
			t.Errorf("reloaded translated row %s should be literal, got ref %q", id, entry.Rows[0].Text[common.DefaultLocalization])
		}
		if got := entry.Rows[0].Text[common.DefaultLocalization]; got != want {
			t.Errorf("reloaded %s = %q, esperado %q", id, got, want)
		}
	}

	// Reverter a cópia para o pristine é outro self-target: o binário dela
	// volta ao inglês. A def (zev001) continua traduzida, então o view
	// seguinte entrega a cópia como célula própria, em inglês — dedupe é
	// só de original para original e nunca pinta a tradução da def em cima
	// de binário não traduzido.
	reverted, err := svc.GetEntry(KindEvents, "zev002", common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("get divergent copy to revert: %v", err)
	}
	reverted.Rows[0].Text[common.DefaultLocalization] = sharedOriginal
	reverted.Rows[0].Divergent = true
	if err := svc.ApplyTextCollection(KindEvents, common.GameVersionFFX2, dto.Collection{"zev002": reverted}); err != nil {
		t.Fatalf("apply reversion: %v", err)
	}
	afterRevert, err := svc.GetEntry(KindEvents, "zev002", common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("reload reverted copy: %v", err)
	}
	if displayRowIsRef(afterRevert.Rows[0]) {
		t.Fatalf("cópia revertida não pode virar ref sob def traduzida, got %q", afterRevert.Rows[0].Text[common.DefaultLocalization])
	}
	if got := afterRevert.Rows[0].Text[common.DefaultLocalization]; got != sharedOriginal {
		t.Fatalf("cópia revertida deveria exibir o original em inglês, got %q", got)
	}
}

// TestGetEntryWithoutOriginalKeepsRawPointers: sem contraparte em data/
// a entrada degrada — sem Original e sem reescrita de ponteiro; o colapso
// cai no ramo por texto, sem ponteiros de origem mista.
func TestGetEntryWithoutOriginalKeepsRawPointers(t *testing.T) {
	svc, env := seedDisplayRoot(t)
	seedEventsSynthetic(env, common.GameVersionFFX2, "zev001", []string{sharedOriginal})
	seedEventsSynthetic(env, common.GameVersionFFX2, "zev002", []string{sharedOriginal})

	// GameFilesRoot é um temp dir: nenhum arquivo em data/ nem mods/.
	e, err := svc.GetEntry(KindEvents, "zev002", common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("get entry: %v", err)
	}
	if e.Rows[0].Original != nil {
		t.Fatal("entrada sem contraparte em data/ não deveria ter Original")
	}
	wantRaw := hash.Sum64Hex(sharedOriginal)
	if got := e.Rows[0].Hash[common.DefaultLocalization]; got != wantRaw {
		t.Fatalf("ponteiro RAW deveria prevalecer: %q != %q", got, wantRaw)
	}
}

// O delete manual de órfãs não muda texto nenhum: o save precisa remover os
// objetos físicos e regravar mesmo assim, em vez de apenas podá-los do DTO.
func TestApplyTextCollectionDeletesTrailingOrphansAndRewritesBinary(t *testing.T) {
	svc, env := seedDisplayRoot(t)
	const id = "zev001"
	seedEventsSynthetic(env, common.GameVersionFFX2, id, []string{sharedOriginal})
	seedEventsData(t, env, common.GameVersionFFX2, id)

	// O pristine fica com uma row; o mods corrente ganha duas vazias, como
	// nagi0000 (361 no original e 363 no mods).
	seedEventsSynthetic(env, common.GameVersionFFX2, id, []string{sharedOriginal, "", ""})
	if err := event.ExportEventStringsToLocalizations(env, common.GameVersionFFX2, id); err != nil {
		t.Fatalf("export com órfãs: %v", err)
	}
	clearDedupViewCache(env)
	entry, err := svc.GetEntry(KindEvents, id, common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("get com órfãs: %v", err)
	}
	if len(entry.Rows) != 3 || !entry.Rows[1].MissingInOriginal || !entry.Rows[2].MissingInOriginal {
		t.Fatalf("setup: esperava duas órfãs no display: %+v", entry.Rows)
	}
	entry.Rows = entry.Rows[:1] // mesmo payload do rascunho após deletar as duas
	if err := svc.ApplyTextCollection(KindEvents, common.GameVersionFFX2, dto.Collection{id: entry}); err != nil {
		t.Fatalf("save sem mudança de texto: %v", err)
	}

	ev := event.GetEvent(env, common.GameVersionFFX2, id)
	if got := len(ev.Strings); got != 1 {
		t.Errorf("estado após save tem %d rows, esperava 1", got)
	} else if got := ev.Strings[0].GetLocalizedString(common.DefaultLocalization); got != sharedOriginal {
		t.Errorf("linha original mudou: %q", got)
	}
	rel, err := event.EventRelPath(id)
	if err != nil {
		t.Fatalf("relpath: %v", err)
	}
	path := filepath.Join(env.ModsDirFor(), common.GetLocalizationRootForVersion(common.GameVersionFFX2, common.DefaultLocalization), rel)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ler mods salvo: %v", err)
	}
	fields, err := event.FromFieldStringData(env, raw, ffxencoding.GetCharsetForLanguage(common.DefaultLocalization), common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("decodificar mods salvo: %v", err)
	}
	if got := len(fields); got != 1 {
		t.Errorf("binário salvo tem %d rows, esperava 1", got)
	}
	reloaded, err := svc.GetEntry(KindEvents, id, common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("reload após save: %v", err)
	}
	if len(reloaded.Rows) != 1 || reloaded.Rows[0].MissingInOriginal {
		t.Errorf("reload após save manteve órfãs em cache: %+v", reloaded.Rows)
	}
}

// O caso real do nagi0000: o binário `us` em mods/ já está (ou passa a ficar)
// com o tamanho certo, mas as cópias dos outros idiomas em mods/ seguem com
// as órfãs. A leitura funde os idiomas pelo máximo, então essas cópias
// ressuscitavam as linhas deletadas a cada reload. O save com deleção
// estrutural precisa truncar as cópias já existentes em mods/ dos demais
// idiomas (sem criar as que não existem nem tocar nas mais curtas).
func TestApplyTextCollectionAlignsOtherLanguageModsAfterOrphanDelete(t *testing.T) {
	svc, env := seedDisplayRoot(t)
	const id = "zev001"
	seedEventsSynthetic(env, common.GameVersionFFX2, id, []string{sharedOriginal})
	seedEventsData(t, env, common.GameVersionFFX2, id)

	mkObj := func(us, jp string) *event.LocalizedFieldStringObject {
		obj := event.NewLocalizedFieldStringObject()
		u := event.NewEmptyFieldString(env, ffxencoding.GetCharsetForLanguage(common.DefaultLocalization), common.GameVersionFFX2)
		u.SetRegularString(us)
		obj.SetLocalizedContent(common.DefaultLocalization, u)
		j := event.NewEmptyFieldString(env, ffxencoding.GetCharsetForLanguage("jp"), common.GameVersionFFX2)
		j.SetRegularString(jp)
		obj.SetLocalizedContent("jp", j)
		return obj
	}
	objs := []*event.LocalizedFieldStringObject{
		mkObj(sharedOriginal, "きょうゆう"),
		mkObj("", "よぶんいち"),
		mkObj("", "よぶんに"),
	}
	event.SetEvent(env, common.GameVersionFFX2, id, &event.EventFile{ID: id, Version: common.GameVersionFFX2, Strings: objs})
	if err := event.ExportEventStringsToLocalizations(env, common.GameVersionFFX2, id); err != nil {
		t.Fatalf("export us com órfãs: %v", err)
	}
	rel, err := event.EventRelPath(id)
	if err != nil {
		t.Fatalf("relpath: %v", err)
	}
	modsPathFor := func(loc string) string {
		return filepath.Join(env.ModsDirFor(), common.GetLocalizationRootForVersion(common.GameVersionFFX2, loc), rel)
	}
	writeModsLang := func(loc string, rows []*event.LocalizedFieldStringObject) []byte {
		t.Helper()
		buf, err := event.EncodeLocalizedStrings(env, rows, loc, common.GameVersionFFX2)
		if err != nil {
			t.Fatalf("codificar mods %s: %v", loc, err)
		}
		p := modsPathFor(loc)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("mkdir mods %s: %v", loc, err)
		}
		if err := os.WriteFile(p, buf, 0o644); err != nil {
			t.Fatalf("gravar mods %s: %v", loc, err)
		}
		return buf
	}
	// jp/fr em mods com as 3 rows (órfãs inclusive); kr com 1 row (não pode
	// ser tocado); de sem cópia em mods (não pode ser criada).
	writeModsLang("jp", objs)
	writeModsLang("fr", objs)
	krBefore := writeModsLang("kr", objs[:1])
	// Carimbo sobre o `us` de 3 rows: o reload pós-save percebe a troca e
	// relê os binários do disco (é a prova de que nada ressuscita).
	event.StampEvent(env, common.GameVersionFFX2, id)

	clearDedupViewCache(env)
	entry, err := svc.GetEntry(KindEvents, id, common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("get com órfãs: %v", err)
	}
	if len(entry.Rows) != 3 {
		t.Fatalf("setup: esperava 3 rows no display, tem %d", len(entry.Rows))
	}
	entry.Rows = entry.Rows[:1] // payload do rascunho após deletar as órfãs
	if err := svc.ApplyTextCollection(KindEvents, common.GameVersionFFX2, dto.Collection{id: entry}); err != nil {
		t.Fatalf("save: %v", err)
	}

	decodeMods := func(loc string) []string {
		t.Helper()
		raw, err := os.ReadFile(modsPathFor(loc))
		if err != nil {
			t.Fatalf("ler mods %s: %v", loc, err)
		}
		fields, err := event.FromFieldStringData(env, raw, ffxencoding.GetCharsetForLanguage(loc), common.GameVersionFFX2)
		if err != nil {
			t.Fatalf("decodificar mods %s: %v", loc, err)
		}
		out := make([]string, len(fields))
		for i, f := range fields {
			out[i] = f.GetRegularString()
		}
		return out
	}
	if got := decodeMods(common.DefaultLocalization); len(got) != 1 || got[0] != sharedOriginal {
		t.Errorf("mods us = %v, esperado só a linha boa", got)
	}
	if got := decodeMods("jp"); len(got) != 1 || got[0] != "きょうゆう" {
		t.Errorf("mods jp = %v, esperado truncado na linha boa", got)
	}
	if got := decodeMods("fr"); len(got) != 1 {
		t.Errorf("mods fr tem %d rows, esperado truncado em 1", len(got))
	}
	krAfter, err := os.ReadFile(modsPathFor("kr"))
	if err != nil {
		t.Fatalf("ler mods kr: %v", err)
	}
	if string(krAfter) != string(krBefore) {
		t.Error("mods kr (1 row) não deveria ter sido tocado")
	}
	if _, err := os.Stat(modsPathFor("de")); !os.IsNotExist(err) {
		t.Errorf("mods de não deveria ter sido criado (err=%v)", err)
	}

	// Reload relendo o disco: sem o alinhamento, jp/fr de 3 rows fundidas
	// pelo máximo trariam as órfãs de volta aqui.
	reloaded, err := svc.GetEntry(KindEvents, id, common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("reload após save: %v", err)
	}
	if len(reloaded.Rows) != 1 || reloaded.Rows[0].MissingInOriginal {
		t.Errorf("reload ressuscitou órfãs: %+v", reloaded.Rows)
	}
}

// O comprimento das rows segue o arquivo do idioma alvo (`us`) NA FONTE
// lida, não o idioma mais longo: um jp pristine mais longo (credits-like)
// não pode esticar a tabela nem criar rows-fantasma no original.
func TestOriginalLengthFollowsSourceUsNotLongestLanguage(t *testing.T) {
	svc, env := seedDisplayRoot(t)
	const id = "zev001"
	seedEventsSynthetic(env, common.GameVersionFFX2, id, []string{sharedOriginal})
	seedEventsData(t, env, common.GameVersionFFX2, id)

	// data/jp passa a ter 3 rows; data/us continua com 1.
	mkJp := func(text string) *event.LocalizedFieldStringObject {
		fs := event.NewEmptyFieldString(env, ffxencoding.GetCharsetForLanguage("jp"), common.GameVersionFFX2)
		fs.SetRegularString(text)
		return event.NewLocalizedFieldStringObjectWithContent("jp", fs)
	}
	buf, err := event.EncodeLocalizedStrings(env, []*event.LocalizedFieldStringObject{
		mkJp("きょうゆう"), mkJp("よぶんいち"), mkJp("よぶんに"),
	}, "jp", common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("codificar jp longo: %v", err)
	}
	rel, err := event.EventRelPath(id)
	if err != nil {
		t.Fatalf("relpath: %v", err)
	}
	jpData := filepath.Join(env.Root(), common.GetLocalizationRootForVersion(common.GameVersionFFX2, "jp"), rel)
	if err := os.WriteFile(jpData, buf, 0o644); err != nil {
		t.Fatalf("gravar data jp longo: %v", err)
	}
	clearDedupViewCache(env)

	entry, err := svc.GetEntry(KindEvents, id, common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(entry.Rows) != 1 {
		t.Fatalf("rows=%d, esperado 1 (comprimento do us pristine): %+v", len(entry.Rows), entry.Rows)
	}
	if got := entry.Rows[0].Original[common.DefaultLocalization]; got != sharedOriginal {
		t.Errorf("original us = %q, esperado %q", got, sharedOriginal)
	}
}

// A exibição carrega a identidade estável gtk1 (TextRowKeyOf do pristine) nas
// rows casadas com o original — é ela que o payload do editor e a poda do save
// usam para casar sem confiar só no índice.
func TestGetEntryAssignsGTK1FromOriginal(t *testing.T) {
	svc, env := seedDisplayRoot(t)
	const id = "zev001"
	seedEventsSynthetic(env, common.GameVersionFFX2, id, []string{sharedOriginal})
	seedEventsData(t, env, common.GameVersionFFX2, id)

	entry, err := svc.GetEntry(KindEvents, id, common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(entry.Rows) != 1 {
		t.Fatalf("rows=%+v, esperado 1", entry.Rows)
	}
	key, kerr := textkey.Parse(entry.Rows[0].Key)
	if kerr != nil {
		t.Fatalf("row.Key=%q não é gtk1: %v", entry.Rows[0].Key, kerr)
	}
	if key.Title != "ffx2" || key.Version != common.GameVersionFFX2.String() ||
		key.Platform != env.Platform().String() || key.Part != "" ||
		key.Locale != common.DefaultLocalization || key.Path != entry.Metadata.Key ||
		key.Order != 0 || key.XXH64 != textkey.ContentHash(sharedOriginal) ||
		key.Raw != "" || !key.HasPair() ||
		*key.Src != common.DefaultLocalization || *key.Dst != common.DefaultTargetLocalization {
		t.Fatalf("row.Key=%q fora do esperado", entry.Rows[0].Key)
	}
	// Name/Index seguem intactos: são a coordenada física do binário.
	if entry.Rows[0].Index != 0 || entry.Rows[0].Name != "" {
		t.Fatalf("coordenada alterada: %+v", entry.Rows[0])
	}
}

// Round-trip display → save: a row exibida com chave gtk1 atravessa a poda do
// payload (prunePayload) sem ser descartada e mantém a coordenada do binário.
func TestDisplayGTK1RowSurvivesPrunePayload(t *testing.T) {
	svc, env := seedDisplayRoot(t)
	const id = "zev001"
	seedEventsSynthetic(env, common.GameVersionFFX2, id, []string{sharedOriginal})
	seedEventsData(t, env, common.GameVersionFFX2, id)

	entry, err := svc.GetEntry(KindEvents, id, common.GameVersionFFX2)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(entry.Rows) != 1 {
		t.Fatalf("rows=%d, esperado 1", len(entry.Rows))
	}
	entry.Rows[0].Text[common.DefaultLocalization] = "Traduzido"

	pruned, err := svc.prunePayload(env, KindEvents, common.GameVersionFFX2, dto.Collection{id: entry})
	if err != nil {
		t.Fatalf("poda do payload gtk1: %v", err)
	}
	rows := pruned[id].Rows
	if len(rows) != 1 {
		t.Fatalf("a row gtk1 não podia sair: %+v", rows)
	}
	if rows[0].Index != 0 || rows[0].Name != "" {
		t.Fatalf("coordenada perdida na poda: %+v", rows[0])
	}
}

// Referência deslocada no target (jp de mods com row inserida no topo) é
// realinhada pela chave DO IDIOMA entre source e target — não pela posição:
// o texto jp inserido não pode parar na row errada.
func TestWithOriginalRealignsReferenceByLanguageKey(t *testing.T) {
	env := newSvcTestEnv("", common.PlatformSteam, common.GameVersionFFX2, true)
	row := func(index int, us, jp string) dto.TextRow {
		return dto.TextRow{
			Index: index,
			Text:  map[string]string{common.DefaultLocalization: us, "jp": jp},
		}
	}
	orig := dto.FileEntry{Rows: []dto.TextRow{
		row(0, "Alpha line", "あ"),
		row(1, "Beta line", "び"),
	}}
	current := dto.FileEntry{Rows: []dto.TextRow{
		row(0, "Alpha line", "ず"), // jp inserido (corrupção/edição externa)
		row(1, "Beta line", "あ"),  // jp do Alpha deslocado; jp do Beta sumiu
	}}

	merged, _ := withOriginal(env, entryRef{kind: KindEvents, id: "zev001", version: common.GameVersionFFX2}, current, orig)
	if len(merged.Rows) != 2 {
		t.Fatalf("rows=%d, esperado 2: %+v", len(merged.Rows), merged.Rows)
	}
	if got := merged.Rows[0].Text["jp"]; got != "あ" {
		t.Errorf("row0 jp=%q, esperado %q (realinhado pela chave)", got, "あ")
	}
	if got := merged.Rows[1].Text["jp"]; got != "" {
		t.Errorf("row1 jp=%q, esperado vazio (jp do Beta ausente no target)", got)
	}
	key, kerr := textkey.Parse(merged.Rows[0].Key)
	if kerr != nil {
		t.Fatalf("row0 Key=%q não é gtk1: %v", merged.Rows[0].Key, kerr)
	}
	if key.Order != 0 || key.XXH64 != textkey.ContentHash("Alpha line") ||
		key.Locale != common.DefaultLocalization || key.Raw != "" {
		t.Errorf("row0 Key=%q fora do esperado (order 0, hash do us pristine)", merged.Rows[0].Key)
	}
}
