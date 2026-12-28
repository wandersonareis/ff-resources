package filelist

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	logging "ffresources/internal/shared/logging"
	"fmt"
)

// ExtractFilelistToData extrai arquivos de um índice do filelist para
// data/partN.
//
// root aceita o mesmo protocolo da árvore:
//   - caminho de um índice em disco/embutido (ex.: "…/filelistu.win32.bin");
//   - "zone:z000" (a raiz virtual de uma zona).
//
// paths são os caminhos INTERNOS do índice (os mesmos que a árvore devolve);
// vazio = todas as entradas do índice. Um caminho de diretório seleciona
// todos os arquivos sob ele.
//
// force=false (padrão) pula o que já existe em data/; force=true sobrescreve.
func (FilelistService) ExtractFilelistToData(part, root string, paths []string, force bool) (result core.FilelistExtractResult, retErr error) {
	env := FilelistService{}.env()
	part = common.NormalizePartID(part)
	op := logging.StartLongOperation("filelist.extract", core.TextOperationFields(part, "filelist", "binary", "data", nil))
	defer func() { op.Finish(retErr, core.CountsFromFilelistExtract(result)) }()
	result = core.FilelistExtractResult{Root: root}

	dataDir, err := env.PartRoot("data", part)
	if err != nil {
		return result, err
	}

	p := parts.Get(part)
	idx, zone, err := ResolveFilelistIndex(env, p, root)
	if err != nil {
		return result, err
	}
	result.Zone = zone
	if idx.Container == "" {
		return result, fmt.Errorf("filelist: índice sem white bin par: %s", root)
	}

	selected := SelectExtractEntries(IndexEntries(p, idx, nil), paths)
	result.Requested = len(selected)
	if len(selected) == 0 {
		return result, fmt.Errorf("filelist: nenhum arquivo encontrado em %s", root)
	}

	extracted := extractIndexEntriesToDataBaseline(env, part, dataDir, zone, idx, selected, force)
	extracted.Root = result.Root
	extracted.Zone = result.Zone
	return extracted, nil
}
