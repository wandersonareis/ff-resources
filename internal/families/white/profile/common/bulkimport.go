package common

import "ffresources/internal/shared/dto"

// BulkImportIssue é um problema de UM arquivo no bulk. Kind separa o
// relatório pós-aplicação por texto/imagem/binário.
type BulkImportIssue struct {
	Kind   string `json:"kind"` // text | image | binary
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

// BulkPreviewArtifact é o resumo de UM artefato de texto encontrado no bulk.
// Um _all aparece como uma linha; arquivos por unidade aparecem como N linhas.
type BulkPreviewArtifact struct {
	// Path é o caminho exibido (relativo a mods/, quando possível).
	Path    string `json:"path"`
	Variant string `json:"variant,omitempty"`
	Units   int    `json:"units"`
	Rows    int    `json:"rows"`
	// Changed é a soma das linhas que o artefato mudaria (respeita
	// SkipIdentical). Pode incluir unidades que perdem para binário/duplicadas.
	Changed int `json:"changed"`
	// State: applied | ignored_binary | unchanged | partial | error | duplicate.
	State string `json:"state"`
}

// BulkImportPreview é o sumário do bulk: mods/partN (binários já comprimidos),
// mods/translated/text (texto) e mods/translated/images (imagens).
// Conta TUDO o que foi encontrado; Selected* já aplica o modo e a precedência
// binário > texto > imagem.
type BulkImportPreview struct {
	Mode string `json:"mode"` // default | binary | text_image
	// Format é o formato de texto ESCOLHIDO pelo usuário (json|strings|...).
	// Vazio = nenhum selecionado: o preview detecta os formatos e não valida
	// texto. Não existe seleção automática/fallback.
	Format string `json:"format"`
	// AvailableFormats são os formatos suportados encontrados nas fontes
	// ativas. O seletor do bulk usa esta lista e começa sem seleção.
	AvailableFormats []dto.BulkTextFormat `json:"available_formats"`
	// Root é a pasta mods/<part> varrida para os binários.
	Root             string         `json:"root"`
	Sources          []string       `json:"sources,omitempty"`
	DetectedSources  []ImportSource `json:"detected_sources,omitempty"`
	SourceLang       string         `json:"source_lang,omitempty"`
	TargetLang       string         `json:"target_lang,omitempty"`
	Binaries         int            `json:"binaries"`
	Texts            int            `json:"texts"`
	Images           int            `json:"images"`
	SelectedBinaries int            `json:"selected_binaries"`
	SelectedTexts    int            `json:"selected_texts"`
	SelectedImages   int            `json:"selected_images"`
	// Ignored* foram encontrados mas perdem para uma fonte de maior prioridade.
	IgnoredTexts  int `json:"ignored_texts"`
	IgnoredImages int `json:"ignored_images"`
	// UnchangedTexts são unidades de texto idênticas ao original: nada a
	// aplicar. Não entram em SelectedTexts nem em IgnoredTexts (não perderam
	// para binário; simplesmente não mudam nada).
	UnchangedTexts           int `json:"unchanged_texts,omitempty"`
	IgnoredLanguageArtifacts int `json:"ignored_language_artifacts"`
	// ChangedTexts é o total de linhas que serão alteradas — só das unidades
	// efetivamente aplicadas (dedupe por unidade, precedência já aplicada).
	ChangedTexts int `json:"changed_texts"`
	// Artifacts é o resumo por artefato encontrado (um _all = uma linha;
	// arquivos individuais = uma linha por arquivo).
	Artifacts []BulkPreviewArtifact `json:"artifacts"`
	// Issues são falhas por arquivo já detectadas no preview (imagem inválida,
	// artefato ilegível). Não bloqueiam o resto do lote.
	Issues   []BulkImportIssue `json:"issues"`
	Warnings []string          `json:"warnings"`
	Errors   []string          `json:"errors"`
	// Conflict informa alvos alterados fora do app no lote com Inserir.
	Conflict *dto.FilelistConflict `json:"conflict,omitempty"`
}

// BulkImportResult é o pós-aplicação: o que entrou e o que falhou, agrupado
// por tipo (texto/imagem/binário).
type BulkImportResult struct {
	Mode            string `json:"mode"`
	Applied         int    `json:"applied"`
	BinariesApplied int    `json:"binaries_applied"`
	// TextsApplied conta UNIDADES de texto aplicadas (não linhas).
	TextsApplied int `json:"texts_applied"`
	// ChangedTexts conta as LINHAS alteradas no texto aplicado.
	ChangedTexts  int               `json:"changed_texts"`
	ImagesApplied int               `json:"images_applied"`
	TextErrors    int               `json:"text_errors"`
	ImageErrors   int               `json:"image_errors"`
	BinaryErrors  int               `json:"binary_errors"`
	Issues        []BulkImportIssue `json:"issues"`
	Warnings      []string          `json:"warnings"`
}
