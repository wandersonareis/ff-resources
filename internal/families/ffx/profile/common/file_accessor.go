package common

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/shared/modslayout"
)

const (
	// Os nomes do layout ficam no pacote neutro `modslayout` (compartilhado
	// com o FF13 quando ele migrar); aqui são aliases para o resto do FFX.
	ModsFolderName     = modslayout.FolderName
	ModsTranslatedDir  = modslayout.TranslatedDir
	ModsImagesDir      = modslayout.ImagesDir
	ModsExportsDirName = modslayout.ExportsDir
	DirData            = modslayout.DataDir
	DirTranslated      = modslayout.TranslatedDir
)

// DefaultTranslatedDir deriva o diretório de tradução de uma raiz de mods:
// <mods>/translated. Usado quando não há valor no config.json.
func DefaultTranslatedDir(modsRoot string) string {
	return modslayout.DefaultTranslatedDir(modsRoot)
}

// DefaultExportsDir deriva a raiz dos artefatos de exportação de uma raiz de
// mods: <mods>/exports — pasta ÚNICA, sem subpasta de plataforma (a
// plataforma vai no nome do arquivo, via shared/artifact.ArtifactNameSpec).
func DefaultExportsDir(modsRoot string) string {
	return modslayout.DefaultExportsDir(modsRoot)
}

var (
	ResourcesRoot = GetExecDir()
	GameFilesRoot = ResourcesRoot
	// DisableMods desliga a preferência por arquivos em mods/. O estado
	// é controlado em runtime via SetModsEnabled (config EnableMods).
	DisableMods = false

	// modsRootConfigured é a raiz de mods da config (ModsLocation) e
	// modsRootForRoot registra para qual GameFilesRoot ela foi aplicada: se a
	// árvore do jogo mudar sem uma nova config (troca de pasta/plataforma),
	// o valor antigo deixa de valer e a raiz volta a derivar de GameFilesRoot
	// — sem isso, um ModsLocation de outra instalação continuaria em uso.
	//
	// O texto e os binários de cada plataforma vivem em
	// <mods>/<plataforma>/{ffx_ps2,ffx_data,ffx-2_data} — no NSW sob
	// <mods>/nsw/<TITLE_ID>/romfs/…; os artefatos de exportação ficam na
	// pasta única <mods>/exports, com a plataforma no NOME do arquivo:
	// Steam e PS3 têm os MESMOS caminhos internos com bytes diferentes,
	// então a cópia entre plataformas/distribuição é um diretório só e as
	// duas cópias não colidem pelo sufixo.
	modsRootConfigured string
	modsRootForRoot    string
	// modsExportsRootConfigured é a raiz dos artefatos de exportação
	// (config ExportsLocation): GLOBAL e única — a separação por
	// plataforma é do nome do arquivo, não do caminho.
	modsExportsRootConfigured string
)

// SetModsRoot configura a raiz de mods (config ModsLocation). Vazio volta a
// derivar de GameFilesRoot. Não move nada: a leitura do layout antigo
// continua valendo como fallback (Steam).
func SetModsRoot(path string) {
	modsRootConfigured = strings.TrimSpace(path)
	if modsRootConfigured != "" {
		modsRootConfigured = filepath.Clean(modsRootConfigured)
	}
	modsRootForRoot = GameFilesRoot
}

// SetModsExportsRoot configura a raiz dos artefatos de exportação (config
// ExportsLocation). O caminho é GLOBAL e único (igual nas três
// plataformas); a plataforma entra no nome do arquivo, não no caminho.
// Vazio volta ao default <mods>/exports.
func SetModsExportsRoot(root string) {
	root = strings.TrimSpace(root)
	if root != "" {
		root = filepath.Clean(root)
	}
	modsExportsRootConfigured = root
}

// ModsRoot devolve a raiz de mods configurada (quando aplicada à árvore
// atual) ou <GameFilesRoot>/mods.
func ModsRoot() string {
	if modsRootConfigured != "" && modsRootForRoot == GameFilesRoot {
		return modsRootConfigured
	}
	if GameFilesRoot == "" {
		return ""
	}
	return filepath.Join(GameFilesRoot, ModsFolderName)
}

