package dto

// DTOs da tela compartilhada "Importar texto" do appmenu (/w/#text-import):
// fluxo APONTADO avulso (um binário + um texto compatível) e varredura de
// pasta (binários + textos casados). Usados pelos dois apps (FF13 e FFX) para
// manter o mesmo contrato JSON na tela.

// PointedTextGtkInfo é a informação (somente leitura) do escopo de uma chave
// gtk1/GTK casada do artefato (ou derivada do metadata.key em artefato
// legado). Não é filtro: a tela exibe apenas como informação.
type PointedTextGtkInfo struct {
	Label    string   `json:"label"`
	Title    string   `json:"title,omitempty"`
	Version  string   `json:"version,omitempty"`
	Platform string   `json:"platform,omitempty"`
	Part     string   `json:"part,omitempty"`
	Variant  string   `json:"variant,omitempty"`
	Locales  []string `json:"locales,omitempty"`
	Src      string   `json:"src,omitempty"`
	Dst      string   `json:"dst,omitempty"`
}

// PointedTextImportBinary descreve um binário apontado (ou encontrado no
// scan) e, quando pareado, o texto escolhido para ele.
type PointedTextImportBinary struct {
	Path          string              `json:"path"`
	Name          string              `json:"name"`
	Size          int64               `json:"size,omitempty"`
	Format        string              `json:"format,omitempty"`
	Version       string              `json:"version,omitempty"`
	Platform      string              `json:"platform,omitempty"`
	Part          string              `json:"part,omitempty"`
	Variant       string              `json:"variant,omitempty"`
	Locale        string              `json:"locale,omitempty"`
	Unit          string              `json:"unit,omitempty"`
	Valid         bool                `json:"valid"`
	Error         string              `json:"error,omitempty"`
	TextPath      string              `json:"text_path,omitempty"`
	TextName      string              `json:"text_name,omitempty"`
	TextFormat    string              `json:"text_format,omitempty"`
	FormatVersion int                 `json:"format_version,omitempty"`
	MatchedRows   int                 `json:"matched_rows,omitempty"`
	Gtk           []PointedTextGtkInfo `json:"gtk,omitempty"`
}

// PointedTextImportText descreve um artefato de texto apontado/encontrado e
// quantas unidades/linhas casaram com os binários.
type PointedTextImportText struct {
	Path            string              `json:"path"`
	Name            string              `json:"name"`
	Size            int64               `json:"size,omitempty"`
	Format          string              `json:"format,omitempty"`
	FormatVersion   int                 `json:"format_version,omitempty"`
	Compatible      bool                `json:"compatible"`
	MatchedBinaries int                 `json:"matched_binaries,omitempty"`
	MatchedUnits    int                 `json:"matched_units,omitempty"`
	MatchedRows     int                 `json:"matched_rows,omitempty"`
	Error           string              `json:"error,omitempty"`
	Reason          string              `json:"reason,omitempty"`
	Gtk             []PointedTextGtkInfo `json:"gtk,omitempty"`
}

// PointedTextImportProbeRequest é o pedido da aba Arquivo: binário e texto
// (text vazio tenta o texto compatível ao lado do binário).
type PointedTextImportProbeRequest struct {
	Binary string `json:"binary"`
	Text   string `json:"text,omitempty"`
}

// PointedTextImportApplyPair é um par binário↔texto pronto para aplicar.
type PointedTextImportApplyPair struct {
	Binary string `json:"binary"`
	Text   string `json:"text"`
}

// PointedTextImportProbe é a resposta da aba Arquivo.
type PointedTextImportProbe struct {
	Binary             PointedTextImportBinary    `json:"binary"`
	Text               *PointedTextImportText     `json:"text,omitempty"`
	AutoText           string                     `json:"auto_text,omitempty"`
	NeedsText          bool                       `json:"needs_text"`
	Pair               *PointedTextImportApplyPair `json:"pair,omitempty"`
	CompatibleBinaries int                        `json:"compatible_binaries"`
	CompatibleTexts    int                        `json:"compatible_texts"`
	Gtk                []PointedTextGtkInfo       `json:"gtk,omitempty"`
	Warnings           []string                   `json:"warnings"`
	Errors             []string                   `json:"errors"`
}

// PointedTextImportScanRequest é o pedido da aba Pasta: a pasta de binários e,
// quando necessário (fallback), a pasta que contém os textos.
type PointedTextImportScanRequest struct {
	Directory     string `json:"directory"`
	TextDirectory string `json:"text_directory,omitempty"`
}

// PointedTextImportScan é o resumo da varredura da pasta.
type PointedTextImportScan struct {
	Directory          string                    `json:"directory"`
	TextDirectory      string                    `json:"text_directory,omitempty"`
	Binaries           []PointedTextImportBinary `json:"binaries"`
	BinariesTruncated  bool                      `json:"binaries_truncated,omitempty"`
	Texts              []PointedTextImportText   `json:"texts"`
	TextsTruncated     bool                      `json:"texts_truncated,omitempty"`
	CompatibleBinaries int                       `json:"compatible_binaries"`
	CompatibleTexts    int                       `json:"compatible_texts"`
	PairedBinaries     int                       `json:"paired_binaries"`
	NeedsTextFolder    bool                      `json:"needs_text_folder"`
	TextFoundLocally   bool                      `json:"text_found_locally"`
	Gtk                []PointedTextGtkInfo      `json:"gtk,omitempty"`
	Versions           []string                  `json:"versions,omitempty"`
	Platforms          []string                  `json:"platforms,omitempty"`
	Warnings           []string                  `json:"warnings"`
	Errors             []string                  `json:"errors"`
}

// PointedTextImportApplyRequest é o pedido de aplicação do import avulso: ou
// um par (binary+text) da aba Arquivo, ou as pastas da aba Pasta (o backend
// re-resolve os pares com a mesma regra do scan).
type PointedTextImportApplyRequest struct {
	Binary       string `json:"binary,omitempty"`
	Text         string `json:"text,omitempty"`
	BinaryFolder string `json:"binary_folder,omitempty"`
	TextFolder   string `json:"text_folder,omitempty"`
}
