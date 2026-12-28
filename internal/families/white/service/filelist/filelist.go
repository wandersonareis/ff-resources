package filelist

import (
	"fmt"
	"strings"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
)

// NAVEGAÇÃO do filelist: as raízes (índices) da part, os filhos de um
// diretório e a união de uma zona. A descoberta e a árvore moram em
// backend/formats; aqui só a ponte com o frontend.
//
// Tudo aqui é SOMENTE LEITURA: os índices são lidos para a memória e os
// embutidos são extraídos para o temp do SO — nada é gravado na instalação do
// jogo. A escrita só existe no fluxo explícito de inserção (filelistinsert.go).

// ListFilelistRoots descobre os filelists da PART informada. Onde procurar é
// decisão da part (part1: white_data/sys; part2: alba_data/sys+udp; part3:
// weiss_data/sys+dlc). Os índices EMBUTIDOS (os de zona, que moram dentro do
// bin global) entram como raízes do grupo "zone".
//
// O que sai daqui é DADO CRU: o nome/caminho do índice como estão no disco
// (sem rótulo, sem normalização), a plataforma e o idioma deduzidos do NOME
// do índice, a pasta onde a cópia vencedora mora e a contagem de entradas. A
// árvore e os nomes exibidos são do frontend.
//
// Também valida o par filelist <-> white bin e registra como ERRO todo
// arquivo que ficou sem par.
func (FilelistService) ListFilelistRoots(part string) ([]common.FilelistRoot, error) {
	env := FilelistService{}.env()
	p := parts.Get(part)
	disc := DiscoverPart(env, p)
	CheckFilelistPairs(env, p, disc.Indexes)
	return PruneKeyOnlyRoots(disc), nil
}

// ListFilelistDir devolve os FILHOS IMEDIATOS de um diretório de um índice.
//
// root pode ser "indice.bin" (índice em disco), "indice.bin#zone/filelist_x"
// (índice EMBUTIDO dentro de um white bin) ou "zone:z000" (a raiz virtual de
// uma zona): nesse caso o índice embutido é extraído do container e lido, e
// dir é o caminho DENTRO dele.
//
// O que sai daqui é DADO CRU: um nível da árvore, com o caminho de cada nó
// (para pedir os filhos), o tamanho descomprimido e o kind (dir/file/index).
// Diretórios com filho único já vêm FUNDIDOS (MergeChain), como no Pulse.
func (FilelistService) ListFilelistDir(part, root, dir string) ([]common.FilelistNode, error) {
	env := FilelistService{}.env()
	p := parts.Get(part)
	if zone, ok := ZoneRootOf(root); ok {
		disc := DiscoverPart(env, p)
		return ZoneNodes(env, p, disc, zone, dir), nil
	}
	idx, err := EmbeddedRoot(env, p, root)
	if err != nil {
		return nil, err
	}
	entries := IndexEntries(p, idx, nil)
	CheckSource(env, idx, common.SourceOf(core.IndexNameOf(idx)), entries)
	return ListDirNodesVariant(env, p, BuildIndexTree(entries), dir, core.ZoneOfIndex(idx), core.IndexVariant(env, p, idx), root), nil
}

// ListFilelistZone devolve a UNIÃO do conteúdo de uma zona: o índice de zona
// (u+c, embutido) e as entradas "zone/<z>/..." dos demais índices da part
// (ex.: o índice de scripts tem "zone/z000/scr000.clb"). O prefixo
// "zone/<z>/" é removido e o dedupe é pelo caminho em minúsculas (o índice de
// zona tem precedência).
func (FilelistService) ListFilelistZone(part, zone string) ([]common.FilelistNode, error) {
	env := FilelistService{}.env()
	p := parts.Get(part)
	zone = strings.ToLower(strings.TrimSpace(zone))
	if zone == "" {
		return nil, fmt.Errorf("filelist: zona vazia")
	}
	disc := DiscoverPart(env, p)
	return ZoneNodes(env, p, disc, zone, ""), nil
}
