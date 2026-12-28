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
	"io"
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
	t.Skipf("fixtures de %s indisponíveis.\n"+
		"Fontes aceitas (em ambiente limpo, sem /data nem container, os testes pulam):\n"+
		"  - Binários extraídos: apps/ffx/bin/data/<plataforma> ou FFX_TESTDATA_ROOT.\n"+
		"  - Containers: .vbf (Steam) / dumps PS3/PS4, descobertos por FFX_CONTAINER_ROOT, "+
		"FFX_GAME_EXE ou pelo config de cada app (apps/<app>/bin/config/config.json: "+
		"GameExeLocation e Locations).\n"+
		"Veja AGENTS.md, \"Fixtures de teste\". (env: %s)", game, RootEnv)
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

// TestdataDir devolve a pasta de fixtures persistente do repositório
// (testdata/ffx). É onde Ensure() materializa os dados de jogo para que a
// árvore continue funcional em clones limpos, sem depender de containers a
// cada execução. Os binários continuam gitignored; só o código de teste é
// versionado.
func TestdataDir() string {
	return filepath.Join(RepoRoot(), "testdata", "ffx")
}

// --- test.config.json: cache de caminhos válidos para os testes -----------

// TestConfig é o cache persistente (testdata/test.config.json) dos caminhos
// de dados e containers que funcionaram. Enquanto forem válidos, não é
// atualizado; se algum quebrar, é re-descoberto e regravado (só o que
// quebrou). O usuário pode editar manualmente.
type TestConfig struct {
	DataDir        string   `json:"DataDir"`
	ContainerRoots []string `json:"ContainerRoots"`
}

// TestConfigPath devolve o caminho do cache (testdata/test.config.json).
func TestConfigPath() string {
	return filepath.Join(RepoRoot(), "testdata", "test.config.json")
}

func loadTestConfig() TestConfig {
	data, err := os.ReadFile(TestConfigPath())
	if err != nil {
		return TestConfig{}
	}
	var c TestConfig
	_ = json.Unmarshal(data, &c)
	return c
}

func saveTestConfig(c TestConfig) {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(TestConfigPath(), data, 0644)
}

func testConfigEqual(a, b TestConfig) bool {
	if a.DataDir != b.DataDir {
		return false
	}
	if len(a.ContainerRoots) != len(b.ContainerRoots) {
		return false
	}
	for i := range a.ContainerRoots {
		if a.ContainerRoots[i] != b.ContainerRoots[i] {
			return false
		}
	}
	return true
}

// EnsureTestConfig valida o cache e re-descobre apenas o que estiver inválido,
// persistindo só se houve mudança. Retorna o cache resultante.
func EnsureTestConfig() TestConfig {
	c := loadTestConfig()
	// Valida DataDir.
	if c.DataDir != "" && !isDir(c.DataDir) {
		c.DataDir = ""
	}
	// Valida ContainerRoots.
	validRoots := []string{}
	allValid := true
	if len(c.ContainerRoots) == 0 {
		allValid = false
	}
	for _, r := range c.ContainerRoots {
		if isDir(r) {
			validRoots = append(validRoots, r)
		} else {
			allValid = false
		}
	}
	// Se tudo válido e não vazio, não redescobre nem regrava.
	if allValid && c.DataDir != "" && isDir(c.DataDir) {
		return c
	}
	// Descobre DataDir se faltar.
	if c.DataDir == "" {
		if d := AppDataDir(); d != "" && isDir(d) {
			c.DataDir = d
		}
	}
	// Descobre container roots faltantes a partir do config de cada app + env.
	seen := map[string]bool{}
	for _, r := range validRoots {
		seen[strings.ToLower(filepath.Clean(r))] = true
	}
	discovered := appConfigContainerRootsFor(AppDataDirs())
	for _, p := range []common.Platform{common.PlatformSteam, common.PlatformPS3, common.PlatformPS4, common.PlatformNSW} {
		for _, r := range populate.CandidateRoots(common.NewEnv(common.EnvConfig{Platform: p}), p) {
			discovered = append(discovered, r)
		}
	}
	changed := len(validRoots) != len(c.ContainerRoots) || c.DataDir != loadTestConfig().DataDir
	for _, r := range discovered {
		if !isDir(r) {
			continue
		}
		key := strings.ToLower(filepath.Clean(r))
		if seen[key] {
			continue
		}
		seen[key] = true
		validRoots = append(validRoots, r)
		changed = true
	}
	c.ContainerRoots = validRoots
	// Persiste só se mudou.
	old := loadTestConfig()
	if changed || !testConfigEqual(c, old) {
		saveTestConfig(c)
	}
	return c
}

// hasWrapperTree informa se dir tem a árvore de jogo no layout "wrapper"
// (FFX/binary e/ou FFX-2/binary), usado pelos fixtures históricos.
func hasWrapperTree(dir string) bool {
	if dir == "" || !isDir(dir) {
		return false
	}
	for _, game := range []string{"FFX", "FFX-2"} {
		if isGameTree(filepath.Join(dir, game, "binary")) {
			return true
		}
		if isGameTree(filepath.Join(dir, game)) {
			return true
		}
	}
	return false
}

