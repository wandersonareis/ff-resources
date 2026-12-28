package service

import (
	"fmt"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
)

// ContentCapabilities descreve o container e a árvore local da plataforma
// ativa para o frontend não precisar de `if platform`. O chamador só usa
// estas flags.
type ContentCapabilities struct {
	Format     string `json:"format"` // "vbf" | "psarc"
	Label      string `json:"label"`
	ReadOnly   bool   `json:"read_only"`
	CanExtract bool   `json:"can_extract"`
	CanApply   bool   `json:"can_apply"`
	CanRepack  bool   `json:"can_repack"`
	// HasLocalData diz se o workspace local (<app>/data/<plataforma>) tem
	// arquivos no disco. O grupo "data/" da sidebar só aparece quando true:
	// conteúdo que vive só no .vbf/PSARC é navegável no grupo do container.
	HasLocalData bool `json:"has_local_data"`
}

// ContentRoot é uma raiz de container (um .vbf ou o conjunto PSARC).
type ContentRoot struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Version string `json:"version"`
	// Versions lista as árvores que o container serve na sidebar: um só item
	// normalmente; o Common_Data.vbf do Switch serve FFX e FFX-2.
	Versions []string `json:"versions,omitempty"`
	Size     int64    `json:"size"`
	Entries  int      `json:"entries"`
	Parts    int      `json:"parts"`
	Format   string   `json:"format"`
}

// ContentNode é um filho de diretório do container.
type ContentNode struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	IsDir   bool   `json:"is_dir"`
	Size    int64  `json:"size"`
	Kind    string `json:"kind"`
	ID      string `json:"id"`
	Version string `json:"version"`
	Macro   bool   `json:"macro"`
	Image   bool   `json:"image"`
}

// containerSource é a implementação INTERNA de um formato de container.
// VBF e PSARC têm implementações separadas (vbfSource/psarcSource); nenhuma
// delas conhece a outra. A fachada escolhe uma e delega.
//
// `root` é o caminho do container aberto. O .vbf usa (há vários arquivos e a
// árvore é por container); no PSARC ele é IGNORADO — o conjunto ativo é único
// por plataforma/versão, então a implementação lê o overlay aberto.
type containerSource interface {
	Capabilities() ContentCapabilities
	// Refresh reabre a fonte a partir da raiz/versão ativas (o reload da
	// árvore chama antes de listar).
	Refresh() error
	Roots() ([]ContentRoot, error)
	Dir(root, dir string) ([]ContentNode, error)
	MacroChunks(root, path string) ([]ContentNode, error)
	OpenText(root, path, id string) (dto.FileEntry, error)
	OpenImage(root, path string) (dto.ImageEntry, error)
	ApplyText(root, kind string, version common.GameVersion, c dto.Collection) error
	Extract(root string, paths []string, destRoot string) (dto.BatchResult, error)
	PreviewExtract(root string, paths []string, destRoot string) (common.VbfExtractPreview, error)
	ExtractImages(root string, paths []string, destRoot string) (dto.BatchResult, error)
	ImportImage(root, path, ddsPath string) error
	SaveImage(root, path, format, destPath string) error
	ReplicateImage(root, sourcePath string, targets []string) (dto.BatchResult, error)
	ExportText(root, format string, paths []string, langs []string) ([]string, error)
	ImageExportPath(root, path, format string) (string, error)
}

// GameContentService é a FACHADA única do navegador de conteúdo. O chamador
// nunca precisa saber qual formato está ativo: a fachada resolve o source da
// plataforma e delega.
type GameContentService struct {
	vbf   containerSource
	psarc containerSource
}

// active devolve a implementação da plataforma ativa. Este é o ÚNICO ponto do
// navegador que consulta a plataforma. Steam e NSW são .vbf; PS3/PS4, PSARC.
func (s *GameContentService) active() containerSource {
	platform := sessionEnv().Platform()
	if platform == common.PlatformSteam || platform == common.PlatformNSW {
		return s.vbf
	}
	return s.psarc
}

func (s *GameContentService) Capabilities() ContentCapabilities {
	caps := ContentCapabilities{Format: "none", Label: "Conteúdo"}
	if src := s.active(); src != nil {
		caps = src.Capabilities()
	}
	// O dado é da árvore local, não do container: preenchido aqui, uma vez,
	// para os dois sources responderem a mesma coisa.
	caps.HasLocalData = sessionEnv().HasLocalData()
	return caps
}

