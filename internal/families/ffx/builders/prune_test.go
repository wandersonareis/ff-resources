package builders_test

import (
	ffxmetadata "ffresources/internal/families/ffx/profile/metadata"
	"testing"

	"ffresources/internal/families/ffx/builders"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
)

// entryWith monta uma FileEntry com as rows dadas (Index/Name/Text us).
func entryWith(rows ...dto.TextRow) dto.FileEntry {
	return dto.FileEntry{
		Metadata: ffxmetadata.NewMacroMetadata(common.GameVersionFFX2, 7).WithRowCount(len(rows)),
		Rows:     rows,
	}
}

func row(index int, name, text string) dto.TextRow {
	return dto.TextRow{Index: index, Name: name, Text: map[string]string{"us": text}}
}

func collection(id string, entry dto.FileEntry) dto.Collection {
	return dto.Collection{id: entry}
}

// O caso do dicionário: o mods tem rows "name_simplified" que o original não
// tem (ponteiro simplified errado no arquivo traduzido). A poda remove só
// essas linhas e mantém TODAS as do original.
func TestPruneNotInOriginalRemoveSoAsOrfas(t *testing.T) {
	original := collection("chunk_07", entryWith(
		row(108, "name", "Besaid Aurochs"),
		row(109, "name", "Zanarkand Abes"),
		row(110, "name", "--------"),
	))
	entrada := collection("chunk_07", entryWith(
		row(108, "name", "Besaid Aurochs"),
		row(108, "name_simplified", "esaid Aurochs"),
		row(109, "name", "Zanarkand Abes"),
		row(109, "name_simplified", "anarkand Abes"),
		row(110, "name", "--------"),
		row(110, "name_simplified", "-------"),
	))

	out, pruned, err := builders.PruneNotInOriginal(entrada, original)
	if err != nil {
		t.Fatalf("poda não deveria falhar: %v", err)
	}
	rows := out["chunk_07"].Rows
	if len(rows) != 3 {
		t.Fatalf("esperava 3 linhas (as do original), veio %d", len(rows))
	}
	for _, r := range rows {
		if r.Name == "name_simplified" {
			t.Fatalf("linha órfã sobreviveu: %+v", r)
		}
	}
	if len(pruned["chunk_07"]) != 3 {
		t.Fatalf("esperava 3 linhas podadas, veio %d", len(pruned["chunk_07"]))
	}
	if got := pruned["chunk_07"][1]; got.Index != 109 || got.Name != "name_simplified" || got.TextOf("us") != "anarkand Abes" {
		t.Fatalf("relatório da poda sem o texto completo: %+v", got)
	}
	if out["chunk_07"].Metadata.RowCount != 3 {
		t.Fatalf("metadata.rowCount devia acompanhar a poda: %d", out["chunk_07"].Metadata.RowCount)
	}
}

// Guarda: o binário não aceita menos linhas que o original. Se o rascunho
// perdeu uma linha do original, a poda aborta (nada é gravado).
func TestPruneNotInOriginalRecusaPerderLinhaDoOriginal(t *testing.T) {
	original := collection("chunk_07", entryWith(
		row(108, "name", "Besaid Aurochs"),
		row(109, "name", "Zanarkand Abes"),
	))
	entrada := collection("chunk_07", entryWith(
		row(108, "name", "Besaid Aurochs"),
		row(108, "name_simplified", "esaid Aurochs"),
	))

	if _, _, err := builders.PruneNotInOriginal(entrada, original); err == nil {
		t.Fatal("esperava erro: a linha 109 do original sumiu do rascunho")
	}
}

