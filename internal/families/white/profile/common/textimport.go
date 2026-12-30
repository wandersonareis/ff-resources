package common

// ImportSource é uma fonte detectada para o modal de import. Variant é
// "neutral" ou a sigla real da part (u/c/a/v). Targets são os áudios que ela
// efetivamente preenche depois da seleção (u/c).
type ImportSource struct {
	Variant string   `json:"variant"`
	Root    string   `json:"root"`
	Files   []string `json:"files,omitempty"`
	Formats []string `json:"formats,omitempty"`
	Count   int      `json:"count"`
	// Images conta os .dds da raiz de imagens dessa variante. Permite que uma
	// fonte só de imagens seja detectada e escolhida no lote.
	Images  int      `json:"images,omitempty"`
	Targets []string `json:"targets,omitempty"`
	// Legacy marca a raiz NEUTRA: ela é somente leitura de legado, nunca
	// destino de gravação.
	Legacy bool `json:"legacy,omitempty"`
}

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
	// Sources são as fontes detectadas que o usuário marcou: "neutral" e/ou
	// siglas reais da part (u/c/a/v). nil = chamada antiga (neutro legado);
	// [] não-nil = nenhuma fonte selecionada (erro).
	Sources []string `json:"sources"`
	// Variant é o ALVO de áudio desta execução (u/c/a/v). Vazio = neutro.
	// As APIs de alto nível preenchem uma execução por alvo.
	Variant string `json:"variant,omitempty"`
	// SourceVariant é a FONTE de onde ler (neutral/u/c/a/v). Uso interno das
	// APIs de alto nível; não é escolhido diretamente pelo usuário.
	SourceVariant string `json:"-"`
	// MultiScope marca o IMPORT MULTI-ESCOPO (appmenu): o artefato traz
	// várias parts/variantes num só arquivo e as linhas de outra part/variante
	// são esperadas — o filtro por part/variante/plataforma escolhe o que
	// aplicar, sem erro de "escopos incompatíveis". Uso interno.
	MultiScope bool `json:"-"`
	// SkipIdentical vale SÓ para artefatos de TEXTO: linhas cujo value é igual
	// ao texto atual do ZTR ou ao original/pristine não são aplicadas (o texto
	// atual permanece). Import de binário pronto ignora esta opção; as chaves
	// continuam sendo validadas.
	SkipIdentical bool `json:"skip_identical,omitempty"`
	// Kinds limita o import de UM artefato às unidades desses kinds. nil/vazio
	// = sem filtro (comportamento da UI). O menu nativo usa para importar um
	// kind específico sem aplicar as demais unidades do mesmo arquivo.
	Kinds []string `json:"kinds,omitempty"`
	// IncludeExports inclui a pasta de exports do app (mods/exports,
	// exportações avulsas; a edits/ legada entra como fallback) nas fontes
	// do IMPORT EM LOTE. Desligado por padrão: o lote lê apenas translated/.
	// Só o bulk usa este campo; arquivo avulso e import por nó têm caminho
	// explícito.
	IncludeExports bool `json:"include_exports,omitempty"`
	// FilelistConflictResolution responde ao conflito de alvo alterado fora
	// do app: "rebase" adota o estado atual; vazio/"abort" recusa o insert.
	FilelistConflictResolution string `json:"filelist_conflict_resolution,omitempty"`
}