// modsLayout monta o layout neutro do overlay (modslayout) com o estado
// atual do FFX: raiz do config, plataforma ativa e raiz de exportação
// global (ExportsLocation).
//
// No NSW o segmento de BINÁRIO é composto — "nsw/<TITLE_ID>/romfs": o
// overlay solto só é aplicado pelo jogo/emulador a partir de
// "<TITLE_ID>/romfs/<caminho interno>" (sem injetar no .vbf), então o
// prefixo é obrigatório no destino. A EXPORTAÇÃO não tem segmento nenhum:
// pasta única, plataforma no nome do arquivo (…_nsw.json).
func modsLayout() modslayout.Layout {
	platform := CurrentPlatform()
	binarySegment := platform.String()
	if platform == PlatformNSW {
		binarySegment = filepath.Join(binarySegment, filepath.FromSlash(NSWTitleSegment()))
	}
	return modslayout.NewWithBinarySegment(ModsRoot(), platform.String(), binarySegment, modsExportsRootConfigured)
}

// ModsDirFor devolve a raiz do overlay da PLATAFORMA ATIVA:
// <mods>/<plataforma> — no NSW, <mods>/nsw/<TITLE_ID>/romfs. É onde ficam
// os binários reconstruídos (ffx_ps2/…, ffx_data/…).
func ModsDirFor() string {
	return modsLayout().PlatformDir()
}

// ModsImagesRoot devolve a raiz dos artefatos de imagem extraídos
// (<mods>/images) — compartilhada: o .dds/.png é o mesmo nas plataformas.
func ModsImagesRoot() string {
	return modsLayout().ImagesDir()
}

// ModsExportsDir devolve a pasta ÚNICA dos artefatos de exportação de
// texto: a própria ExportsLocation. A plataforma ativa entra no NOME de
// cada arquivo (shared/artifact.ArtifactNameSpec), nunca na pasta.
func ModsExportsDir() string {
	return modsLayout().ExportsDir()
}

// ModsPathFor devolve o destino de gravação do overlay mods/ para um caminho
// relativo do jogo: SEMPRE <mods>/<plataforma>/<rel> — no NSW,
// <mods>/nsw/<TITLE_ID>/romfs/<rel> (a plataforma ativa é a única que
// escreve; o store da outra fica intocado).
func ModsPathFor(rel string) string {
	return modsLayout().PathFor(rel)
}

// SetModsEnabled liga/desliga a preferência mods-first da resolução de
// caminhos (FileAccessor + loaders de binário). O valor vem do config
// (EnableMods) e é aplicado no bootstrap da aplicação.
func SetModsEnabled(enabled bool) {
	DisableMods = !enabled
}

// FileSource escolhe a árvore usada na LEITURA de um caminho relativo ao
// GameFilesRoot. `data/` é imutável e é a fonte da verdade; `mods/` guarda
// o binário traduzido do último save e só pode ser usado para a coluna
// Traduzido (e para export/apply, que nunca escrevem em data/).
type FileSource int

const (
	// SourcePreferred mantém o fluxo mods-first: mods/ quando EnableMods,
	// senão a árvore original. É a leitura da TRADUÇÃO (estado do último
	// save) e de tudo que alimenta export/apply.
	SourcePreferred FileSource = iota

	// SourceData lê SEMPRE a árvore original (data/), ignorando mods/ e o
	// toggle EnableMods. É a fonte da verdade: coluna Original e presença
	// de arquivo/linha/idioma.
	SourceData

	// SourceMods lê SEMPRE a árvore mods/ (para testes e conferência de
	// presença do overlay).
	SourceMods

	// SourceVbf lê SEMPRE o overlay do .vbf em memória (coluna Original
	// vinda do container). Só tem conteúdo dentro de WithVbfSource.
	SourceVbf

	// SourceVbfPreferred é o mods-first de SourcePreferred com data/ trocado
	// pelo .vbf: mods/ quando existe, senão o container (estado atual da
	// tradução para uma entrada que só existe no .vbf).
	SourceVbfPreferred
)

// IsVbfSource informa se a fonte resolve pelo overlay do .vbf.
func (s FileSource) IsVbfSource() bool {
	return s == SourceVbf || s == SourceVbfPreferred
}

