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
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"

	"ffresources/internal/families/white/languages"
	"ffresources/internal/families/white/profile/appconfig"
	"ffresources/internal/families/white/profile/parts"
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

// DataRoot devolve a raiz de dados do FF13, RELATIVA AO EXECUTÁVEL — a mesma
// convenção do projeto FFX antigo (bin/data):
//
//	<bin>/data/partN        originais (filelist/white bin)
//	<bin>/data/mods/partN   traduções (7z)
//
// Overrides: FF_RESOURCES_DATA (raiz dos originais) e FF_RESOURCES_MODS
// (raiz das traduções) para uma cópia de release em outra pasta.
func DataRoot(kind string) (string, error) {
	if kind == "data" {
		if env := strings.TrimSpace(os.Getenv("FF_RESOURCES_DATA")); env != "" {
			return env, nil
		}
	} else if kind == "mods" {
		if env := strings.TrimSpace(os.Getenv("FF_RESOURCES_MODS")); env != "" {
			return env, nil
		}
	}
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("localizando o executável: %w", err)
	}
	data := filepath.Join(filepath.Dir(exe), "data")
	if kind == "mods" {
		return filepath.Join(data, "mods"), nil
	}
	return data, nil
}

// PartRoot garante que <data>/partN e <data>/mods/partN existem e devolve o
// diretório.
func PartRoot(kind, part string) (string, error) {
	base, err := DataRoot(kind)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, NormalizePart(part))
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
	if env := strings.TrimSpace(os.Getenv("FF_RESOURCES_GAME_ROOT")); env != "" {
		return env
	}
	cfg, _, err := appconfig.Load()
	if err != nil {
		return ""
	}
	return cfg.Root(NormalizePart(part))
}

// ConfigSnapshot é o que a interface precisa saber sobre a configuração local:
// onde está o arquivo, as raízes dos jogos e os binários apontados.
type ConfigSnapshot struct {
	// Path do arquivo de config em uso.
	Path string `json:"path"`
	// Roots: pasta de instalação por part.
	Roots map[string]string `json:"roots"`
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
		DefaultLanguage: "us",
		TargetLanguage:  "br",
	}
	if cfg == nil {
		return snap
	}
	for k, v := range cfg.Roots {
		snap.Roots[k] = v
	}
	for k, v := range cfg.Binaries {
		snap.Binaries[k] = v
	}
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
	if cfg.Roots == nil {
		cfg.Roots = map[string]string{}
	}
	root = strings.TrimSpace(root)
	if root == "" {
		delete(cfg.Roots, part)
	} else {
		cfg.Roots[part] = root
	}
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
