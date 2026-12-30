package text

// Regra do import multi para unidade que SÓ tem rows common e não existe no
// pristine da plataforma do combo: vira pulo/aviso agregado, nunca erro de
// "chave/unidade não existente". Row específica da plataforma ativa ausente,
// id inválido e plataforma sem fonte/pristine continuam sendo erro.

import (
	"fmt"
	"strings"
	"testing"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/textkey"
)

func multiCommonMissingOpts() common.TextImportOptions {
	return common.TextImportOptions{
		WriteMods:     true,
		Variant:       "u",
		SourceVariant: "u",
		MultiScope:    true,
	}
}

func summaryEntryFor(plan *textImportPlan, id string) (dto.ImportEntryInfo, bool) {
	for _, e := range plan.summary.Entries {
		if e.ID == id {
			return e, true
		}
	}
	return dto.ImportEntryInfo{}, false
}

// Unidade common-only ausente no pristine ps3 (que tem fonte válida): sem
// batch.Errors, com skip, cobertura common, entrada no summary e aviso
// agregado com o ID.
func TestImportMultiCommonOnlyMissingUnitSkippedNotError(t *testing.T) {
	f := setupPlatformImport(t, "ps3")
	missingUnit := "txtres/missing/common_unit"
	artifact := writePlatformArtifact(t, f, "ps3",
		gtkRow(PlatformCommon, f.part, missingUnit, "idX", 9, "us",
			textkey.ContentHash("Nada"), "Nada", "Nada"),
	)

	plan, err := buildTextImportPlan(config.LoadEnv(), f.part, "", []string{artifact},
		nil, false, nil, core.ValidationSourceFor(true, false), multiCommonMissingOpts())
	if err != nil {
		t.Fatalf("buildTextImportPlan: %v", err)
	}
	if len(plan.batch.Errors) != 0 || len(plan.summary.Errors) != 0 {
		t.Fatalf("unidade common-only ausente não pode gerar erro: batch=%v summary=%v",
			plan.batch.Errors, plan.summary.Errors)
	}
	foundSkip := false
	for _, is := range plan.summary.Skipped {
		if is.ID == missingUnit && strings.Contains(is.Reason, "unidade ausente") {
			foundSkip = true
		}
	}
	if !foundSkip {
		t.Fatalf("esperado skip common da unidade %s: %+v", missingUnit, plan.summary.Skipped)
	}
	if cov, ok := coverageOf(plan, PlatformCommon); !ok || cov.Skipped != 1 {
		t.Fatalf("cobertura common = %+v (ok=%v), quer skipped=1", cov, ok)
	}
	entry, ok := summaryEntryFor(plan, missingUnit)
	if !ok {
		t.Fatalf("entrada %s ausente em summary.Entries: %+v", missingUnit, plan.summary.Entries)
	}
	if entry.Key != f.part+"/"+missingUnit || entry.IndexCount != 1 || entry.SkippedRows != 1 ||
		entry.Error != "" || entry.ChangedTexts != 0 {
		t.Fatalf("entrada da unidade pulada inesperada: %+v", entry)
	}
	if plan.summary.EntryCount != 0 || plan.summary.TotalIndices != 0 || plan.batch.EntryCount != 0 {
		t.Fatalf("unidade pulada não pode entrar nos contadores: summary=(%d,%d) batch=%d",
			plan.summary.EntryCount, plan.summary.TotalIndices, plan.batch.EntryCount)
	}
	if len(plan.units) != 0 {
		t.Fatalf("unidade pulada não pode entrar em plan.units: %+v", plan.units)
	}
	wantWarn := "1 linha(s) common de 1 unidade(s) sem unidade no pristine de ps3 ignorada(s) no import multi: " + missingUnit
	if joined := strings.Join(plan.batch.Warnings, "\n"); !strings.Contains(joined, wantWarn) {
		t.Fatalf("aviso agregado inesperado no batch: %q (quer %q)", joined, wantWarn)
	}
	if joined := strings.Join(plan.summary.Warnings, "\n"); !strings.Contains(joined, wantWarn) {
		t.Fatalf("aviso agregado inesperado no summary: %q (quer %q)", joined, wantWarn)
	}
}

// A MESMA unidade ausente, mas com row específica da plataforma ativa (ps3):
// o erro de resolução permanece — a tolerância é só para common-only.
func TestImportMultiActiveMissingUnitStillErrors(t *testing.T) {
	f := setupPlatformImport(t, "ps3")
	missingUnit := "txtres/missing/active_unit"
	artifact := writePlatformArtifact(t, f, "ps3",
		gtkRow("ps3", f.part, missingUnit, "idY", 10, "us",
			textkey.ContentHash("Src"), "Src", "Tgt"),
	)

	plan, err := buildTextImportPlan(config.LoadEnv(), f.part, "", []string{artifact},
		nil, false, nil, core.ValidationSourceFor(true, false), multiCommonMissingOpts())
	if err != nil {
		t.Fatalf("buildTextImportPlan: %v", err)
	}
	if len(plan.batch.Errors) == 0 {
		t.Fatalf("row específica da ativa em unidade ausente deve gerar erro")
	}
	joined := strings.Join(plan.batch.Errors, "\n")
	if !strings.Contains(joined, missingUnit) {
		t.Fatalf("erro deveria citar a unidade %s: %s", missingUnit, joined)
	}
	if entry, ok := summaryEntryFor(plan, missingUnit); !ok || entry.Error == "" {
		t.Fatalf("entrada de erro deveria manter Error preenchido: %+v (ok=%v)", entry, ok)
	}
	if joinedWarn := strings.Join(plan.batch.Warnings, "\n"); strings.Contains(joinedWarn, "ignorada(s) no import multi") {
		t.Fatalf("row específica ausente não pode virar skip common: %v", plan.batch.Warnings)
	}
}