// String devolve o rótulo da fonte (logs/diagnóstico).
func (s FileSource) String() string {
	switch s {
	case SourceData:
		return "data"
	case SourceMods:
		return "mods"
	case SourceVbf:
		return "vbf"
	case SourceVbfPreferred:
		return "mods>vbf"
	default:
		return "preferred"
	}
}

func SetGameFilesRoot(path string) {
	if path == "" {
		fmt.Println("Invalid path provided for GameFilesRoot")
		return
	}
	GameFilesRoot = filepath.Clean(path)
	fmt.Printf("GameFilesRoot set to: %s\n", GameFilesRoot)
}

func getRealFile(path string) string {
	return filepath.Join(GameFilesRoot, path)
}

// getModdedFile resolve a LEITURA de um caminho relativo no overlay de
// tradução: SEMPRE o subtree da plataforma ativa (<mods>/<plataforma>/<rel>).
// O layout antigo (sem pasta de plataforma) não é lido: o mesmo caminho
// guardaria bytes de outra plataforma.
func getModdedFile(path string) string {
	rel := filepath.FromSlash(strings.TrimPrefix(strings.ReplaceAll(path, "\\", "/"), "/"))
	return filepath.Join(ModsDirFor(), rel)
}

// ResolveModsCIPath resolve um caminho relativo no overlay mods/ com a CAIXA
// REAL do disco, sempre no subtree da plataforma ativa. Sem fallback para o
// layout antigo.
func ResolveModsCIPath(rel string) (string, bool) {
	rel = filepath.FromSlash(strings.TrimPrefix(strings.ReplaceAll(rel, "\\", "/"), "/"))
	return resolvePathCIFrom(ModsDirFor(), rel)
}

// resolveCommonPath resolve rel em data/common (caixa exata primeiro, depois
// CI). Devolve false quando a pasta/arquivo não existe.
func resolveCommonPath(rel string) (string, bool) {
	root := DataCommonDir()
	if strings.TrimSpace(root) == "" {
		return "", false
	}
	rel = filepath.FromSlash(strings.TrimPrefix(strings.ReplaceAll(rel, "\\", "/"), "/"))
	if strings.TrimSpace(rel) == "" {
		return "", false
	}
	exact := filepath.Join(root, rel)
	if _, err := os.Stat(exact); err == nil {
		return exact, true
	}
	return resolvePathCIFrom(root, rel)
}

// WriteBytesToFileAnywhere writes a slice of integers as bytes to a file
// WITHOUT the tree guard: o acesso externo (menu/CLI avulso) lê e grava em
// QUALQUER lugar — inclusive dentro da árvore do jogo, ao lado do arquivo
// apontado pelo usuário (regra: o menu não respeita a estrutura do frontend).
// Cria os diretórios necessários antes de gravar.
func WriteBytesToFileAnywhere(path string, bytes []byte) error {
	CreateDirectories(path)
	err := os.WriteFile(path, bytes, 0644)
	recordWrite(path, len(bytes), err)
	return err
}

// WriteBytesToFile writes a slice of integers as bytes to a file
// Creates necessary directories before writing
//
// Todo escritor de binário/texto do app (frontend) passa por aqui, então é
// também o ponto único da trava de gravação: alvo .vbf ou fora de mods/ é
// recusado antes de criar diretório (ver CheckWritablePath). O caminho SEM
// a trava é WriteBytesToFileAnywhere — é o que o menu/CLI usa.
func WriteBytesToFile(path string, bytes []byte) error {
	if err := CheckWritablePath(path); err != nil {
		// Recusado antes de criar diretório: o destino é conhecido e a
		// operação precisa vê-lo no log (data/ somente leitura, .vbf).
		recordWrite(path, len(bytes), err)
		return err
	}
	return WriteBytesToFileAnywhere(path, bytes)
}

// CreateDirectories creates the necessary directories for a given file path
// If the path is a directory, it ensures the directory exists
// If the path is a file, it creates all necessary parent directories
func CreateDirectories(path string) {
	info, err := os.Stat(path)
	var dirPath string

	if err == nil && info.IsDir() {
		dirPath = path
	} else {
		dirPath = filepath.Dir(path)
	}

	if dirPath == "" || dirPath == "." {
		return
	}

	err = os.MkdirAll(dirPath, os.ModePerm)
	if err != nil {
		fmt.Println("Failed to create directories: ", err)
	}
}

