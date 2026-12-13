package dto

// Contratos dos SERVIÇOS DE VALIDAÇÃO em lote. Sempre um array: o caso de um
// arquivo é um array de tamanho 1. A validação NUNCA aplica nada.
//
// Fontes:
//   - Os arquivos a importar vêm de mods/ (binários) e de mods/translated/
//     (texto/imagem).
//   - O baseline de compatibilidade do bulk é a visão de baseline por caminho
//     (backup pristine, filelist atual para caminho externo e data/partN como
//     fallback).
//   - No import pelo nó do filelist o baseline é o próprio nó.

const (
	ValidationSourceData     = "data"
	ValidationSourceFilelist = "filelist"
)

// TextValidateItem é UM artefato a validar contra UMA unidade.
type TextValidateItem struct {
	// UnitID é a unidade alvo ("<dir>/<base>"). No bulk vem do metadata do
	// artefato; no nó do filelist é a unidade do nó.
	UnitID string `json:"unit_id"`
	// Variant é o ALVO de áudio (u/c/a/v); vazio = neutro/padrão.
	Variant string `json:"variant,omitempty"`
	// Path é o artefato (json/strings/csv/xlsx/po).
	Path string `json:"path"`
	// SkipIdentical: no import por nó, pula linhas cujo value é igual ao texto
	// atual do ZTR ou ao original/pristine. Só artefatos de texto; binário
	// pronto não usa este campo.
	SkipIdentical bool `json:"skip_identical,omitempty"`
	// OverlayMods: no import por NÓ, compara com o que a tabela mostra
	// (mods-first) mesmo quando o baseline caiu para data/. O bulk mantém o
	// baseline de data/ (false).
	OverlayMods bool `json:"overlay_mods,omitempty"`
	// SuppressNoopWarnings: o bulk já resume os textos sem mudança em
	// UnchangedTexts e não precisa de um aviso "nada a importar" por unidade.
	SuppressNoopWarnings bool `json:"suppress_noop_warnings,omitempty"`
}

// TextValidation é o resultado por item. Compatible=false bloqueia o item;
// avisos permitem "importar mesmo assim".
type TextValidation struct {
	Path    string `json:"path"`
	UnitID  string `json:"unit_id"`
	Variant string `json:"variant,omitempty"`
	Kind    string `json:"kind"`
	Source  string `json:"source"`
	// Found=false: a unidade não existe no baseline (data/partN no bulk).
	// É aviso, não erro — pode ser intencional e o usuário extrai depois.
	Found bool `json:"found"`
	// TargetPath é o arquivo original da unidade (usado na precedência
	// binário > texto).
	TargetPath  string `json:"target_path,omitempty"`
	Compatible  bool   `json:"compatible"`
	Rows        int    `json:"rows"`
	UnitKeys    int    `json:"unit_keys"`
	KeysPresent int    `json:"keys_present"`
	// KeysMissing é o total de ocorrências da unidade ausentes no artefato.
	// KeysMissingText e KeysMissingEmpty separam o que ainda tem texto no
	// original (lacuna real, gera aviso) do que já é vazio (omitir é o
	// esperado; não há tradução a importar).
	KeysMissing      int `json:"keys_missing"`
	KeysMissingText  int `json:"keys_missing_text,omitempty"`
	KeysMissingEmpty int `json:"keys_missing_empty,omitempty"`
	KeysExtra        int `json:"keys_extra"`
	Changed          int `json:"changed"`
	// MissingKeys lista só as chaves ausentes com texto no original — as
	// vazias não têm o que importar e não entram no aviso.
	MissingKeys []string `json:"missing_keys,omitempty"`
	Warnings    []string `json:"warnings"`
	// Errors são os problemas exibidos como ERRO no modal (inclui fechamento
	// obrigatório de tag: cor sem reset, itálico sem par, tag sem "}").
	// Compatible=false continua sendo o bloqueio duro; no bulk o erro de
	// fechamento apenas deixa a row fora do import.
	Errors []string `json:"errors"`
	// Conflict informa alvos alterados fora do app.
	Conflict *FilelistConflict `json:"conflict,omitempty"`
}

// ImageValidateItem é UM arquivo de imagem a validar.
type ImageValidateItem struct {
	// Path é o caminho do arquivo. Quando Root é vazio, é relativo a
	// mods/translated/images/<part>.
	Path string `json:"path"`
	// Root é a pasta base da varredura (bulk pode ler exports/images e
	// translated/images). Vazio = TranslatedImagesRoot(part).
	Root string `json:"root,omitempty"`
	// Ref é a imagem ABERTA (import pelo nó): quando preenchida, o alvo é a
	// própria ref e o nome do arquivo não importa.
	Ref string `json:"ref,omitempty"`
	// Variant é a variante de áudio do alvo (u/c/a/v). Vazio = neutro.
	Variant string `json:"variant,omitempty"`
}

// ImageValidation é o resultado por arquivo.
type ImageValidation struct {
	Path      string `json:"path"`
	Ref       string `json:"ref,omitempty"`
	Source    string `json:"source"`
	Container string `json:"container"`
	// Payload é o binário pareado (.imgb) quando houver — usado na precedência.
	Payload   string `json:"payload,omitempty"`
	ImageName string `json:"image_name"`
	// Found=false: container ou nome original não existe no baseline.
	// Vira aviso de "não encontrado", nunca erro.
	Found          bool     `json:"found"`
	Compatible     bool     `json:"compatible"`
	FormatExpected string   `json:"format_expected"`
	FormatActual   string   `json:"format_actual"`
	FormatOK       bool     `json:"format_ok"`
	WidthExpected  uint32   `json:"width_expected"`
	HeightExpected uint32   `json:"height_expected"`
	WidthActual    uint32   `json:"width_actual"`
	HeightActual   uint32   `json:"height_actual"`
	DimsOK         bool     `json:"dims_ok"`
	MipsExpected   uint32   `json:"mips_expected"`
	MipsActual     uint32   `json:"mips_actual"`
	MipsOK         bool     `json:"mips_ok"`
	Warnings       []string `json:"warnings"`
	Errors         []string `json:"errors"`
	// Conflict informa alvos alterados fora do app.
	Conflict *FilelistConflict `json:"conflict,omitempty"`
}
