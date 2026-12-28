package filelist

// Validação de PARIDADE dos filelists de áudio no STEAM: os dois filelists de
// uma part (u/c no part1/2, a/v no part3) indexam os MESMOS arquivos (mesmo
// xxh64 + tamanho)? O populate usa UMA lista congelada por (plataforma, part)
// para os DOIS áudios (o gerador indexa com "primeira ocorrência ganha", sem
// noção de áudio). Se os áudios diferirem, os hashes pristine de um podem não
// valer para o outro — esta validação quantifica a diferença e, havendo, a
// lista passa a precisar de versão POR SIGLA.
//
// OPT-IN: FF13_AUDIO_PARITY=1 (custo: extrai + faz hash dos arquivos
// compartilhados das instalações steam). FF13_AUDIO_PARITY_LIMIT=N limita os
// rels compartilhados verificados por part (validação rápida). Sem root steam
// configurado/acessível, a part é pulada. Os discos de console NÃO têm áudio
// japonês (só u/a) — a paridade é um fenômeno do steam (dois áudios).

import (
	"os"
	"strconv"
	"testing"

	fl "ffresources/internal/families/white/codecs/filelist"
	"ffresources/internal/families/white/codecs/whitebin"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	xxhash "github.com/bouine-cache/xxhash/v3"
)

// parityEntry é a fonte de um rel dentro do white bin de um índice de áudio.
type parityEntry struct {
	container string
	coll      *fl.Collection
	entryPath string
}

func TestAudioListParityReal(t *testing.T) {
	if os.Getenv("FF13_AUDIO_PARITY") == "" {
		t.Skip("defina FF13_AUDIO_PARITY=1 para validar a paridade u/c (a/v) dos filelists de áudio no steam")
	}
	limit := 0
	if s := os.Getenv("FF13_AUDIO_PARITY_LIMIT"); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			limit = n
		}
	}
	env := config.LoadEnvForPlatformPart("win32", "part1")

	for _, part := range []string{"part1", "part2", "part3"} {
		p := parts.Get(part)
		siglas := p.Siglas(common.PlatformWin32)
		if len(siglas) < 2 {
			t.Logf("%s: %d sigla(s) %v — sem par de áudio para comparar (consoles regionais?)", part, len(siglas), siglas)
			continue
		}
		root := env.GameRootFor(part, "steam")
		if root == "" {
			t.Logf("%s: sem root steam configurado — pulando", part)
			continue
		}
		if _, err := os.Stat(root); err != nil {
			t.Logf("%s: root steam inacessível (%q) — pulando", part, root)
			continue
		}
		byVariant := audioIndexByVariant(t, env, p, root)
		compareAudioParity(t, part, siglas[0], siglas[1], byVariant, limit)
	}
}

// audioIndexByVariant agrupa, por variante de RAIZ do índice, os rels de data
// que cada filelist de áudio indexa (primeira ocorrência ganha, como no
// populate). Índices unificados (variante "") ficam de fora — a paridade é
// entre os filelists de áudio reais.
func audioIndexByVariant(t *testing.T, env *common.Env, p parts.Part, root string) map[string]map[string]parityEntry {
	t.Helper()
	disc := discoverPartFor(env, p, liveFilelistLoader{part: p.ID()}, root, common.PlatformWin32)
	out := map[string]map[string]parityEntry{}
	for _, idx := range disc.Indexes {
		if idx == nil || idx.Coll == nil || idx.Container == "" {
			continue
		}
		variant := core.IndexVariant(env, p, idx)
		if variant == "" {
			continue
		}
		zone := core.ZoneOfIndex(idx)
		m, ok := out[variant]
		if !ok {
			m = map[string]parityEntry{}
			out[variant] = m
		}
		for ci := range idx.Coll.Chunks {
			for ei := range idx.Coll.Chunks[ci].Entries {
				ep := fl.EntryPath(idx.Coll.Chunks[ci].Entries[ei].FileInfo)
				rel := core.NormalizeImageRel(core.FilelistDataPath(zone, ep))
				if rel == "" {
					continue
				}
				if _, exists := m[rel]; exists {
					continue
				}
				m[rel] = parityEntry{container: idx.Container, coll: idx.Coll, entryPath: ep}
			}
		}
	}
	return out
}

// compareAudioParity compara os DOIS filelists de áudio de uma part.
//
// O achado definitivo (rápido, só de índices) é o CONJUNTO DE RELS: quantos
// rels cada áudio indexa sozinho e quantos compartilham. Os áudios de idioma
// (u=en, c=jp) carregam conteúdo específico de cada idioma, então os conjuntos
// diferem por design.
//
// A amostra POR HASH (limit>0) extrai os rels compartilhados (neutros) de cada
// áudio e compara o xxh64 — resposta se os arquivos compartilhados são de fato
// os mesmos. É opcional e LENTO (extrai do white bin); FF13_AUDIO_PARITY_LIMIT
// limita quantos. Extração tolerante a pânico (entry path de índice de zona
// pode não casar com o caminho interno do bin — conta como falha, não derruba).
func compareAudioParity(t *testing.T, part, a, b string, byVariant map[string]map[string]parityEntry, limit int) {
	t.Helper()
	ma, mb := byVariant[a], byVariant[b]
	onlyA, shared := 0, 0
	for rel := range ma {
		if _, ok := mb[rel]; ok {
			shared++
		} else {
			onlyA++
		}
	}
	onlyB := len(mb) - shared
	t.Logf("%s [%s×%s]: só-%s=%d | só-%s=%d | compartilhados=%d", part, a, b, a, onlyA, b, onlyB, shared)

	if limit <= 0 {
		t.Logf("  (amostra por hash desligada — FF13_AUDIO_PARITY_LIMIT=N para hash dos %d compartilhados)", shared)
		return
	}
	same, diff, extractFail, checked := 0, 0, 0, 0
	var diffSamples []string
	for rel, ea := range ma {
		if checked >= limit {
			break
		}
		eb, ok := mb[rel]
		if !ok {
			continue
		}
		checked++
		dataA, okA := safeExtract(ea)
		dataB, okB := safeExtract(eb)
		if !okA || !okB {
			extractFail++
			continue
		}
		if xxhash.Sum64(dataA) == xxhash.Sum64(dataB) {
			same++
		} else {
			diff++
			if len(diffSamples) < 8 {
				diffSamples = append(diffSamples, rel)
			}
		}
	}
	t.Logf("  amostra hash (%d verificáveis): iguais=%d DIFERENTES=%d extração-falhou=%d", checked, same, diff, extractFail)
	if len(diffSamples) > 0 {
		t.Logf("  amostras DIFERENTES: %v", diffSamples)
	}
}

// safeExtract extrai com recover: entry path de índice de zona pode não casar
// com o caminho interno do white bin (a amostra conta a falha e segue).
func safeExtract(e parityEntry) (data []byte, ok bool) {
	defer func() {
		if r := recover(); r != nil {
			data, ok = nil, false
		}
	}()
	d, err := whitebin.ExtractBytes(e.container, e.entryPath, e.coll)
	if err != nil {
		return nil, false
	}
	return d, true
}
