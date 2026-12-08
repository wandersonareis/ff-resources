package interactions

import (
	"bytes"
	"encoding/json"
	"ffresources/internal/families/ffx/profile/common"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type IGetAppConfig interface {
	GetGameVersion() common.GameVersion
	GetLocations() map[string]string
	GetLocation(name string) string
	GetEnableMods() bool
	GetTheme() string
	GetPlatform() common.Platform
	GetPlatformLocation(platform common.Platform) string
}

type ISetAppConfig interface {
	SetGameVersion(version common.GameVersion)
	SetLocation(name, path string)
	SetEnableMods(enabled bool)
	SetTheme(theme string)
	SetPlatform(platform common.Platform)
	SetPlatformLocation(platform common.Platform, path string)
}

type IAppConfig interface {
	IGetAppConfig
	ISetAppConfig
	FromJson() error
	ToJson() error
	// GameExeLocation é o executável do jogo escolhido pelo usuário
	// (caminho de ARQUIVO, não diretório): é a partir dele que se
	// localizam os .vbf que abrem a árvore original completa.
	GetGameExeLocation() string
	SetGameExeLocation(path string)
}

type AppConfig struct {
	filePath    string
	locations   map[string]string
	gameVersion common.GameVersion
	enableMods  bool
	gameExeLoc  string
	// platform é o eixo PS3/Steam (ver common.Platform). Vazio = detectar
	// pela árvore de dados na primeira leitura.
	platform common.Platform
	// theme é "dark"|"light": espelho do next-themes no backend, para a
	// janela de atualização (HTML estático, sem localStorage) seguir o
	// tema do app. Ver docs/updater.md §5.
	theme string
	// layoutVersion marca a versão do layout de pastas do mods. Config antiga
	// (sem a chave = 0) reseta ModsLocation/TranslateLocation/ExportsLocation
	// para os defaults uma única vez; o caminho do jogo é preservado.
	layoutVersion int
}

// currentLayoutVersion é a versão ATUAL do layout de pastas do mods:
// <app>/data/mods com translated/ e exports/ dentro, e a subpasta de
// plataforma separando binários e exportações. Incrementar dispara o reset
// dos três caminhos derivados na próxima carga.
const currentLayoutVersion = 1

type appConfigJSON struct {
	Locations       map[string]string  `json:"Locations"`
	GameVersion     common.GameVersion `json:"GameVersion"`
	EnableMods      *bool              `json:"EnableMods,omitempty"`
	GameExeLocation string             `json:"GameExeLocation,omitempty"`
	Theme           string             `json:"Theme,omitempty"`
	Platform        string             `json:"Platform,omitempty"`
	LayoutVersion   int                `json:"LayoutVersion,omitempty"`
}

func NewAppConfig() *AppConfig {
	filePath := filepath.Join(common.GetExecDir(), "config", "config.json")

	c := &AppConfig{
		filePath:      filePath,
		locations:     defaultLocations(),
		gameVersion:   common.GameVersionFFX,
		enableMods:    true,   // mods-first é o comportamento padrão
		theme:         "dark", // mesmo default do Providers (next-themes)
		layoutVersion: currentLayoutVersion,
	}

	if err := c.FromJson(); err != nil {
		common.LogVerbose("Using default config (%v)", err)
	}

	common.SetModsEnabled(c.enableMods)

	if err := c.validateConfig(); err != nil {
		common.LogVerbose("Could not persist default config (%v)", err)
	}

	return c
}

// defaultLocations monta os diretórios padrão a partir do diretório do
// executável e dos nomes em common. GameFiles = <exec>/data; Mods =
// <exec>/data/mods; Translate = <mods>/translated; Exports = <mods>/exports.
// Os três últimos são GLOBAIS (iguais nas três plataformas) — a separação por
// plataforma é interna (<mods>/<plataforma> e <exports>/<plataforma>).
func defaultLocations() map[string]string {
	execDir := common.GetExecDir()
	gameDir := filepath.Join(execDir, common.DirData)
	modsDir := filepath.Join(gameDir, common.ModsFolderName)
	return map[string]string{
		"GameFilesLocation": gameDir,
		// Um caminho por plataforma: o input da pasta do jogo muda com a
		// plataforma e cada uma guarda o seu último caminho. O Steam herda o
		// default histórico (<exec>/data); PS3/PS4 começam vazios — o usuário
		// aponta a árvore extraída do PSARC / a instalação.
		"SteamGameFilesLocation": gameDir,
		"PS3GameFilesLocation":   "",
		"PS4GameFilesLocation":   "",
		// ModsLocation é a raiz dos artefatos/binários de tradução, SEPARADA
		// da árvore do jogo (que pode ser somente leitura) e ao lado do app.
		// Steam e PS3 convivem nela: <mods>/<plataforma>/… + translated/ e
		// images/ compartilhados + exports/<plataforma>.
		"ModsLocation":      modsDir,
		"TranslateLocation": common.DefaultTranslatedDir(modsDir),
		"ExportsLocation":   common.DefaultExportsDir(modsDir),
	}
}

// defaultModsDir é a raiz de mods padrão (<exec>/data/mods), usada quando a
// chave está ausente/vazia e na migração de layout.
func defaultModsDir() string {
	return filepath.Join(common.GetExecDir(), common.DirData, common.ModsFolderName)
}

// ensureModsDerived preenche ModsLocation quando a chave está ausente/vazia.
// Valores customizados do usuário nunca são sobrescritos.
func ensureModsDerived(locations map[string]string) {
	if strings.TrimSpace(locations["ModsLocation"]) != "" {
		return
	}
	locations["ModsLocation"] = defaultModsDir()
}

// ensureTranslateDerived preenche TranslateLocation derivando do ModsLocation
// atual quando a chave está ausente/vazia. Valores customizados do usuário
// nunca são sobrescritos.
func ensureTranslateDerived(locations map[string]string) {
	if strings.TrimSpace(locations["TranslateLocation"]) != "" {
		return
	}
	ensureModsDerived(locations)
	locations["TranslateLocation"] = common.DefaultTranslatedDir(
		strings.TrimSpace(locations["ModsLocation"]))
}

// ensureExportsDerived preenche ExportsLocation derivando do ModsLocation
// atual quando a chave está ausente/vazia. O caminho é GLOBAL: a subpasta de
// plataforma é acrescentada em runtime (<exports>/<plataforma>).
func ensureExportsDerived(locations map[string]string) {
	if strings.TrimSpace(locations["ExportsLocation"]) != "" {
		return
	}
	ensureModsDerived(locations)
	locations["ExportsLocation"] = common.DefaultExportsDir(
		strings.TrimSpace(locations["ModsLocation"]))
}

func (c *AppConfig) validateConfig() error {
	changed := false

	if c.locations == nil {
		c.locations = defaultLocations()
		changed = true
	} else {
		// Preenche chaves ausentes sem sobrescrever as definidas pelo usuário.
		for key, defPath := range defaultLocations() {
			if key == "TranslateLocation" || key == "ModsLocation" || key == "ExportsLocation" {
				continue
			}
			current, exists := c.locations[key]
			if !exists {
				c.locations[key] = defPath
				changed = true
				continue
			}
			// Default só preenche vazio quando existe: PS3/PS4 vazios são um
			// estado válido ("o usuário ainda não apontou a pasta").
			if defPath != "" && strings.TrimSpace(current) == "" {
				c.locations[key] = defPath
				changed = true
			}
		}
	}

	// Migração de layout: config anterior ao formato atual reseta os três
	// caminhos derivados para os DEFAULTS (<app>/data/mods, translated e
	// exports). Só o caminho do jogo é preservado. O marcador evita repetir
	// o reset a cada carga.
	if c.layoutVersion < currentLayoutVersion {
		defaults := defaultLocations()
		c.locations["ModsLocation"] = defaults["ModsLocation"]
		c.locations["TranslateLocation"] = defaults["TranslateLocation"]
		c.locations["ExportsLocation"] = defaults["ExportsLocation"]
		c.layoutVersion = currentLayoutVersion
		changed = true
	} else {
		// Chaves ausentes/vazias derivam dos defaults atuais.
		beforeMods := strings.TrimSpace(c.locations["ModsLocation"])
		ensureModsDerived(c.locations)
		if strings.TrimSpace(c.locations["ModsLocation"]) != beforeMods {
			changed = true
		}
		beforeTranslate := strings.TrimSpace(c.locations["TranslateLocation"])
		ensureTranslateDerived(c.locations)
		if strings.TrimSpace(c.locations["TranslateLocation"]) != beforeTranslate {
			changed = true
		}
		beforeExports := strings.TrimSpace(c.locations["ExportsLocation"])
		ensureExportsDerived(c.locations)
		if strings.TrimSpace(c.locations["ExportsLocation"]) != beforeExports {
			changed = true
		}
	}

	// Garante que os diretórios padrão existam.
	for _, dir := range c.locations {
		if strings.TrimSpace(dir) == "" {
			continue
		}
		if err := os.MkdirAll(dir, 0755); err != nil {
			common.LogVerbose("Could not create directory %s (%v)", dir, err)
		}
	}

	// Plataforma ausente → detectar da árvore de dados (marcadores PS3 ou
	// o header da primeira textura); fica persistida no próximo ToJson.
	if c.platform == "" {
		c.platform = common.DetectPlatform(c.locations["GameFilesLocation"])
		changed = true
	}
	// O caminho ATIVO (legado GameFilesLocation) acompanha a plataforma.
	if p := c.GetPlatformLocation(c.GetPlatform()); p != "" && c.locations["GameFilesLocation"] != p {
		c.locations["GameFilesLocation"] = p
		changed = true
	}

	if changed {
		return c.ToJson()
	}

	return nil
}

func (c *AppConfig) MarshalJSON() ([]byte, error) {
	return json.Marshal(appConfigJSON{
		Locations:       c.locations,
		GameVersion:     c.gameVersion,
		EnableMods:      &c.enableMods,
		GameExeLocation: c.gameExeLoc,
		Theme:           c.theme,
		Platform:        c.GetPlatform().String(),
		LayoutVersion:   c.layoutVersion,
	})
}

func (c *AppConfig) UnmarshalJSON(data []byte) error {
	var aux appConfigJSON
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	// Mescla sobre os defaults: chaves ausentes/vazias no arquivo
	// mantêm os diretórios padrão em vez de zerarem a config.
	// Translate/Exports vazios derivam do ModsLocation.
	merged := defaultLocations()
	// Remove os pré-derivados do default para serem recalculados a partir do
	// ModsLocation/TranslateLocation/ExportsLocation efetivos (arquivo ou
	// default).
	delete(merged, "TranslateLocation")
	delete(merged, "ModsLocation")
	delete(merged, "ExportsLocation")
	for key, path := range aux.Locations {
		if key == "TranslateLocation" || key == "ModsLocation" || key == "ExportsLocation" {
			continue
		}
		// Só entra o que o schema atual conhece (merged nasce com os
		// defaults): chaves de fluxos descontinuados — ExtractLocation,
		// ImportLocation — são descartadas aqui e somem do arquivo no
		// próximo ToJson() (roda a cada saída).
		if _, known := merged[key]; !known {
			continue
		}
		if strings.TrimSpace(path) != "" {
			merged[key] = path
		}
	}
	// Config antigo sem ModsLocation: usa o default ao lado do app; um valor
	// persistido continua valendo (a migração de layout só roda no
	// validateConfig, com o marcador LayoutVersion).
	if p := strings.TrimSpace(aux.Locations["ModsLocation"]); p != "" {
		merged["ModsLocation"] = p
	} else {
		ensureModsDerived(merged)
	}
	if p := strings.TrimSpace(aux.Locations["TranslateLocation"]); p != "" {
		merged["TranslateLocation"] = p
	} else {
		ensureTranslateDerived(merged)
	}
	if p := strings.TrimSpace(aux.Locations["ExportsLocation"]); p != "" {
		merged["ExportsLocation"] = p
	} else {
		ensureExportsDerived(merged)
	}
	c.locations = merged
	c.layoutVersion = aux.LayoutVersion
	c.gameVersion = aux.GameVersion
	// Caminho do executável: vazio mantém "sem VBF configurado" (a árvore
	// vbf simplesmente não aparece na sidebar).
	// Valor que não seja FFX.exe/FFX-2.exe vem de versões antigas do
	// config e é descartado ("" mantém "sem VBF configurado").
	if exe, ok := NormalizeGameExe(aux.GameExeLocation); ok {
		c.gameExeLoc = exe
	}
	// EnableMods ausente no arquivo → mantém o default (true).
	if aux.EnableMods != nil {
		c.enableMods = *aux.EnableMods
	}
	// Theme ausente/inválido (não dark/light) → mantém o default ("dark").
	switch theme := strings.TrimSpace(aux.Theme); theme {
	case "dark", "light":
		c.theme = theme
	}
	// Platform ausente → detectar da árvore já mesclada (mantém a escolha
	// explícita do usuário quando presente).
	if p := strings.TrimSpace(aux.Platform); p != "" {
		c.platform = common.ParsePlatform(p)
	} else {
		c.platform = common.DetectPlatform(c.locations["GameFilesLocation"])
	}
	// Migração de config antigo: o GameFilesLocation legado vira o caminho da
	// plataforma ativa quando ela ainda não tem um.
	if c.platformLocation(c.platform) == "" {
		if legacy := strings.TrimSpace(c.locations["GameFilesLocation"]); legacy != "" {
			c.locations[common.PlatformLocationKey(c.platform)] = legacy
		}
	}
	return nil
}

func (c *AppConfig) ToJson() error {
	if c == nil {
		return fmt.Errorf("invalid configuration")
	}

	if err := os.MkdirAll(filepath.Dir(c.filePath), 0755); err != nil {
		return err
	}

	file, err := os.Create(c.filePath)
	if err != nil {
		return err
	}
	defer func(file *os.File) {
		if err := file.Close(); err != nil {
			common.LogVerbose("Error closing config file: %v", err)
		}
	}(file)

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	err = encoder.Encode(c)
	if err != nil {
		return err
	}

	return nil
}

func (c *AppConfig) FromJson() error {
	file, err := os.ReadFile(c.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return c.validateConfig()
		}
		return err
	}
	defer func() { file = file[:0] }()

	if len(bytes.TrimSpace(file)) == 0 {
		return c.validateConfig()
	}

	if err := json.Unmarshal(file, c); err != nil {
		return err
	}

	return c.validateConfig()
}