// Linha que existe no original SÓ em outro idioma: a linha fica, mas o texto
// do idioma sem par sai (o caso do "simplified" no us onde só o de o tem).
func TestPruneNotInOriginalPorIdioma(t *testing.T) {
	original := collection("chunk_07", entryWith(
		dto.TextRow{Index: 1, Name: "name_simplified", Text: map[string]string{"de": "Kurz"}},
	))
	entrada := collection("chunk_07", entryWith(
		dto.TextRow{
			Index: 1,
			Name:  "name_simplified",
			Text:  map[string]string{"de": "Kurz", "us": "anarkand Abes"},
		},
	))

	out, pruned, err := builders.PruneNotInOriginal(entrada, original)
	if err != nil {
		t.Fatalf("poda não deveria falhar: %v", err)
	}
	rows := out["chunk_07"].Rows
	if len(rows) != 1 {
		t.Fatalf("a linha do original não pode sair: %d", len(rows))
	}
	if _, ok := rows[0].Text["us"]; ok {
		t.Fatalf("texto us sem par devia sair: %+v", rows[0].Text)
	}
	if rows[0].Text["de"] != "Kurz" {
		t.Fatalf("texto de (existe no original) devia ficar: %+v", rows[0].Text)
	}
	if len(pruned["chunk_07"]) != 1 {
		t.Fatalf("esperava 1 idioma podado, veio %d", len(pruned["chunk_07"]))
	}
	got := pruned["chunk_07"][0]
	if got.TextOf("us") != "anarkand Abes" || len(got.Langs) != 1 || got.Langs[0] != "us" {
		t.Fatalf("relatório por idioma incorreto: %+v", got)
	}
}

// Com chave estável, o casamento é por identidade (não pelo índice que o
// payload carrega — ele pode vir deslocado de outra plataforma) e o índice
// físico é resolvido pelo pristine local.
func TestPruneMatchesByKeyResolvesIndex(t *testing.T) {
	counts := map[string]int{}
	kAlpha := common.SourceKey("Alpha line", "name", counts)
	kBeta := common.SourceKey("Beta line", "name", counts)

	original := collection("chunk_07", entryWith(
		row(10, "name", "Alpha line"),
		row(11, "name", "Beta line"),
	))
	// Payload com índices trocados (cross-plataforma): só a chave diz quem é quem.
	beta := row(0, "name", "Beta traduzido")
	beta.Key = kBeta
	alpha := row(1, "name", "Alpha traduzido")
	alpha.Key = kAlpha
	entrada := collection("chunk_07", entryWith(beta, alpha))

	out, _, err := builders.PruneNotInOriginal(entrada, original)
	if err != nil {
		t.Fatalf("poda por chave não deveria falhar: %v", err)
	}
	rows := out["chunk_07"].Rows
	if len(rows) != 2 {
		t.Fatalf("esperava 2 linhas, veio %d: %+v", len(rows), rows)
	}
	byText := map[string]dto.TextRow{}
	for _, r := range rows {
		byText[r.Text["us"]] = r
	}
	if got := byText["Alpha traduzido"]; got.Index != 10 {
		t.Errorf("Alpha pela chave resolveu para index=%d, esperado 10", got.Index)
	}
	if got := byText["Beta traduzido"]; got.Index != 11 {
		t.Errorf("Beta pela chave resolveu para index=%d, esperado 11", got.Index)
	}
}

// gtk1Of monta a chave gtk1 de exibição de uma row pristine (o mesmo
// TextRowKeyOf do serviço), usada no payload v4.
func gtk1Of(t *testing.T, entry dto.FileEntry, r dto.TextRow) string {
	t.Helper()
	k, err := testEnv(common.GameVersionFFX2).TextRowKeyOf(common.GameVersionFFX2, entry, r, common.DefaultLocalization)
	if err != nil {
		t.Fatalf("gtk1 da row %+v: %v", r, err)
	}
	return k.String()
}

// Payload v4 (row.Key gtk1): o casamento é pela identidade PORTÁTIL da chave
// (hash do us + Name + Order), então o índice deslocado do payload não
// importa e a coordenada física sai do pristine local.
func TestPruneMatchesGTK1KeyResolvesIndex(t *testing.T) {
	original := collection("chunk_07", entryWith(
		row(10, "name", "Alpha line"),
		row(11, "name", "Beta line"),
	))
	// Payload com índices trocados: só a identidade da chave diz quem é quem.
	beta := row(0, "name", "Beta traduzido")
	beta.Key = gtk1Of(t, original["chunk_07"], row(11, "name", "Beta line"))
	alpha := row(1, "name", "Alpha traduzido")
	alpha.Key = gtk1Of(t, original["chunk_07"], row(10, "name", "Alpha line"))
	entrada := collection("chunk_07", entryWith(beta, alpha))

	out, _, err := builders.PruneNotInOriginal(entrada, original)
	if err != nil {
		t.Fatalf("poda por gtk1 não deveria falhar: %v", err)
	}
	rows := out["chunk_07"].Rows
	if len(rows) != 2 {
		t.Fatalf("esperava 2 linhas, veio %d: %+v", len(rows), rows)
	}
	byText := map[string]dto.TextRow{}
	for _, r := range rows {
		byText[r.Text["us"]] = r
	}
	if got := byText["Alpha traduzido"]; got.Index != 10 {
		t.Errorf("Alpha pelo gtk1 resolveu para index=%d, esperado 10", got.Index)
	}
	if got := byText["Beta traduzido"]; got.Index != 11 {
		t.Errorf("Beta pelo gtk1 resolveu para index=%d, esperado 11", got.Index)
	}
}

