package builders

// MOTOR DE APPLY DE TABELAS DE TEXTO (events e eventtable) — 4 fases.
//
// Todas as decisões são tomadas contra o estado PRÉ-aplicação, para o
// resultado não depender da ordem das entradas do lote:
//
//  1. defs do lote: hash → texto literal de 'us' (refs resolvem por aqui;
//     def fora do lote ⇒ identidade — a ref mantém o texto atual);
//  2. índice pré-estado: texto 'us' → todos os FieldStrings iguais em TODOS
//     os arquivos do ESCOPO (a alavanca da propagação: a edição de uma def
//     alcança as cópias — mesmo fora do lote — e cada binário tocado é
//     recompilado). Row.Divergent faz self-target e é excluída do grupo da
//     def, para B não ser sobrescrita por A;
//  3. coleta: valida a estrutura de cada entrada e agenda as mudanças —
//     um 'us' que difere do estado atual agenda TODAS as cópias dele;
//  4. escrita + save só dos arquivos realmente tocados.
//
// O escopo é quem separa data/ de .vbf: os dois fluxos rodam o MESMO motor;
// data/ lista tudo que está presente na árvore, o .vbf lista o que foi
// aberto no clique (sessão). Nada aqui decide presença — quem monta o
// escopo sabe o que está carregado.

import (
	"fmt"
	"sort"

	"ffresources/internal/families/ffx/codecs/event"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
)

// TableApplyScope é o conjunto de arquivos CARREGADOS onde o apply atua.
// Exportado porque o .vbf monta o escopo fora do pacote (a sessão de
// cliques); data/ monta o dele internamente.
type TableApplyScope struct {
	// Ids são os arquivos carregados no escopo (ordenados na saída).
	Ids []string
	// StringsFor devolve as strings do arquivo; nil/vazio = não carregado.
	StringsFor func(id string) []*event.LocalizedFieldStringObject
	// SetStrings substitui o slice do dono após a deleção estrutural do save.
	// Reslicing o retorno de StringsFor não alteraria EventFile/File/sessão.
	SetStrings func(id string, strings []*event.LocalizedFieldStringObject)
	// AlignAfterDelete, quando presente, roda após o Save de um arquivo que
	// sofreu deleção estrutural: alinha as cópias em mods/ dos demais idiomas
	// ao novo tamanho (a leitura funde os idiomas pelo máximo — cópia antiga
	// mais longa ressuscitaria as órfãs no próximo reload).
	AlignAfterDelete func(id string, kept []*event.LocalizedFieldStringObject) error
	// Save grava o binário do arquivo tocado em mods/.
	Save func(id string) error
}

// ApplyTextDTOWithScope roda o motor text-only com um escopo montado pelo
// chamador (o codec avulso também usa: row ausente NÃO significa delete).
func ApplyTextDTOWithScope(label string, c dto.Collection, scope TableApplyScope) error {
	return applyTextDTO(label, c, nil, scope)
}

// ApplyTextDTOWithScopeForSave roda o save do editor, no qual o payload já
// podado representa as rows físicas desejadas e as órfãs ausentes são deletadas.
func ApplyTextDTOWithScopeForSave(label string, c dto.Collection, scope TableApplyScope) error {
	return applyTextDTOForSave(label, c, nil, scope)
}

// applyTarget é um segmento 'us' alvo de escrita, com seu arquivo.
type applyTarget struct {
	fileID string
	fs     *event.FieldString
}

// applySlot devolve o índice FÍSICO no arquivo traduzido onde a row grava.
// Row marcada como ausente na tradução não tem slot (não dá para inserir
// linha no binário).
func applySlot(row dto.TextRow) (int, bool) {
	if row.MissingInTranslated {
		return 0, false
	}
	return row.Index, true
}

// applyChange é uma mudança agendada: todos os FieldStrings que devem
// passar a ter newText (em 'us', as cópias idênticas do estado pré-aplicação).
type applyChange struct {
	targets []applyTarget
	newText string
}

// applyTextDTO roda as 4 fases text-only sobre o lote e o escopo.
func applyTextDTO(label string, c dto.Collection, ids []string, scope TableApplyScope) error {
	return applyTextDTOMode(label, c, ids, scope, false)
}

