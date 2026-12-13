package interactions

import (
	"bytes"
	"encoding/json"
	"ffresources/internal/families/ffx/profile/common"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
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

// currentLayoutVersion é a versão ATUAL do layout de pastas:
//
//  1. <app>/data/mods com translated/ e exports/ dentro, e a subpasta de
//     plataforma separando binários e exportações;
//  2. <app>/data/<plataforma> (steam|ps3|ps4) para a árvore pristine local —
//     textos e imagens diferem entre as plataformas e não podem compartilhar
//     uma única raiz. O mods/ continua global, com a subpasta da plataforma.
//  3. sem fallback ao layout antigo: o mods direto (<mods>/{ffx_ps2,...}) é
//     migrado para <mods>/steam e deixa de ser lido; a árvore Steam antiga
//     (<app>/data/ffx_ps2) idem.
//  4. o overlay de binários do NSW ganha o prefixo obrigatório
//     "<TITLE_ID>/romfs" (<mods>/nsw/<TITLE_ID>/romfs/...): as árvores já
//     salvas em <mods>/nsw/{ffx_ps2,ffx_data,ffx-2_data} são movidas para
//     baixo do título resolvido da origem configurada (ou do título
//     constante) e o layout antigo deixa de ser lido. exports/nsw,
//     translated/ e images/ não mudam.
//  5. os artefatos de exportação saem da subpasta por plataforma
//     (<exports>/<plataforma>/…) para a pasta única <exports>/, com a
//     plataforma no NOME do arquivo (…_<plataforma>.<ext>), na convenção
//     compartilhada de shared/artifact. Binários seguem por plataforma.
const currentLayoutVersion = 5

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
// executável. A árvore de dados é POR PLATAFORMA:
//
//	<exec>/data/<plataforma>       pristine local (steam|ps3|ps4)
//	<exec>/data/mods               overlay global (com <plataforma>/ dentro)
//
// Steam começa apontando para <exec>/data/steam (a árvore extraída); PS3/PS4
// começam vazios — o usuário aponta o dump/extração (ou copia para o
// workspace data/ps3|ps4). Os textos e imagens das três plataformas podem
// diferir, então nunca compartilham a mesma raiz.
func defaultLocations() map[string]string {
	execDir := common.GetExecDir()
	dataDir := filepath.Join(execDir, common.DirData)
	steamDir := filepath.Join(dataDir, common.PlatformSteam.String())
	modsDir := filepath.Join(dataDir, common.ModsFolderName)
	return map[string]string{
		"GameFilesLocation":      steamDir,
		"SteamGameFilesLocation": steamDir,
		"PS3GameFilesLocation":   "",
		"PS4GameFilesLocation":   "",
		"ModsLocation":           modsDir,
		"TranslateLocation":      common.DefaultTranslatedDir(modsDir),
		"ExportsLocation":        common.DefaultExportsDir(modsDir),
	}
}

// dataPlatformDir devolve <exec>/data/<plataforma>.
func dataPlatformDir(execDir string, platform common.Platform) string {
	return filepath.Join(execDir, common.DirData, platform.String())
}

// migrateDataLayout é a migração para o layout 2: move a árvore antiga
// compartilhada (<exec>/data/{ffx_ps2,ffx_data,ffx-2_data}) para
// <exec>/data/steam e reaponta quem apontava para a raiz antiga. Não cria
// workspaces vazios de PS3/PS4 e não mantém fallback para <exec>/data.
func migrateDataLayout(locations map[string]string, execDir string) {
	oldData := filepath.Join(execDir, common.DirData)
	steamDir := dataPlatformDir(execDir, common.PlatformSteam)

	migrateLegacySteamTree(oldData, steamDir)
	if err := os.MkdirAll(steamDir, 0o755); err != nil {
		common.LogVerbose("data: não criou %s (%v)", steamDir, err)
	}

	// O Steam lê SEMPRE data/steam. Se a árvore antiga não pôde ser movida,
	// ela não é usada como fallback (o usuário reextrai/copia para data/steam).
	if sameLocation(locations["SteamGameFilesLocation"], oldData) {
		locations["SteamGameFilesLocation"] = steamDir
	}
	if sameLocation(locations["GameFilesLocation"], oldData) {
		locations["GameFilesLocation"] = steamDir
	}
	// PS3/PS4 não herdam a raiz antiga: o caminho vira vazio e o usuário
	// aponta o dump (ou o workspace local, se quiser).
	if sameLocation(locations["PS3GameFilesLocation"], oldData) {
		locations["PS3GameFilesLocation"] = ""
	}
	if sameLocation(locations["PS4GameFilesLocation"], oldData) {
		locations["PS4GameFilesLocation"] = ""
	}
}

// cleanupEmptyWorkspaceDirs remove <exec>/data/ps3|ps4 quando estão vazios e
// sem caminho configurado. Eles não são workspaces padrão; foram criados pela
// migração antiga e não devem aparecer no app.
func cleanupEmptyWorkspaceDirs(locations map[string]string, execDir string) {
	for _, platform := range []common.Platform{common.PlatformPS3, common.PlatformPS4} {
		if strings.TrimSpace(locations[common.PlatformLocationKey(platform)]) != "" {
			continue
		}
		dir := dataPlatformDir(execDir, platform)
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) > 0 {
			continue
		}
		if err := os.Remove(dir); err == nil {
			common.LogVerbose("data: workspace vazio removido: %s", dir)
		}
	}
}