func (c *AppConfig) GetGameVersion() common.GameVersion {
	return c.gameVersion
}

func (c *AppConfig) SetGameVersion(version common.GameVersion) {
	c.gameVersion = version
	common.SetCurrentGameVersion(c.gameVersion)

	_ = c.ToJson()
}

func (c *AppConfig) GetLocations() map[string]string {
	return c.locations
}

func (c *AppConfig) GetLocation(name string) string {
	if name == "GameFilesLocation" {
		if p := c.platformLocation(c.GetPlatform()); p != "" {
			return p
		}
	}
	return c.locations[name]
}

func (c *AppConfig) SetLocation(name, path string) {
	if c.locations == nil {
		c.locations = make(map[string]string)
	}
	c.locations[name] = path
	// GameFilesLocation é o caminho ATIVO: gravar nele também grava na
	// plataforma corrente (o input da UI é sempre o da plataforma ativa).
	if name == "GameFilesLocation" {
		c.locations[common.PlatformLocationKey(c.GetPlatform())] = path
	}
	_ = c.ToJson()
}

// GetPlatformLocation devolve o último caminho apontado pelo usuário para a
// plataforma ("" = ainda não apontado; o app não herda o caminho da outra).
func (c *AppConfig) GetPlatformLocation(platform common.Platform) string {
	return c.platformLocation(platform)
}