// applyTextDTOForSave adiciona a remoção física das rows ausentes do payload.
func applyTextDTOForSave(label string, c dto.Collection, ids []string, scope TableApplyScope) error {
	return applyTextDTOMode(label, c, ids, scope, true)
}

// applyTextDTOMode roda as 4 fases sobre o lote e o escopo. label é o nome do
// kind para os logs/erros. structuralDelete é exclusivo do save do editor.
func applyTextDTOMode(label string, c dto.Collection, ids []string, scope TableApplyScope, structuralDelete bool) error {
	if structuralDelete && scope.SetStrings == nil {
		return fmt.Errorf("%s: escopo do save sem suporte a deleção de linhas", label)
	}
	filter := make(map[string]bool)
	if len(ids) > 0 {
		for _, id := range ids {
			filter[id] = true
		}
	}
	inBatch := func(id string) bool { return len(filter) == 0 || filter[id] }

	// Fase 1 — defs do lote: hash → texto literal de 'us'. Montadas antes
	// de qualquer escrita porque uma ref pode vir antes da def na ordem das
	// entradas. Ref não vira def (o valor dela é $hash, não texto).
	defs := make(map[string]string)
	for _, id := range c.SortedKeys() {
		if !inBatch(id) {
			continue
		}
		for _, row := range c[id].Rows {
			if row.Divergent {
				// Divergência não substitui a definição canônica do hash:
				// refs do lote continuam resolvendo para a def (A), não para
				// a cópia divergida (B).
				continue
			}
			t := row.Text[common.DefaultLocalization]
			if t == "" {
				continue
			}
			if _, isRef := refBare(row, t); isRef {
				continue
			}
			if h := row.Hash[common.DefaultLocalization]; h != "" {
				defs[h] = t
			}
		}
	}

	// Fase 2 — índice pré-estado: texto 'us' → todos os FieldStrings iguais
	// em TODOS os arquivos do escopo. É por ele que cada edição enxerga as
	// cópias ANTES de qualquer escrita: um texto novo igual ao velho de
	// outro arquivo não arrasta alvos alheios nem reverte rascunho de
	// terceiros. Tradução divergente não entra em grupo nenhum: dedupe é
	// de original para original.
	index := make(map[string][]applyTarget)
	for _, id := range scope.Ids {
		for _, obj := range scope.StringsFor(id) {
			if obj == nil {
				continue
			}
			fs := obj.GetLocalizedContent(common.DefaultLocalization)
			if fs == nil {
				continue
			}
			text := fs.GetRegularString()
			index[text] = append(index[text], applyTarget{fileID: id, fs: fs})
		}
	}

	// Fase 2½ — divergentes do lote: cada segmento 'us' com edição
	// DIVERGENTE é self-target — grava só nele. Anotados no pré-estado
	// para a expansão de grupo das edições normais filtrá-los: a def
	// editada com A não pode tocar a cópia que divergiu com B, em
	// nenhuma ordem de escrita do lote (freeze + exclusão = cada fs é
	// alvo de no máximo UMA mudança).
	divergent := divergentTableTargets(c, ids, scope, defs)

	// Fase 3 — coleta: valida tudo do lote antes de escrever qualquer coisa
	// (um DTO malformado não deixa meio arquivo aplicado).
	var failed, applied []string
	var usChanges, dirChanges []applyChange
	for _, id := range c.SortedKeys() {
		if !inBatch(id) {
			continue
		}
		strings := scope.StringsFor(id)
		if len(strings) == 0 {
			common.LogError("failed to update %s %s: arquivo não carregado no escopo", label, id)
			failed = append(failed, id)
			continue
		}
		us, dir, err := collectTableChanges(id, strings, c[id], defs, index, divergent)
		if err != nil {
			common.LogError("failed to update %s %s: %v", label, id, err)
			failed = append(failed, id)
			continue
		}
		usChanges = append(usChanges, us...)
		dirChanges = append(dirChanges, dir...)
		applied = append(applied, id)
	}
	if len(applied) == 0 && len(failed) == 0 {
		return fmt.Errorf("no matching %s entries in DTO to apply", label)
	}

	// Fase 4 — escrita: alvos congelados no pré-estado; conflitos (mesmo
	// texto velho editado de formas diferentes) resolvem por último da ordem
	// do lote (SortedKeys), mantendo o grupo inteiro alinhado.
	saveSet := make(map[string]bool)
	write := func(changes []applyChange) {
		for _, ch := range changes {
			for _, t := range ch.targets {
				if ch.newText == t.fs.GetRegularString() {
					continue
				}
				t.fs.SetRegularString(ch.newText)
				saveSet[t.fileID] = true
			}
		}
	}
	write(dirChanges)
	write(usChanges)

	// Delete estrutural: os textos já foram aplicados nos índices ORIGINAIS.
	// Agora as rows físicas ausentes do payload podado saem e o restante é
	// compactado na mesma ordem. Mesmo um delete só de rows vazias suja o
	// arquivo e força a gravação — sem isto saveSet continuaria vazio.
	truncated := map[string][]*event.LocalizedFieldStringObject{}
	if structuralDelete {
		for _, id := range applied {
			current := scope.StringsFor(id)
			keepSlot := make(map[int]bool, len(c[id].Rows))
			for _, row := range c[id].Rows {
				if slot, ok := applySlot(row); ok {
					keepSlot[slot] = true
				}
			}
			kept := make([]*event.LocalizedFieldStringObject, 0, len(current))
			for slot, obj := range current {
				if keepSlot[slot] {
					kept = append(kept, obj)
				}
			}
			if len(kept) != len(current) {
				scope.SetStrings(id, kept)
				saveSet[id] = true
				truncated[id] = kept
			}
		}
	}

	// Save: texto novo ou delete estrutural — o binário compilado vai para
	// mods/; a fonte (data/ ou container) fica intacta. Arquivo truncado
	// alinha as cópias dos demais idiomas em mods/ logo após gravar o `us`.
	var saveFailed []string
	for _, id := range scope.Ids {
		if !saveSet[id] {
			continue
		}
		if err := scope.Save(id); err != nil {
			common.LogVerbose("Error saving %s %s: %v", label, id, err)
			saveFailed = append(saveFailed, id)
			continue
		}
		if kept, ok := truncated[id]; ok && scope.AlignAfterDelete != nil {
			if err := scope.AlignAfterDelete(id, kept); err != nil {
				common.LogVerbose("Error aligning %s %s after delete: %v", label, id, err)
				saveFailed = append(saveFailed, id)
			}
		}
	}
	if len(failed) > 0 || len(saveFailed) > 0 {
		sort.Strings(failed)
		sort.Strings(saveFailed)
		return fmt.Errorf("failed to update %d %s(s): %v; failed to save %d %s(s): %v",
			len(failed), label, failed, len(saveFailed), label, saveFailed)
	}
	common.LogVerbose("%s processed successfully! (%d entries)", label, len(applied))
	return nil
}

