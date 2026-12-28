// Package fixtures resolve a raiz dos fixtures de jogo herdados do projeto
// FFX (árvore testData/FFX/binary). Os binários NÃO entram no git: cada dev
// aponta a raiz por FFX_TESTDATA_ROOT, ou o resolvedor acha a árvore já
// extraída em apps/ffx/bin/data — e, em último caso, EXTRAI do container
// (.vbf do Steam, PSARC do PS3/PS4) para um diretório de cache.
//
// Não importa nenhum pacote interno de propósito: pacotes de teste INTERNOS
// (ex.: package services) são importados pelo serviço, então não podem
// importar testdata/ffx (que importa services) — seria ciclo de import.
// A extração vive em internal/families/ffx/populate, que só depende de
// codecs e de profile/common.
package fixtures

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"ffresources/internal/families/ffx/populate"
	"ffresources/internal/families/ffx/profile/common"
)

// RootEnv aponta a raiz dos fixtures (a pasta que contém FFX/ e FFX-2/, ou a
// árvore plana data/steam).
const RootEnv = "FFX_TESTDATA_ROOT"

// NoExtractEnv desabilita a extração automática do container.
const NoExtractEnv = "FFX_TESTDATA_NO_EXTRACT"

// PopulateEnv desabilita o complemento por populate da árvore de fixtures
// (ver complementTree). "0" desliga; vazio (default) liga.
const PopulateEnv = "FFX_TESTDATA_POPULATE"

// gameTrees são as pastas que formam uma árvore de jogo completa.
var gameTrees = []string{"ffx_ps2", "ffx_data", "ffx-2_data"}

// resolveOnce memoiza a resolução: a extração do container é cara e vários
// pacotes de teste perguntam a mesma raiz no mesmo processo.
var (
	resolveOnce  sync.Once
	resolvedRoot string
)

// Root devolve a raiz dos fixtures, ou "" quando nenhuma fonte existe.
//
// Ordem: FFX_TESTDATA_ROOT (explícito) → data/steam (árvore já extraída) →
// data/ (raiz plana) → extração do container .vbf/PSARC para o cache.
func Root() string {
	resolveOnce.Do(func() { resolvedRoot = resolve() })
	return resolvedRoot
}

// Available informa se há fixture utilizável neste ambiente.
func Available() bool { return Root() != "" }

// RequireTree é o Require de UMA árvore de jogo ("FFX"/"FFX-2"): é o que os
// testes que leem binários de uma versão específica precisam — a raiz pode
// ter o wrapper legado (testdata/ffx/FFX/binary) ou ser plana (data/steam).
func RequireTree(t interface {
	Skipf(format string, args ...any)
	Helper()
}, game string) string {
	t.Helper()
	if tree := Tree(game); tree != "" {
		return tree
	}
	t.Skipf("fixtures de %s indisponíveis: aponte %s ou extraia o container (veja AGENTS.md, \"Fixtures de teste\")", game, RootEnv)
	return ""
}

// Tree devolve a raiz da árvore de UM jogo ("FFX", "FFX-2", "ffx", "ffx2").
// Aceita os dois layouts: com wrapper (testdata/ffx/FFX/binary) e plano
// (data/steam, que tem os dois jogos na mesma raiz).
func Tree(game string) string {
	root := Root()
	if root == "" {
		return ""
	}
	game = canonicalGame(game)
	for _, wrapper := range []string{
		filepath.Join(root, game, "binary"),
		filepath.Join(root, game),
	} {
		if isDir(wrapper) {
			return wrapper
		}
	}
	if isGameTree(root) {
		return root
	}
	return root
}

// Path monta um caminho dentro da árvore do jogo. Os dois primeiros
// elementos do layout legado ("FFX"/"FFX-2" e "binary") são o WRAPPER dos
// testes históricos e são ignorados na resolução — a árvore local já é plana.
func Path(parts ...string) string {
	root := Root()
	rest := stripWrapper(parts)
	if root == "" {
		return filepath.Join(rest...)
	}
	game := ""
	if len(parts) > 0 {
		game = canonicalGame(parts[0])
	}
	if game == "" {
		return filepath.Join(append([]string{root}, rest...)...)
	}
	return filepath.Join(append([]string{Tree(game)}, rest...)...)
}