func platformDataDir(platform common.Platform) string {
	return platformDataDirFor(AppDataDir(), platform)
}

func platformDataDirFor(base string, platform common.Platform) string {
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
	// Antes de procurar fontes: garante que a árvore persistente de testdata
	// esteja materializada (local-first; container só se faltar). Best-effort:
	// falha de container não aborta a resolução.
	_ = Ensure()
	// test.config.json pode apontar um DataDir válido (cache): usa antes de
	// procurar no app.
	if c := EnsureTestConfig(); c.DataDir != "" && isDir(c.DataDir) {
		for _, platform := range []common.Platform{
			common.PlatformSteam, common.PlatformPS3, common.PlatformPS4, common.PlatformNSW,
		} {
			if dir := platformDataDirFor(c.DataDir, platform); dir != "" {
				complementTree(platform, dir)
				return dir
			}
		}
		if isGameTree(c.DataDir) {
			complementTree(common.PlatformSteam, c.DataDir)
			return c.DataDir
		}
	}
	// testdata/ffx persistente (wrapper ou plano) — preferida quando presente,
	// para que clones que já popularam a pasta não reabram containers.
	if td := TestdataDir(); isGameTree(td) {
		complementTree(common.PlatformSteam, td)
		return td
	}
	if td := TestdataDir(); hasWrapperTree(td) {
		return td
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

// appConfigContainerRoots devolve as pastas dos containers, preferindo o cache
// test.config.json (validado; re-descoberto só se algo quebrou) e caindo no
// config de cada app + env quando necessário. É o que complementTree usa.
func appConfigContainerRoots() []string {
	c := EnsureTestConfig()
	out := []string{}
	for _, r := range c.ContainerRoots {
		if isDir(r) {
			out = append(out, r)
		}
	}
	if len(out) == 0 {
		// fallback direto (sem cache) para não perder a descoberta
		out = appConfigContainerRootsFor(AppDataDirs())
	}
	return out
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

// --- Ensure: materializa testdata/ffx de forma persistente -----------------

var (
	ensureMu   sync.Mutex
	ensureDone bool
)

// Ensure materializa a árvore de fixtures em TestdataDir() a partir das fontes
// disponíveis (cópia de apps/ffx/bin/data primeiro; extração de containers em
// último caso), sem deletar nada do que já existe. Idempotente e local-first:
// se a árvore já estiver completa (verificação por existência das pastas de
// jogo), retorna sem abrir nenhum container.
//
// Pensado para ser chamado no BeforeAll das suites (Ginkgo: BeforeAll(func() {
// fixtures.Ensure() })) ou, indiretamente, por fixtures.Root(). Falhas de
// container são reportadas no retorno, mas não interrompem a resolução — os
// testes dependentes de dados pulam sozinhos.
func Ensure() error {
	ensureMu.Lock()
	defer ensureMu.Unlock()
	if ensureDone && isFixtureTreeReady(TestdataDir()) {
		return nil
	}
	err := doEnsure()
	if isFixtureTreeReady(TestdataDir()) {
		ensureDone = true
	}
	return err
}

// isFixtureTreeReady faz a checagem LOCAL (barata): existe pelo menos uma
// árvore de jogo em dir, no layout plano ou wrapper, sem tocar em containers.
func isFixtureTreeReady(dir string) bool {
	if dir == "" || !isDir(dir) {
		return false
	}
	if isGameTree(dir) {
		return true
	}
	return hasWrapperTree(dir)
}

// doEnsure executa a materialização não-destrutiva.
func doEnsure() error {
	target := TestdataDir()
	if err := os.MkdirAll(target, 0755); err != nil {
		return err
	}
	if isFixtureTreeReady(target) {
		// complementa lacunas de tamanho sem container quando possível
		complementTree(common.PlatformSteam, target)
		if isFixtureTreeReady(target) {
			return nil
		}
	}
	// 1) Copiar de data/ do app (sem abrir container).
	for _, src := range AppDataDirs() {
		if !isDir(src) {
			continue
		}
		if isGameTree(src) {
			if err := copyTree(src, target); err != nil {
				return err
			}
		} else {
			for _, platform := range []common.Platform{
				common.PlatformSteam, common.PlatformPS3, common.PlatformPS4, common.PlatformNSW,
			} {
				pdir := filepath.Join(src, platform.String())
				if isGameTree(pdir) {
					if err := copyTree(pdir, target); err != nil {
						return err
					}
				}
			}
		}
		if isFixtureTreeReady(target) {
			break
		}
	}
	if isFixtureTreeReady(target) {
		complementTree(common.PlatformSteam, target)
		return nil
	}
	// 2) Extrair de containers (último recurso), persistindo em target.
	if strings.TrimSpace(os.Getenv(NoExtractEnv)) == "" {
		if extractInto(target) {
			complementTree(common.PlatformSteam, target)
			return nil
		}
	}
	complementTree(common.PlatformSteam, target)
	if isFixtureTreeReady(target) {
		return nil
	}
	return fmt.Errorf("fixtures: nenhuma fonte disponível para popular %s.\n" +
		"Em ambiente limpo (sem dados em /data e sem containers) os testes de dados são pulados.\n" +
		"Para tornar a pasta funcional, forneça UMA das fontes abaixo:\n" +
		"  1) Binários já extraídos: coloque a árvore do jogo em apps/ffx/bin/data/<plataforma> " +
		"(steam/ps3/ps4/nsw), aponte FFX_TESTDATA_ROOT, ou edite testdata/test.config.json (DataDir).\n" +
		"  2) Containers do jogo: os .vbf (Steam) e/ou dumps PS3/PS4 precisam estar acessíveis. " +
		"Eles são descobertos (nesta ordem): env FFX_CONTAINER_ROOT / FFX_GAME_EXE; " +
		"e o config de cada app em apps/<app>/bin/config/config.json (campos GameExeLocation " +
		"e Locations) — ou seja, configure os caminhos no diálogo de Configuração de cada app " +
		"(FFX/FF13) e rode-o uma vez para gravar o config; também via CandidateRoots.\n" +
		"Desligar: FFX_TESTDATA_NO_EXTRACT=1 (não extrai) ou FFX_TESTDATA_POPULATE=0 (só desliga o complemento).", target)
}

// copyTree copia recursivamente src → dst, pulando arquivos já existentes
// (não-destrutivo). Erros de arquivo individual são ignorados (best-effort).
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, rerr := filepath.Rel(src, path)
		if rerr != nil || rel == "." {
			return nil
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			_ = os.MkdirAll(target, 0755)
			return nil
		}
		if _, serr := os.Stat(target); serr == nil {
			return nil // já existe: não sobrescreve
		}
		_ = os.MkdirAll(filepath.Dir(target), 0755)
		in, ierr := os.Open(path)
		if ierr != nil {
			return nil
		}
		defer in.Close()
		out, oerr := os.Create(target)
		if oerr != nil {
			return nil
		}
		_, _ = io.Copy(out, in)
		out.Close()
		return nil
	})
}