// migrateModsLayout move a árvore de jogo que ficou DIRETO em <mods>/
// (<mods>/{ffx_ps2,ffx_data,ffx-2_data}) para <mods>/steam/, o subtree da
// plataforma. Depois disto o layout antigo não é mais lido.
func migrateModsLayout(locations map[string]string, execDir string) {
	modsRoot := strings.TrimSpace(locations["ModsLocation"])
	if modsRoot == "" {
		modsRoot = filepath.Join(execDir, common.DirData, common.ModsFolderName)
	}
	if !dirHasGameTree(modsRoot) {
		return
	}
	steamMods := filepath.Join(modsRoot, common.PlatformSteam.String())
	if err := os.MkdirAll(steamMods, 0o755); err != nil {
		common.LogWarning("mods: migração para %s falhou ao criar a pasta: %v", steamMods, err)
		return
	}
	for _, name := range gameTreeDirs {
		src := filepath.Join(modsRoot, name)
		if st, err := os.Stat(src); err != nil || !st.IsDir() {
			continue
		}
		dst := filepath.Join(steamMods, name)
		if st, err := os.Stat(dst); err == nil && st.IsDir() {
			common.LogWarning("mods: %s já existe; %s antigo não será mesclado", dst, src)
			continue
		}
		if err := os.Rename(src, dst); err != nil {
			common.LogWarning("mods: migração de %s para %s falhou: %v", src, dst, err)
			continue
		}
		common.LogVerbose("mods: %s migrado para %s", src, dst)
	}
}

// migrateNSWModsLayout é a migração para o layout 4: move as árvores de
// jogo que ficaram DIRETO em <mods>/nsw/ para
// <mods>/nsw/<TITLE_ID>/romfs/, o prefixo obrigatório do overlay do
// Switch (sem ele o arquivo solto não é aplicado por cima do .vbf). O
// título sai da origem configurada (a pasta do dump) ou da constante de
// fallback. Sem árvore em <mods>/nsw nada acontece; destino já existente
// não é mesclado (mesma regra da migração 3) e exports/, translated/ e
// images/ ficam fora.
func migrateNSWModsLayout(locations map[string]string, execDir, romfsOrigin string) {
	modsRoot := strings.TrimSpace(locations["ModsLocation"])
	if modsRoot == "" {
		modsRoot = filepath.Join(execDir, common.DirData, common.ModsFolderName)
	}
	nswDir := filepath.Join(modsRoot, common.PlatformNSW.String())
	if !dirHasGameTree(nswDir) {
		return
	}
	dstBase := filepath.Join(nswDir, filepath.FromSlash(common.ResolveNSWTitleSegment(romfsOrigin)))
	if err := os.MkdirAll(dstBase, 0o755); err != nil {
		common.LogWarning("mods: migração para %s falhou ao criar a pasta: %v", dstBase, err)
		return
	}
	for _, name := range gameTreeDirs {
		src := filepath.Join(nswDir, name)
		if st, err := os.Stat(src); err != nil || !st.IsDir() {
			continue
		}
		dst := filepath.Join(dstBase, name)
		if st, err := os.Stat(dst); err == nil && st.IsDir() {
			common.LogWarning("mods: %s já existe; %s antigo não será mesclado", dst, src)
			continue
		}
		if err := os.Rename(src, dst); err != nil {
			common.LogWarning("mods: migração de %s para %s falhou: %v", src, dst, err)
			continue
		}
		common.LogVerbose("mods: %s migrado para %s", src, dst)
	}
}