// RepoRoot sobe a partir deste arquivo até achar o go.mod do monorepo.
func RepoRoot() string {
	dir := filepath.Dir(currentFilePath())
	for {
		if isFile(filepath.Join(dir, "go.mod")) {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// AppDataDir devolve a pasta de dados extraídos do app FFX no monorepo
// (apps/ffx/bin/data).
func AppDataDir() string {
	for _, candidate := range AppDataDirs() {
		if isDir(candidate) {
			return candidate
		}
	}
	return ""
}

// AppDataDirs devolve os candidatos de dados extraídos do app FFX no monorepo
// (build/bin/data primeiro, bin/data depois).
func AppDataDirs() []string {
	root := RepoRoot()
	return []string{
		filepath.Join(root, "apps", "ffx", "build", "bin", "data"),
		filepath.Join(root, "apps", "ffx", "bin", "data"),
	}
}

func platformDataDir(platform common.Platform) string {
	base := AppDataDir()
	if base == "" {
		return ""
	}
	dir := filepath.Join(base, platform.String())
	if isGameTree(dir) {
		return dir
	}
	return ""
}

// --- resolução -------------------------------------------------------

func resolve() string {
	if env := strings.TrimSpace(os.Getenv(RootEnv)); env != "" {
		return env
	}
	// data/steam e as demais plataformas já extraídas — complementadas por
	// populate (lista embutida + containers disponíveis) quando houver
	// container: a árvore de teste passa a ter os binários PRISTINE da lista,
	// não só "o que o app extraiu por ali".
	for _, platform := range []common.Platform{
		common.PlatformSteam, common.PlatformPS3, common.PlatformPS4, common.PlatformNSW,
	} {
		if dir := platformDataDir(platform); dir != "" {
			complementTree(platform, dir)
			return dir
		}
	}
	// Fallback /data: a raiz plana (layout anterior à separação por
	// plataforma), que ainda existe em instalações antigas. O conteúdo é o da
	// referência steam.
	if base := AppDataDir(); base != "" && isGameTree(base) {
		complementTree(common.PlatformSteam, base)
		return base
	}
	// Último recurso: extrair do container.
	if strings.TrimSpace(os.Getenv(NoExtractEnv)) == "" {
		if root := extractFromContainers(); root != "" {
			return root
		}
	}
	return ""
}

// complementTree completa dir com o que falta da lista CONGELADA da
// plataforma, lendo dos containers disponíveis — o mesmo populate do app
// (Arquivo ▸ Popular dados…): por complemento, arquivo pristine (tamanho+hash)
// é pulado sem tocar na fonte, corrompido é reparado e fonte com hash
// divergente (container com tradução inserida) é recusada. Nunca limpa
// extras.
//
// A verificação de entrada é por TAMANHO (barata: um stat por entrada da
// lista): se todos os arquivos existem com o tamanho esperado, a árvore está
// completa e nada é lido dos containers nem gravado — só com lacuna o
// populate por hash roda. A reparação completa por hash (mesmo tamanho
// corrompido) continua sendo a do menu do app; em teste o gate por tamanho
// mantém a suíte rápida.
//
// Fontes de container: FFX_CONTAINER_ROOT/FFX_GAME_EXE (CandidateRoots) + as
// localizações do config do app (<bin>/config/config.json — GameExeLocation
// do Steam, dumps PS3/PS4). Sem container disponível o populate falha e a
// árvore segue como está — os testes dependentes de arquivo específico pulam
// sozinhos (regra do repo: nunca falhar por fixture ausente).
//
// FFX_TESTDATA_NO_EXTRACT desliga também o complemento (é a mesma classe de
// operação: container → disco); FFX_TESTDATA_POPULATE=0 desliga só o
// complemento. `roots` limita a busca de containers (vazio = CandidateRoots +
// config do app); os testes injetam uma pasta para garantir que nenhum
// container real é tocado.
func complementTree(platform common.Platform, dir string, roots ...string) {
	if strings.TrimSpace(os.Getenv(NoExtractEnv)) != "" {
		return
	}
	if strings.TrimSpace(os.Getenv(PopulateEnv)) == "0" {
		return
	}
	entries, err := populate.LoadList(platform)
	if err != nil || len(entries) == 0 {
		return
	}
	gaps := 0
	for _, e := range entries {
		st, serr := os.Stat(filepath.Join(dir, filepath.FromSlash(e.Rel)))
		if serr != nil || st.IsDir() || uint64(st.Size()) != e.Size {
			gaps++
			if gaps > 8 {
				break // amostra: já há lacuna, não é preciso varrer a lista toda
			}
		}
	}
	if gaps == 0 {
		return // árvore completa pelo tamanho: nada a popular
	}
	env := common.NewEnv(common.EnvConfig{Platform: platform})
	if len(roots) == 0 {
		roots = populate.CandidateRoots(env, platform)
		roots = append(roots, appConfigContainerRoots()...)
	}
	_, _ = populate.PopulateList(env, platform, dir, populate.ListOptions{Roots: roots})
}

// appConfigContainerRoots lê o config do app FFX (<pasta-do-bin>/config/
// config.json — gitignored, é o estado local do app) e devolve as pastas dos
// containers que ele configura: o diretório do GameExeLocation (Steam: a
// pasta do exe e o data/ ao lado têm os .vbf) e cada localização de plataforma
// (dumps PS3/PS4). O populate do app usa as mesmas fontes. Sem config
// legível: nil (o complemento fica só com as envs/CandidateRoots).
func appConfigContainerRoots() []string {
	return appConfigContainerRootsFor(AppDataDirs())
}

// appConfigContainerRootsFor é appConfigContainerRoots com as pastas de data
// injetáveis (testes): o config é procurado em <pasta-do-bin>/config/
// config.json de cada candidato.
func appConfigContainerRootsFor(dataDirs []string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(p string) {
		p = strings.TrimSpace(p)
		if p == "" {
			return
		}
		if st, err := os.Stat(p); err != nil || !st.IsDir() {
			return
		}
		key := strings.ToLower(filepath.Clean(p))
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, p)
	}
	for _, dataDir := range dataDirs {
		cfgPath := filepath.Join(filepath.Dir(dataDir), "config", "config.json")
		data, err := os.ReadFile(cfgPath)
		if err != nil {
			continue
		}
		var cfg struct {
			Locations       map[string]string `json:"Locations"`
			GameExeLocation string            `json:"GameExeLocation"`
		}
		if json.Unmarshal(data, &cfg) != nil {
			continue
		}
		// O exe do jogo fica DENTRO da pasta varrida pelo populate
		// (containerDirs olha a raiz e o data/ ao lado): entra a pasta do exe.
		add(filepath.Dir(cfg.GameExeLocation))
		for _, loc := range cfg.Locations {
			add(loc)
		}
		// NÃO há break: todos os candidatos contribuem (um config defasado em
		// build/bin não pode esconder as localizações do config atual de
		// bin/config). O dedupe por pasta evita repetição.
	}
	return out
}

// extractFromContainers materializa a árvore de texto do container num
// diretório de cache e devolve a raiz ("" quando não há container ou a
// extração não produz nada de útil).
//
// Só as árvores de TEXTO são extraídas (ffx_ps2, ffx_data, ffx-2_data): o
// resto do container é áudio/vídeo/textura, que nenhum teste de texto lê.
func extractFromContainers() string {
	// O cache mora ao lado dos dados do app quando eles existem; num clone
	// limpo (sem apps/ffx/bin/data) cai no temporário do sistema — a
	// extração continua disponível para quem aponta um container.
	cache := filepath.Join(AppDataDir(), ".fixtures")
	if AppDataDir() == "" {
		cache = filepath.Join(os.TempDir(), "ffx-fixtures")
	}

	// PSARC (PS3/PS4) traz as DUAS árvores no mesmo conjunto: uma extração
	// plana resolve os dois jogos.
	for _, platform := range []common.Platform{common.PlatformPS3, common.PlatformPS4} {
		env := common.NewEnv(common.EnvConfig{Platform: platform})
		srcs := populate.FindSources(env, platform)
		for _, src := range srcs {
			dest := filepath.Join(cache, "psarc-"+sourceKey(src))
			if isGameTree(dest) {
				return dest
			}
			if _, err := populate.Populate(env, platform, dest, populate.Options{
				Roots:        sourceRoots(src),
				Prefix:       "",
				SkipExisting: true,
			}); err != nil {
				continue
			}
			if isGameTree(dest) {
				return dest
			}
		}
	}

	// .vbf do Steam: um container por jogo, então um destino por jogo.
	root := filepath.Join(cache, "vbf")
	anyOK := false
	steamEnv := common.NewEnv(common.EnvConfig{Platform: common.PlatformSteam})
	for _, src := range populate.FindSources(steamEnv, common.PlatformSteam) {
		game := gameOfContainer(src.Paths[0])
		if game == "" {
			continue
		}
		dest := filepath.Join(root, game)
		if isGameTree(dest) {
			anyOK = true
			continue
		}
		if _, err := populate.Populate(steamEnv, common.PlatformSteam, dest, populate.Options{
			Roots:        sourceRoots(src),
			SkipExisting: true,
		}); err != nil {
			continue
		}
		if isGameTree(dest) {
			anyOK = true
		}
	}
	if anyOK {
		return root
	}
	return ""
}

// sourceRoots devolve as pastas que a busca deve varrer para reencontrar a
// fonte (a extração não guarda o Source).
func sourceRoots(src populate.Source) []string {
	if len(src.Paths) == 0 {
		return nil
	}
	return []string{filepath.Dir(src.Paths[0])}
}

// gameOfContainer adivinha o jogo pelo nome do container.
func gameOfContainer(path string) string {
	base := strings.ToLower(filepath.Base(path))
	switch {
	case strings.Contains(base, "ffx-2"), strings.Contains(base, "ffx2"):
		return "FFX-2"
	case strings.Contains(base, "ffx"):
		return "FFX"
	}
	return ""
}

// sourceKey é um identificador estável da fonte (para o cache não se perder
// entre execuções e nem reextrair o mesmo container).
func sourceKey(src populate.Source) string {
	h := sha1.New()
	for _, p := range src.Paths {
		fmt.Fprintf(h, "%s|%s|%s\n", p, fileSize(p), fileMod(p))
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
}

func fileSize(path string) string {
	st, err := os.Stat(path)
	if err != nil {
		return "0"
	}
	return strconv.FormatInt(st.Size(), 10)
}

func fileMod(path string) string {
	st, err := os.Stat(path)
	if err != nil {
		return "0"
	}
	return strconv.FormatInt(st.ModTime().UnixNano(), 10)
}

// --- utilidades ------------------------------------------------------

// canonicalGame normaliza "ffx"/"FFX"/"FFX-2"/"ffx2" para "FFX"/"FFX-2".
func canonicalGame(game string) string {
	switch strings.ToLower(strings.TrimSpace(game)) {
	case "ffx":
		return "FFX"
	case "ffx-2", "ffx2":
		return "FFX-2"
	}
	return ""
}

// stripWrapper remove os elementos de wrapper do layout legado.
func stripWrapper(parts []string) []string {
	out := append([]string(nil), parts...)
	if len(out) > 0 && canonicalGame(out[0]) != "" {
		out = out[1:]
		if len(out) > 0 && strings.EqualFold(out[0], "binary") {
			out = out[1:]
		}
	}
	return out
}

// isGameTree informa se dir tem os arquivos de alguma árvore de jogo.
func isGameTree(dir string) bool {
	if dir == "" || !isDir(dir) {
		return false
	}
	for _, name := range gameTrees {
		if isDir(filepath.Join(dir, name)) {
			return true
		}
	}
	return false
}

func isDir(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}

func isFile(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

// currentFilePath devolve o caminho deste arquivo em tempo de execução.
func currentFilePath() string {
	_, filename, _, ok := runtime.Caller(1)
	if !ok {
		return ""
	}
	return filename
}
