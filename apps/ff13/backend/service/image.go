package service

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"ffresources/apps/ff13/backend/dialog"
	"ffresources/internal/families/white/profile/config"
	whiteservice "ffresources/internal/families/white/service"
)

// SELETORES de imagem do app. O núcleo (internal/families/white/service) só
// lê/grava; quem abre o diálogo nativo é o app.

// imageExportRoot é a raiz padrão dos exports de imagem (mods/exports/images).
func imageExportRoot(part string) string {
	root, err := config.ExportsRoot()
	if err != nil {
		return ""
	}
	return filepath.Join(root, "images", config.NormalizePart(part))
}

// SelectImageExportDir escolhe a pasta raiz do "Extrair para…".
func (FF13Service) SelectImageExportDir(part string) string {
	return dialog.PickDirectory("Extrair imagens para…", imageExportRoot(part))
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

// SelectImageFile abre o seletor de DDS para importar. O diretório inicial é
// translated/images/<part>; ao clicar em importar, as pastas translated/text
// e translated/images da part são criadas se ainda não existirem.
func (FF13Service) SelectImageFile(part, id, version string) string {
	part = config.NormalizePart(part)
	_ = whiteservice.Service{}.EnsureTranslatedDirs(part)
	dir := whiteservice.TranslatedImagesRoot(part)
	if !dirExists(dir) {
		dir = imageExportRoot(part)
	}
	return dialog.PickFile("Importar DDS", dir, imageImportFilters()...)
}

func imageImportFilters() []application.FileFilter {
	return []application.FileFilter{
		{DisplayName: "Imagem DDS (*.dds)", Pattern: "*.dds"},
	}
}

// SelectImageNodeFile abre o seletor do import pelo CONTEXTO DA ÁRVORE de um
// nó de imagem: DDS ou binário pronto (.imgb/container). O primeiro filtro é
// "todos os formatos de imagem"; não existe coringa *.*.
func (FF13Service) SelectImageNodeFile(part, id string) string {
	part = config.NormalizePart(part)
	_ = whiteservice.Service{}.EnsureTranslatedDirs(part)
	dir := whiteservice.TranslatedImagesRoot(part)
	if !dirExists(dir) {
		dir = imageExportRoot(part)
	}
	return dialog.PickFile("Importar imagem ou binário pronto", dir, imageNodeImportFilters()...)
}

func imageNodeImportFilters() []application.FileFilter {
	return []application.FileFilter{
		{DisplayName: "Todos os formatos de imagem (*.dds;*.imgb;*.xgr;*.xfv;*.trb;*.bin;*.wpd;*.wdb;*.xwb;*.xwp;*.grs)", Pattern: "*.dds;*.imgb;*.xgr;*.xfv;*.trb;*.bin;*.wpd;*.wdb;*.xwb;*.xwp;*.grs"},
		{DisplayName: "DDS (*.dds)", Pattern: "*.dds"},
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
func (FF13Service) SelectImageSavePath(part, format, suggestedName, id, version string) string {
	return dialog.PickSave("Salvar imagem", imageExportRoot(part), suggestedName,
		application.FileFilter{DisplayName: strings.ToUpper(format), Pattern: "*." + format})
}
