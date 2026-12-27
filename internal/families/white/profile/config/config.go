// Package config concentra a CONFIGURAÇÃO de execução do app FF13: onde os
// dados e as traduções moram, a raiz de instalação de cada jogo e as
// preferências persistidas (enableMods e part ativa).
//
// Nada aqui conhece o filelist, os formatos ou os serviços Wails: é a base que
// os outros pacotes consultam. Os caminhos seguem a convenção do app
// (<bin>/data/partN e <bin>/data/mods/partN), com override por variável de
// ambiente para cópias de release.
package config

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"

	"ffresources/internal/families/white/languages"
	"ffresources/internal/families/white/profile/appconfig"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/shared/modslayout"
)

// NormalizePart devolve o id canônico da part (part1/part2/part3). Ids
// desconhecidos caem no part1, mantendo o comportamento antigo.
func NormalizePart(part string) string {
	return parts.NormalizedPart(part)
}

// NormalizeInternalPath normaliza um caminho interno (relativo a data/partN):
// barras "/", sem a barra inicial e sem "..". Devolve "" para caminho vazio ou
// que tenta escapar da raiz.
func NormalizeInternalPath(id string) string {
	id = filepath.ToSlash(strings.TrimSpace(id))
	id = strings.TrimPrefix(id, "/")
	if id == "" || strings.Contains(id, "..") {
		return ""
	}
	return id
}

// Platform devolve a plataforma ativa do config e sincroniza o estado global.
func Platform() common.Platform {
	p := common.PlatformWin32
	if cfg, _, err := appconfig.Load(); err == nil && cfg != nil {
		p = common.ParsePlatform(cfg.PlatformName())
	}
	common.SetCurrentPlatform(p)
	return p
}

// SetPlatform persiste a plataforma ativa.
func SetPlatform(platform string) error {
	p := common.ParsePlatform(platform)
	cfg, path, err := appconfig.Load()
	if err != nil {
		return err
	}
	if cfg == nil {
		cfg = appconfig.Placeholder()
	}
	cfg.Platform = p.String()
	if err := appconfig.Save(path, cfg); err != nil {
		return err
	}
	common.SetCurrentPlatform(p)
	return nil
}

// rawRoot devolve a raiz de dados SEM a subpasta de plataforma (o ponto de
// partida de DataRoot e da raiz de exports, que NÃO leva plataforma no
// caminho — ela vai no nome do artefato). Overrides: FF_RESOURCES_DATA e
// FF_RESOURCES_MODS.
func rawRoot(kind string) (string, error) {
	var root string
	if kind == "data" {
		root = strings.TrimSpace(os.Getenv("FF_RESOURCES_DATA"))
	} else if kind == "mods" {
		root = strings.TrimSpace(os.Getenv("FF_RESOURCES_MODS"))
	}
	if root == "" {
		data, err := defaultDataDir()
		if err != nil {
			return "", fmt.Errorf("localizando o executável: %w", err)
		}
		root = data
		if kind == "mods" {
			root = filepath.Join(root, "mods")
		}
	}
	return root, nil
}

// defaultDataDir devolve a raiz base de dados (sem subpasta de plataforma)
// quando FF_RESOURCES_DATA/FF_RESOURCES_MODS não está definido: no Linux é a
// pasta gravável do usuário (o diretório do AppImage/.deb é read-only); nas
// demais plataformas, `<pasta do executável>/data`.
func defaultDataDir() (string, error) {
	if base := userDataBase(); base != "" {
		return filepath.Join(base, "data"), nil
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(exe), "data"), nil
}

// DataRoot devolve a raiz de dados do FF13. Steam mantém o layout histórico
// (data/, data/mods/); consoles usam a subpasta da plataforma (data/ps3/,
// data/x360/). Overrides: FF_RESOURCES_DATA e FF_RESOURCES_MODS.
func DataRoot(kind string) (string, error) {
	root, err := rawRoot(kind)
	if err != nil {
		return "", err
	}
	if sub := common.DataSubdir(Platform()); sub != "" {
		if !strings.EqualFold(filepath.Base(filepath.Clean(root)), sub) {
			root = filepath.Join(root, sub)
		}
	}
	return root, nil
}

// isDataPlatformSubdir informa se o último segmento é uma subpasta de
// plataforma (steam/ps3/x360) — o override FF_RESOURCES_DATA pode apontar
// tanto para a raiz data/ quanto para data/<plataforma>.
func isDataPlatformSubdir(dir string) bool {
	base := filepath.Base(filepath.Clean(dir))
	for _, p := range common.ConfigurablePlatforms() {
		if strings.EqualFold(base, common.DataSubdir(p)) {
			return true
		}
	}
	return false
}