// extractInto materializa a árvore de texto do container em dest e informa
// se produziu uma árvore de jogo utilizável. Não-destrutivo (SkipExisting).
func extractInto(dest string) bool {
	if err := os.MkdirAll(dest, 0755); err != nil {
		return false
	}
	anyOK := false
	// PSARC (PS3/PS4): extração plana (ambos os jogos na mesma raiz).
	for _, platform := range []common.Platform{common.PlatformPS3, common.PlatformPS4} {
		env := common.NewEnv(common.EnvConfig{Platform: platform})
		srcs := populate.FindSources(env, platform)
		for _, src := range srcs {
			if isGameTree(dest) {
				anyOK = true
				continue
			}
			if _, err := populate.Populate(env, platform, dest, populate.Options{
				Roots:        sourceRoots(src),
				Prefix:       "",
				SkipExisting: true,
			}); err != nil {
				continue
			}
			if isGameTree(dest) || hasWrapperTree(dest) {
				anyOK = true
			}
		}
	}
	// .vbf do Steam: um container por jogo → subpasta por jogo (wrapper).
	steamEnv := common.NewEnv(common.EnvConfig{Platform: common.PlatformSteam})
	steamRoot := filepath.Join(dest, "vbf")
	for _, src := range populate.FindSources(steamEnv, common.PlatformSteam) {
		game := gameOfContainer(src.Paths[0])
		if game == "" {
			continue
		}
		gameDest := filepath.Join(steamRoot, game)
		if isGameTree(gameDest) {
			anyOK = true
			continue
		}
		if _, err := populate.Populate(steamEnv, common.PlatformSteam, gameDest, populate.Options{
			Roots:        sourceRoots(src),
			SkipExisting: true,
		}); err != nil {
			continue
		}
		if isGameTree(gameDest) {
			anyOK = true
		}
	}
	if anyOK && isGameTree(steamRoot) == false && hasWrapperTree(steamRoot) {
		// move vbf/* up? Mantém wrapper; Root()/Tree() lidam com FFX/FFX-2.
		_ = steamRoot
	}
	// Se a extração steam criou vbf/ com jogos, considera o dest utilizável
	// via wrapper (vbf/FFX, vbf/FFX-2).
	if hasWrapperTree(steamRoot) {
		// expõe como testdata/ffx/vbf (wrapper) — Root() via hasWrapperTree já
		// cobre testdata/ffx? não: hasWrapperTree(testdata/ffx) checa FFX/binary.
		// Copia os jogos para o nível do dest para ficar "funcional" sem vbf/.
		for _, game := range []string{"FFX", "FFX-2"} {
			srcGame := filepath.Join(steamRoot, game)
			dstGame := filepath.Join(dest, game)
			if isGameTree(srcGame) && !isDir(dstGame) {
				_ = os.Rename(srcGame, dstGame)
			}
		}
		anyOK = true
	}
	return anyOK || isFixtureTreeReady(dest)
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
	if err := os.MkdirAll(cache, 0755); err != nil {
		return ""
	}
	if extractInto(cache) {
		// Preferir um subdiretório utilizável.
		if isGameTree(cache) {
			return cache
		}
		if hasWrapperTree(cache) {
			return cache
		}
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
