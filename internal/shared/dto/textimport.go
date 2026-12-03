package dto

// TextImportOptions escolhe os DESTINOS da importação de texto. Os dois são
// independentes:
//
//	WriteMods      → reconstrói o binário (.ztr/container WPD) e grava em
//	                 mods/partN (o destino que a UI chama de "Comprimir");
//	InsertFilelist → insere o binário no filelist (append no white bin +
//	                 reaponta os ponteiros). Não toca em data/.
//
// Sem nenhum dos dois a importação não tem destino: o backend assume
// WriteMods (compatibilidade).
type TextImportOptions struct {
	WriteMods      bool `json:"write_mods"`
	InsertFilelist bool `json:"insert_filelist"`
	// SkipIdentical vale SÓ para artefatos de TEXTO: linhas cujo value é igual
	// ao texto atual do ZTR ou ao original/pristine não são aplicadas (o texto
	// atual permanece). Import de binário pronto ignora esta opção; as chaves
	// continuam sendo validadas.
	SkipIdentical bool `json:"skip_identical,omitempty"`
	// IncludeEdits inclui mods/edits (exportações/edições avulsas) nas fontes
	// do IMPORT EM LOTE. Desligado por padrão: o lote lê apenas translated/.
	// Só o bulk usa este campo; arquivo avulso e import por nó têm caminho
	// explícito.
	IncludeEdits bool `json:"include_edits,omitempty"`
	// FilelistConflictResolution responde ao conflito de alvo alterado fora
	// do app: "rebase" adota o estado atual; vazio/"abort" recusa o insert.
	FilelistConflictResolution string `json:"filelist_conflict_resolution,omitempty"`
}