// O import normal (MultiScope=false) continua estrito para unidade
// common-only inteira ausente no pristine.
func TestPlatformImportCommonOnlyMissingUnitStillErrors(t *testing.T) {
	f := setupPlatformImport(t, "ps3")
	missingUnit := "txtres/missing/common_unit"
	artifact := writePlatformArtifact(t, f, "ps3",
		gtkRow(PlatformCommon, f.part, missingUnit, "idX", 9, "us",
			textkey.ContentHash("Nada"), "Nada", "Nada"),
	)
	opts := common.TextImportOptions{WriteMods: true, Variant: "u", SourceVariant: "u"}
	plan, err := buildTextImportPlan(config.LoadEnv(), f.part, "", []string{artifact},
		nil, false, nil, core.ValidationSourceFor(true, false), opts)
	if err != nil {
		t.Fatalf("buildTextImportPlan: %v", err)
	}
	if len(plan.batch.Errors) == 0 {
		t.Fatalf("import normal deve manter erro de resolução")
	}
	if joined := strings.Join(plan.batch.Errors, "\n"); !strings.Contains(joined, missingUnit) {
		t.Fatalf("erro deveria citar a unidade %s: %s", missingUnit, joined)
	}
	if joinedWarn := strings.Join(plan.batch.Warnings, "\n"); strings.Contains(joinedWarn, "ignorada(s) no import multi") {
		t.Fatalf("import normal não pode emitir aviso de skip multi: %v", plan.batch.Warnings)
	}
}

// Id inválido common-only não é engolido pela tolerância.
func TestImportMultiCommonOnlyInvalidIDStillErrors(t *testing.T) {
	f := setupPlatformImport(t, "ps3")
	badUnit := "////"
	artifact := writePlatformArtifact(t, f, "ps3",
		gtkRow(PlatformCommon, f.part, badUnit, "idZ", 11, "us",
			textkey.ContentHash("Nada"), "Nada", "Nada"),
	)
	plan, err := buildTextImportPlan(config.LoadEnv(), f.part, "", []string{artifact},
		nil, false, nil, core.ValidationSourceFor(true, false), multiCommonMissingOpts())
	if err != nil {
		t.Fatalf("buildTextImportPlan: %v", err)
	}
	if len(plan.batch.Errors) == 0 {
		t.Fatalf("id inválido common-only deve manter erro de resolução")
	}
	if joined := strings.Join(plan.batch.Errors, "\n"); !strings.Contains(joined, "id vazio") {
		t.Fatalf("erro deveria citar id vazio: %s", joined)
	}
	if joinedWarn := strings.Join(plan.batch.Warnings, "\n"); strings.Contains(joinedWarn, "ignorada(s) no import multi") {
		t.Fatalf("id inválido não pode emitir aviso de skip common: %v", plan.batch.Warnings)
	}
	if cov, ok := coverageOf(plan, PlatformCommon); ok && cov.Skipped != 0 {
		t.Fatalf("id inválido não pode contar skipped common: %+v", cov)
	}
}

// O aviso agregado mostra até 5 IDs e resume o restante em (+K).
func TestImportMultiCommonOnlyMissingWarningSampleLimit(t *testing.T) {
	f := setupPlatformImport(t, "ps3")
	units := make([]multiArtifactUnit, 0, 7)
	for i := 1; i <= 7; i++ {
		id := fmt.Sprintf("txtres/missing/unit_%02d", i)
		units = append(units, multiArtifactUnit{
			unitID: id,
			rows: []dto.TextRow{
				gtkRow(PlatformCommon, f.part, id, "idX", 9, "us",
					textkey.ContentHash("Nada"), "Nada", "Nada"),
			},
		})
	}
	artifact := writeMultiCollection(t, config.LoadEnv(), units...)
	plan, err := buildTextImportPlan(config.LoadEnv(), f.part, "", []string{artifact},
		nil, false, nil, core.ValidationSourceFor(true, false), multiCommonMissingOpts())
	if err != nil {
		t.Fatalf("buildTextImportPlan: %v", err)
	}
	if len(plan.batch.Errors) != 0 {
		t.Fatalf("erros inesperados: %v", plan.batch.Errors)
	}
	joined := strings.Join(plan.batch.Warnings, "\n")
	for _, want := range []string{
		"7 linha(s) common de 7 unidade(s)",
		"txtres/missing/unit_01",
		"txtres/missing/unit_05",
		"(+2)",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("aviso agregado sem %q: %v", want, plan.batch.Warnings)
		}
	}
	for _, absent := range []string{"unit_06", "unit_07"} {
		if strings.Contains(joined, absent) {
			t.Fatalf("amostra do aviso deveria limitar a 5 IDs (achou %s): %v", absent, plan.batch.Warnings)
		}
	}
	if len(plan.summary.Entries) != 7 {
		t.Fatalf("summary.Entries = %d, quer 7", len(plan.summary.Entries))
	}
}
