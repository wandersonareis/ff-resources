package services

// DICIONÁRIO POR CHAVE (estilo FF13) PARA O TEXTO DO FFX.
//
// O binário de evento do FFX é POSICIONAL: não existe id por string. A chave
// estável é sintetizada do texto-FONTE (`us`) na árvore ORIGINAL do Steam —
// a mesma base em que a tradução foi feita:
//
//	chave = hash(us do original) + "#" + ocorrência
//
// A ocorrência desempata textos repetidos ("Save"/"Cancel"): a n-ésima vez do
// mesmo `us` no Steam casa com a n-ésima no original da plataforma. O índice
// é usado SÓ para percorrer o arquivo do Steam (o mod tem a mesma ordem) e
// para gravar no slot certo; o casamento com o original é pelo dicionário
// chave → row, não por posição.
//
// Rows do Steam sem chave no original (ex.: as telas "Installing…" do Steam)
// são ignoradas; rows do original sem chave no Steam entram marcadas como
// MissingInTranslated. Se a cobertura for baixa (original do Steam ausente,
// conteúdo regional diferente), a ponte devolve ok=false e o chamador cai no
// alinhamento por esqueleto de tags (original_align.go).
//
// TODO(ps3): SAVE. O store clonado é o binário do Steam; gravar nele com a
// estrutura/charset do PS3 corromperia o traduzido. A ponte marca as rows
// com SaveIndex e o apply bloqueia a gravação; salvar exige reconstruir o
// binário da plataforma (original do PS3 + us traduzido) — mesmo motor do
// import por chave.

import (
	"fmt"
	"regexp"

	"ffresources/internal/families/ffx/builders"
	"ffresources/internal/families/ffx/codecs/event"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"
)

var spaceTagPattern = regexp.MustCompile(`(?i)\{SPACE:[^}]*\}`)

// steamKey devolve a chave-base (hash do us) e a ocorrência da row. A chave
// usa SOMENTE o `us` (idioma-fonte da tradução), sem cair para outro idioma:
// os demais idiomas podem vir de origens diferentes quando só o us foi
// traduzido. Row sem us usa um sentinela (separadores vazios casam na ordem).
func steamKey(us string, counts map[string]int) (string, bool) {
	base := "<empty>"
	if us != "" {
		base = hash.Sum64Hex(usKeyText(us))
	}
	n := counts[base]
	counts[base] = n + 1
	return fmt.Sprintf("%s#%d", base, n), true
}

// usTextOf devolve exclusivamente o texto `us` da row ("" quando vazio).
func usTextOf(row dto.TextRow) string {
	return row.Text[common.DefaultLocalization]
}

// usKeyText normaliza o us para a chave: o `{SPACE:xxxx}` é padding de tela
// e varia entre as versões (Steam/PS3) sem mudar a frase. O texto exibido
// continua intacto; só a chave ignora o padding.
func usKeyText(us string) string {
	return spaceTagPattern.ReplaceAllString(us, "")
}

// buildSteamDictionary monta chave → índice da row no original da plataforma.
// Textos repetidos ficam em fila, na ordem em que aparecem.
func buildSteamDictionary(rows []dto.TextRow) map[string][]int {
	dict := make(map[string][]int, len(rows))
	counts := make(map[string]int, len(rows))
	for j := range rows {
		key, ok := steamKey(usTextOf(rows[j]), counts)
		if !ok {
			continue
		}
		dict[key] = append(dict[key], j)
	}
	return dict
}

