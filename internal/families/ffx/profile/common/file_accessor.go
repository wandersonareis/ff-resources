package common

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	ModsFolder        = "mods/"
	ModsTranslatedDir = "translated"
	// ModsImagesDir guarda os artefatos de imagem extraídos (.dds/.png) com
	// o caminho interno do .vbf — irmão de mods/edits, que é SÓ de texto.
	ModsImagesDir = "images"
	DirData       = "data"
	DirTranslated = "translated"
)

// DefaultTranslatedDir deriva o diretório de tradução de um gamefiles:
// <gamefiles>/mods/translated. Usado quando não há valor no config.json.
func DefaultTranslatedDir(gameFilesDir string) string {
	return filepath.Join(gameFilesDir, ModsFolder, ModsTranslatedDir)
}

var (
	ResourcesRoot = GetExecDir()
	GameFilesRoot = ResourcesRoot
	// DisableMods desliga a preferência por arquivos em mods/. O estado
	// é controlado em runtime via SetModsEnabled (config EnableMods).
	DisableMods = false

	// sharedTextModsRoot é um segundo root de mods usado SOMENTE para texto
	// (ffx_ps2/…). O texto é idêntico em Steam e PS3, então o tradutor pode
	// manter um único store e ler a mesma tradução nas duas plataformas. As
	// imagens (ffx_data/…dds.phyre) continuam no root da plataforma: o mesmo
	// caminho guarda DX11 no Steam e GCM no PS3.
	//
	// Precedência de leitura: <GameFilesRoot>/mods/<rel> vence; o root
	// compartilhado é o fallback. Vazio = sem compartilhamento.
	sharedTextModsRoot string

	// steamOriginalRoot é a árvore ORIGINAL do Steam (<steam>/ffx_ps2/…),
	// usada como ponte para alinhar a tradução `us` ao original da plataforma
	// ativa pelo HASH do texto-fonte (SourceSteam). Vazio = sem ponte.
	steamOriginalRoot string
)

// SetSharedTextModsRoot configura o root de mods compartilhado de TEXTO
// (vazio desliga). Chamado no applyConfig; não afeta imagens.
func SetSharedTextModsRoot(path string) {
	sharedTextModsRoot = filepath.Clean(strings.TrimSpace(path))
	if path == "" || sharedTextModsRoot == "." {
		sharedTextModsRoot = ""
	}
}

// SharedTextModsRoot devolve o root compartilhado de texto ("" = nenhum).
func SharedTextModsRoot() string { return sharedTextModsRoot }

// SetSteamOriginalRoot configura a árvore original do Steam usada pela ponte
// de alinhamento por hash do `us` (vazio desliga).
func SetSteamOriginalRoot(path string) {
	steamOriginalRoot = filepath.Clean(strings.TrimSpace(path))
	if path == "" || steamOriginalRoot == "." {
		steamOriginalRoot = ""
	}
}

// SteamOriginalRoot devolve a árvore original do Steam ("" = sem ponte).
func SteamOriginalRoot() string { return steamOriginalRoot }

// IsTextRelPath informa se o caminho relativo pertence à árvore de texto
// (ffx_ps2/…), a única compartilhável entre plataformas.
func IsTextRelPath(path string) bool {
	p := strings.TrimPrefix(strings.ReplaceAll(path, "\\", "/"), "/")
	return strings.HasPrefix(strings.ToLower(p), "ffx_ps2/")
}

// ModsPathFor devolve o destino de gravação no overlay mods/ para um caminho
// relativo do jogo. A gravação é SEMPRE no mods/ da plataforma ativa: o root
// compartilhado de texto é SOMENTE LEITURA (a tradução pode ter sido feita com
// outra tabela de charset/estrutura, e sobrescrevê-la corromperia o store).
func ModsPathFor(rel string) string {
	rel = filepath.FromSlash(strings.TrimPrefix(strings.ReplaceAll(rel, "\\", "/"), "/"))
	return filepath.Join(GameFilesRoot, ModsFolder, rel)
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

	// SourceSteam lê a árvore ORIGINAL do Steam (a fonte usada pelo tradutor),
	// fora do GameFilesRoot da plataforma ativa. É a ponte para casar a
	// tradução `us` (feita sobre o binário do Steam) com o original do PS3
	// pelo HASH do texto us — em vez de casar por índice.
	SourceSteam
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
	case SourceSteam:
		return "steam"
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

// getSteamFile resolve na árvore ORIGINAL do Steam (SourceSteam). "" quando
// não há ponte configurada — o chamador decide degradar.
func getSteamFile(path string) string {
	if steamOriginalRoot == "" {
		return ""
	}
	return filepath.Join(steamOriginalRoot, path)
}

func getModdedFile(path string) string {
	local := filepath.Join(GameFilesRoot, ModsFolder, path)
	if sharedTextModsRoot == "" || !IsTextRelPath(path) || fileExists(local) {
		return local
	}
	// Texto sem cópia local: usa o store compartilhado (tradução de outra
	// plataforma) em vez de esconder a tradução existente.
	if shared := filepath.Join(sharedTextModsRoot, path); fileExists(shared) {
		return shared
	}
	return local
}

// ResolveModsCIPath resolve um caminho relativo no overlay mods/ com a CAIXA
// REAL do disco, incluindo o fallback de texto no root compartilhado. É o
// equivalente CI de getModdedFile.
func ResolveModsCIPath(rel string) (string, bool) {
	if p, ok := ResolvePathCI(filepath.Join(ModsFolder, rel)); ok {
		return p, true
	}
	if sharedTextModsRoot != "" && IsTextRelPath(rel) {
		if p, ok := resolvePathCIFrom(sharedTextModsRoot, rel); ok {
			return p, true
		}
	}
	return "", false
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
	if !exists && !src.IsVbfSource() && src != SourceMods && src != SourceSteam {
		if data, ok := psarcReadEntry(path); ok {
			return FileAccessor{
				RootPath:     path,
				ResolvedPath: "psarc:" + filepath.ToSlash(path),
				Info:         psarcFileInfo{name: filepath.Base(path), size: int64(len(data)), mod: psarcModTime()},
				Size:         int64(len(data)),
				Exists:       true,
				mem:          data,
				psarc:        true,
				source:       src,
			}, nil
		}
		if _, isDir, ok := psarcStat(path); ok && isDir {
			return FileAccessor{
				RootPath:     path,
				ResolvedPath: resolvedPath,
				Info:         psarcFileInfo{name: filepath.Base(path), dir: true, mod: psarcModTime()},
				Exists:       true,
				psarc:        true,
				source:       src,
			}, nil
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
	case SourceSteam:
		if steamOriginalRoot == "" {
			return "", false
		}
		return resolvePathCIFrom(steamOriginalRoot, rel)
	default:
		// Preferred: mods primeiro (mesma ordem de resolveModdedPath),
		// incluindo o root compartilhado de texto.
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

// getRealPath resolve o caminho absoluto na árvore original, sem mods.
func getRealPath(path string) (string, error) {
	if filepath.IsAbs(path) {
		return filepath.Clean(path), nil
	}
	return getRealFile(path), nil
}

func resolvePath(path string) (string, error) {
	return resolvePathFrom(path, SourcePreferred)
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
	case SourceSteam:
		// Ponte de alinhamento: lê a árvore ORIGINAL do Steam, nunca o
		// GameFilesRoot da plataforma ativa.
		if steamOriginalRoot == "" {
			return "", fmt.Errorf("source steam sem root configurado")
		}
		return getSteamFile(path), nil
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