// migrateExportsLayout é a migração para o layout 5: os artefatos de
// exportação saem da subpasta por plataforma (<exports>/<plataforma>/…) para
// a pasta ÚNICA <exports>/, e a plataforma passa a ir no NOME do arquivo
// (…_<plataforma>.<ext> — convenção de shared/artifact). Move preservando o
// caminho interno (macrodic/ continua subpasta); destino já existente NÃO é
// sobrescrito — o arquivo fica no lugar antigo (a leitura tem fallback para
// lá) e o aviso fica no log. Dirs de plataforma vazios são removidos.
func migrateExportsLayout(locations map[string]string, execDir string) {
	exportsRoot := strings.TrimSpace(locations["ExportsLocation"])
	if exportsRoot == "" {
		modsRoot := strings.TrimSpace(locations["ModsLocation"])
		if modsRoot == "" {
			modsRoot = filepath.Join(execDir, common.DirData, common.ModsFolderName)
		}
		exportsRoot = common.DefaultExportsDir(modsRoot)
	}
	entries, err := os.ReadDir(exportsRoot)
	if err != nil {
		return
	}
	known := map[string]bool{}
	for _, p := range common.ConfigurablePlatforms() {
		known[p.String()] = true
	}
	for _, entry := range entries {
		if !entry.IsDir() || !known[entry.Name()] {
			continue
		}
		migrateExportsPlatformDir(exportsRoot, entry.Name())
	}
}

// migrateExportsPlatformDir achata <exports>/<plat>/… em <exports>/…,
// acrescentando _<plat> ao nome de cada arquivo (antes da extensão).
func migrateExportsPlatformDir(exportsRoot, platform string) {
	srcBase := filepath.Join(exportsRoot, platform)
	var dirs []string
	_ = filepath.WalkDir(srcBase, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			dirs = append(dirs, path)
			return nil
		}
		rel, rerr := filepath.Rel(srcBase, path)
		if rerr != nil {
			return nil
		}
		dst := filepath.Join(exportsRoot, relDir(rel), exportsPlatformFileName(filepath.Base(rel), platform))
		if _, serr := os.Stat(dst); serr == nil {
			common.LogWarning("exports: %s já existe; %s não será sobrescrito na migração", dst, path)
			return nil
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			common.LogWarning("exports: migração de %s falhou ao criar a pasta: %v", path, err)
			return nil
		}
		if err := os.Rename(path, dst); err != nil {
			common.LogWarning("exports: migração de %s para %s falhou: %v", path, dst, err)
			return nil
		}
		common.LogVerbose("exports: %s migrado para %s", path, dst)
		return nil
	})
	// Poda de baixo para cima: só dirs vazios e nunca um link/junction.
	sort.Slice(dirs, func(i, j int) bool { return len(dirs[i]) > len(dirs[j]) })
	for _, dir := range dirs {
		if info, err := os.Lstat(dir); err != nil || info.Mode()&os.ModeSymlink != 0 {
			continue
		}
		if entries, err := os.ReadDir(dir); err == nil && len(entries) == 0 {
			_ = os.Remove(dir)
		}
	}
}

// relDir é o diretório de um caminho relativo ("." na raiz).
func relDir(rel string) string {
	dir := filepath.Dir(rel)
	if dir == "." {
		return ""
	}
	return dir
}

// exportsPlatformFileName acrescenta _<platform> antes da extensão (se o
// nome já terminar assim, devolve intacto).
func exportsPlatformFileName(name, platform string) string {
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	if strings.HasSuffix(stem, "_"+platform) {
		return name
	}
	return stem + "_" + platform + ext
}

