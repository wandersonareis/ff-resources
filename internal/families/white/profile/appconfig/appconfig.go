// Package appconfig lê o arquivo de configuração LOCAL do app: onde estão
// instalados os jogos/ binários que o editor precisa.
//
// O arquivo NUNCA entra no git (é gitignored) e é criado com placeholders
// quando não existe. Os testes usam o MESMO arquivo — nada de caminho
// hardcoded no código.
package appconfig

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// EnvPath sobrescreve o caminho do arquivo de config (útil em CI).
const EnvPath = "FF_RESOURCES_CONFIG"

// FileName é o nome do arquivo procurado a partir da pasta do app/teste.
const FileName = "ff13.config.json"

// Config é o conteúdo do arquivo local.
type Config struct {
	// Roots: pasta de instalação de cada jogo. Chave "partN" (Steam/legado) ou
	// "partN|ps3"/"partN|x360" (plataformas de console).
	Roots map[string]string `json:"roots"`
	// Platform é a plataforma ativa: win32 (default), ps3 ou x360.
	Platform string `json:"platform,omitempty"`
	// Binaries: caminho de qualquer binário necessário (nome livre ->
	// caminho absoluto). Ex.: {"ffx": "D:\\Games\\FFX\\ffx.exe"}.
	Binaries map[string]string `json:"binaries"`
	// EnableMods: ligado = a tabela mostra a TRADUÇÃO (mods/); desligado =
	// mostra o original. nil = não configurado (default: ligado, mods-first).
	//
	// O ponteiro distingue "não configurado" de "desligado" — sem ele, o
	// default (ligado) e o valor explícito false seriam o mesmo campo.
	EnableMods *bool `json:"enableMods,omitempty"`
	// DefaultLanguage é o idioma fonte (source) padrão usado nos artefatos.
	// Padrão: "us". Este campo é opcional: quando ausente, o app usa "us".
	DefaultLanguage string `json:"defaultLanguage,omitempty"`
	// TargetLanguage é o idioma alvo padrão usado nos artefatos.
	// Padrão: "br". Este campo é opcional: quando ausente, o app usa "br".
	TargetLanguage string `json:"targetLanguage,omitempty"`
	// LayoutVersion registra a versão do layout de pastas já migrado.
	//
	// 0 = arquivo sem o campo (legado): o layout era `data/partN` e
	// `mods/partN`, sem subpasta de plataforma. A migração 0 -> 1 move as
	// duas árvores para `data/steam/` e `mods/steam/`. Depois disso o
	// caminho antigo NÃO é mais lido.
	//
	// 1 -> 2: os artefatos de exportação saem de mods/<plataforma>/edits/
	// para a pasta única mods/exports/, com a plataforma no nome do
	// arquivo de texto (…_<plataforma>.<ext>); imagens vão para
	// exports/images/ preservando o rel. Binários seguem por plataforma.
	LayoutVersion int `json:"layoutVersion,omitempty"`
}

// CurrentLayoutVersion é a versão atual do layout de pastas.
//
// 1 = plataformas uniformes em data/<plataforma> e mods/<plataforma>, com a
// dimensão disco em data/<plataforma>/diskN/partN onde há multi-disco.
// 2 = exports/ único (sem edits/ por plataforma), plataforma no nome.
const CurrentLayoutVersion = 2

// findUpMaxLevels limita a busca do arquivo de config subindo pastas: 8
// níveis bastam para sair de subpastas fundas do repo/app (ex.:
// apps/<app>/frontend/...) até a raiz, sem varrer até a raiz do disco.
const findUpMaxLevels = 8

// Placeholder devolve a config inicial (sem caminhos reais): serve para o
// arquivo ser criado na primeira execução.
func Placeholder() *Config {
	return &Config{
		Roots: map[string]string{
			"part1|steam": `C:\Games\FINAL FANTASY XIII`,
			"part2|steam": `C:\Games\FINAL FANTASY XIII-2`,
			"part3|steam": `C:\Games\LIGHTNING RETURNS FINAL FANTASY XIII`,
		},
		Binaries:        map[string]string{},
		DefaultLanguage: "us",
		TargetLanguage:  "br",
		// Já nasce no layout atual: não precisa migrar.
		LayoutVersion: CurrentLayoutVersion,
	}
}

// ResolvePath devolve o caminho do arquivo de config: env > pasta atual >
// pasta do executável. Devolve "" quando não encontra nenhum (aí o Load
// cria o arquivo na pasta atual).
func ResolvePath() string {
	if p := strings.TrimSpace(os.Getenv(EnvPath)); p != "" {
		return p
	}
	if p := findUp(FileName, "."); p != "" {
		return p
	}
	if base := platformBaseDir(); base != "" {
		candidate := filepath.Join(base, FileName)
		if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
			return candidate
		}
	}
	if exe, err := os.Executable(); err == nil {
		if p := findUp(FileName, filepath.Dir(exe)); p != "" {
			return p
		}
	}
	return ""
}

