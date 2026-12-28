package services

// ÁRVORE DO PSARC (PS3/PS4) — implementação SEPARADA do navegador .vbf.
//
// O PS3/PS4 não usa .vbf: o conteúdo vem de FFX_Data.psarc(s) (somente leitura)
// com algumas pastas soltas no USRDIR. Este arquivo expõe o lado PSARC do
// contrato de container (roots/dir/macro/texto/imagem/aplicar/repack). A
// fachada GameContentService decide qual lado (vbfSource × psarcSource) a
// plataforma ativa usa; nenhum deles conhece o outro.
//
// O archive é sempre somente leitura: edições vão para mods/ (e o overlay de
// leitura as enxerga por cima). O repack monta um conjunto novo em
// <mods>/repack/<plataforma>.

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
)

// psarcTreeRoot devolve a raiz sintética do PSARC ativo (PS3/PS4). ok=false
// quando a plataforma é Steam ou não há overlay aberto.
func psarcTreeRoot(env *common.Env) (common.VbfRoot, bool) {
	platform := env.Platform()
	if platform != common.PlatformPS3 && platform != common.PlatformPS4 {
		return common.VbfRoot{}, false
	}
	info := env.PsarcInfo()
	if !info.Active {
		return common.VbfRoot{}, false
	}
	name := filepath.Base(info.Path)
	version := vbfVersionOf(name, "").String()
	return common.VbfRoot{
		Name:     name,
		Path:     info.Path,
		Version:  version,
		Versions: []string{version},
		Size:     info.Size,
		Entries:  int(info.Entries),
		Parts:    info.Parts,
	}, true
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
func listPsarcDir(env *common.Env, dir string) ([]common.VbfNode, error) {
	a := env.ActivePsarc()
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

// ListPsarcRoots devolve a raiz sintética do conjunto PSARC ativo (PS3/PS4).
func (s *MetadataService) ListPsarcRoots() ([]common.VbfRoot, error) {
	if root, ok := psarcTreeRoot(s.env()); ok {
		return []common.VbfRoot{root}, nil
	}
	return []common.VbfRoot{}, nil
}

// ListPsarcDir lista os filhos imediatos de um diretório interno do PSARC.
func (s *MetadataService) ListPsarcDir(dir string) ([]common.VbfNode, error) {
	return listPsarcDir(s.env(), dir)
}

func (s *MetadataService) ListPsarcMacroChunks(vbfPath, macroPath string) ([]common.VbfNode, error) {
	return s.listPsarcMacroChunks(vbfPath, macroPath)
}

func (s *MetadataService) GetPsarcTextEntry(vbfPath, innerPath, id string) (dto.FileEntry, error) {
	return s.getPsarcTextEntry(vbfPath, innerPath, id)
}

func (s *MetadataService) GetPsarcImageEntry(vbfPath, innerPath string) (dto.ImageEntry, error) {
	t, ok := matchVbfPath(filepath.Base(vbfPath), innerPath)
	if !ok || t.Kind != KindImages {
		return dto.ImageEntry{}, fmt.Errorf("não é uma textura do app no PSARC: %s", cleanVbfPath(innerPath))
	}
	return s.GetImageFrom(t.Kind, t.ID, t.Version, common.SourcePreferred)
}

func (s *MetadataService) ImportPsarcImage(vbfPath, innerPath, ddsPath string) error {
	t, ok := matchVbfPath(filepath.Base(vbfPath), innerPath)
	if !ok || t.Kind != KindImages {
		return fmt.Errorf("não é uma textura do app no PSARC: %s", cleanVbfPath(innerPath))
	}
	return s.ImportImage(t.Kind, t.ID, ddsPath, t.Version)
}

func (s *MetadataService) SavePsarcImage(vbfPath, innerPath, format, destPath string) error {
	t, ok := matchVbfPath(filepath.Base(vbfPath), innerPath)
	if !ok || t.Kind != KindImages {
		return fmt.Errorf("não é uma textura do app no PSARC: %s", cleanVbfPath(innerPath))
	}
	return s.SaveImage(t.Kind, t.ID, format, destPath, t.Version)
}

func (s *MetadataService) PsarcImageExportPath(vbfPath, innerPath, format string) (string, error) {
	t, ok := matchVbfPath(filepath.Base(vbfPath), innerPath)
	if !ok || t.Kind != KindImages {
		return "", fmt.Errorf("não é uma textura do app no PSARC: %s", cleanVbfPath(innerPath))
	}
	return s.ImageExportPath(t.Kind, t.ID, format, t.Version)
}

func (s *MetadataService) ReplicatePsarcImage(
	vbfPath, sourcePath string,
	targetPaths []string,
) (dto.BatchResult, error) {
	base := filepath.Base(vbfPath)
	source, ok := matchVbfPath(base, sourcePath)
	if !ok || source.Kind != KindImages {
		return dto.BatchResult{}, fmt.Errorf("não é uma textura válida do PSARC: %s", cleanVbfPath(sourcePath))
	}
	ids := make([]string, 0, len(targetPaths))
	for _, p := range targetPaths {
		t, tok := matchVbfPath(base, p)
		if !tok || t.Kind != KindImages || t.Version != source.Version {
			continue
		}
		ids = append(ids, t.ID)
	}
	if len(ids) == 0 {
		return dto.BatchResult{}, fmt.Errorf("textura %s não tem cópias para replicar", source.ID)
	}
	return s.ReplicateImage(source.Kind, source.ID, ids, source.Version)
}

func (s *MetadataService) PreviewPsarcExtraction(
	paths []string,
	destRoot string,
) (common.VbfExtractPreview, error) {
	return previewPsarcExtraction(s.env(), paths, destRoot)
}

func (s *MetadataService) ExtractPsarcSelection(paths []string, destRoot string) (dto.BatchResult, error) {
	return s.extractPsarcSelection(paths, destRoot)
}

func (s *MetadataService) ExtractPsarcImagesSelection(
	paths []string,
	destRoot string,
) (dto.BatchResult, error) {
	return s.extractPsarcImagesSelection(paths, destRoot)
}

func (s *MetadataService) ExportPsarcSelection(
	vbfPath, format string,
	paths []string,
	langs []string,
) ([]string, error) {
	return s.exportPsarcSelection(vbfPath, format, paths, langs)
}

func (s *MetadataService) ApplyPsarcTextCollection(kind string, version common.GameVersion, c dto.Collection) error {
	return s.ApplyTextCollection(kind, version, c)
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