// gameTreeDirs são os diretórios que identificam uma árvore de jogo extraída.
var gameTreeDirs = []string{"ffx_ps2", "ffx_data", "ffx-2_data"}

// dirHasGameTree informa se dir contém ao menos uma das árvores do jogo.
func dirHasGameTree(dir string) bool {
	for _, name := range gameTreeDirs {
		if st, err := os.Stat(filepath.Join(dir, name)); err == nil && st.IsDir() {
			return true
		}
	}
	return false
}

// migrateLegacySteamTree move as três árvores da raiz antiga para steamDir.
// Devolve true quando moveu (ou quando o destino já tinha a árvore); false
// quando não havia nada a mover ou a operação falhou.
func migrateLegacySteamTree(oldData, steamDir string) bool {
	if oldData == "" || steamDir == "" || sameLocation(oldData, steamDir) {
		return false
	}
	if !dirHasGameTree(oldData) {
		return false
	}
	if dirHasGameTree(steamDir) {
		return true
	}
	if err := os.MkdirAll(steamDir, 0o755); err != nil {
		common.LogWarning("data: migração para %s falhou ao criar a pasta: %v", steamDir, err)
		return false
	}
	ok := true
	for _, name := range gameTreeDirs {
		src := filepath.Join(oldData, name)
		if st, err := os.Stat(src); err != nil || !st.IsDir() {
			continue
		}
		dst := filepath.Join(steamDir, name)
		if err := os.Rename(src, dst); err != nil {
			common.LogWarning("data: migração de %s para %s falhou: %v", src, dst, err)
			ok = false
		}
	}
	if ok {
		common.LogVerbose("data: árvore Steam migrada para %s", steamDir)
	}
	return ok
}

