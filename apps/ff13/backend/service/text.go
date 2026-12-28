package service

import (
	"github.com/wailsapp/wails/v3/pkg/application"

	"ffresources/apps/ff13/backend/dialog"
	"ffresources/internal/families/white/profile/config"
	whiteservice "ffresources/internal/families/white/service"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/platform/dialogfilters"
)

// SelectImportFile abre o seletor de UM artefato de texto (JSON/Strings/CSV/
// XLSX/PO). O diretório inicial é o da tradução: a ÚNICA variante de áudio
// detectada ou a raiz translated/text (que lista as variantes). A raiz neutra
// nunca é default: é só leitura de legado. Nada é criado pelo clique.
func (s *FF13Service) SelectImportFile(part string) string {
	return dialog.PickFile("Importar textos.", translatedImportDir(s.Service, part), textImportFilters()...)
}

// SelectImportNodeFile abre o seletor do import POR NÓ: o mesmo diálogo
// aceita os 5 formatos de texto e os binários .ztr/.bin/.wpd. A extensão
// decide o caminho no backend.
func (s *FF13Service) SelectImportNodeFile(part string) string {
	return dialog.PickFile("Importar no filelist.", translatedImportDir(s.Service, part), nodeImportFilters()...)
}

// translatedImportDir escolhe a pasta inicial do import de texto: a ÚNICA
// variante com artefatos detectados; senão a raiz translated/text. O neutro é
// ignorado de propósito (legado somente leitura) e nenhuma pasta é criada.
func translatedImportDir(svc *whiteservice.Service, part string) string {
	part = config.NormalizePart(part)
	env := svc.Env()
	if sources, err := svc.ListImportSources(part, "text_image", "", false); err == nil {
		detected := []string{}
		for _, src := range sources {
			if src.Variant == core.SourceNeutral || src.Count == 0 {
				continue
			}
			detected = append(detected, src.Variant)
		}
		if len(detected) == 1 {
			if dir := core.TranslatedTextRootVariant(env, part, detected[0]); dirExists(dir) {
				return dir
			}
		}
	}
	if base := core.TranslatedTextBaseRoot(env); dirExists(base) {
		return base
	}
	root, _ := env.DataRoot("mods")
	return root
}

func textImportFilters() []application.FileFilter {
	return dialogfilters.TextImportFilters()
}

func nodeImportFilters() []application.FileFilter {
	filters := []application.FileFilter{
		{DisplayName: "Todos os formatos compatíveis (*.json;*.strings;*.csv;*.xlsx;*.po;*.ztr;*.bin;*.wpd)", Pattern: "*.json;*.strings;*.csv;*.xlsx;*.po;*.ztr;*.bin;*.wpd"},
		{DisplayName: "Texto — todos (*.json;*.strings;*.csv;*.xlsx;*.po)", Pattern: "*.json;*.strings;*.csv;*.xlsx;*.po"},
	}
	filters = append(filters, dialogfilters.IndividualTextFilters()...)
	return append(filters,
		application.FileFilter{DisplayName: "ZTR (*.ztr)", Pattern: "*.ztr"},
		application.FileFilter{DisplayName: "Binário/WPD (*.bin;*.wpd)", Pattern: "*.bin;*.wpd"},
	)
}