type FileAccessor struct {
	RootPath     string
	ResolvedPath string
	Info         os.FileInfo
	Size         int64
	Exists       bool

	// source é a árvore/fonte resolvida (para leituras que precisam saber
	// de onde veio — ex.: pular o atalho de disco quando é .vbf).
	source FileSource
	// mem/vbf marcam conteúdo vindo do overlay do .vbf: a leitura não toca
	// o disco (ResolvedPath é um caminho-de-falsa-conta só para log).
	mem []byte
	vbf bool
	// psarc marca conteúdo lido do FFX_Data.psarc (PS3): ResolvedPath é
	// "psarc:<rel>" e a leitura vem de mem.
	psarc bool
}

// NewFileAccessor creates a new FileAccessor instance for the given path
// This function handles both existing and non-existing paths gracefully
//
// Parameters:
//   - path: File path to access (can be relative or absolute)
//
// Returns:
//   - *FileAccessor: FileAccessor instance with file information
//   - error: Error if path resolution fails (not if file doesn't exist)
func NewFileAccessor(path string) (FileAccessor, error) {
	return NewFileAccessorFrom(path, SourcePreferred)
}

// NewFileAccessorFrom cria um FileAccessor resolvido na árvore indicada
// (ver FileSource). Caminhos absolutos passam direto (a fonte não se aplica)
// — exceto as fontes de .vbf, que nunca trabalham com caminho absoluto.
func NewFileAccessorFrom(path string, src FileSource) (FileAccessor, error) {
	if src.IsVbfSource() {
		if filepath.IsAbs(path) {
			return FileAccessor{}, fmt.Errorf("fonte %s não aceita caminho absoluto: %s", src, path)
		}
		return newVbfAccessor(path, src)
	}

	resolvedPath, err := resolvePathFrom(path, src)
	if err != nil {
		return FileAccessor{}, err
	}

	fileInfo, exists := getFileInfo(resolvedPath)
	if !exists {
		if ci, ok := resolvePathCIForSource(path, src); ok {
			resolvedPath = ci
			fileInfo, exists = getFileInfo(ci)
		}
	}
	// Overlay do PSARC (PS3): arquivo ou diretório que só existe no archive.
	//
	// O STAT vem antes da leitura: `psarcReadEntry` descomprime a entrada
	// inteira, e quem só quer existência/tamanho (a árvore, os inventários de
	// data/ vs mods/) pagaria dezenas de milhares de descompressões por
	// listagem — no PS3 o `data/` local costuma estar vazio e TODA consulta
	// caía no archive. `psarcStat` é consulta de índice (mapa), então o
	// accessor nasce só com o stat e o payload é lido sob demanda em
	// ReadBytes.
	if !exists && !src.IsVbfSource() && src != SourceMods {
		if size, isDir, ok := psarcStat(path); ok {
			if isDir {
				return FileAccessor{
					RootPath:     path,
					ResolvedPath: resolvedPath,
					Info:         psarcFileInfo{name: filepath.Base(path), dir: true, mod: psarcModTime()},
					Exists:       true,
					psarc:        true,
					source:       src,
				}, nil
			}
			return FileAccessor{
				RootPath:     path,
				ResolvedPath: "psarc:" + filepath.ToSlash(path),
				Info:         psarcFileInfo{name: filepath.Base(path), size: int64(size), mod: psarcModTime()},
				// Size do índice é o tamanho DESCOMPRIMIDO (o mesmo que a
				// leitura devolvia antes) — leitores de tamanho não mudam.
				Size:   int64(size),
				Exists: true,
				psarc:  true,
				source: src,
			}, nil
		}
	}

	// Complemento comum: só depois de esgotada a fonte da plataforma (disco +
	// PSARC) e nunca para mods/. Mesmo com common ausente, segue o fluxo
	// normal (Exists=false).
	if !exists && !src.IsVbfSource() && src != SourceMods && !filepath.IsAbs(path) {
		if p, ok := resolveCommonPath(path); ok {
			resolvedPath = p
			foundInfo, found := getFileInfo(p)
			if found {
				fileInfo, exists = foundInfo, true
			}
		}
	}

	return FileAccessor{
		RootPath:     path,
		ResolvedPath: resolvedPath,
		Info:         fileInfo,
		Size:         getFileSize(fileInfo),
		Exists:       exists,
		source:       src,
	}, nil
}

