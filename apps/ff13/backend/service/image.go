package service

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"ffresources/apps/ff13/backend/dialog"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/platform/nativedialog"
)

// SELETORES de imagem do app. O núcleo (internal/families/white/service) só
// lê/grava; quem abre o diálogo nativo é o app.

// imageExportBase é a pasta-base dos exports de imagem (mods/exports/images).
// A variante de áudio entra como subpasta (<part>_<sigla>), nunca no neutro.
func imageExportBase(env *common.Env) string {
	root, err := env.ExportsRoot()
	if err != nil {
		return ""
	}
	return filepath.Join(root, "images")
}

// imageExportRoot é a raiz de UMA variante (ou a base quando vazia). O neutro
// <part> não é devolvido: é só leitura de legado.
func imageExportRoot(env *common.Env, part, variant string) string {
	part = config.NormalizePart(part)
	if variant != "" {
		if root, err := core.ImageExportRootVariant(env, part, variant); err == nil {
			return root
		}
	}
	return imageExportBase(env)
}

// imageVariantOfID resolve a variante de áudio da imagem pela ref opaca.
func imageVariantOfID(env *common.Env, part, id string) string {
	r, err := core.DecodeImageRef(id)
	if err != nil {
		return ""
	}
	return core.ImageVariantOfRef(env, part, r)
}

// imageImportDefaultDir escolhe a pasta inicial do import de imagem: a raiz da
// VARIANTE da imagem aberta (criada só ela) ou a base translated/images. O
// neutro nunca é default nem é criado.
func (s *FF13Service) imageImportDefaultDir(part, id string) string {
	env := s.Env()
	part = config.NormalizePart(part)
	if v := imageVariantOfID(env, part, id); v != "" {
		_ = s.Service.EnsureTranslatedDirs(part, v)
		return core.TranslatedImagesRootVariant(env, part, v)
	}
	if base := core.TranslatedImagesBaseRoot(env); dirExists(base) {
		return base
	}
	root, _ := env.DataRoot("mods")
	return root
}

// SelectImageExportDir escolhe a pasta raiz do "Extrair para…".
func (s *FF13Service) SelectImageExportDir(part string) string {
	return dialog.PickDirectory("Extrair imagens para…", imageExportBase(s.Env()))
}

// lastPointedImageDir guarda a pasta do último arquivo apontado na tela de
// extração do appmenu (sessão). Não é diretório canônico nenhum: o picker
// reabre onde o usuário estava.
var lastPointedImageDir string

// SelectPointedImageFile abre o seletor do arquivo apontado da tela
// "Extrair imagens" do appmenu: um container de imagem ou uma imagem
// direta (.dds/.png). Devolve "" no cancelamento.
func (FF13Service) SelectPointedImageFile() string {
	path := dialog.PickFile("Extrair imagens — selecione o container ou a imagem", lastPointedImageDir,
		application.FileFilter{DisplayName: "Containers de imagem (*.xgr;*.xfv;*.trb;*.wpd;*.bin;*.grs;*.wdb;*.xwb;*.xwp)", Pattern: "*.xgr;*.xfv;*.trb;*.wpd;*.bin;*.grs;*.wdb;*.xwb;*.xwp"},
		application.FileFilter{DisplayName: "Imagens diretas (*.dds;*.png)", Pattern: "*.dds;*.png"},
		application.FileFilter{DisplayName: "Todos os arquivos (*.*)", Pattern: "*.*"},
	)
	if path != "" {
		lastPointedImageDir = filepath.Dir(path)
	}
	return path
}

// lastPointedImportDir guarda a pasta do último arquivo apontado na tela de
// import do appmenu (sessão). Não é diretório canônico nenhum: o picker
// reabre onde o usuário estava.
var lastPointedImportDir string

// pointedImportBinFilters são os filtros do seletor do binário apontado da
// tela "Importar imagens" — os mesmos da extração apontada (container de
// imagem ou imagem direta).
func pointedImportBinFilters() []application.FileFilter {
	return []application.FileFilter{
		{DisplayName: "Containers de imagem (*.xgr;*.xfv;*.trb;*.wpd;*.bin;*.grs;*.wdb;*.xwb;*.xwp)", Pattern: "*.xgr;*.xfv;*.trb;*.wpd;*.bin;*.grs;*.wdb;*.xwb;*.xwp"},
		{DisplayName: "Imagens diretas (*.dds;*.png)", Pattern: "*.dds;*.png"},
		{DisplayName: "Todos os arquivos (*.*)", Pattern: "*.*"},
	}
}