func (c *AppConfig) platformLocation(platform common.Platform) string {
	if c.locations == nil {
		return ""
	}
	if v := strings.TrimSpace(c.locations[common.PlatformLocationKey(platform)]); v != "" {
		return v
	}
	// Compatibilidade: Steam herda o GameFilesLocation legado/default.
	if platform == common.PlatformSteam {
		return strings.TrimSpace(c.locations["GameFilesLocation"])
	}
	return ""
}

// SetPlatformLocation persiste o caminho da plataforma; quando ela é a ativa,
// sincroniza o GameFilesLocation legado.
func (c *AppConfig) SetPlatformLocation(platform common.Platform, path string) {
	if c.locations == nil {
		c.locations = make(map[string]string)
	}
	c.locations[common.PlatformLocationKey(platform)] = path
	if c.GetPlatform() == platform {
		c.locations["GameFilesLocation"] = path
	}
	_ = c.ToJson()
}

// GetEnableMods devolve a preferência mods-first (config EnableMods).
func (c *AppConfig) GetEnableMods() bool {
	return c.enableMods
}

// SetEnableMods persiste o toggle e aplica na resolução de caminhos.
func (c *AppConfig) SetEnableMods(enabled bool) {
	c.enableMods = enabled
	common.SetModsEnabled(enabled)
	_ = c.ToJson()
}

