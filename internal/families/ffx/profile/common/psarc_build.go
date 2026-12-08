package common

// REPACK DO PSARC (PS3/PS4) — DTOs do preview e do resultado expostos ao
// frontend. O PSARC é somente leitura para o app; o repack gera um conjunto
// NOVO (as partes alteradas reescritas + as intocadas copiadas) a partir do
// overlay do mods, sem recomprimir o que não mudou.

// PsarcBuildPart é o retrato de uma parte no preview.
type PsarcBuildPart struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	Replaced int    `json:"replaced"`
	// Size é o tamanho atual da parte em disco.
	Size int64 `json:"size"`
	// OutputBytes é a estimativa da parte na saída.
	OutputBytes int64 `json:"output_bytes"`
	// Action é "build" (reescreve), "copy" (copia) ou "skip".
	Action string `json:"action"`
}

// PsarcBuildPreview resume o que o repack faria agora.
type PsarcBuildPreview struct {
	Platform string           `json:"platform"`
	Version  string           `json:"version"`
	OutDir   string           `json:"out_dir"`
	Active   bool             `json:"active"`
	Parts    []PsarcBuildPart `json:"parts"`
	// Files é o nº de arquivos do mods que casam com o conjunto.
	Files int `json:"files"`
	// Ignored são os arquivos do mods sem contraparte (amostra) e o total.
	Ignored      []string `json:"ignored"`
	IgnoredCount int      `json:"ignored_count"`
	// BytesComplete/BytesChanged são as estimativas: conjunto completo
	// (reescritas + cópias) e só as partes alteradas.
	BytesComplete int64 `json:"bytes_complete"`
	BytesChanged  int64 `json:"bytes_changed"`
	FreeBytes     int64 `json:"free_bytes"`
	// Warnings/Errors explicam o que impede o build (sem overlay, etc.).
	Warnings []string `json:"warnings"`
	Errors   []string `json:"errors"`
}

// PsarcBuildResult é o retrato do que foi gravado.
type PsarcBuildResult struct {
	OutDir       string   `json:"out_dir"`
	Parts        []string `json:"parts"`
	Copied       []string `json:"copied"`
	Skipped      []string `json:"skipped"`
	Replaced     int      `json:"replaced"`
	IgnoredCount int      `json:"ignored_count"`
	BytesWritten int64    `json:"bytes_written"`
}

// PsarcBuildPartFile é um arquivo do subtree do jogo em mods/ candidato a
// substituição (o preview não lê o conteúdo).
type PsarcBuildPartFile struct {
	Rel  string
	Path string
	Size int64
}

// PsarcBuildOptions são as opções do repack.
type PsarcBuildOptions struct {
	// OnlyChanged grava só as partes alteradas (não copia as intocadas).
	OnlyChanged bool
	// Verify confere a estrutura da saída.
	Verify bool
	// DeepVerify compara os blocos intocados com a fonte (lento).
	DeepVerify bool
}
