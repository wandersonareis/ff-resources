// Caminhos de artefato por escopo de export: o dedup do marshal é por
// arquivo (mapa `seen` local à serialização), então o NOME do artefato
// precisa refletir o escopo do pedido — um subconjunto nunca pode colidir
// com o bulk completo (sobrescreveria o arquivo completo do tradutor).
//
// O formato do nome (plataforma por último, antes da extensão) é do núcleo
// compartilhado (shared/artifact.ArtifactNameSpec) via fachada
// artifactpaths.CanonicalExportPath; aqui só se traduz escopo/kind para
// base física. A pasta é a única exports/ (sem subpasta de plataforma).
package services

import (
	ffxpaths "ffresources/internal/families/ffx/artifactpaths"
	"fmt"

	"ffresources/internal/families/ffx/profile/common"
)

// treeBulkPrefix prefixa o base do artefato bulk gerado pela SELEÇÃO
// completa de um kind na árvore (checkbox da raiz). Separa o artefato
// vindo da árvore do canônico do export completo (mesmo conteúdo, outra
// origem) sem colidir com ele — e sem depender do nome no import, que
// casa o kind pelo metadata.key das entradas.
const treeBulkPrefix = "tree_"

// hasBulkArtifact informa se o kind tem artefato bulk ÚNICO (ids vazios =
// um arquivo por kind). lockit não tem: é sempre por entrada, então a
// marcação "kind completo" nele segue o caminho normal da seleção.
func hasBulkArtifact(kind string) bool {
	switch kind {
	case KindEvents, KindMacro, KindHelp, KindObjects,
		KindBattleText, KindCloud, KindTutorial, KindMenuMain:
		return true
	}
	return false
}

// eventsExportPath resolve o caminho do artefato JSON de events:
//   - ids vazio (tudo)     → [<prefix>]events_all_localizations[_<v>]_<plat>.json
//   - 1 entrada            → event_<id>_all_localizations[_<v>]_<plat>.json
//   - subconjunto          → events_sel_<n>_<id1>_all_localizations[_<v>]_<plat>.json
//
// prefix só vale no ramo bulk: subconjunto nunca carrega prefixo.
func eventsExportPath(env *common.Env, version common.GameVersion, ids []string, prefix string) (string, error) {
	switch len(ids) {
	case 0:
		return ffxpaths.CanonicalExportPath(env, "", prefix, "events", nil, version)
	case 1:
		return ffxpaths.CanonicalExportPath(env, "", "", "event", ids, version)
	default:
		return ffxpaths.CanonicalExportPath(env, "", "", "events", ids, version)
	}
}

// objectsBulkPath resolve o caminho do artefato JSON ÚNICO de objects
// (export completo): [<prefix>]objects_all_localizations[_<v>]_<plat>.json
// em exports/.
func objectsBulkPath(env *common.Env, version common.GameVersion, prefix string) (string, error) {
	return ffxpaths.CanonicalExportPath(env, "", prefix, "objects", nil, version)
}

// tableBulkNames mapeia kind de tabela → base do artefato bulk em exports/.
// O nome é da FAMÍLIA FÍSICA, nunca de um id de entrada — é a régua do
// topo deste arquivo: o bulk completo não pode colidir com o artefato
// por-entrada, senão a seleção sobrescreveria o arquivo do tradutor:
//   - battletext → battletext (nenhuma entrada tem esse id);
//   - cloud      → cloudsave (diretório real do jogo; a entrada "cloud"
//     já usa cloud_all_localizations);
//   - menumain   → mainmenu (a entrada "menumain" já usa
//     menumain_all_localizations);
//   - tutorial   → tuto (as entradas "tutorial"/"tuto0000" já usam
//     tutorial_all_localizations/tuto0000_all_localizations).
var tableBulkNames = map[string]string{
	KindBattleText: "battletext",
	KindCloud:      "cloudsave",
	KindMenuMain:   "mainmenu",
	KindTutorial:   "tuto",
}

// tableBulkPath resolve o caminho do artefato JSON ÚNICO do export
// completo (ids vazio) dos kinds de tabela: exports/<base>_all_localizations
// [_<versão>]_<plat>.json — irmão do bulk de objects (objectsBulkPath), mesmo
// padrão de dedup global entre entradas no WriteObjectsFile.
func tableBulkPath(env *common.Env, kind string, version common.GameVersion, prefix string) (string, error) {
	base, ok := tableBulkNames[kind]
	if !ok {
		return "", fmt.Errorf("sem nome bulk registrado para o kind: %s", kind)
	}
	return ffxpaths.CanonicalExportPath(env, "", prefix, base, nil, version)
}

// macroExportPath resolve o caminho do artefato JSON do dicionário:
//   - ids vazio (tudo)  → exports/macrodic/macro_dictionary_all_localizations
//     [_<v>]_<plat> (artefato canônico, mesmo do import padrão);
//   - 1 chunk           → macro_chunk_NN_all_localizations[_<v>]_<plat>
//   - subconjunto       → macro_sel_<n>_<chunk1>_all_localizations[_<v>]_<plat>
func macroExportPath(env *common.Env, version common.GameVersion, ids []string, prefix string) (string, error) {
	switch len(ids) {
	case 0:
		return ffxpaths.CanonicalExportPath(env, "macrodic", prefix, "macro_dictionary", nil, version)
	case 1:
		return ffxpaths.CanonicalExportPath(env, "macrodic", "", "macro", ids, version)
	default:
		return ffxpaths.CanonicalExportPath(env, "macrodic", "", "macro", ids, version)
	}
}