// collectTableChanges valida a entrada e agenda as mudanças dela contra o
// estado pré-aplicação (index). Não escreve nada. divergent é o conjunto
// de segmentos 'us' com edição divergente NO LOTE: self-target na própria
// row e filtrados dos alvos de grupo das edições normais.
func collectTableChanges(fileID string, strings []*event.LocalizedFieldStringObject, entry dto.FileEntry, defs map[string]string, index map[string][]applyTarget, divergent map[*event.FieldString]bool) (usChanges, dirChanges []applyChange, err error) {
	dto.SortRows(entry.Rows)

	// Fase 1 — validação estrutural.
	for _, row := range entry.Rows {
		slot, ok := applySlot(row)
		if !ok {
			continue // row só no original: não há slot no arquivo traduzido
		}
		if slot < 0 || slot >= len(strings) {
			return nil, nil, fmt.Errorf("string index out of range for %s: %d", fileID, slot)
		}
		for lang, newText := range row.Text {
			if newText == "" {
				continue
			}
			if _, ok := common.SupportedLanguages[lang]; !ok {
				common.LogVerbose("unsupported localization %s for %s[%d]", lang, fileID, slot)
				continue
			}
			obj := strings[slot]
			if obj == nil {
				continue
			}
			if obj.GetLocalizedContent(lang) == nil {
				return nil, nil, fmt.Errorf("failed to get localized content for %s", lang)
			}
		}
	}

	// Fase 2 — agendamento contra o pré-estado.
	for _, row := range entry.Rows {
		slot, ok := applySlot(row)
		if !ok {
			continue
		}
		obj := strings[slot]
		if obj == nil {
			continue
		}
		for lang, newText := range row.Text {
			if newText == "" {
				continue
			}
			if _, ok := common.SupportedLanguages[lang]; !ok {
				continue
			}
			fs := obj.GetLocalizedContent(lang)

			if lang != common.DefaultLocalization {
				// Idiomas ≠ us nunca participam do dedup nem da
				// propagação: escrevem direto quando mudam.
				if newText != fs.GetRegularString() {
					dirChanges = append(dirChanges, applyChange{
						targets: []applyTarget{{fileID: fileID, fs: fs}},
						newText: newText,
					})
				}
				continue
			}

			// 'us': ref vira o texto da def do lote (sem def = identidade,
			// mantém o atual); literal editada agenda as cópias.
			if bare, isRef := refBare(row, newText); isRef {
				resolved, ok := defs[bare]
				if !ok {
					continue
				}
				newText = resolved
			}
			if newText == fs.GetRegularString() {
				continue // sem mudança no segmento desta row: nada a agendar
			}
			if row.Divergent {
				// Divergência: grava só NESTA row (self-target) — sem
				// expandir às cópias iguais e imune à propagação da def
				// no mesmo lote. O resultado não depende da ordem de
				// escrita: os divergentes saem dos grupos no pré-estado.
				usChanges = append(usChanges, applyChange{
					targets: []applyTarget{{fileID: fileID, fs: fs}},
					newText: newText,
				})
				continue
			}
			targets := index[fs.GetRegularString()]
			if len(targets) == 0 {
				targets = []applyTarget{{fileID: fileID, fs: fs}}
			} else if len(divergent) > 0 {
				targets = excludeDivergent(targets, divergent)
				if len(targets) == 0 {
					continue // o grupo inteiro divergiu: nada a replicar
				}
			}
			usChanges = append(usChanges, applyChange{targets: targets, newText: newText})
		}
	}
	return usChanges, dirChanges, nil
}

