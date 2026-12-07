package services

// ÁRVORE DO PSARC (PS3) — reaproveita o navegador de containers.
//
// O PS3 não usa .vbf: o conteúdo vem de FFX_Data.psarc (somente leitura) com
// algumas pastas soltas no USRDIR. Para a sidebar não ficar sem a árvore de
// containers, o PSARC entra no MESMO slot do .vbf: a raiz é um `VbfRoot`
// sintético apontando para o archive ativo e `ListVbfDir` lista os diretórios
// internos (ffx_data/, ffx_ps2/) quando o caminho é o PSARC. Os caminhos
// internos têm exatamente a forma que o app resolve em data/ (ffx_data/…),
// então `matchVbfPath` continua sendo a confirmação de (kind, id, versão).
//
// TODO(ps3): escrever no PSARC (repack "Build PSARC"/aplicar mods) ainda NÃO
// existe. O archive é sempre somente leitura: edições vão para mods/ (e o
// overlay de leitura as enxerga por cima). O botão "Criar/Repackar PSARC"
// fica como TODO no diálogo de configuração/conteúdo.

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
)

// psarcTreeRoot devolve a raiz sintética do PSARC ativo (PS3). ok=false
// quando a plataforma não é PS3 ou não há overlay aberto.
func psarcTreeRoot() (common.VbfRoot, bool) {
	if common.CurrentPlatform() != common.PlatformPS3 {
		return common.VbfRoot{}, false
	}
	info := common.CurrentPsarcInfo()
	if !info.Active {
		return common.VbfRoot{}, false
	}
	var size int64
	if st, err := os.Stat(info.Path); err == nil {
		size = st.Size()
	}
	name := filepath.Base(info.Path)
	return common.VbfRoot{
		Name:    name,
		Path:    info.Path,
		Version: vbfVersionOf(name, "").String(),
		Size:    size,
		Entries: int(info.Entries),
	}, true
}

// psarcTreePath devolve o caminho absoluto do PSARC ativo.
func psarcTreePath() string {
	info := common.CurrentPsarcInfo()
	if !info.Active {
		return ""
	}
	return info.Path
}

// isPsarcTreePath informa se o caminho recebido pela UI é o PSARC ativo.
func isPsarcTreePath(p string) bool {
	active := psarcTreePath()
	if active == "" || strings.TrimSpace(p) == "" {
		return false
	}
	a, err := filepath.Abs(strings.TrimSpace(p))
	if err != nil {
		return false
	}
	b, err := filepath.Abs(active)
	if err != nil {
		return false
	}
	return strings.EqualFold(a, b)
}

// psarcJoin une um diretório interno (já normalizado, sem barra) ao filho.
func psarcJoin(dir, name string) string {
	dir = strings.Trim(strings.ReplaceAll(dir, "\\", "/"), "/")
	if dir == "" {
		return name
	}
	return dir + "/" + name
}

// listPsarcDir devolve os filhos imediatos de um diretório do PSARC, com
// kind/id/versão quando o app sabe servir o arquivo (mesma regra do .vbf).
func listPsarcDir(dir string) ([]common.VbfNode, error) {
	a := common.ActivePsarc()
	if a == nil {
		return nil, fmt.Errorf("PSARC não está aberto")
	}
	base := filepath.Base(a.Path())
	children := a.Children(dir)
	out := make([]common.VbfNode, 0, len(children))
	for _, c := range children {
		childPath := psarcJoin(dir, c.Name)
		node := common.VbfNode{Name: c.Name, Path: childPath, IsDir: c.IsDir}
		if !c.IsDir {
			if size, _, ok := a.Stat(childPath); ok {
				node.Size = size
			}
			if t, ok := matchVbfPath(base, childPath); ok {
				node.Kind = t.Kind
				node.ID = t.ID
				node.Version = t.Version.String()
				node.Macro = t.Kind == KindMacro
				node.Image = t.Kind == KindImages
			}
		}
		out = append(out, node)
	}
	return out, nil
}

// listPsarcMacroChunks devolve os chunks do macrodic.dcp do PSARC: o
// dicionário é um arquivo por localização e o app o trata como grupo, igual
// ao fluxo do .vbf. Os ids vêm do índice data-driven (o overlay alimenta o
// leitor), sem reimplementar o parser do dicionário aqui.
func (s *MetadataService) listPsarcMacroChunks(vbfPath, macroPath string) ([]common.VbfNode, error) {
	version := vbfVersionOf(filepath.Base(vbfPath), macroPath)
	entries, err := s.ListEntries(KindMacro, version)
	if err != nil {
		return nil, err
	}
	out := make([]common.VbfNode, 0, len(entries))
	for _, e := range entries {
		out = append(out, common.VbfNode{
			Name:    e.ID,
			Path:    macroPath,
			Kind:    KindMacro,
			ID:      e.ID,
			Version: version.String(),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// getPsarcTextEntry abre um arquivo de TEXTO do PSARC pelo fluxo normal
// (data-driven): o overlay do archive já é a fonte de leitura do GameFilesRoot,
// então não há container a decodificar aqui — é o mesmo GetEntry da árvore de
// conteúdo, com a coluna Original vinda do PSARC.
func (s *MetadataService) getPsarcTextEntry(vbfPath, innerPath, id string) (dto.FileEntry, error) {
	t, ok := matchVbfPath(filepath.Base(vbfPath), innerPath)
	if !ok {
		return dto.FileEntry{}, fmt.Errorf("arquivo fora do escopo do app no PSARC: %s", cleanVbfPath(innerPath))
	}
	if t.Kind == KindMacro {
		if strings.TrimSpace(id) == "" {
			return dto.FileEntry{}, fmt.Errorf("macro: chunk não informado em %s", cleanVbfPath(innerPath))
		}
		t.ID = id
	}
	return s.GetEntry(t.Kind, t.ID, t.Version)
}