func pointedImportDDSFilter() []application.FileFilter {
	return []application.FileFilter{
		{DisplayName: "DirectDraw Surface (*.dds)", Pattern: "*.dds"},
		{DisplayName: "Todos os arquivos (*.*)", Pattern: "*.*"},
	}
}

// SelectImportImageFile abre o seletor do binário apontado da tela
// "Importar imagens" do appmenu (janela /w/#image-import): um container de
// imagem ou uma imagem direta. Devolve "" no cancelamento.
func (FF13Service) SelectImportImageFile() string {
	path := dialog.PickFile("Importar imagens — selecione o container ou a imagem", lastPointedImportDir,
		pointedImportBinFilters()...)
	if path != "" {
		lastPointedImportDir = filepath.Dir(path)
	}
	return path
}

// SelectImportDDS abre o seletor de UM .dds da tela de import (fluxo avulso:
// o DDS casa com a imagem VISUALIZADA por formato e dimensões, dispensando o
// nome). Devolve "" no cancelamento.
func (FF13Service) SelectImportDDS() string {
	path := dialog.PickFile("Importar imagens — selecione o .dds", lastPointedImportDir,
		pointedImportDDSFilter()...)
	return path
}

// SelectImportDDSFiles abre o seletor de VÁRIOS .dds da tela de import (em
// lote: cada arquivo casa sozinho com as imagens do binário por nome,
// formato e dimensões). Devolve slice vazia no cancelamento.
func (FF13Service) SelectImportDDSFiles() []string {
	paths, ok := nativedialog.PickOpenMulti("Importar imagens — selecione os .dds", pointedImportDDSFilter())
	if !ok {
		return []string{}
	}
	return paths
}

// SelectImageFile abre o seletor de DDS para importar. O diretório inicial é
// a raiz da VARIANTE da imagem aberta (ou a base translated/images): o neutro
// é leitura de legado e não é criado.
func (s *FF13Service) SelectImageFile(part, id, version string) string {
	return dialog.PickFile("Importar DDS", s.imageImportDefaultDir(part, id), imageImportFilters()...)
}

func imageImportFilters() []application.FileFilter {
	return []application.FileFilter{
		{DisplayName: "Imagem DDS (*.dds)", Pattern: "*.dds"},
	}
}

// SelectImageNodeFile abre o seletor do import pelo CONTEXTO DA ÁRVORE de um
// nó de imagem: binário pronto do PAR (tabela + .imgb). A aba "Binário
// pronto" é só de binário (a aba DDS tem o seletor próprio); o usuário aponta
// uma metade do par e a outra é resolvida ao lado dela. O primeiro filtro é
// "todos os formatos"; não existe coringa *.*.
func (s *FF13Service) SelectImageNodeFile(part, id string) string {
	return dialog.PickFile("Importar binário pronto (par tabela + .imgb)", s.imageImportDefaultDir(part, id), imageNodeImportFilters()...)
}

func imageNodeImportFilters() []application.FileFilter {
	return []application.FileFilter{
		{DisplayName: "Binários de imagem (*.imgb;*.xgr;*.xfv;*.trb;*.bin;*.wpd;*.wdb;*.xwb;*.xwp;*.grs)", Pattern: "*.imgb;*.xgr;*.xfv;*.trb;*.bin;*.wpd;*.wdb;*.xwb;*.xwp;*.grs"},
		{DisplayName: "IMGB (*.imgb)", Pattern: "*.imgb"},
		{DisplayName: "Container (*.xgr;*.xfv;*.trb;*.bin;*.wpd;*.wdb;*.xwb;*.xwp;*.grs)", Pattern: "*.xgr;*.xfv;*.trb;*.bin;*.wpd;*.wdb;*.xwb;*.xwp;*.grs"},
	}
}

// dirExists diz se o caminho é um diretório existente.
func dirExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}

// SelectImageSavePath abre o diálogo "Salvar imagem".
func (s *FF13Service) SelectImageSavePath(part, format, suggestedName, id, version string) string {
	env := s.Env()
	part = config.NormalizePart(part)
	return dialog.PickSave("Salvar imagem", imageExportRoot(env, part, imageVariantOfID(env, part, id)), suggestedName,
		application.FileFilter{DisplayName: strings.ToUpper(format), Pattern: "*." + format})
}