// dataBaseFor devolve a raiz base de dados SEM a subpasta de plataforma
// (usada para derivar o irmão data/common). Se o override já aponta para
// data/<plataforma>, sobe um nível.
func dataBaseFor(platform common.Platform) string {
	base := strings.TrimSpace(os.Getenv("FF_RESOURCES_DATA"))
	if base == "" {
		data, err := defaultDataDir()
		if err != nil {
			return ""
		}
		base = data
	}
	base = filepath.Clean(base)
	sub := common.DataSubdir(platform)
	if sub != "" && strings.EqualFold(filepath.Base(base), sub) {
		base = filepath.Dir(base)
	} else if isDataPlatformSubdir(base) {
		base = filepath.Dir(base)
	}
	if strings.EqualFold(filepath.Base(base), "common") {
		return base
	}
	return base
}

// PlatformCommonRoot devolve <data>/common para uma plataforma explícita.
// É SEMPRE irmão de data/<plataforma> (nunca derivado de GameFilesRoot), não
// depende da plataforma ativa e não cria diretório.
func PlatformCommonRoot(platform common.Platform) string {
	base := dataBaseFor(platform)
	if base == "" {
		return ""
	}
	commonDir := filepath.Join(base, "common")
	if strings.EqualFold(filepath.Base(base), "common") {
		return base
	}
	return commonDir
}

// PlatformCommonPartRoot devolve <data>/common/[diskN/]partN (leitura, sem
// criar diretório). O disco é opcional e vem por último, como em
// PlatformPartRoot.
func PlatformCommonPartRoot(platform common.Platform, part string, disc ...string) string {
	dir := PlatformCommonRoot(platform)
	if dir == "" {
		return ""
	}
	if len(disc) > 0 {
		if d := strings.TrimSpace(disc[0]); d != "" {
			dir = filepath.Join(dir, d)
		}
	}
	return filepath.Join(dir, NormalizePart(part))
}

// CommonPartRoot é PlatformCommonPartRoot para a plataforma ativa.
func CommonPartRoot(part string, disc ...string) string {
	return PlatformCommonPartRoot(Platform(), part, disc...)
}

// DataReadRootsFor devolve as raízes de LEITURA de dados da (plataforma,
// part): a árvore da plataforma primeiro e data/common como complemento. Não
// cria diretório; raízes inexistentes são simplesmente ignoradas pelo overlay.
func DataReadRootsFor(platform common.Platform, part string, disc ...string) []string {
	part = NormalizePart(part)
	platformRoot := PlatformPartRoot(platform.String(), "data", part, disc...)
	commonRoot := PlatformCommonPartRoot(platform, part, disc...)
	out := make([]string, 0, 2)
	if platformRoot != "" {
		out = append(out, platformRoot)
	}
	if commonRoot != "" && !strings.EqualFold(platformRoot, commonRoot) {
		out = append(out, commonRoot)
	}
	return out
}

// DataReadRoots é DataReadRootsFor para a plataforma ativa.
func DataReadRoots(part string, disc ...string) []string {
	return DataReadRootsFor(Platform(), part, disc...)
}

// ExportsRoot devolve a pasta ÚNICA dos artefatos de exportação do FF13:
// <mods-raw>/exports (texto e imagens/ sob ela), SEM subpasta de
// plataforma — a plataforma vai no nome do arquivo de texto, na convenção
// compartilhada (shared/artifact). Os binários continuam em
// mods/<plataforma>/partN (DataRoot).
func ExportsRoot() (string, error) {
	root, err := rawRoot("mods")
	if err != nil {
		return "", err
	}
	return filepath.Join(root, modslayout.ExportsDir), nil
}