// mergeEventBySteamKeys é a ponte PURA (sem I/O): recebe o estado atual
// (mods), o original do STEAM e o original da plataforma. Devolve ok=false
// quando a cobertura é insuficiente para confiar no dicionário.
func mergeEventBySteamKeys(ref entryRef, current, steam, orig dto.FileEntry) (dto.FileEntry, divergeDiag, bool) {
	if len(current.Rows) == 0 || len(steam.Rows) == 0 || len(orig.Rows) == 0 {
		return dto.FileEntry{}, divergeDiag{}, false
	}
	// O mod tem a MESMA ordem/contagem do original do Steam (foi gerado
	// sobre ele). Sem isso não há como usar o índice para percorrer o par.
	if len(steam.Rows) != len(current.Rows) {
		return dto.FileEntry{}, divergeDiag{}, false
	}

	dict := buildSteamDictionary(orig.Rows)
	counts := make(map[string]int, len(steam.Rows))
	mapped := make([]int, len(current.Rows))
	for i := range mapped {
		mapped[i] = -1
	}
	for i := range steam.Rows {
		key, ok := steamKey(usTextOf(steam.Rows[i]), counts)
		if !ok {
			continue
		}
		queue := dict[key]
		if len(queue) == 0 {
			continue
		}
		mapped[i] = queue[0]
		dict[key] = queue[1:]
	}

	covered := 0
	for _, j := range mapped {
		if j >= 0 {
			covered++
		}
	}
	// Menos da metade do original coberto: não é a mesma estrutura (ou a
	// árvore do Steam não é a fonte da tradução). Deixa o fallback decidir.
	if covered == 0 || covered*2 < len(orig.Rows) {
		return dto.FileEntry{}, divergeDiag{}, false
	}

	rawMods := len(current.Rows)
	byOrig := make([]*dto.TextRow, len(orig.Rows))
	onlyInMods := make([]DiagRow, 0)
	for i, j := range mapped {
		if j < 0 {
			onlyInMods = append(onlyInMods, diagRowOf(current.Rows[i].Index, current.Rows[i].Name, current.Rows[i].Text[common.DefaultLocalization]))
			continue
		}
		// Traduzido: `us` do mod (slot i); os OUTROS idiomas ficam como estão
		// no estado atual (store do mod) para o save não reescrever colunas
		// que não foram editadas. A coluna Original vem da row casada no
		// original da plataforma.
		text := copyTextMap(current.Rows[i].Text)
		if text == nil {
			text = make(map[string]string, 1)
		}
		slot := current.Rows[i].Index
		row := dto.TextRow{
			Index:     orig.Rows[j].Index, // identidade lógica (poda/original)
			SaveIndex: &slot,              // slot no binário de mods (save)
			Original:  copyTextMap(orig.Rows[j].Text),
			Text:      text,
		}
		byOrig[j] = &row
	}

	rows := make([]dto.TextRow, 0, len(orig.Rows))
	onlyInData := make([]DiagRow, 0)
	for j := range orig.Rows {
		if r := byOrig[j]; r != nil {
			rows = append(rows, *r)
			continue
		}
		onlyInData = append(onlyInData, diagRowOf(orig.Rows[j].Index, orig.Rows[j].Name, orig.Rows[j].Text[common.DefaultLocalization]))
		rows = append(rows, dto.TextRow{
			Index:               orig.Rows[j].Index,
			Original:            copyTextMap(orig.Rows[j].Text),
			MissingInTranslated: true,
		})
	}

	// Ponteiros de exibição = hash do original (mesmo contrato do merge por
	// posição).
	for i := range rows {
		if rows[i].Original == nil {
			continue
		}
		for lang, o := range rows[i].Original {
			if o == "" {
				continue
			}
			if rows[i].Hash == nil {
				rows[i].Hash = map[string]string{}
			}
			rows[i].Hash[lang] = hash.Sum64Hex(o)
		}
	}

	// Ordem da view = ordem do original da plataforma (o índice da row é o
	// slot de gravação no mod, que pode não ser monotônico aqui). Não
	// ordenar por Index: a linha do original sem tradução deve ficar na
	// posição dela.
	current.Rows = rows
	if current.Metadata.ID != "" {
		current.Metadata = current.Metadata.WithRowCount(len(rows))
	}
	return current, divergeDiag{
		ref:        ref,
		dataRows:   len(orig.Rows),
		modsRows:   rawMods,
		onlyInMods: onlyInMods,
		onlyInData: onlyInData,
	}, true
}

// mergeEventWithSteamDictionary lê o original do Steam (SourceSteam) e aplica
// a ponte. ok=false quando não há árvore do Steam configurada ou o arquivo
// não existe/é ilegível.
func mergeEventWithSteamDictionary(ref entryRef, current, orig dto.FileEntry) (dto.FileEntry, divergeDiag, bool) {
	if common.SteamOriginalRoot() == "" {
		return dto.FileEntry{}, divergeDiag{}, false
	}
	strs, err := event.ReadLocalizedEventStringsFrom(ref.id, ref.version, common.SourceSteam)
	if err != nil || len(strs) == 0 {
		return dto.FileEntry{}, divergeDiag{}, false
	}
	steam, ok := builders.BuildEventEntryDTOFrom(ref.id, ref.version, strs)
	if !ok {
		return dto.FileEntry{}, divergeDiag{}, false
	}
	return mergeEventBySteamKeys(ref, current, steam, orig)
}
