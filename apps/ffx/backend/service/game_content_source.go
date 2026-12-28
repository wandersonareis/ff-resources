package service

import (
	"fmt"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/interactions"
	"ffresources/internal/families/ffx/service"
	"ffresources/internal/shared/dto"
)

// vbfSource implementa o contrato de container para o .vbf (Steam). Isolado:
// não conhece PSARC.
type vbfSource struct {
	meta *services.MetadataService
}

func (s *vbfSource) Capabilities() ContentCapabilities {
	return ContentCapabilities{
		Format:     "vbf",
		Label:      "Containers .vbf",
		ReadOnly:   true,
		CanExtract: true,
		CanApply:   true,
	}
}

// Refresh não tem estado a reabrir: as raízes .vbf são varridas a cada
// Roots() — criar/remover um arquivo já aparece no reload.
func (s *vbfSource) Refresh() error { return nil }

func (s *vbfSource) Roots() ([]ContentRoot, error) {
	roots, err := s.meta.ListVbfRoots()
	if err != nil {
		return nil, err
	}
	out := make([]ContentRoot, 0, len(roots))
	for _, r := range roots {
		out = append(out, ContentRoot{
			Name: r.Name, Path: r.Path, Version: r.Version, Versions: r.Versions,
			Size: r.Size, Entries: r.Entries, Parts: r.Parts, Format: "vbf",
		})
	}
	return out, nil
}

func (s *vbfSource) Dir(root, dir string) ([]ContentNode, error) {
	nodes, err := s.meta.ListVbfDir(root, dir)
	if err != nil {
		return nil, err
	}
	return toContentNodes(nodes), nil
}

func (s *vbfSource) MacroChunks(root, macroPath string) ([]ContentNode, error) {
	nodes, err := s.meta.ListVbfMacroChunks(root, macroPath)
	if err != nil {
		return nil, err
	}
	return toContentNodes(nodes), nil
}

func (s *vbfSource) OpenText(root, path, id string) (dto.FileEntry, error) {
	return s.meta.GetVbfTextEntry(root, path, id)
}

func (s *vbfSource) OpenImage(root, path string) (dto.ImageEntry, error) {
	return s.meta.GetVbfImageEntry(root, path)
}

func (s *vbfSource) ApplyText(
	root, kind string,
	version common.GameVersion,
	c dto.Collection,
) error {
	return s.meta.ApplyVbfTextCollection(root, kind, version, c)
}

func (s *vbfSource) Extract(root string, paths []string, destRoot string) (dto.BatchResult, error) {
	return s.meta.ExtractVbfSelection(root, paths, destRoot)
}

func (s *vbfSource) PreviewExtract(
	root string,
	paths []string,
	destRoot string,
) (common.VbfExtractPreview, error) {
	return s.meta.PreviewVbfExtraction(root, paths, destRoot)
}

func (s *vbfSource) ExtractImages(root string, paths []string, destRoot string) (dto.BatchResult, error) {
	return s.meta.ExtractVbfImagesSelection(root, paths, destRoot)
}

func (s *vbfSource) ImportImage(root, path, ddsPath string) error {
	return s.meta.ImportVbfImage(root, path, ddsPath)
}

func (s *vbfSource) SaveImage(root, path, format, destPath string) error {
	return s.meta.SaveVbfImage(root, path, format, destPath)
}

func (s *vbfSource) ReplicateImage(
	root, sourcePath string,
	targets []string,
) (dto.BatchResult, error) {
	return s.meta.ReplicateVbfImage(root, sourcePath, targets)
}

func (s *vbfSource) ExportText(
	root, format string,
	paths []string,
	langs []string,
) ([]string, error) {
	return s.meta.ExportVbfSelection(root, format, paths, langs)
}

func (s *vbfSource) ImageExportPath(root, path, format string) (string, error) {
	return s.meta.VbfImageExportPath(root, path, format)
}

func toContentNodes(nodes []common.VbfNode) []ContentNode {
	out := make([]ContentNode, 0, len(nodes))
	for _, n := range nodes {
		out = append(out, ContentNode{
			Name: n.Name, Path: n.Path, IsDir: n.IsDir, Size: int64(n.Size),
			Kind: n.Kind, ID: n.ID, Version: n.Version, Macro: n.Macro, Image: n.Image,
		})
	}
	return out
}