// IsPsarc informa se o arquivo resolvido veio do FFX_Data.psarc.
func (f *FileAccessor) IsPsarc() bool { return f.psarc }

// resolvePathCIForSource tenta o caminho canônico com a CAIXA REAL do disco.
// É o que faz a árvore do PS3 funcionar com o layout canônico minúsculo do
// app (ffx_data/gamedata/ps3data/lockit → FFX_Data/GameData/PS3Data/LocKit).
// Só para fontes em disco; .vbf já foi tratado antes.
func resolvePathCIForSource(path string, src FileSource) (string, bool) {
	if filepath.IsAbs(path) {
		return "", false
	}
	rel := filepath.FromSlash(path)
	switch src {
	case SourceMods:
		return ResolveModsCIPath(rel)
	case SourceData:
		return ResolvePathCI(rel)
	default:
		// Preferred: mods primeiro (mesma ordem de resolveModdedPath,
		// incluindo o fallback do layout antigo).
		if p, ok := ResolveModsCIPath(rel); ok {
			return p, true
		}
		return ResolvePathCI(rel)
	}
}

// IsVbf informa se o arquivo resolvido veio do overlay do .vbf.
func (f *FileAccessor) IsVbf() bool { return f.vbf }

// Source devolve a árvore/fonte da qual o accessor foi resolvido.
func (f *FileAccessor) Source() FileSource { return f.source }

func (f *FileAccessor) ReadBytes() ([]byte, error) {
	if f.vbf || f.psarc {
		if f.mem == nil {
			// PSARC lê SOB DEMANDA: o accessor nasceu só com o stat (ver
			// NewFileAccessorFrom) e ninguém tinha pago a descompressão. A
			// primeira leitura materializa e memoiza; as seguintes são de
			// memória. `.vbf` continua exigindo o payload já resolvido.
			if f.psarc {
				data, ok := psarcReadEntry(f.RootPath)
				if !ok {
					return nil, ErrVbfMissing
				}
				f.mem = data
				return f.mem, nil
			}
			return nil, ErrVbfMissing
		}
		return f.mem, nil
	}
	data, err := os.ReadFile(f.ResolvedPath)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// NewRealFileAccessor cria um FileAccessor apontando SEMPRE para o arquivo
// original (<gamefiles>/<path>), ignorando mods — para enumeração de
// diretórios (descoberta de eventos) e casos onde o caminho deve ser o
// original mesmo com mods habilitado. A leitura por arquivo continua podendo
// preferir mods via NewFileAccessor.
func NewRealFileAccessor(path string) (FileAccessor, error) {
	return NewFileAccessorFrom(path, SourceData)
}

// resolvePathFrom resolve o caminho conforme a fonte pedida. Caminhos
// absolutos são inalterados (a árvore só se aplica a caminhos relativos).
func resolvePathFrom(path string, src FileSource) (string, error) {
	if filepath.IsAbs(path) {
		return filepath.Clean(path), nil
	}

	switch src {
	case SourceData:
		return getRealFile(path), nil
	case SourceMods:
		return getModdedFile(path), nil
	case SourceVbf, SourceVbfPreferred:
		// Caminho-de-falsa-conta do overlay: o conteúdo só sai pelo
		// FileAccessor.ReadBytes (os acessores VBF nem passam por aqui).
		return vbfPathFor(path), nil
	default:
		if DisableMods {
			return getRealFile(path), nil
		}
		return resolveModdedPath(path), nil
	}
}

func resolveModdedPath(path string) string {
	moddedPath := getModdedFile(path)
	if fileExists(moddedPath) {
		return moddedPath
	}
	return getRealFile(path)
}

func getFileInfo(path string) (os.FileInfo, bool) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, false
	}
	return info, true
}

func getFileSize(info os.FileInfo) int64 {
	if info == nil {
		return 0
	}
	return info.Size()
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func (f *FileAccessor) String() string {
	if f.Exists {
		return fmt.Sprintf("FileAccessor{RootPath: %s, ResolvedPath: %s, Size: %d bytes}", f.RootPath, f.ResolvedPath, f.Size)
	}
	return fmt.Sprintf("FileAccessor{RootPath: %s, ResolvedPath: %s, Exists: false}", f.RootPath, f.ResolvedPath)
}
