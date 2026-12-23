// Package portability_test contém a suíte ÚNICA de portabilidade de texto
// entre plataformas do FFX e do FF13, exercitando as chaves gtk1 e as camadas
// de dedupe do pacote textkey contra as fontes reais dos jogos.
//
// O teste é gated: sem TEXTKEY_PORTABILITY=1 ele é pulado, para não carregar as
// famílias dos apps na suíte normal do shared. Nada de dado de jogo entra no
// worktree/git: as árvores materializadas e os caches de linhas vivem em
// %TEMP%\opencode\platform-portability (ou TEXTKEY_PORTABILITY_TMP); os
// artefatos em docs/ levam só contagens e percentuais.
package portability_test

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"

	"ffresources/internal/shared/textkey"
)

const (
	envGate = "TEXTKEY_PORTABILITY"

	defaultFFXConfig  = `F:\ff-resources\apps\ffx\bin\config\config.json`
	defaultNSWDump    = `C:\Users\wande\AppData\Roaming\yuzu\dump\0100FE500D0CA000`
	defaultFF13Config = `F:\ff-resources\apps\ff13\ff13.config.json`
	defaultPart3X360  = `D:\Mestre\Compressed\Lightning Returns - Final Fantasy XIII (USA) (Xbox 360)`
)

// runConfig é a configuração da execução, sempre sobrescrevível por ambiente.
type runConfig struct {
	worktree   string
	tmpBase    string
	docsDir    string
	ffxConfig  string
	nswDump    string
	ff13Config string
	part3X360  string
	games      map[string]bool
}

// worktreeRoot deriva a raiz do checkout a partir deste arquivo:
// <root>/internal/shared/textkey/portability/portability_test.go.
func worktreeRoot() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return ""
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "..", ".."))
}

func envOr(name, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(name)); v != "" {
		return v
	}
	return fallback
}

func loadRunConfig(t *testing.T) runConfig {
	t.Helper()
	root := worktreeRoot()
	tmp := envOr("TEXTKEY_PORTABILITY_TMP", filepath.Join(os.TempDir(), "opencode", "platform-portability"))
	cfg := runConfig{
		worktree:   root,
		tmpBase:    tmp,
		docsDir:    envOr("TEXTKEY_PORTABILITY_DOCS", filepath.Join(root, "docs")),
		ffxConfig:  envOr("TEXTKEY_FFX_CONFIG", defaultFFXConfig),
		nswDump:    envOr("TEXTKEY_FFX_NSW_DUMP", defaultNSWDump),
		ff13Config: envOr("TEXTKEY_FF13_CONFIG", defaultFF13Config),
		part3X360:  envOr("TEXTKEY_FF13_PART3_X360", defaultPart3X360),
		games:      map[string]bool{},
	}
	for _, name := range strings.Split(envOr("TEXTKEY_PORTABILITY_GAMES", "ffx,ff13"), ",") {
		if name = strings.ToLower(strings.TrimSpace(name)); name != "" {
			cfg.games[name] = true
		}
	}
	return cfg
}

// TestPlatformPortability é o teste ÚNICO: lê as fontes reais, monta as chaves
// gtk1 por linha, aplica o dedupe de plataforma e o de conteúdo, valida os
// invariantes e gera os artefatos de contagem.
func TestPlatformPortability(t *testing.T) {
	if os.Getenv(envGate) != "1" {
		t.Skipf("gate desligado: defina %s=1 para rodar a portabilidade entre plataformas", envGate)
	}
	cfg := loadRunConfig(t)
	if err := os.MkdirAll(cfg.tmpBase, 0o755); err != nil {
		t.Fatalf("criando %s: %v", cfg.tmpBase, err)
	}
	log := newRawLog(t, filepath.Join(cfg.tmpBase, "raw.log"))
	defer log.Close()
	cacheDir := filepath.Join(cfg.tmpBase, "cache")
	if err := os.RemoveAll(cacheDir); err != nil {
		t.Fatalf("limpando cache %s: %v", cacheDir, err)
	}
	cache := newLineCache(cacheDir)
	defer cache.Close()

	log.printf("portabilidade: worktree=%s tmp=%s docs=%s jogos=%v\n",
		cfg.worktree, cfg.tmpBase, cfg.docsDir, sortedKeys(cfg.games))

	var games []*gameReport
	if cfg.games["ffx"] {
		if g := runFFX(t, cfg, log, cache); g != nil {
			games = append(games, g)
		}
	}
	if cfg.games["ff13"] {
		if g := runFF13(t, cfg, log, cache); g != nil {
			games = append(games, g)
		}
	}
	if len(games) == 0 {
		t.Fatal("nenhum jogo rodou: confira as raízes dos configs/dumps")
	}
	art := buildArtifact(cfg, games)
	writeArtifacts(t, cfg, art)
}