// GetTheme devolve o tema do app ("dark"|"light") — espelho do
// next-themes para o backend (janela de atualização e qualquer janela
// filha de HTML embutido, que não têm acesso ao localStorage).
func (c *AppConfig) GetTheme() string {
	return c.theme
}

// GetPlatform devolve a plataforma ativa. Config antigo sem o campo detecta
// da árvore de dados na primeira leitura.
func (c *AppConfig) GetPlatform() common.Platform {
	if c.platform == "" {
		c.platform = common.DetectPlatform(c.locations["GameFilesLocation"])
	}
	return c.platform
}

// SetPlatform persiste a escolha explícita (PS3/Steam).
func (c *AppConfig) SetPlatform(platform common.Platform) {
	c.platform = platform
	common.SetCurrentPlatform(platform)
	_ = c.ToJson()
}

// SetTheme persiste o tema escolhido no frontend. Valor fora de
// dark/light é ignorado (mantém o atual) — a janela de update só
// conhece esses dois seletores.
func (c *AppConfig) SetTheme(theme string) {
	theme = strings.TrimSpace(theme)
	if theme != "dark" && theme != "light" {
		return
	}
	c.theme = theme
	_ = c.ToJson()
}

// GetGameExeLocation devolve o executável do jogo configurado ("" quando o
// usuário ainda não escolheu — nesse caso não há raízes VBF na sidebar).
func (c *AppConfig) GetGameExeLocation() string {
	return c.gameExeLoc
}

