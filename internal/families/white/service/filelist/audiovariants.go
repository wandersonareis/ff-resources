package filelist

import (
	"slices"
	"strings"
	"sync"

	fl "ffresources/internal/families/white/codecs/filelist"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
)

// ÁUDIO REAL DA PART POR PLATAFORMA: as siglas dos filelists de áudio (u/c no
// part1/2, a/v no part3) derivadas da DESCOBERTA dos índices, não só da
// convenção hardcoded (parts.Siglas()). Versões regionais de console podem ter
// um áudio só (EUA: u/a, sem c/v) ou siglas extras (e/j) — a descoberta reflete
// o que a instalação realmente tem. Sem instalação (testes/CI) cai na convenção.
//
// Os caches são chaveados por part|plataforma|gameRoot: trocar plataforma ou
// raiz gera chave nova (rebuild); inserts/saves/populate chamam
// invalidateAudioCaches (junto de InvalidateFilelistCaches/InvalidateImageFileIndex).

var (
	audioVariantsMu    sync.Mutex
	audioVariantsCache = map[string][]string{}

	audioMembershipMu    sync.Mutex
	audioMembershipCache = map[string]map[string][]string{}
)

// invalidateAudioCaches limpa os caches de variantes/membership de áudio.
func invalidateAudioCaches() {
	audioVariantsMu.Lock()
	audioVariantsCache = map[string][]string{}
	audioVariantsMu.Unlock()
	audioMembershipMu.Lock()
	audioMembershipCache = map[string]map[string][]string{}
	audioMembershipMu.Unlock()
}

// audioCacheKey identifica a descoberta de uma part: part|plataforma|gameRoot.
func audioCacheKey(p parts.Part) string {
	return p.ID() + "|" + common.CurrentPlatform().String() + "|" + config.GameRoot(p.ID())
}

// AudioVariants devolve as siglas de áudio REAIS da part na plataforma ativa,
// em ordem canônica (parts.Siglas() primeiro) e depois as extras descobertas
// (e/j…). Sem instalação devolve parts.Siglas(). É a lista que o fan-out de
// leitura de uma ref NEUTRA consulta (mods/<part>_<sigla>), e a base do
// membership por áudio.
func AudioVariants(part string) []string {
	p := parts.Get(config.NormalizePart(part))
	key := audioCacheKey(p)
	audioVariantsMu.Lock()
	if v, ok := audioVariantsCache[key]; ok {
		audioVariantsMu.Unlock()
		return v
	}
	audioVariantsMu.Unlock()

	v := audioVariantsFromDiscovery(p)
	if len(v) == 0 {
		v = append([]string{}, p.Siglas()...)
	}
	audioVariantsMu.Lock()
	audioVariantsCache[key] = v
	audioVariantsMu.Unlock()
	return v
}

// audioVariantsFromDiscovery lê as variantes dos Roots descobertos (a sigla
// real de cada índice de áudio). Ordem: canônica primeiro (estável), extras
// depois (ordem da descoberta). nil quando a descoberta não traz variante
// (sem instalação) — quem chama decide o fallback.
func audioVariantsFromDiscovery(p parts.Part) []string {
	disc := DiscoverPartForPlatform(p, common.CurrentPlatform())
	seen := map[string]bool{}
	for _, r := range disc.Roots {
		if v := strings.ToLower(strings.TrimSpace(r.Variant)); v != "" {
			seen[v] = true
		}
	}
	if len(seen) == 0 {
		return nil
	}
	out := make([]string, 0, len(seen))
	for _, s := range p.Siglas() {
		if seen[s] {
			out = append(out, s)
		}
	}
	for _, r := range disc.Roots {
		if v := strings.ToLower(strings.TrimSpace(r.Variant)); v != "" && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

// AudioMembershipFor devolve, por caminho relativo a data/partN (normalizado:
// minúsculas, barras "/", sem barra inicial), as siglas de áudio cujos
// filelists indexam o arquivo. Índices UNIFICADOS (sem variante de raiz) contam
// para TODAS as siglas descobertas — um índice neutro pode preencher os dois
// áudios. Cacheado por part|plataforma|gameRoot.
//
// É o que permite à árvore /data emitir um nó POR ÁUDIO de arquivo ("cada um
// apenas se houver data referente a ele"): a membership é a verdade de qual
// áudio indexa qual arquivo.
func AudioMembershipFor(part string) map[string][]string {
	p := parts.Get(config.NormalizePart(part))
	key := audioCacheKey(p)
	audioMembershipMu.Lock()
	if m, ok := audioMembershipCache[key]; ok {
		audioMembershipMu.Unlock()
		return m
	}
	audioMembershipMu.Unlock()

	m := buildAudioMembership(p)
	audioMembershipMu.Lock()
	audioMembershipCache[key] = m
	audioMembershipMu.Unlock()
	return m
}

func buildAudioMembership(p parts.Part) map[string][]string {
	out := map[string][]string{}
	disc := DiscoverPartForPlatform(p, common.CurrentPlatform())
	variants := audioVariantsFromDiscovery(p)
	if len(variants) == 0 {
		variants = p.Siglas()
	}
	for _, idx := range disc.Indexes {
		if idx == nil || idx.Coll == nil {
			continue
		}
		zone := core.ZoneOfIndex(idx)
		// Variante da RAIZ do índice (a cadeia inteira herda o áudio do pai).
		variant := core.IndexVariant(p, idx)
		targets := []string{variant}
		if variant == "" {
			// Índice unificado: serve os dois áudios.
			targets = variants
		}
		for ci := range idx.Coll.Chunks {
			for ei := range idx.Coll.Chunks[ci].Entries {
				ep := fl.EntryPath(idx.Coll.Chunks[ci].Entries[ei].FileInfo)
				rel := core.NormalizeImageRel(core.FilelistDataPath(zone, ep))
				if rel == "" {
					continue
				}
				for _, t := range targets {
					out[rel] = appendUniqueLower(out[rel], t)
				}
			}
		}
	}
	return out
}

func appendUniqueLower(s []string, v string) []string {
	v = strings.ToLower(strings.TrimSpace(v))
	if v == "" {
		return s
	}
	for _, x := range s {
		if x == v {
			return s
		}
	}
	return append(s, v)
}