// findUp procura o arquivo subindo a partir de start (no máximo findUpMaxLevels níveis).
func findUp(name, start string) string {
	dir, err := filepath.Abs(start)
	if err != nil {
		return ""
	}
	for range findUpMaxLevels {
		candidate := filepath.Join(dir, name)
		if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}

// Load lê a config. Quando o arquivo não existe, cria com placeholders.
// Quando existe mas está inválido, devolve o erro (sem sobrescrever).
func Load() (*Config, string, error) {
	path := ResolvePath()
	if path == "" {
		if base := platformBaseDir(); base != "" {
			path = filepath.Join(base, FileName)
		} else {
			path = filepath.Join(".", FileName)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, path, err
		}
		cfg := Placeholder()
		if err := Save(path, cfg); err != nil {
			return nil, path, err
		}
		return cfg, path, nil
	}
	cfg := &Config{}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, path, fmt.Errorf("config invalida (%s): %w", path, err)
	}
	if cfg.Roots == nil {
		cfg.Roots = map[string]string{}
	}
	if cfg.Binaries == nil {
		cfg.Binaries = map[string]string{}
	}
	// Define defaults para campos opcionais.
	if cfg.DefaultLanguage == "" {
		cfg.DefaultLanguage = "us"
	}
	if cfg.TargetLanguage == "" {
		cfg.TargetLanguage = "br"
	}
	// Migração de layout: 0 -> 1 move data/partN e mods/partN para as
	// subpastas de plataforma; 1 -> 2 achata mods/<plat>/edits/ na pasta
	// única mods/exports/. Roda uma vez só (o campo é gravado logo
	// abaixo) e nunca falha o Load.
	if cfg.LayoutVersion < CurrentLayoutVersion {
		if cfg.LayoutVersion < 1 {
			MigrateLayout(execDir())
			MigrateRootKeys(cfg)
		}
		if cfg.LayoutVersion < 2 {
			MigrateExportsLayout(execDir())
		}
		cfg.LayoutVersion = CurrentLayoutVersion
		if err := Save(path, cfg); err != nil {
			return cfg, path, nil
		}
	}
	return cfg, path, nil
}

// execDir devolve a raiz do layout de dados: no Linux usa a pasta do usuário
// (o diretório do executável costuma ser read-only em AppImage/.deb).
func execDir() string {
	if base := platformDataBaseDir(); base != "" {
		return base
	}
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return filepath.Dir(exe)
}

// Save grava a config no caminho dado (cria a pasta se preciso).
func Save(path string, cfg *Config) error {
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

// Root devolve a raiz configurada de uma part ("" se não houver).
func (c *Config) Root(part string) string {
	if c == nil {
		return ""
	}
	return strings.TrimSpace(c.Roots[part])
}

// RootFor devolve a raiz da part na plataforma. A chave é sempre
// "<part>|<plataforma>" ("part1|steam", "part1|ps3", "part1|x360") — as três
// plataformas são uniformes. A chave antiga "part1" (layout sem plataforma)
// deixou de ser lida.
func (c *Config) RootFor(part, platform string) string {
	if c == nil {
		return ""
	}
	return strings.TrimSpace(c.Roots[rootKey(part, platform)])
}

// SetRootFor grava a raiz da part/plataforma (vazio remove).
func (c *Config) SetRootFor(part, platform, root string) {
	if c == nil {
		return
	}
	if c.Roots == nil {
		c.Roots = map[string]string{}
	}
	key := rootKey(part, platform)
	root = strings.TrimSpace(root)
	if root == "" {
		delete(c.Roots, key)
		return
	}
	c.Roots[key] = root
}

// rootKey normaliza a chave de raiz. Plataforma vazia/desconhecida cai em
// steam, que é o default.
func rootKey(part, platform string) string {
	platform = strings.ToLower(strings.TrimSpace(platform))
	switch platform {
	case "", "win32", "steam":
		platform = "steam"
	}
	return strings.TrimSpace(part) + "|" + platform
}

// PlatformName devolve a plataforma configurada ("win32" quando ausente).
func (c *Config) PlatformName() string {
	if c == nil {
		return "win32"
	}
	if v := strings.ToLower(strings.TrimSpace(c.Platform)); v != "" {
		return v
	}
	return "win32"
}

// Binary devolve o caminho configurado de um binário ("" se não houver).
func (c *Config) Binary(name string) string {
	if c == nil {
		return ""
	}
	return strings.TrimSpace(c.Binaries[name])
}

// Language devolve o idioma fonte configurado, com default "us".
func (c *Config) Language() string {
	if c == nil {
		return "us"
	}
	if v := strings.TrimSpace(c.DefaultLanguage); v != "" {
		return strings.ToLower(v)
	}
	return "us"
}

// Target devolve o idioma alvo configurado, com default "br".
func (c *Config) Target() string {
	if c == nil {
		return "br"
	}
	if v := strings.TrimSpace(c.TargetLanguage); v != "" {
		return strings.ToLower(v)
	}
	return "br"
}

// EnableModsEnabled devolve a preferência de mods: LIGADA por padrão
// (mods-first). nil (não configurado) = ligada.
func (c *Config) EnableModsEnabled() bool {
	if c == nil || c.EnableMods == nil {
		return true
	}
	return *c.EnableMods
}

// SetEnableMods grava a preferência de mods (o ponteiro é sempre gravado:
// nil = não configurado ≠ desligado).
func (c *Config) SetEnableMods(enabled bool) {
	if c == nil {
		return
	}
	v := enabled
	c.EnableMods = &v
}