// psarcSource implementa o contrato de container para o conjunto PSARC
// (PS3/PS4). Isolado: não conhece .vbf. O archive é somente leitura; a
// extração de binários não existe e as edições vão para mods/.
type psarcSource struct {
	meta *services.MetadataService
}

// errPsarcNoExtract é o erro de toda operação de extração de binário no
// PSARC: o archive é somente leitura e o app não o materializa em disco.
var errPsarcNoExtract = fmt.Errorf(
	"extração de binário não existe no PSARC; o archive é somente leitura",
)

func (s *psarcSource) Capabilities() ContentCapabilities {
	return ContentCapabilities{
		Format:    "psarc",
		Label:     "Conteúdo do PSARC",
		ReadOnly:  true,
		CanApply:  true,
		CanRepack: true,
	}
}

// Refresh reabre o conjunto PSARC da raiz/versão ativas — o reload da árvore
// passa a enxergar um arquivo renomeado/movido depois do boot. Idempotente:
// com o conjunto certo já aberto, não relê o TOC.
func (s *psarcSource) Refresh() error {
	interactions.NewInteractionService().RefreshEnv()
	return nil
}

func (s *psarcSource) Roots() ([]ContentRoot, error) {
	roots, err := s.meta.ListPsarcRoots()
	if err != nil {
		return nil, err
	}
	out := make([]ContentRoot, 0, len(roots))
	for _, r := range roots {
		out = append(out, ContentRoot{
			Name: r.Name, Path: r.Path, Version: r.Version, Versions: r.Versions,
			Size: r.Size, Entries: r.Entries, Parts: r.Parts, Format: "psarc",
		})
	}
	return out, nil
}

func (s *psarcSource) Dir(root, dir string) ([]ContentNode, error) {
	nodes, err := s.meta.ListPsarcDir(dir)
	if err != nil {
		return nil, err
	}
	return toContentNodes(nodes), nil
}

func (s *psarcSource) MacroChunks(root, macroPath string) ([]ContentNode, error) {
	nodes, err := s.meta.ListPsarcMacroChunks(root, macroPath)
	if err != nil {
		return nil, err
	}
	return toContentNodes(nodes), nil
}

func (s *psarcSource) OpenText(root, path, id string) (dto.FileEntry, error) {
	return s.meta.GetPsarcTextEntry(root, path, id)
}

func (s *psarcSource) OpenImage(root, path string) (dto.ImageEntry, error) {
	return s.meta.GetPsarcImageEntry(root, path)
}

func (s *psarcSource) ApplyText(
	root, kind string,
	version common.GameVersion,
	c dto.Collection,
) error {
	return s.meta.ApplyPsarcTextCollection(kind, version, c)
}

func (s *psarcSource) Extract(root string, paths []string, destRoot string) (dto.BatchResult, error) {
	return dto.BatchResult{}, errPsarcNoExtract
}

func (s *psarcSource) PreviewExtract(
	root string,
	paths []string,
	destRoot string,
) (common.VbfExtractPreview, error) {
	// O preview anda junto do Extract: sem binário a extrair, ele também não
	// promete resumo (a UI esconde a ação quando CanExtract=false).
	return common.VbfExtractPreview{}, errPsarcNoExtract
}

func (s *psarcSource) ExtractImages(
	root string,
	paths []string,
	destRoot string,
) (dto.BatchResult, error) {
	return s.meta.ExtractPsarcImagesSelection(paths, destRoot)
}

func (s *psarcSource) ImportImage(root, path, ddsPath string) error {
	return s.meta.ImportPsarcImage(root, path, ddsPath)
}

func (s *psarcSource) SaveImage(root, path, format, destPath string) error {
	return s.meta.SavePsarcImage(root, path, format, destPath)
}

func (s *psarcSource) ReplicateImage(
	root, sourcePath string,
	targets []string,
) (dto.BatchResult, error) {
	return s.meta.ReplicatePsarcImage(root, sourcePath, targets)
}

func (s *psarcSource) ExportText(
	root, format string,
	paths []string,
	langs []string,
) ([]string, error) {
	return s.meta.ExportPsarcSelection(root, format, paths, langs)
}

func (s *psarcSource) ImageExportPath(root, path, format string) (string, error) {
	return s.meta.PsarcImageExportPath(root, path, format)
}
