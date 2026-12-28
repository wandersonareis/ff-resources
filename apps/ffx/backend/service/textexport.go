package service

// Export de TEXTO APONTADO da tela "Exportar texto" do appmenu (janela filha
// /w/#text-export): o fluxo AVULSO — o usuário aponta binários de texto (ou
// busca uma pasta) e cada um vira um artefato AO LADO dele, com o nome do
// próprio binário + extensão do formato. Nada aqui lê aba ativa, versão
// selecionada ou caminho canônico do app: a decodificação é toda avulso
// (appcore.ExportText detecta kind/versão de cada arquivo). A casca só abre o
// seletor nativo, caminha a pasta e embrulha o appcore.
//
// Dedupe LIGADO (artefato único com todos os textos) e o visualizador são
// fatias posteriores; esta base cobre o avulso padrão (dedupe OFF).

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/ffx/appcore"
	"ffresources/internal/platform/nativedialog"
	"ffresources/internal/shared/dto"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// PointedTextFileDTO é um item da lista de arquivos de texto apontados
// (contrato da tela compartilhada PointedTextFile).
type PointedTextFileDTO struct {
	Path string `json:"path"`
	Name string `json:"name"`
	Size int64  `json:"size"`
	Kind string `json:"kind,omitempty"`
}

// ffxTextBinaryExts são as extensões de binário de TEXTO do FFX — os mesmos
// do filtro de seleção do menu (textBinaryFilters). A busca em pasta e o
// seletor usam esta lista.
var ffxTextBinaryExts = map[string]bool{
	".bin":  true,
	".dcp":  true,
	".sps2": true,
	".msb":  true,
}

// TextExportService expõe o export de texto apontado à tela /w/#text-export.
// Stateless: todos os argumentos vêm da tela.
type TextExportService struct{}

// SelectPointedTextFiles abre o seletor MÚTIPLO one-shot de binários de texto
// e retrata cada escolhido. Vazio = cancelou. Não há "adicionar mais": a
// seleção é a lista (re-selecionar substitui).
func (TextExportService) SelectPointedTextFiles() []PointedTextFileDTO {
	paths, ok := nativedialog.PickOpenMulti("Exportar texto — selecione os binários", []application.FileFilter{
		{DisplayName: "Binários de texto do jogo (*.bin;*.dcp;*.sps2;*.msb)", Pattern: "*.bin;*.dcp;*.sps2;*.msb"},
		{DisplayName: "Todos os arquivos (*.*)", Pattern: "*.*"},
	})
	if !ok {
		return []PointedTextFileDTO{}
	}
	return pointTextFilesFromPaths(paths)
}

// SelectPointedTextFolder abre o seletor nativo de PASTA para a busca em
// pasta (todos os níveis). Vazio = cancelou. A busca em si é
// SearchPointedTextFolder(dir).
func (TextExportService) SelectPointedTextFolder() string {
	path, ok := nativedialog.PickDirectory("Exportar texto — pasta para buscar", "")
	if !ok {
		return ""
	}
	return path
}

// SearchPointedTextFolder caminha a pasta (e subpastas, qualquer nível) e
// retorna os binários de texto compatíveis encontrados.
func (TextExportService) SearchPointedTextFolder(root string) ([]PointedTextFileDTO, error) {
	root = strings.TrimSpace(root)
	if root == "" {
		return nil, fmt.Errorf("pasta vazia")
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(abs)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("%s não é uma pasta", root)
	}
	out := []PointedTextFileDTO{}
	werr := filepath.WalkDir(abs, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // item ilegível: segue o walk sem abortar o lote
		}
		if d.IsDir() || !ffxTextBinaryExts[strings.ToLower(filepath.Ext(path))] {
			return nil
		}
		item := PointedTextFileDTO{Path: path, Name: filepath.Base(path)}
		if st, serr := d.Info(); serr == nil {
			item.Size = st.Size()
		}
		out = append(out, item)
		return nil
	})
	if werr != nil {
		return nil, werr
	}
	return out, nil
}

// pointTextFilesFromPaths retrata caminhos absolutos em itens da lista (nome +
// tamanho), deduplicando. Arquivo ilegível entra com tamanho 0 (o export
// reporta a falha por item).
func pointTextFilesFromPaths(paths []string) []PointedTextFileDTO {
	out := []PointedTextFileDTO{}
	seen := map[string]bool{}
	for _, p := range paths {
		abs, err := filepath.Abs(strings.TrimSpace(p))
		if err != nil || seen[abs] {
			continue
		}
		seen[abs] = true
		item := PointedTextFileDTO{Path: abs, Name: filepath.Base(abs)}
		if st, serr := os.Stat(abs); serr == nil && !st.IsDir() {
			item.Size = st.Size()
		}
		out = append(out, item)
	}
	return out
}

// ExportPointedText exporta CADA binário apontado ao lado dele, no formato
// pedido. Embrulha appcore.ExportText com Kind vazio (aceita o que a
// detecção disser) e versão a detectar por arquivo. `dedupe` liga o passe
// v2 de dedupe de conteúdo dentro de cada arquivo. overwrite=false recusa
// destino existente por arquivo (a tela confirma antes via modal único de
// colisão).
func (TextExportService) ExportPointedText(paths []string, format string, overwrite bool, dedupe bool) (dto.BatchResult, error) {
	if len(paths) == 0 {
		return dto.BatchResult{}, fmt.Errorf("nenhum binário selecionado")
	}
	f, err := pointedTextFormat(format)
	if err != nil {
		return dto.BatchResult{}, err
	}
	collision := appcore.CollisionFail
	if overwrite {
		collision = appcore.CollisionOverwrite
	}
	res, err := appcore.ExportText(context.Background(), sessionEnv(), appcore.ExportRequest{
		Inputs:           paths,
		Kind:             "",
		Format:           f,
		Collision:        collision,
		NameByBinaryBase: true,
		DedupeContent:    dedupe,
	})
	if err != nil {
		return dto.BatchResult{}, err
	}
	out := dto.BatchResult{Done: []string{}, Failed: []string{}, Skipped: []string{}}
	for _, oc := range res.Outcomes {
		out.Total++
		label := filepath.Base(oc.Input)
		switch oc.Status {
		case appcore.StatusWritten, appcore.StatusOverwritten:
			out.Done = append(out.Done, oc.Output)
		case appcore.StatusCollision:
			out.Failed = append(out.Failed, label+": destino já existe")
		default:
			if oc.Reason != "" {
				out.Failed = append(out.Failed, label+": "+oc.Reason)
			} else {
				out.Failed = append(out.Failed, label+": falhou")
			}
		}
	}
	return out, nil
}

// pointedTextFormat traduz o formato da tela para o artefato do appcore.
func pointedTextFormat(format string) (appcore.ArtifactFormat, error) {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "json":
		return appcore.FormatJSON, nil
	case "strings":
		return appcore.FormatStrings, nil
	case "csv":
		return appcore.FormatCSV, nil
	case "xlsx":
		return appcore.FormatXLSX, nil
	case "po":
		return appcore.FormatPO, nil
	default:
		return appcore.FormatJSON, fmt.Errorf("formato %q inválido (esperado json, strings, csv, xlsx ou po)", format)
	}
}