// sameLocation compara dois caminhos sem diferenciar caixa (Windows).
func sameLocation(a, b string) bool {
	a = strings.TrimSpace(a)
	b = strings.TrimSpace(b)
	if a == "" || b == "" {
		return false
	}
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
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
// atual quando a chave está ausente/vazia. O caminho é GLOBAL e único: a
// plataforma entra no nome do arquivo, não numa subpasta.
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

	// Migração de layout. 0 → 1 reseta os três caminhos derivados do mods;
	// 1 → 2 move a árvore compartilhada para data/steam; 2 → 3 move o mods
	// direto para <mods>/steam e elimina o fallback ao layout antigo;
	// 3 → 4 move os binários do NSW para <mods>/nsw/<TITLE_ID>/romfs;
	// 4 → 5 achata exports/<plataforma>/ na pasta única, com a plataforma
	// no nome do arquivo.
	if c.layoutVersion < currentLayoutVersion {
		execDir := common.GetExecDir()
		if c.layoutVersion < 1 {
			defaults := defaultLocations()
			c.locations["ModsLocation"] = defaults["ModsLocation"]
			c.locations["TranslateLocation"] = defaults["TranslateLocation"]
			c.locations["ExportsLocation"] = defaults["ExportsLocation"]
		}
		if c.layoutVersion < 2 {
			migrateDataLayout(c.locations, execDir)
		}
		if c.layoutVersion < 3 {
			migrateModsLayout(c.locations, execDir)
			cleanupEmptyWorkspaceDirs(c.locations, execDir)
			// A árvore antiga que sobrou no <app>/data (migração 2 parcial)
			// vai para data/steam; depois disto não há fallback.
			migrateLegacySteamTree(filepath.Join(execDir, common.DirData),
				dataPlatformDir(execDir, common.PlatformSteam))
		}
		if c.layoutVersion < 4 {
			// gameExeLoc já foi resolvido do arquivo (o campo do NSW
			// guarda a pasta do dump): é dele que sai o título.
			migrateNSWModsLayout(c.locations, execDir, c.gameExeLoc)
		}
		if c.layoutVersion < 5 {
			migrateExportsLayout(c.locations, execDir)
		}
		c.layoutVersion = currentLayoutVersion
		changed = true
	}
	// Chaves ausentes/vazias derivam dos defaults atuais (inclusive após a
	// migração).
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

	// Steam lê SEMPRE a árvore local <exec>/data/steam. O caminho do install/
	// .vbf é o GameExeLocation; a pasta de dados do jogo não é fonte de texto
	// e o layout antigo (<exec>/data) nunca é usado.
	steamDir := dataPlatformDir(common.GetExecDir(), common.PlatformSteam)
	if !sameLocation(c.locations["SteamGameFilesLocation"], steamDir) {
		c.locations["SteamGameFilesLocation"] = steamDir
		changed = true
	}
	// Um PS3/PS4 apontando para data/steam é config corrompida pelo switch
	// antigo; limpa para não ler o Steam como console (o usuário reaponte).
	for _, key := range []string{"PS3GameFilesLocation", "PS4GameFilesLocation"} {
		if sameLocation(c.locations[key], steamDir) {
			c.locations[key] = ""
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
	// O NSW é Steam-shaped: a árvore pristine é SEMPRE <app>/data/nsw (local)
	// e o dump vive no campo do executável. O caminho ativo NUNCA herda o dump
	// — o container seria lido como árvore solta. A chave da plataforma é
	// forçada junto: GetLocation("GameFilesLocation") dá preferência a ela, e
	// uma config antiga (GameFilesLocation apontando para o dump) a preencheria
	// por compatibilidade, anulando a árvore local.
	if c.GetPlatform() == common.PlatformNSW {
		nswDir := dataPlatformDir(common.GetExecDir(), common.PlatformNSW)
		for _, key := range []string{"GameFilesLocation", common.PlatformLocationKey(common.PlatformNSW)} {
			if !sameLocation(c.locations[key], nswDir) {
				c.locations[key] = nswDir
				changed = true
			}
		}
	} else {
		// O caminho ATIVO (legado GameFilesLocation) acompanha a plataforma.
		// PS3/PS4 sem caminho apontado ficam VAZIOS (não herdam o do Steam).
		activeLoc := c.GetPlatformLocation(c.GetPlatform())
		if activeLoc != "" {
			if c.locations["GameFilesLocation"] != activeLoc {
				c.locations["GameFilesLocation"] = activeLoc
				changed = true
			}
		} else if c.GetPlatform() != common.PlatformSteam && c.locations["GameFilesLocation"] != "" {
			c.locations["GameFilesLocation"] = ""
			changed = true
		}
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
	// Compatibilidade com configs antigas: a chave por plataforma pode não
	// existir e o caminho ativo mora no GameFilesLocation legado. Herda para
	// a plataforma persistida (ou detectada) sem vazar entre plataformas.
	legacy := strings.TrimSpace(aux.Locations["GameFilesLocation"])
	if legacy != "" {
		platform := common.ParsePlatform(aux.Platform)
		if strings.TrimSpace(aux.Platform) == "" {
			platform = common.DetectPlatform(legacy)
		}
		if platform == common.PlatformSteam {
			if _, ok := aux.Locations["SteamGameFilesLocation"]; !ok {
				merged["SteamGameFilesLocation"] = legacy
			}
		} else {
			key := common.PlatformLocationKey(platform)
			if _, ok := aux.Locations[key]; !ok {
				merged[key] = legacy
			}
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
	// Plataforma ANTES do caminho do container: a validação do campo depende
	// dela (no NSW ele guarda a pasta romfs do dump). Ausente no arquivo,
	// detecta da árvore já mesclada.
	if p := strings.TrimSpace(aux.Platform); p != "" {
		c.platform = common.ParsePlatform(p)
	} else {
		c.platform = common.DetectPlatform(c.locations["GameFilesLocation"])
	}
	// Caminho do executável: vazio mantém "sem VBF configurado" (a árvore
	// vbf simplesmente não aparece na sidebar).
	// Valor que não seja FFX.exe/FFX-2.exe vem de versões antigas do
	// config e é descartado ("" mantém "sem VBF configurado").
	//
	// No NSW o mesmo campo guarda a pasta romfs do dump (NormalizeGameRomfs).
	if c.platform == common.PlatformNSW {
		if romfs, ok := NormalizeGameRomfs(aux.GameExeLocation); ok {
			c.gameExeLoc = romfs
		}
	} else if exe, ok := NormalizeGameExe(aux.GameExeLocation); ok {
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

// syncNSWTitleSegment reaplica o prefixo "<TITLE_ID>/romfs" do overlay
// do NSW a partir da origem (pasta do dump) já configurada. Fora do NSW
// é no-op: o segmento só é consultado com a plataforma NSW ativa.
func (c *AppConfig) syncNSWTitleSegment() {
	if c.platform == common.PlatformNSW {
		common.SetNSWTitleSegmentFromPath(c.gameExeLoc)
	}
}

// SetPlatform persiste a escolha explícita (PS3/Steam).
func (c *AppConfig) SetPlatform(platform common.Platform) {
	c.platform = platform
	common.SetCurrentPlatform(platform)
	c.syncNSWTitleSegment()
	// O caminho ATIVO acompanha a plataforma DESTINO. PS3/PS4 sem caminho
	// ficam vazios; Steam usa sempre data/steam. Sem isto o SetPlatform do
	// backend lia o caminho da plataforma anterior e o PS3 herdava o Steam.
	c.locations["GameFilesLocation"] = c.GetPlatformLocation(platform)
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

// NormalizeGameRomfs valida a pasta romfs do dump do Nintendo Switch. No NSW
// o campo do executável guarda essa PASTA — o romfs não tem executável — e é
// dela que saem os .vbf de romfs/data. "" é aceito (desliga as raízes VBF);
// o resto passa quando é um diretório que parece dump do Switch.
//
// "Parece" é deliberadamente largo: marcadores do DetectPlatform, um romfs/
// dentro (a pasta do título 0100FE500D0CA000) ou .vbf soltos na raiz/no data/
// (dump parcial, sem Common_Data.vbf). Recusar aqui EM SILÊNCIO escondia a
// escolha do usuário: o campo voltava ao valor anterior e a árvore aparecia
// vazia, com um aviso mandando apontar FFX.exe — que o Switch não tem. Quem
// dá o veredito sobre o CONTEÚDO é a validação da instalação (validateNSW),
// que fala a língua da plataforma.
func NormalizeGameRomfs(path string) (string, bool) {
	p := strings.TrimSpace(path)
	if p == "" {
		return "", true
	}
	info, err := os.Stat(p)
	if err != nil || !info.IsDir() {
		return "", false
	}
	if !looksLikeNswDump(p) {
		common.LogVerbose("romfs do Switch recusado (não é dump NSW): %q", p)
		return "", false
	}
	return p, true
}

// looksLikeNswDump informa se a pasta pode ser o dump do Switch: pelos
// marcadores do DetectPlatform, por um romfs/ dentro dela (a pasta do título)
// ou por haver .vbf na raiz ou no data/ (dump sem Common_Data.vbf).
func looksLikeNswDump(dir string) bool {
	if common.DetectPlatform(dir) == common.PlatformNSW {
		return true
	}
	if _, ok := common.FindEntryCI(dir, "romfs"); ok {
		return true
	}
	for _, base := range []string{dir, filepath.Join(dir, common.DirData)} {
		entries, err := os.ReadDir(base)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".vbf") {
				return true
			}
		}
	}
	return false
}

// SetGameExeLocation persiste o caminho do executável do jogo (fonte da
// localização dos .vbf). Caminho que não seja FFX.exe/FFX-2.exe é
// recusado em silêncio - o valor guardado continua o anterior, então o
// eco do config (event GameExeLocation) devolve a UI ao estado válido.
//
// No NSW o campo guarda a pasta romfs do dump (NormalizeGameRomfs).
func (c *AppConfig) SetGameExeLocation(path string) {
	if c.platform == common.PlatformNSW {
		normalized, ok := NormalizeGameRomfs(path)
		if !ok {
			// NormalizeGameRomfs já registra o motivo no modo verboso.
			return
		}
		c.gameExeLoc = normalized
		// A origem nova pode trazer (ou deixar de trazer) título/romfs:
		// o prefixo do overlay do NSW acompanha na hora.
		c.syncNSWTitleSegment()
		_ = c.ToJson()
		return
	}
	normalized, ok := NormalizeGameExe(path)
	if !ok {
		common.LogVerbose("game exe rejeitado (só FFX.exe/FFX-2.exe): %q", path)
		return
	}
	c.gameExeLoc = normalized
	_ = c.ToJson()
}
