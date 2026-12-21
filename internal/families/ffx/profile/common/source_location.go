package common

// Localização da FONTE pristine de um arquivo do jogo, com o nome/caixa
// reais da plataforma. É o que os escritores usam para:
//
//   - gerar o binário em mods/ com o MESMO caminho/caixa da plataforma
//     (PS3 solto FFX_Data/GameData/PS3Data/LocKit/…; entrada do PSARC com o
//     Entry.Name real);
//   - não criar binário para um caminho que não existe na fonte (fantasma).
//
// A ordem é a mesma da leitura do app: disco solto (inclusive a árvore
// extraída) > PSARC > overlay do .vbf. O mods/ NUNCA é fonte.

import (
	"path/filepath"
	"strings"
)

// SourceLocation é o retrato da fonte de um caminho relativo ao
// GameFilesRoot.
type SourceLocation struct {
	// Rel é o caminho relativo ao GameFilesRoot com a caixa REAL: o caminho
	// do solto no disco (ResolvePathCI) ou o Entry.Name do PSARC (sem a barra
	// inicial).
	Rel string
	// Path é o caminho absoluto do solto no disco ("" para entrada do PSARC
	// e para o overlay do .vbf).
	Path string
	// Exists informa se a fonte contém o arquivo.
	Exists bool
	// Psarc marca Rel vindo de uma entrada do PSARC (e não de um solto).
	Psarc bool
}

// normalizeRel normaliza um caminho relativo do jogo para o formato do
// app: separador "/", sem barra inicial, limpo.
func normalizeRel(rel string) string {
	rel = strings.ReplaceAll(strings.TrimSpace(rel), "\\", "/")
	rel = strings.TrimPrefix(rel, "/")
	rel = filepath.ToSlash(filepath.Clean(filepath.FromSlash(rel)))
	if rel == "." || rel == "" || strings.HasPrefix(rel, "../") {
		return ""
	}
	return rel
}

// ResolveSourceLocation resolve o arquivo na fonte pristine da plataforma
// ativa, mantendo a caixa real. Caminho ausente devolve Exists=false (o
// chamador NÃO deve criar o binário).
func ResolveSourceLocation(rel string) SourceLocation {
	rel = normalizeRel(rel)
	if rel == "" {
		return SourceLocation{}
	}
	// 1) Solto no disco (inclui a árvore extraída do Steam). O jogo lê o
	// solto antes do archive; a caixa real é a do disco.
	if abs, ok := ResolvePathCI(filepath.FromSlash(rel)); ok {
		if real, ok := relFromRoot(abs); ok {
			return SourceLocation{Rel: real, Path: abs, Exists: true}
		}
	}
	// 2) Entrada do PSARC ativo (PS3 único / PS4 partes). O nome do TOC é a
	// caixa real da plataforma.
	if a := ActivePsarc(); a != nil {
		if i, ok := a.Lookup(rel); ok {
			name := strings.TrimPrefix(filepath.ToSlash(a.EntryAt(i).Name), "/")
			if name != "" {
				return SourceLocation{Rel: name, Exists: true, Psarc: true}
			}
		}
	}
	// 3) Complemento data/common (compartilhado entre plataformas).
	if abs, ok := resolveCommonPath(rel); ok {
		if relCommon, rerr := filepath.Rel(DataCommonDir(), abs); rerr == nil {
			relCommon = filepath.ToSlash(relCommon)
			if relCommon != "." && !strings.HasPrefix(relCommon, "../") {
				return SourceLocation{Rel: relCommon, Path: abs, Exists: true}
			}
		}
	}
	// 4) Overlay do .vbf (sessão de leitura do container). O caminho interno
	// do .vbf é o canônico do app; não há um nome de disco para recuperar.
	if VbfSourceActive() {
		if _, ok := vbfLookup(rel); ok {
			return SourceLocation{Rel: rel, Exists: true}
		}
	}
	return SourceLocation{}
}

// ModsPathForSource devolve o destino em mods/ para o binário de um caminho
// relativo do jogo, usando o NOME/CAIXA REAIS da fonte. ok=false quando a
// fonte não existe (nenhum binário deve ser criado).
//
// Se já existe um arquivo no mods/ com outra caixa (overlay antigo), ele é
// reutilizado para não criar duplicata de caixa no Linux; a limpeza de mods
// normaliza essa caixa para a da fonte.
func ModsPathForSource(rel string) (string, bool) {
	rel = normalizeRel(rel)
	if rel == "" {
		return "", false
	}
	loc := ResolveSourceLocation(rel)
	if !loc.Exists {
		return "", false
	}
	if existing, ok := ResolveModsCIPath(filepath.FromSlash(rel)); ok {
		return existing, true
	}
	return ModsPathFor(loc.Rel), true
}