// PartRoot garante que data/<plataforma>/[diskN/]partN existem e devolve o
// diretório.
//
// O disco é OPCIONAL e vem por último: PartRoot(kind, part) é o caminho de
// disco único (data/<plataforma>/partN), e PartRoot(kind, part, "disc1")
// insere o nível de disco (data/<plataforma>/disc1/partN).
//
// A dimensão disco é o que permite saber, em data/ e mods/, de qual disco
// cada arquivo veio — e portanto o que já foi completado.
// PlatformPartRoot é o PartRoot de uma plataforma EXPLÍCITA (sem depender da
// ativa). Serve para comparar/ler árvores de outra plataforma — ex.: a lista
// de referência em data/steam.
//
// Não cria diretório (só leitura): quem vai gravar chama PartRoot/PartRootFor,
// que criam.
func PlatformPartRoot(platform, kind, part string, disc ...string) string {
	sub := common.DataSubdir(common.ParsePlatform(platform))
	dir := strings.TrimSpace(os.Getenv("FF_RESOURCES_DATA"))
	if kind == "mods" {
		dir = strings.TrimSpace(os.Getenv("FF_RESOURCES_MODS"))
	}
	if dir == "" {
		data, err := defaultDataDir()
		if err != nil {
			return ""
		}
		dir = data
		if kind == "mods" {
			dir = filepath.Join(dir, "mods")
		}
	}
	if sub != "" && !strings.EqualFold(filepath.Base(filepath.Clean(dir)), sub) {
		dir = filepath.Join(dir, sub)
	}
	if len(disc) > 0 {
		if d := strings.TrimSpace(disc[0]); d != "" {
			dir = filepath.Join(dir, d)
		}
	}
	return filepath.Join(dir, NormalizePart(part))
}

