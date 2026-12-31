package service

// Import de TEXTO APONTADO da tela "Importar texto" do appmenu (/w/#text-import)
// para o FFX: a casca só abre os seletores nativos e chama o appcore
// (ProbePointedText/ScanPointedText/ApplyPointedText). Stateless.

import (
	"context"

	"ffresources/internal/families/ffx/appcore"
	"ffresources/internal/platform/dialogfilters"
	"ffresources/internal/platform/nativedialog"
	"ffresources/internal/shared/dto"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// TextImportService expõe o import de texto apontado à tela /w/#text-import.
type TextImportService struct{}

// SelectImportTextBinary abre o seletor de UM binário de texto do FFX.
func (TextImportService) SelectImportTextBinary() string {
	path, ok := nativedialog.PickOpenSingle("Importar texto — selecione o binário", []application.FileFilter{
		{DisplayName: "Binários de texto do jogo (*.bin;*.dcp;*.sps2;*.msb)", Pattern: "*.bin;*.dcp;*.sps2;*.msb"},
		{DisplayName: "Todos os arquivos (*.*)", Pattern: "*.*"},
	})
	if !ok {
		return ""
	}
	return path
}

// SelectImportTextArtifact abre o seletor de UM artefato de texto.
func (TextImportService) SelectImportTextArtifact() string {
	path, ok := nativedialog.PickOpenSingle("Importar texto — selecione o texto", dialogfilters.TextImportFilters())
	if !ok {
		return ""
	}
	return path
}

// SelectImportTextBinaryFolder abre o seletor da pasta dos binários.
func (TextImportService) SelectImportTextBinaryFolder() string {
	path, ok := nativedialog.PickDirectory("Importar texto — pasta dos binários", "")
	if !ok {
		return ""
	}
	return path
}

// SelectImportTextTextFolder abre o seletor da pasta que contém os textos.
func (TextImportService) SelectImportTextTextFolder() string {
	path, ok := nativedialog.PickDirectory("Importar texto — pasta dos textos", "")
	if !ok {
		return ""
	}
	return path
}

// PreviewPointedTextImport valida o binário e o texto (aba Arquivo).
func (TextImportService) PreviewPointedTextImport(req dto.PointedTextImportProbeRequest) dto.PointedTextImportProbe {
	probe, err := appcore.ProbePointedText(sessionEnv(), req)
	if err != nil && len(probe.Errors) == 0 {
		probe.Errors = append(probe.Errors, err.Error())
	}
	if probe.Warnings == nil {
		probe.Warnings = []string{}
	}
	if probe.Errors == nil {
		probe.Errors = []string{}
	}
	return probe
}

// ScanPointedTextImportFolder varre a pasta dos binários (aba Pasta).
func (TextImportService) ScanPointedTextImportFolder(req dto.PointedTextImportScanRequest) dto.PointedTextImportScan {
	scan, err := appcore.ScanPointedText(sessionEnv(), req)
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
func (TextImportService) ImportPointedText(req dto.PointedTextImportApplyRequest) (dto.BatchResult, error) {
	return appcore.ApplyPointedText(context.Background(), sessionEnv(), req, "")
}
