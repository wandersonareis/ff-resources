package dto

// ExportOptions escolhe o que o Exportar produz para o escopo selecionado:
//
//	Decode  → "Converter": os formatos úteis (artefato de texto ou DDS/PNG).
//	Extract → "Extrair": o binário REAL do filelist/white bin, descomprimido
//	          quando necessário, gravado em data/partN (só vale para filelist).
//
// Os dois são independentes; ambos ligados = cada um faz a sua parte. Nenhum
// ligado = Decode (compatibilidade com chamadas antigas).
type ExportOptions struct {
	Decode  bool `json:"decode"`
	Extract bool `json:"extract"`
	// Overwrite manda a extração sobrescrever o que já existe em data/. É a
	// escolha explícita do diálogo do filelist (Converter desmarcado); as
	// chamadas antigas continuam pulando existentes.
	Overwrite bool `json:"overwrite,omitempty"`
}