// Chave presente no payload mas ausente no pristine local: a row é podada
// (nunca aplicada na posição chutada) — e o guarda continua cobrindo as
// rows do original que faltarem no payload.
func TestPruneKeyAbsentLocallyDropsRow(t *testing.T) {
	counts := map[string]int{}
	kAlpha := common.SourceKey("Alpha line", "name", counts)
	original := collection("chunk_07", entryWith(
		row(10, "name", "Alpha line"),
		row(11, "name", "Beta line"),
	))
	alpha := row(10, "name", "Alpha traduzido")
	alpha.Key = kAlpha
	ghost := row(11, "name", "Fantasma traduzido")
	ghost.Key = "0123456789abcdef#0|name"
	entrada := collection("chunk_07", entryWith(alpha, ghost))

	if _, _, err := builders.PruneNotInOriginal(entrada, original); err == nil {
		t.Fatal("esperava erro: a linha do Beta (original) sumiu do payload")
	}

	// Com o Beta presente, a fantasma sai podada e o save segue.
	kBeta := common.SourceKey("Beta line", "name", map[string]int{})
	beta := row(99, "name", "Beta traduzido")
	beta.Key = kBeta
	entrada2 := collection("chunk_07", entryWith(alpha, beta, ghost))
	out, pruned, err := builders.PruneNotInOriginal(entrada2, original)
	if err != nil {
		t.Fatalf("poda não deveria falhar: %v", err)
	}
	if len(out["chunk_07"].Rows) != 2 {
		t.Fatalf("fantasma deveria sair: rows=%d", len(out["chunk_07"].Rows))
	}
	if len(pruned["chunk_07"]) != 1 || pruned["chunk_07"][0].TextOf("us") != "Fantasma traduzido" {
		t.Fatalf("relatório: %+v", pruned["chunk_07"])
	}
}

// No modo por chave, a guarda só exige as rows do original COM slot `us`
// (as de referência, sem texto us, não são linhas físicas do target).
func TestPruneKeyModeReferenceOnlyOriginalNotRequired(t *testing.T) {
	kAlpha := common.SourceKey("Alpha line", "name", map[string]int{})
	original := collection("chunk_07", entryWith(
		row(10, "name", "Alpha line"),
		dto.TextRow{Index: 11, Name: "name", Text: map[string]string{"jp": "び"}},
	))
	alpha := row(10, "name", "Alpha traduzido")
	alpha.Key = kAlpha
	entrada := collection("chunk_07", entryWith(alpha))

	out, _, err := builders.PruneNotInOriginal(entrada, original)
	if err != nil {
		t.Fatalf("row só de referência não pode bloquear o save: %v", err)
	}
	if len(out["chunk_07"].Rows) != 1 {
		t.Fatalf("esperava só a linha do us: %+v", out["chunk_07"].Rows)
	}
}

// Sem original (arquivo só em mods ou fora de data/) nada é podado nem
// rejeitado: não há com o que comparar.
func TestPruneNotInOriginalSemOriginal(t *testing.T) {
	entrada := collection("chunk_07", entryWith(row(1, "name", "x"), row(1, "name_simplified", "y")))

	out, pruned, err := builders.PruneNotInOriginal(entrada, dto.Collection{})
	if err != nil {
		t.Fatalf("sem original não deve falhar: %v", err)
	}
	if len(out["chunk_07"].Rows) != 2 || len(pruned) != 0 {
		t.Fatalf("sem original a entrada deve passar intacta: rows=%d pruned=%d", len(out["chunk_07"].Rows), len(pruned))
	}
}
