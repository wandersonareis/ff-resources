package service

// Import de TEXTO APONTADO da tela "Importar texto" do appmenu (/w/#text-import)
// para o FF13: a casca só abre os seletores nativos e chama o pacote pointedtext
// (detecção/pareamento/apply). Nada depende de aba/part/plataforma ativa.

import (
	"ffresources/internal/families/white/service/pointedtext"
	"ffresources/internal/platform/dialogfilters"
	"ffresources/internal/platform/nativedialog"
	"ffresources/internal/shared/dto"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// SelectImportTextBinary abre o seletor de UM binário de texto (.ztr/.wpd/.bin).
func (FF13Service) SelectImportTextBinary() string {
	path, ok := nativedialog.PickOpenSingle("Importar texto — selecione o binário", []application.FileFilter{
		{DisplayName: "Binários de texto do jogo (*.ztr;*.wpd;*.bin)", Pattern: "*.ztr;*.wpd;*.bin"},
		{DisplayName: "Todos os arquivos (*.*)", Pattern: "*.*"},
	})
	if !ok {
		return ""
	}
	return path
}

// SelectImportTextArtifact abre o seletor de UM artefato de texto.
func (FF13Service) SelectImportTextArtifact() string {
	path, ok := nativedialog.PickOpenSingle("Importar texto — selecione o texto", dialogfilters.TextImportFilters())
	if !ok {
		return ""
	}
	return path
}

// SelectImportTextBinaryFolder abre o seletor da pasta dos binários.
func (FF13Service) SelectImportTextBinaryFolder() string {
	path, ok := nativedialog.PickDirectory("Importar texto — pasta dos binários", "")
	if !ok {
		return ""
	}
	return path
}

// SelectImportTextTextFolder abre o seletor da pasta que contém os textos.
func (FF13Service) SelectImportTextTextFolder() string {
	path, ok := nativedialog.PickDirectory("Importar texto — pasta dos textos", "")
	if !ok {
		return ""
	}
	return path
}

// PreviewPointedTextImport valida o binário e o texto (aba Arquivo).
func (FF13Service) PreviewPointedTextImport(req dto.PointedTextImportProbeRequest) dto.PointedTextImportProbe {
	probe, err := pointedtext.Probe(req)
	if err != nil && len(probe.Errors) == 0 {
		probe.Errors = append(probe.Errors, err.Error())
	}
	return probe
}

// ScanPointedTextImportFolder varre a pasta dos binários (aba Pasta).
func (FF13Service) ScanPointedTextImportFolder(req dto.PointedTextImportScanRequest) dto.PointedTextImportScan {
	scan, err := pointedtext.ScanFolder(req.Directory, req.TextDirectory)
	if err != nil {
		if len(scan.Errors) == 0 {
			scan.Errors = append(scan.Errors, err.Error())
		}
	}
	if scan.Binaries == nil {
		scan.Binaries = []dto.PointedTextImportBinary{}
	}
	if scan.Texts == nil {
		scan.Texts = []dto.PointedTextImportText{}
	}
	if scan.Warnings == nil {
		scan.Warnings = []string{}
	}
	if scan.Errors == nil {
		scan.Errors = []string{}
	}
	return scan
}

// ImportPointedText aplica o import avulso (grava em imported/ ao lado do
// binário).
func (FF13Service) ImportPointedText(req dto.PointedTextImportApplyRequest) (dto.BatchResult, error) {
	return pointedtext.Apply(req)
}