// gameExeNames é o PAR de executáveis aceitos. O seletor de arquivo e o
// campo de configuração não podem virar seletor de qualquer .exe do disco:
// só FFX.exe e FFX-2.exe, sem curinga.
var gameExeNames = map[string]bool{
	"ffx.exe":   true,
	"ffx-2.exe": true,
}

// NormalizeGameExe valida e normaliza o caminho do executável do jogo.
//
// "" é aceito (limpar a configuração desliga as raízes VBF da sidebar).
// Qualquer outro caminho só passa se o nome base for FFX.exe ou
// FFX-2.exe, sem diferenciar maiúsculas — devolve o caminho como veio.
// Caminho rejeitado sai como ("", false) e NÃO é persistido.
func NormalizeGameExe(path string) (string, bool) {
	p := strings.TrimSpace(path)
	if p == "" {
		return "", true
	}
	if !gameExeNames[strings.ToLower(filepath.Base(p))] {
		return "", false
	}
	return p, true
}

// SetGameExeLocation persiste o caminho do executável do jogo (fonte da
// localização dos .vbf). Caminho que não seja FFX.exe/FFX-2.exe é
// recusado em silêncio — o valor guardado continua o anterior, então o
// eco do config (event GameExeLocation) devolve a UI ao estado válido.
func (c *AppConfig) SetGameExeLocation(path string) {
	normalized, ok := NormalizeGameExe(path)
	if !ok {
		common.LogVerbose("game exe rejeitado (só FFX.exe/FFX-2.exe): %q", path)
		return
	}
	c.gameExeLoc = normalized
	_ = c.ToJson()
}