// Refresh reabre a fonte da plataforma ATIVA a partir da raiz configurada. O
// reload da árvore chama ANTES de listar: renomear/mover o container em disco
// passa a valer sem reiniciar o app.
func (s *GameContentService) Refresh() error {
	src := s.active()
	if src == nil {
		return fmt.Errorf("metadata service not initialized")
	}
	return src.Refresh()
}

func (s *GameContentService) ListRoots() ([]ContentRoot, error) {
	src := s.active()
	if src == nil {
		return nil, fmt.Errorf("metadata service not initialized")
	}
	return src.Roots()
}

func (s *GameContentService) ListDir(root, dir string) ([]ContentNode, error) {
	src := s.active()
	if src == nil {
		return nil, fmt.Errorf("metadata service not initialized")
	}
	return src.Dir(root, dir)
}

func (s *GameContentService) ListMacroChunks(root, macroPath string) ([]ContentNode, error) {
	src := s.active()
	if src == nil {
		return nil, fmt.Errorf("metadata service not initialized")
	}
	return src.MacroChunks(root, macroPath)
}

func (s *GameContentService) OpenText(root, path, id string) (dto.FileEntry, error) {
	src := s.active()
	if src == nil {
		return dto.FileEntry{}, fmt.Errorf("metadata service not initialized")
	}
	return src.OpenText(root, path, id)
}

func (s *GameContentService) OpenImage(root, path string) (dto.ImageEntry, error) {
	src := s.active()
	if src == nil {
		return dto.ImageEntry{}, fmt.Errorf("metadata service not initialized")
	}
	return src.OpenImage(root, path)
}

func (s *GameContentService) ApplyText(
	root, kind string,
	version common.GameVersion,
	c dto.Collection,
) error {
	src := s.active()
	if src == nil {
		return fmt.Errorf("metadata service not initialized")
	}
	return src.ApplyText(root, kind, version, c)
}

func (s *GameContentService) Extract(
	root string,
	paths []string,
	destRoot string,
) (dto.BatchResult, error) {
	src := s.active()
	if src == nil {
		return dto.BatchResult{}, fmt.Errorf("metadata service not initialized")
	}
	return src.Extract(root, paths, destRoot)
}

func (s *GameContentService) PreviewExtract(
	root string,
	paths []string,
	destRoot string,
) (common.VbfExtractPreview, error) {
	src := s.active()
	if src == nil {
		return common.VbfExtractPreview{}, fmt.Errorf("metadata service not initialized")
	}
	return src.PreviewExtract(root, paths, destRoot)
}

func (s *GameContentService) ExtractImages(
	root string,
	paths []string,
	destRoot string,
) (dto.BatchResult, error) {
	src := s.active()
	if src == nil {
		return dto.BatchResult{}, fmt.Errorf("metadata service not initialized")
	}
	return src.ExtractImages(root, paths, destRoot)
}

func (s *GameContentService) ImportImage(root, path, ddsPath string) error {
	src := s.active()
	if src == nil {
		return fmt.Errorf("metadata service not initialized")
	}
	return src.ImportImage(root, path, ddsPath)
}

func (s *GameContentService) SaveImage(root, path, format, destPath string) error {
	src := s.active()
	if src == nil {
		return fmt.Errorf("metadata service not initialized")
	}
	return src.SaveImage(root, path, format, destPath)
}

func (s *GameContentService) ReplicateImage(
	root, sourcePath string,
	targets []string,
) (dto.BatchResult, error) {
	src := s.active()
	if src == nil {
		return dto.BatchResult{}, fmt.Errorf("metadata service not initialized")
	}
	return src.ReplicateImage(root, sourcePath, targets)
}

func (s *GameContentService) ExportText(
	root, format string,
	paths []string,
	langs []string,
) ([]string, error) {
	src := s.active()
	if src == nil {
		return nil, fmt.Errorf("metadata service not initialized")
	}
	return src.ExportText(root, format, paths, langs)
}

func (s *GameContentService) ImageExportPath(
	root, path, format string,
) (string, error) {
	src := s.active()
	if src == nil {
		return "", fmt.Errorf("metadata service not initialized")
	}
	return src.ImageExportPath(root, path, format)
}