// divergentTableTargets anota os segmentos 'us' com edição divergente no
// lote (row.Divergent): a expansão de grupo das edições normais os exclui,
// então cada fs é alvo de no máximo UMA mudança — def com A e divergente
// com B no mesmo lote convergem independente da ordem de chaves.
func divergentTableTargets(c dto.Collection, ids []string, scope TableApplyScope, defs map[string]string) map[*event.FieldString]bool {
	filter := make(map[string]bool)
	if len(ids) > 0 {
		for _, id := range ids {
			filter[id] = true
		}
	}
	inBatch := func(id string) bool { return len(filter) == 0 || filter[id] }

	var divergent map[*event.FieldString]bool
	for _, id := range c.SortedKeys() {
		if !inBatch(id) {
			continue
		}
		strings := scope.StringsFor(id)
		for _, row := range c[id].Rows {
			slot, ok := applySlot(row)
			if !row.Divergent || !ok || slot < 0 || slot >= len(strings) {
				continue
			}
			newText := row.Text[common.DefaultLocalization]
			if newText == "" {
				continue
			}
			if bare, isRef := refBare(row, newText); isRef {
				resolved, ok := defs[bare]
				if !ok {
					continue
				}
				newText = resolved
			}
			obj := strings[slot]
			if obj == nil {
				continue
			}
			if fs := obj.GetLocalizedContent(common.DefaultLocalization); fs != nil {
				if newText == fs.GetRegularString() {
					continue
				}
				if divergent == nil {
					divergent = make(map[*event.FieldString]bool)
				}
				divergent[fs] = true
			}
		}
	}
	return divergent
}

// excludeDivergent devolve os alvos de grupo SEM os segmentos divergentes
// do lote. Cópia nova (alocada): index compartilha slices — filtrar no
// lugar corromperia o índice do pré-estado.
func excludeDivergent(targets []applyTarget, divergent map[*event.FieldString]bool) []applyTarget {
	out := make([]applyTarget, 0, len(targets))
	for _, t := range targets {
		if !divergent[t.fs] {
			out = append(out, t)
		}
	}
	return out
}
