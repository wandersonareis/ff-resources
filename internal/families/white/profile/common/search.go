package common

// Resultados da busca (conteúdo + caminho do filelist). Os nomes JSON
// espelham o contrato que o modal do frontend já consome.

// TextSearchMatch é uma row casada.
type TextSearchMatch struct {
	Index         int    `json:"index"`
	Name          string `json:"name,omitempty"`
	Data          bool   `json:"data"`
	Mods          bool   `json:"mods"`
	SnippetBefore string `json:"snippetBefore,omitempty"`
	SnippetHit    string `json:"snippetHit,omitempty"`
	SnippetAfter  string `json:"snippetAfter,omitempty"`
}

// TextSearchResult é um arquivo com rows casadas OU um caminho do filelist
// (rows vazio). Leaf/FilelistRoot/FilelistPath permitem revelar o nó na
// árvore sem depender do formato `leaf:<kind>:<id>`.
type TextSearchResult struct {
	Kind string            `json:"kind"`
	ID   string            `json:"id"`
	Rows []TextSearchMatch `json:"rows"`
	// Leaf é o id do nó alvo na árvore (vazio = usar leaf:<kind>:<id>).
	Leaf string `json:"leaf,omitempty"`
	// Label é o rótulo exibido quando o id não é amigável (caminho).
	Label string `json:"label,omitempty"`
	// Filelist marca resultado vindo do inventário do filelist.
	Filelist bool `json:"filelist,omitempty"`
	// Root/Path do filelist para a revelação preguiçosa (root do índice e
	// caminho do ARQUIVO dentro dele).
	FilelistRoot string `json:"filelistRoot,omitempty"`
	FilelistPath string `json:"filelistPath,omitempty"`
}

// TextSearchResponse é a resposta completa: arquivos (cortados) mais totais.
type TextSearchResponse struct {
	Results    []TextSearchResult `json:"results"`
	TotalRows  int                `json:"totalRows"`
	TotalFiles int                `json:"totalFiles"`
	Truncated  bool               `json:"truncated"`
}