// cachedLine é uma linha do cache em disco: a chave gtk1 e o texto-fonte.
type cachedLine struct {
	key  textkey.Key
	text string
}

// lineCache grava e relê as linhas por (unidade, plataforma). O formato é
// "<gtk1>\t<strconv.Quote(texto)>", lossless para qualquer byte e sem JSON.
type lineCache struct {
	dir     string
	files   map[string]*os.File
	writers map[string]*bufio.Writer
}

func newLineCache(dir string) *lineCache {
	return &lineCache{dir: dir, files: map[string]*os.File{}, writers: map[string]*bufio.Writer{}}
}

func (c *lineCache) path(unit, platform string) string {
	return filepath.Join(c.dir, unit+"_"+platform+".lines")
}

func (c *lineCache) writer(unit, platform string) (*bufio.Writer, error) {
	id := unit + "\x00" + platform
	if w := c.writers[id]; w != nil {
		return w, nil
	}
	if err := os.MkdirAll(c.dir, 0o755); err != nil {
		return nil, err
	}
	f, err := os.Create(c.path(unit, platform))
	if err != nil {
		return nil, err
	}
	w := bufio.NewWriterSize(f, 1<<20)
	c.files[id] = f
	c.writers[id] = w
	return w, nil
}

func (c *lineCache) write(unit, platform string, key textkey.Key, text string) error {
	w, err := c.writer(unit, platform)
	if err != nil {
		return err
	}
	if _, err := w.WriteString(key.String()); err != nil {
		return err
	}
	if err := w.WriteByte('\t'); err != nil {
		return err
	}
	if _, err := w.WriteString(strconv.Quote(text)); err != nil {
		return err
	}
	return w.WriteByte('\n')
}

// CloseWriters descarrega os caches: necessário antes de relê-los.
func (c *lineCache) CloseWriters() error {
	var first error
	for id, w := range c.writers {
		if err := w.Flush(); err != nil && first == nil {
			first = err
		}
		if err := c.files[id].Close(); err != nil && first == nil {
			first = err
		}
		delete(c.writers, id)
		delete(c.files, id)
	}
	return first
}

func (c *lineCache) Close() {
	_ = c.CloseWriters()
}

// read percorre o cache de (unit, platform) na ordem gravada.
func (c *lineCache) read(unit, platform string, fn func(textkey.Key, string) error) (int, error) {
	f, err := os.Open(c.path(unit, platform))
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil // fonte ausente: registrada na leitura, corpus vazio
		}
		return 0, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 8*1024*1024)
	n := 0
	for sc.Scan() {
		line := sc.Text()
		tab := strings.IndexByte(line, '\t')
		if tab < 0 {
			return n, fmt.Errorf("cache %s: linha sem tab", c.path(unit, platform))
		}
		key, err := textkey.Parse(line[:tab])
		if err != nil {
			return n, fmt.Errorf("cache %s: chave: %w", c.path(unit, platform), err)
		}
		text, err := strconv.Unquote(line[tab+1:])
		if err != nil {
			return n, fmt.Errorf("cache %s: texto: %w", c.path(unit, platform), err)
		}
		if err := fn(key, text); err != nil {
			return n, err
		}
		n++
	}
	return n, sc.Err()
}

// readAll carrega o cache inteiro de (unit, platform) em memória.
func (c *lineCache) readAll(unit, platform string) ([]cachedLine, error) {
	var out []cachedLine
	_, err := c.read(unit, platform, func(k textkey.Key, text string) error {
		out = append(out, cachedLine{key: k, text: text})
		return nil
	})
	return out, err
}

// rawLog grava o log bruto FORA do worktree (no diretório temporário) e
// espelha no log do teste.
type rawLog struct {
	t *testing.T
	f *os.File
	w *bufio.Writer
}

func newRawLog(t *testing.T, path string) *rawLog {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("criando log bruto %s: %v", path, err)
	}
	return &rawLog{t: t, f: f, w: bufio.NewWriterSize(f, 1<<16)}
}

func (l *rawLog) printf(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	l.t.Logf("%s", strings.TrimSuffix(msg, "\n"))
	if l.w != nil {
		_, _ = l.w.WriteString(msg)
	}
}

func (l *rawLog) Close() {
	if l.w != nil {
		_ = l.w.Flush()
		l.w = nil
	}
	if l.f != nil {
		_ = l.f.Close()
		l.f = nil
	}
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sortStrings(out)
	return out
}

func sortStrings(s []string) {
	sort.Strings(s)
}

func pct(part, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(part) * 100 / float64(total)
}

func ratio(part, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(part) / float64(total)
}

func round2(v float64) float64 {
	return float64(int64(v*100+0.5)) / 100
}
