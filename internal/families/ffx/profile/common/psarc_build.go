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
	// Files é o nº de arquivos do mods que o repack usa (substituições do
	// archive + soltos copiados ao lado).
	Files int `json:"files"`
	// Ignored são os arquivos do mods sem contraparte (amostra) e o total:
	// não existem no PSARC nem soltos na árvore do jogo.
	Ignored      []string `json:"ignored"`
	IgnoredCount int      `json:"ignored_count"`
	// Loose são os arquivos que vivem FORA do PSARC (ex.: LocKit do PS3 no
	// USRDIR): serão copiados ao lado do(s) PSARC(s), com a caixa real.
	Loose      []string `json:"loose"`
	LooseCount int      `json:"loose_count"`
	LooseBytes int64    `json:"loose_bytes"`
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
	// Loose são os arquivos copiados FORA do archive (caminho relativo ao
	// USRDIR), e Redundant os que eram idênticos à fonte e por isso não
	// foram reempacotados.
	Loose        []string `json:"loose"`
	LooseCount   int      `json:"loose_count"`
	Redundant    int      `json:"redundant"`
	BytesWritten int64    `json:"bytes_written"`
}

// PsarcBuildCleanupPreview resume os arquivos do mods que não precisam
// existir: idênticos à fonte (redundantes) e caminhos que a plataforma não
// tem (fantasmas). É a varredura sob demanda da ação "Limpar mods".
type PsarcBuildCleanupPreview struct {
	Redundant      int   `json:"redundant"`
	RedundantBytes int64 `json:"redundant_bytes"`
	Phantom        int   `json:"phantom"`
	PhantomBytes   int64 `json:"phantom_bytes"`
	Normalized     int   `json:"normalized"`
	// NonUS são os binários de texto de OUTRAS localizações (raízes new_<loc>pc
	// com loc != us e lockit _<lang> != _us), legado do writer que gravava
	// todas as raízes. Só são removidos com a opção explícita (opt-in).
	NonUS      int   `json:"non_us"`
	NonUSBytes int64 `json:"non_us_bytes"`
	// Conflicts são caminhos com mais de uma variante de caixa e conteúdo
	// DIFERENTE: a limpeza não apaga nenhum (evita perder tradução).
	Conflicts int      `json:"conflicts"`
	Sample    []string `json:"sample"`
	Errors    []string `json:"errors"`
}

// PsarcBuildCleanupResult é o retrato da limpeza.
type PsarcBuildCleanupResult struct {
	Removed          int      `json:"removed"`
	RemovedBytes     int64    `json:"removed_bytes"`
	RemovedRedundant int      `json:"removed_redundant"`
	RemovedPhantom   int      `json:"removed_phantom"`
	RemovedNonUS     int      `json:"removed_non_us"`
	Normalized       int      `json:"normalized"`
	Errors           []string `json:"errors"`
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
