package services

// ALINHAMENTO DE ROWS DE EVENTO ENTRE TRADUÇÃO (mods/Steam) E ORIGINAL (PS3).
//
// O binário de evento não carrega um id estável por string: a row é a POSIÇÃO
// física no arquivo. Steam e PS3 podem ter contagens diferentes (o Steam tem
// telas de loading próprias, por exemplo), e aí casar por índice desloca todas
// as rows seguintes — a tabela mostra o original de outra linha.
//
// A âncora disponível é o "esqueleto de tags" da row ({MCR:…}, {PC:…},
// {CHOICE:…}, {TEXT_NEWLINE}…): a tradução preserva os mesmos códigos de
// controle da linha original. Quando as contagens diferem (ou o casamento
// posicional é fraco), procuramos um deslocamento constante que maximize as
// rows com o MESMO esqueleto. Sem confiança, fica o casamento posicional de
// sempre (comportamento anterior).

import (
	"regexp"
	"strings"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
)

var rowTagPattern = regexp.MustCompile(`\{[^}]*\}`)

// tagSkeleton devolve os códigos de controle da row, na ordem, sem o texto.
func tagSkeleton(s string) string {
	if s == "" {
		return ""
	}
	tags := rowTagPattern.FindAllString(s, -1)
	if len(tags) == 0 {
		return ""
	}
	return strings.Join(tags, "|")
}

// rowPrimaryText devolve o texto da row no idioma default (fallback para
// qualquer idioma preenchido) — só para comparar esqueleto/conteúdo.
func rowPrimaryText(row dto.TextRow) string {
	if t := row.Text[common.DefaultLocalization]; t != "" {
		return t
	}
	for _, t := range row.Text {
		if t != "" {
			return t
		}
	}
	return ""
}

// alignEventRows procura o deslocamento row-mod ↔ row-original que melhor
// casa os esqueletos de tag. Devolve (delta, true) quando há confiança;
// delta > 0 significa que a tradução tem linhas EXTRAS no início.
//
// Só entra quando as contagens diferem ou o casamento posicional (delta 0)
// cobre menos da metade das rows — em arquivos idênticos em estrutura nada
// muda. As linhas extras da tradução (fora do intervalo alinhado) ficam de
// fora: o jogo não tem slot para elas.
func alignEventRows(current, orig []dto.TextRow) (int, bool) {
	if len(current) == 0 || len(orig) == 0 {
		return 0, false
	}
	curTags := make([]string, len(current))
	curText := make([]string, len(current))
	for i := range current {
		t := rowPrimaryText(current[i])
		curText[i], curTags[i] = t, tagSkeleton(t)
	}
	origTags := make([]string, len(orig))
	origText := make([]string, len(orig))
	for j := range orig {
		t := rowPrimaryText(orig[j])
		origText[j], origTags[j] = t, tagSkeleton(t)
	}

	score := func(delta int) int {
		n := 0
		for i := range curTags {
			j := i - delta
			if j < 0 || j >= len(origTags) {
				continue
			}
			switch {
			case curTags[i] != "" && curTags[i] == origTags[j]:
				n++
			case curTags[i] == "" && origTags[j] == "":
				// Sem tags: igualdade de texto é o único sinal (row não traduzida).
				if curText[i] != "" && curText[i] == origText[j] {
					n++
				}
			}
		}
		return n
	}

	zero := score(0)
	if len(current) == len(orig) && zero*2 >= len(current) {
		return 0, false
	}

	limit := 64
	if limit > len(orig)-1 {
		limit = len(orig) - 1
	}
	best, bestScore := 0, zero
	for delta := -limit; delta <= limit; delta++ {
		if delta == 0 {
			continue
		}
		if s := score(delta); s > bestScore {
			best, bestScore = delta, s
		}
	}
	if best == 0 {
		return 0, false
	}

	overlap := 0
	for i := range curTags {
		j := i - best
		if j >= 0 && j < len(orig) {
			overlap++
		}
	}
	if !shiftAccepted(zero, bestScore, overlap) {
		return 0, false // sinal fraco: mantém o casamento posicional
	}
	return best, true
}

// shiftAccepted decide se o deslocamento vencedor é confiável. O escore de
// tags pode favorecer um deslocamento errado quando o arquivo repete muito os
// mesmos códigos (falas do mesmo personagem): exigimos melhora REAL sobre o
// casamento posicional (delta 0), não só um ponto a mais.
func shiftAccepted(zero, best, overlap int) bool {
	if best < 3 || overlap == 0 || best*2 < overlap {
		return false
	}
	if best-zero < 3 {
		return false
	}
	if zero > 0 && best < zero*2 {
		return false
	}
	return true
}
