package dto

// Contrato do IMPORT MULTI-ESCOPO (appmenu /w/#multi-import): a contraparte do
// export multi-escopo. O artefato em <mods>/translated/text reúne
// versões × plataformas (e, no FF13, parts × variantes de áudio) com chaves
// gtk1; o import detecta o que existe e aplica as plataformas/versões
// selecionadas numa passada, gravando o overlay de cada plataforma em
// mods/<plataforma>/... .
//
// O import multi é INDEPENDENTE da aba/plataforma/versão ativa do app (ao
// contrário do import normal, que continua filtrando só a plataforma e a
// versão ativas).

// MultiImportFormat é um formato de texto detectado na pasta multi.
// Newest é o mtime mais recente (Unix) entre os arquivos do formato — é o
// mesmo campo do BulkTextFormat que o seletor de formatos exibe e usa para
// carregar o formato mais recente quando há mais de um.
type MultiImportFormat struct {
	Format string `json:"format"` // json | strings | csv | xlsx | po
	Files  int    `json:"files"`
	Newest int64  `json:"newest_unix,omitempty"`
}

// MultiImportAvailability conta o que UM par (plataforma, versão) tem nos
// artefatos da pasta multi. version é a parte no FF13 (part1..part3) e a
// versão do jogo no FFX (ffx/eternalcalm/ffx2/lastmiss). É o que alimenta os
// chips (ativados quando presentes) da janela.
type MultiImportAvailability struct {
	Platform string `json:"platform"`
	Version  string `json:"version"`
	Rows     int    `json:"rows,omitempty"`
	Units    int    `json:"units,omitempty"`
}

// MultiImportSelection é a escolha da janela: formato + plataformas/versões
// selecionadas. Plataformas/versões vazios no preview = todas as detectadas.
type MultiImportSelection struct {
	Format    string   `json:"format,omitempty"`
	Platforms []string `json:"platforms"`
	Versions  []string `json:"versions"`
}

// MultiImportScope é o desfecho de UM par (plataforma, versão) no preview ou
// no apply. Rows/Units vêm do artefato; Applied/Changed/Conflicts/Skipped vêm
// da regra v4 daquela plataforma (só a plataforma + common aplicável entram).
type MultiImportScope struct {
	Platform  string `json:"platform"`
	Version   string `json:"version"`
	Rows      int    `json:"rows,omitempty"`
	Units     int    `json:"units,omitempty"`
	Applied   int    `json:"applied,omitempty"`
	Changed   int    `json:"changed,omitempty"`
	Conflicts int    `json:"conflicts,omitempty"`
	Skipped   int    `json:"skipped,omitempty"`
	Error     string `json:"error,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

// MultiImportPreview é o resumo (sem aplicar) que alimenta a janela: os
// formatos disponíveis, as plataformas/versões detectadas nos artefatos, a
// contagem por par e, para a seleção atual, os escopos/erros.
type MultiImportPreview struct {
	Root             string              `json:"root"`
	Format           string              `json:"format"`
	AvailableFormats []MultiImportFormat `json:"available_formats"`
	// Platforms/Versions são as DETECTADAS nos artefatos (chips ativados
	// por padrão). PlatformOptions/VersionOptions são todas as opções do app
	// (chips das ausentes ficam desativados).
	Platforms       []string                  `json:"platforms"`
	Versions        []string                  `json:"versions"`
	PlatformOptions []string                  `json:"platform_options"`
	VersionOptions  []string                  `json:"version_options"`
	Availability    []MultiImportAvailability `json:"availability"`
	Scopes          []MultiImportScope        `json:"scopes"`
	Warnings        []string                  `json:"warnings"`
	Errors          []string                  `json:"errors"`
}

// MultiImportResult é o resumo do apply.
type MultiImportResult struct {
	Root      string             `json:"root"`
	Format    string             `json:"format"`
	Platforms []string           `json:"platforms"`
	Versions  []string           `json:"versions"`
	Scopes    []MultiImportScope `json:"scopes"`
	Applied   int                `json:"applied"`
	Changed   int                `json:"changed"`
	Warnings  []string           `json:"warnings"`
	Errors    []string           `json:"errors"`
}
