package services

// FONTE DA SESSÃO .vbf NO SAVE — o save da sessão acontece FORA do escopo
// WithVbfSourceReader (o estado já está decodificado em memória), mas os
// writers só gravam o binário que o jogo carrega: precisam de uma fonte que
// confirme a existência do caminho. Aqui montamos um overlay de EXISTÊNCIA
// (bytes vazios) com todos os caminhos carregados na sessão; nenhum writer
// lê esse overlay, só consulta Exists.

import (
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/families/ffx/codecs/event"
	"ffresources/internal/families/ffx/codecs/eventtable"
	"ffresources/internal/families/ffx/codecs/helpfile"
	"ffresources/internal/families/ffx/codecs/lockit"
	"ffresources/internal/families/ffx/codecs/objectsfile"
	"ffresources/internal/families/ffx/profile/common"
)

// vbfSessionSourcePaths devolve todos os caminhos (relativos ao
// GameFilesRoot) que a sessão do container carregou. O save instala esse
// conjunto como fonte para os writers resolverem a plataforma.
func vbfSessionSourcePaths(env *common.Env, vbfPath string) []string {
	st := stateFor(env)
	key := strings.ToLower(strings.TrimSpace(vbfPath))
	st.vbfSessionMu.Lock()
	defer st.vbfSessionMu.Unlock()
	sess := st.vbfSessions[key]
	if sess == nil {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	add := func(p string) {
		if p == "" || seen[p] {
			return
		}
		seen[p] = true
		out = append(out, p)
	}
	for _, k := range sess.kinds {
		ids := make([]string, 0, len(k.estado))
		for id := range k.estado {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			for _, p := range vbfSourcePathsFor(k.kind, k.version, id) {
				add(p)
			}
		}
	}
	sort.Strings(out)
	return out
}

// vbfSourcePathsFor lista os caminhos físicos de uma entrada/tabela da
// sessão. O save grava só `us`, mas a existência é por idioma: inclui todas
// as raízes para o writer não depender de qual localização foi clicada.
func vbfSourcePathsFor(kind string, version common.GameVersion, id string) []string {
	var out []string
	addLocales := func(rel string) {
		if rel == "" {
			return
		}
		for _, loc := range common.SupportedLanguageCodes() {
			out = append(out, filepath.ToSlash(filepath.Join(
				common.GetLocalizationRootForVersion(version, loc), rel)))
		}
	}
	switch kind {
	case KindEvents:
		if rel, err := event.EventRelPath(id); err == nil {
			addLocales(rel)
		}
	case KindBattleText, KindCloud, KindTutorial, KindMenuMain:
		for _, rel := range eventtable.RelPaths(kind, id) {
			addLocales(rel)
		}
	case KindHelp:
		for _, loc := range common.SupportedLanguageCodes() {
			out = append(out, helpfile.HelpPathForVersion(version, loc, id))
		}
	case KindLockit:
		if l, ok := lockit.LayoutForID(version, id); ok {
			for _, lang := range common.SupportedLanguageCodes() {
				out = append(out, l.RelPath(lang))
			}
		}
	case KindObjects:
		if key, ok := objectKeyForID(version, id); ok {
			if layout, ok := objectsfile.FileLayouts[key]; ok {
				addLocales(layout.PatternPath())
			}
		}
	case KindMacro:
		addLocales(filepath.Join("menu", "macrodic.dcp"))
	}
	return out
}