func PartRoot(kind, part string, disc ...string) (string, error) {
	base, err := DataRoot(kind)
	if err != nil {
		return "", err
	}
	dir := base
	if len(disc) > 0 {
		if d := strings.TrimSpace(disc[0]); d != "" {
			dir = filepath.Join(dir, d)
		}
	}
	dir = filepath.Join(dir, NormalizePart(part))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// GameRoot devolve a pasta de instalação do jogo da PART. Prioridade:
//
// 1) env FF_RESOURCES_GAME_ROOT (override pontual, ex.: testes manuais);
// 2) arquivo de config local (ff13.config.json) — o mesmo que os testes usam.
func GameRoot(part string) string {
	return GameRootFor(part, "")
}

// GameRootFor é GameRoot para uma plataforma EXPLÍCITA ("" = a ativa): a
// instalação configurada daquela (part, plataforma), sem trocá-la como
// ativa. O override por ambiente vale igual para qualquer plataforma.
func GameRootFor(part, platform string) string {
	if env := strings.TrimSpace(os.Getenv("FF_RESOURCES_GAME_ROOT")); env != "" {
		return env
	}
	cfg, _, err := appconfig.Load()
	if err != nil || cfg == nil {
		return ""
	}
	p := ""
	if strings.TrimSpace(platform) != "" {
		p = common.ParsePlatform(platform).String()
	} else {
		p = Platform().String()
	}
	return cfg.RootFor(NormalizePart(part), p)
}

// ConfigSnapshot é o que a interface precisa saber sobre a configuração local:
// onde está o arquivo, as raízes dos jogos e os binários apontados.
type ConfigSnapshot struct {
	// Path do arquivo de config em uso.
	Path string `json:"path"`
	// Roots: pasta de instalação por part (e plataforma, para consoles).
	Roots map[string]string `json:"roots"`
	// Platform é a plataforma ativa (win32/ps3/x360).
	Platform string `json:"platform"`
	// Binaries: nome -> caminho de binários configurados.
	Binaries map[string]string `json:"binaries"`
	// DefaultLanguage é o idioma fonte (source) configurado.
	DefaultLanguage string `json:"defaultLanguage"`
	// TargetLanguage é o idioma alvo configurado.
	TargetLanguage string `json:"targetLanguage"`
}

// Snapshot monta o retrato da config local (sem falhar: devolve vazio).
func Snapshot() ConfigSnapshot {
	cfg, path, _ := appconfig.Load()
	snap := ConfigSnapshot{
		Path:            path,
		Roots:           map[string]string{},
		Binaries:        map[string]string{},
		Platform:        Platform().String(),
		DefaultLanguage: "us",
		TargetLanguage:  "br",
	}
	if cfg == nil {
		return snap
	}
	maps.Copy(snap.Roots, cfg.Roots)
	maps.Copy(snap.Binaries, cfg.Binaries)
	snap.DefaultLanguage = cfg.Language()
	if !languages.IsSourceLanguage(snap.DefaultLanguage) {
		snap.DefaultLanguage = "us"
	}
	snap.TargetLanguage = cfg.Target()
	return snap
}

// activePart é a part que a aba principal está mostrando. É estado de
// EXECUÇÃO (não config): a aba manda a part na tela e o snapshot a devolve.
var activePart atomic.Value

// ActivePart devolve a part ativa (default "part1").
func ActivePart() string {
	if v, ok := activePart.Load().(string); ok && v != "" {
		return v
	}
	return "part1"
}

// SetActivePart registra a part ativa (sem emitir evento: quem chama decide
// quando publicar o snapshot).
func SetActivePart(part string) {
	activePart.Store(NormalizePart(part))
}

// SetGameRoot persiste a pasta de instalação de uma part (string vazia remove
// a entrada). É o que o seletor de executável grava: a pasta do .exe escolhido
// é a raiz do jogo. A validação do conteúdo fica fora daqui.
func SetGameRoot(part, root string) error {
	part = NormalizePart(part)
	cfg, path, err := appconfig.Load()
	if err != nil {
		return err
	}
	if cfg == nil {
		cfg = appconfig.Placeholder()
	}
	cfg.SetRootFor(part, Platform().String(), root)
	return appconfig.Save(path, cfg)
}

// EnableModsEnabled devolve a preferência real (default: ligada, mods-first).
func EnableModsEnabled() bool {
	cfg, _, err := appconfig.Load()
	if err != nil || cfg == nil {
		return true
	}
	return cfg.EnableModsEnabled()
}

// SetEnableMods persiste a preferência de mods (sem emitir evento).
func SetEnableMods(enabled bool) error {
	cfg, path, err := appconfig.Load()
	if err != nil {
		return err
	}
	if cfg == nil {
		cfg = appconfig.Placeholder()
	}
	cfg.SetEnableMods(enabled)
	return appconfig.Save(path, cfg)
}

// DefaultLanguage devolve o idioma fonte configurado (default "us"). Códigos
// que não são mais oferecidos como source (ck/uk/ru) caem para "us": a config
// antiga continua abrindo, sem esconder todo o texto atrás de um idioma
// removido do seletor.
func DefaultLanguage() string {
	cfg, _, err := appconfig.Load()
	if err != nil || cfg == nil {
		return "us"
	}
	lang := cfg.Language()
	if !languages.IsSourceLanguage(lang) {
		return "us"
	}
	return lang
}

// TargetLanguage devolve o idioma alvo configurado (default "br").
func TargetLanguage() string {
	cfg, _, err := appconfig.Load()
	if err != nil || cfg == nil {
		return "br"
	}
	return cfg.Target()
}

// SetDefaultLanguage persiste o idioma fonte. O código é normalizado e
// validado contra a lista de SOURCE: ck/uk/ru continuam no catálogo como
// referência, mas não são oferecidos como fonte.
func SetDefaultLanguage(lang string) error {
	lang = normalizeLanguageCode(lang)
	if !languages.IsSourceLanguage(lang) {
		return fmt.Errorf("idioma fonte inválido: %q (use um dos códigos de source do catálogo)", lang)
	}
	cfg, path, err := appconfig.Load()
	if err != nil {
		return err
	}
	if cfg == nil {
		cfg = appconfig.Placeholder()
	}
	cfg.DefaultLanguage = lang
	return appconfig.Save(path, cfg)
}

// SetTargetLanguage persiste o idioma alvo. Diferente do fonte, o alvo é um
// rótulo de tradução: aceita qualquer código de 2 letras (inclusive um que
// ainda não exista no catálogo).
func SetTargetLanguage(lang string) error {
	lang = normalizeLanguageCode(lang)
	if lang == "" {
		lang = "br"
	}
	if !isTwoLetterCode(lang) {
		return fmt.Errorf("idioma alvo inválido: %q (use 2 letras, ex.: br)", lang)
	}
	cfg, path, err := appconfig.Load()
	if err != nil {
		return err
	}
	if cfg == nil {
		cfg = appconfig.Placeholder()
	}
	cfg.TargetLanguage = lang
	return appconfig.Save(path, cfg)
}

// normalizeLanguageCode padroniza um código: minúsculas, sem espaços e sem
// hífen. "pt-BR"/"pt_br" viram "ptbr"; a decisão de aceitar o alias fica fora
// daqui (o input da UI já é de 2 letras).
func normalizeLanguageCode(lang string) string {
	lang = strings.ToLower(strings.TrimSpace(lang))
	lang = strings.ReplaceAll(lang, "-", "")
	lang = strings.ReplaceAll(lang, "_", "")
	return lang
}

// isTwoLetterCode aceita exatamente duas letras ASCII.
func isTwoLetterCode(code string) bool {
	if len(code) != 2 {
		return false
	}
	for _, r := range code {
		if r < 'a' || r > 'z' {
			return false
		}
	}
	return true
}
