// Command ff13data limpa a árvore data/partN do app FF13 para o formato de
// leitura atual (unidades "<dir>/<base>_<lang>.ztr|.bin"):
//
//   - move os textos de nome de zona que ficaram em local inválido
//     (zone/<z>/txtres/zone/<z2>/...) para o caminho interno correto
//     (txtres/zone/<z2>/...), completando os idiomas das unidades;
//   - remove repetições byte a byte: cópias da mesma unidade em zonas
//     não-donas e cópias de zona que duplicam o conteúdo global;
//   - remove unidades sem "_us" (o leitor as ignora);
//   - remove unidades 100% vazias (todos os idiomas sem linhas);
//   - remove do part2/part3 o que a árvore /data não mostra e não é imagem
//     (mot, event/schedule, btscene, ac, sys, scene, db sem ZTR...).
//
// O padrão é -dry-run. Use -apply para executar; um manifesto com todas as
// ações (caminho, tamanho, hash, motivo) é gravado em <root>/_cleanup.
//
// Uso:
//
//	go run ./scripts/ff13data                 # simula as três parts
//	go run ./scripts/ff13data -part part1     # simula só a part1
//	go run ./scripts/ff13data -apply          # executa
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"ffresources/internal/families/white/codecs/ztr"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service"
)

// action registra uma alteração planejada/executada.
type action struct {
	Op     string `json:"op"` // move | delete
	Part   string `json:"part"`
	Rel    string `json:"rel"`
	To     string `json:"to,omitempty"`
	Reason string `json:"reason"`
	Size   int64  `json:"size,omitempty"`
	Hash   string `json:"hash,omitempty"`
}

// vfile é um arquivo no estado lógico (pós-move, antes de apagar).
type vfile struct {
	rel     string
	abs     string
	size    int64
	text    bool
	dir     string
	base    string
	lang    string
	hash    string
	hashed  bool
	moved   bool
	deleted bool
}

func (f *vfile) sha() string {
	if !f.hashed {
		f.hash = sha256File(f.abs)
		f.hashed = true
	}
	return f.hash
}

func sha256File(p string) string {
	raw, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// plan é o estado de UMA part.
type plan struct {
	part    string
	dir     string
	files   map[string]*vfile // rel -> arquivo (texto e não-texto)
	texts   []*vfile
	others  []*vfile
	moves   []action
	deletes []action
}

func main() {
	var (
		root    = flag.String("root", "apps/ff13/bin/data", "raiz de data/ (contém partN e mods/)")
		part    = flag.String("part", "all", "part1, part2, part3 ou all")
		apply   = flag.Bool("apply", false, "executa (padrão: simula)")
		verbose = flag.Bool("verbose", false, "lista cada ação planejada")
	)
	flag.Parse()
	dryRun := !*apply

	partsToRun := []string{"part1", "part2", "part3"}
	if strings.ToLower(*part) != "all" {
		partsToRun = []string{config.NormalizePart(*part)}
	}

	all := make([]*plan, 0, len(partsToRun))
	for _, id := range partsToRun {
		p, err := newPlan(*root, id)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ff13data %s: %v\n", id, err)
			os.Exit(1)
		}
		p.build()
		all = append(all, p)
	}

	if dryRun {
		fmt.Println("modo: dry-run (simulação)")
	} else {
		fmt.Println("modo: apply (executando)")
	}
	fmt.Println()
	for _, p := range all {
		p.report()
		if *verbose {
			p.listActions()
		}
	}

	if dryRun {
		fmt.Println("nada foi alterado (use -apply para executar).")
		return
	}

	manifest := map[string]any{
		"root":    *root,
		"time":    time.Now().Format(time.RFC3339),
		"applied": true,
		"parts":   map[string]any{},
	}
	for _, p := range all {
		if err := p.applyActions(); err != nil {
			fmt.Fprintf(os.Stderr, "ff13data %s: %v\n", p.part, err)
			os.Exit(1)
		}
		manifest["parts"].(map[string]any)[p.part] = map[string]any{
			"moves":   p.moves,
			"deletes": p.deletes,
		}
	}
	if err := writeManifest(*root, manifest); err != nil {
		fmt.Fprintf(os.Stderr, "ff13data: gravando manifesto: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("limpeza aplicada.")
}

// newPlan lê a árvore da part.
func newPlan(root, part string) (*plan, error) {
	dir := filepath.Join(root, part)
	if _, err := os.Stat(dir); err != nil {
		return nil, fmt.Errorf("data/%s ausente: %w", part, err)
	}
	p := &plan{part: part, dir: dir, files: map[string]*vfile{}}
	err := filepath.WalkDir(dir, func(abs string, d fs.DirEntry, err error) error {
		if err != nil || d == nil {
			return err
		}
		rel, rerr := filepath.Rel(dir, abs)
		if rerr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			// Os índices não fazem parte da árvore /data (grupo Filelist).
			if rel == "filelist" {
				return fs.SkipDir
			}
			return nil
		}
		return p.addFile(rel, abs, d)
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(p.texts, func(i, j int) bool { return p.texts[i].rel < p.texts[j].rel })
	sort.Slice(p.others, func(i, j int) bool { return p.others[i].rel < p.others[j].rel })
	return p, nil
}

func (p *plan) addFile(rel, abs string, d fs.DirEntry) error {
	info, err := d.Info()
	if err != nil {
		return nil
	}
	f := &vfile{rel: rel, abs: abs, size: info.Size()}
	_, isText := service.DetectContainer(abs, rel)
	if isText {
		f.text = true
		f.dir, f.base, f.lang = splitUnit(rel)
		p.texts = append(p.texts, f)
	} else {
		p.others = append(p.others, f)
	}
	p.files[rel] = f
	return nil
}

// splitUnit separa diretório, nome-base e idioma de um arquivo de texto.
func splitUnit(rel string) (dir, base, lang string) {
	dir, file := service.SplitRel(rel)
	base, lang = service.ParseUnitFileName(file)
	return dir, base, lang
}

func (p *plan) build() {
	p.planZoneNameMoves()
	p.planCrossZoneDupes()
	p.planGlobalDupes()
	p.planNoPrimary()
	p.planEmptyUnits()
	p.planOutOfScope()
}

// ---- 1. nomes de zona em caminho aninhado ----

// planZoneNameMoves move zone/<z>/txtres/zone/<z2>/... para txtres/zone/<z2>/...
// Processa primeiro as cópias da própria zona dona (z == z2) para que elas
// ganhem a corrida em caso de conteúdo divergente.
func (p *plan) planZoneNameMoves() {
	type cand struct {
		f         *vfile
		to, z, z2 string
	}
	var list []cand
	for _, f := range p.texts {
		segs := strings.Split(f.rel, "/")
		if len(segs) < 6 || segs[0] != "zone" || segs[2] != "txtres" || segs[3] != "zone" {
			continue
		}
		z, z2 := segs[1], segs[4]
		to := "txtres/" + strings.Join(segs[3:], "/")
		list = append(list, cand{f: f, to: to, z: z, z2: z2})
	}
	sort.SliceStable(list, func(i, j int) bool {
		oi, oj := list[i].z == list[i].z2, list[j].z == list[j].z2
		if oi != oj {
			return oi
		}
		return list[i].f.rel < list[j].f.rel
	})
	for _, c := range list {
		if c.f.deleted || p.files[c.f.rel] == nil {
			continue
		}
		if dst := p.files[c.to]; dst != nil {
			if dst.sha() == c.f.sha() {
				p.delete(c.f, "cópia idêntica de "+c.to)
				continue
			}
			if c.z == c.z2 {
				// A cópia da zona dona vence: o destino veio de outra zona.
				p.delete(dst, "cópia de "+c.to+" veio de zona errada ("+c.z+", dona "+c.z2+")")
			} else {
				p.noteConflict(c.to, c.f.rel, "conteúdo difere do destino existente")
				continue
			}
		}
		p.move(c.f, c.to, "zona aninhada: "+c.z+"→"+c.z2)
	}
}

// ---- 2. repetição da mesma unidade em zonas diferentes ----

var unitPrefix = regexp.MustCompile(`^(?:ev|ac)_([a-z]{4})_`)

type unitRef struct {
	lang string
	f    *vfile
}

// zoneUnits agrupa as unidades de zona por local (zone).
func (p *plan) zoneUnits() map[string]map[string]map[string]unitRef {
	// grupo -> zona -> idioma -> arquivo
	out := map[string]map[string]map[string]unitRef{}
	for _, f := range p.texts {
		if f.deleted || !strings.HasPrefix(f.dir, "zone/") {
			continue
		}
		zone, rest := splitZone(f.dir)
		if zone == "" {
			continue
		}
		key := rest + "|" + f.base
		if out[key] == nil {
			out[key] = map[string]map[string]unitRef{}
		}
		if out[key][zone] == nil {
			out[key][zone] = map[string]unitRef{}
		}
		out[key][zone][f.lang] = unitRef{lang: f.lang, f: f}
	}
	return out
}

// splitZone separa "zone/z004/txtres/event/ev_x" em ("z004","txtres/event/ev_x").
func splitZone(dir string) (zone, rest string) {
	dir = strings.TrimPrefix(dir, "zone/")
	i := strings.Index(dir, "/")
	if i < 0 {
		return "", ""
	}
	return dir[:i], dir[i+1:]
}

// ownerVotes conta, por prefixo de 4 letras, quantas unidades cada zona tem.
func (p *plan) ownerVotes() map[string]map[string]int {
	votes := map[string]map[string]int{}
	seen := map[string]bool{}
	for _, f := range p.texts {
		if f.deleted || !strings.HasPrefix(f.dir, "zone/") {
			continue
		}
		zone, rest := splitZone(f.dir)
		if zone == "" {
			continue
		}
		key := zone + "|" + rest + "|" + f.base
		if seen[key] {
			continue
		}
		seen[key] = true
		prefix := zonePrefix(rest)
		if prefix == "" {
			continue
		}
		if votes[prefix] == nil {
			votes[prefix] = map[string]int{}
		}
		votes[prefix][zone]++
	}
	return votes
}

// zonePrefix extrai "hiku" de "txtres/event/ev_hiku_495".
func zonePrefix(rest string) string {
	last := path.Base(rest)
	if m := unitPrefix.FindStringSubmatch(last); m != nil {
		return m[1]
	}
	return ""
}

// planCrossZoneDupes mantém a cópia da zona dona e remove (ou funde idiomas
// faltantes de) as demais.
func (p *plan) planCrossZoneDupes() {
	votes := p.ownerVotes()
	groups := p.zoneUnits()
	keys := make([]string, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, key := range keys {
		zones := groups[key]
		if len(zones) < 2 {
			continue
		}
		rest, _ := splitUnitKey(key)
		owner := ownerZone(votes, zonePrefix(rest), zones)
		if owner == "" {
			p.noteConflict(key, "", "zona dona ambígua; mantidas as cópias")
			continue
		}
		ownerUnit := zones[owner]
		if ownerUnit == nil {
			continue
		}
		znames := make([]string, 0, len(zones))
		for z := range zones {
			znames = append(znames, z)
		}
		sort.Strings(znames)
		for _, z := range znames {
			if z == owner {
				continue
			}
			copyUnit := zones[z]
			if !p.canMerge(copyUnit, ownerUnit) {
				p.noteConflict(key, z, "conteúdo difere da cópia dona "+owner)
				continue
			}
			// Funde os idiomas que faltam na cópia dona.
			for _, ref := range copyUnit {
				if _, exists := ownerUnit[ref.lang]; exists {
					continue
				}
				to := path.Join("zone", owner, rest, filepath.Base(ref.f.rel))
				p.move(ref.f, to, "idioma "+ref.lang+" ausente na cópia dona "+owner)
				ownerUnit[ref.lang] = ref
			}
			// Remove o que sobrou da cópia.
			for _, ref := range copyUnit {
				if ref.f.deleted || ref.f.moved || p.files[ref.f.rel] == nil {
					continue
				}
				p.delete(ref.f, "cópia idêntica em zona não-dona ("+z+"; dona "+owner+")")
			}
		}
	}
}

func splitUnitKey(key string) (rest, base string) {
	i := strings.LastIndex(key, "|")
	if i < 0 {
		return key, ""
	}
	return key[:i], key[i+1:]
}

func ownerZone(votes map[string]map[string]int, prefix string, zones map[string]map[string]unitRef) string {
	if prefix != "" {
		best, bestN := "", 0
		for z, n := range votes[prefix] {
			if n > bestN || (n == bestN && (best == "" || z < best)) {
				best, bestN = z, n
			}
		}
		if best != "" {
			return best
		}
	}
	best := ""
	for z := range zones {
		if best == "" || z < best {
			best = z
		}
	}
	return best
}

func (p *plan) canMerge(copyUnit, ownerUnit map[string]unitRef) bool {
	for _, ref := range copyUnit {
		if own, ok := ownerUnit[ref.lang]; ok && own.f.sha() != ref.f.sha() {
			return false
		}
	}
	return true
}

// ---- 3. cópia de zona que repete o conteúdo global ----

// unitView separa a unidade em cópia global (raiz) e cópias por zona.
type unitView struct {
	root  map[string]*vfile
	zones map[string]map[string]*vfile
}

func (p *plan) allUnits() map[string]*unitView {
	units := map[string]*unitView{}
	get := func(key string) *unitView {
		v := units[key]
		if v == nil {
			v = &unitView{root: map[string]*vfile{}, zones: map[string]map[string]*vfile{}}
			units[key] = v
		}
		return v
	}
	for _, f := range p.texts {
		if f.deleted {
			continue
		}
		if strings.HasPrefix(f.dir, "zone/") {
			_, rest := splitZone(f.dir)
			v := get(rest + "|" + f.base)
			z := zoneOf(f.dir)
			if v.zones[z] == nil {
				v.zones[z] = map[string]*vfile{}
			}
			v.zones[z][f.lang] = f
			continue
		}
		v := get(f.dir + "|" + f.base)
		v.root[f.lang] = f
	}
	return units
}

func zoneOf(dir string) string {
	dir = strings.TrimPrefix(dir, "zone/")
	if i := strings.Index(dir, "/"); i >= 0 {
		return dir[:i]
	}
	return dir
}

func rootRel(rest, base string) string {
	if rest == "" {
		return base
	}
	return path.Join(rest, base)
}

// planGlobalDupes remove a cópia de zona quando o global já tem a mesma
// unidade com os mesmos bytes (e funde idiomas que faltem no global).
func (p *plan) planGlobalDupes() {
	units := p.allUnits()
	keys := make([]string, 0, len(units))
	for k := range units {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, key := range keys {
		u := units[key]
		if len(u.root) == 0 || len(u.zones) != 1 {
			continue
		}
		rest, base := splitUnitKey(key)
		var zone string
		var zfiles map[string]*vfile
		for z, files := range u.zones {
			zone, zfiles = z, files
		}
		if !p.canMergeFiles(zfiles, u.root) {
			p.noteConflict(rootRel(rest, base), zone, "conteúdo difere do global; mantidas as cópias")
			continue
		}
		rootDir := filepath.Dir(rootRel(rest, base))
		for lang, f := range zfiles {
			if _, exists := u.root[lang]; exists {
				continue
			}
			to := path.Join(rootDir, filepath.Base(f.rel))
			p.move(f, to, "idioma "+lang+" ausente no global")
			u.root[lang] = f
		}
		for lang, f := range zfiles {
			if f.deleted || f.moved || p.files[f.rel] == nil {
				continue
			}
			if _, exists := u.root[lang]; exists {
				p.delete(f, "cópia idêntica do texto global")
			}
		}
		_ = zone
	}
}

func (p *plan) canMergeFiles(zfiles map[string]*vfile, root map[string]*vfile) bool {
	for lang, f := range zfiles {
		if rf, ok := root[lang]; ok && rf.sha() != f.sha() {
			return false
		}
	}
	return true
}

// ---- 4. unidades sem _us ----

func (p *plan) planNoPrimary() {
	units := p.allUnits()
	keys := make([]string, 0, len(units))
	for k := range units {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, key := range keys {
		u := units[key]
		if _, ok := u.root["us"]; ok {
			continue
		}
		hasUS := false
		for _, files := range u.zones {
			if _, ok := files["us"]; ok {
				hasUS = true
			}
		}
		if hasUS {
			continue
		}
		for _, f := range u.root {
			p.delete(f, "unidade sem _us")
		}
		for _, files := range u.zones {
			for _, f := range files {
				p.delete(f, "unidade sem _us")
			}
		}
	}
}

// ---- 5. unidades 100% vazias ----

func (p *plan) planEmptyUnits() {
	units := p.allUnits()
	keys := make([]string, 0, len(units))
	for k := range units {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, key := range keys {
		u := units[key]
		var allFiles []*vfile
		for _, f := range u.root {
			allFiles = append(allFiles, f)
		}
		for _, files := range u.zones {
			for _, f := range files {
				allFiles = append(allFiles, f)
			}
		}
		if len(allFiles) == 0 {
			continue
		}
		empty := true
		for _, f := range allFiles {
			if f.deleted {
				continue
			}
			if !isEmptyTextFile(f) {
				empty = false
				break
			}
		}
		if !empty {
			continue
		}
		for _, f := range allFiles {
			if !f.deleted {
				p.delete(f, "unidade 100% vazia")
			}
		}
	}
}

// isEmptyTextFile diz se o arquivo de texto não tem linhas (o "vazio" do jogo).
// Arquivo ilegível conta como NÃO vazio (nunca apagar por dúvida).
func isEmptyTextFile(f *vfile) bool {
	raw, err := os.ReadFile(f.abs)
	if err != nil {
		return false
	}
	if strings.EqualFold(filepath.Ext(f.rel), ".bin") {
		_, data, ok := service.DetectWpdZtr(raw)
		if !ok {
			return false
		}
		raw = data
	}
	zf, err := ztr.Read(raw)
	if err != nil {
		return false
	}
	return len(zf.IDs) == 0 && len(zf.Lines) == 0
}

// ---- 6. fora do escopo (não é texto nem imagem) ----

func (p *plan) planOutOfScope() {
	all := make(map[string]bool, len(p.files))
	for rel := range p.files {
		all[rel] = true
	}
	for _, f := range p.others {
		if f.deleted || !all[f.rel] {
			continue
		}
		if keepAsImage(f.rel, all) {
			continue
		}
		p.delete(f, "fora do escopo (não é texto nem imagem)")
	}
}

// keepAsImage reproduz a regra de ImageDataEntries: imagem solta e containers
// com par .imgb; .xgr/.xfv/.trb aparecem mesmo sem par.
func keepAsImage(rel string, all map[string]bool) bool {
	switch strings.ToLower(filepath.Ext(rel)) {
	case ".dds", ".png":
		return true
	case ".imgb":
		return true
	case ".xgr", ".xfv", ".trb":
		return true
	case ".bin", ".wpd", ".wdb", ".xwb", ".xwp", ".grs":
		pair := service.ImagePairPath(rel)
		return pair != "" && all[pair]
	}
	return false
}

// ---- operações ----

func (p *plan) move(f *vfile, to, reason string) {
	if f.deleted || p.files[f.rel] == nil {
		return
	}
	to = path.Clean(to)
	p.moves = append(p.moves, action{
		Op: "move", Part: p.part, Rel: f.rel, To: to,
		Reason: reason, Size: f.size, Hash: f.sha(),
	})
	delete(p.files, f.rel)
	f.rel = to
	f.dir, f.base, f.lang = splitUnit(to)
	f.moved = true
	p.files[to] = f
}

func (p *plan) delete(f *vfile, reason string) {
	if f == nil || f.deleted {
		return
	}
	f.deleted = true
	delete(p.files, f.rel)
	a := action{Op: "delete", Part: p.part, Rel: f.rel, Reason: reason, Size: f.size}
	if f.text {
		a.Hash = f.sha()
	}
	p.deletes = append(p.deletes, a)
}

func (p *plan) noteConflict(subject, who, why string) {
	if who != "" {
		fmt.Printf("  [%s] conflito %s (%s): %s — mantido\n", p.part, subject, who, why)
		return
	}
	fmt.Printf("  [%s] conflito %s: %s — mantido\n", p.part, subject, why)
}

// ---- relatório ----

func (p *plan) report() {
	var moveBytes, delBytes int64
	reasons := map[string]int{}
	for _, a := range p.deletes {
		delBytes += a.Size
		reasons[a.Reason]++
	}
	for _, a := range p.moves {
		moveBytes += a.Size
	}
	fmt.Printf("== %s ==\n", p.part)
	fmt.Printf("  arquivos: %d (texto: %d, fora do escopo: %d)\n",
		len(p.texts)+len(p.others), len(p.texts), len(p.others))
	fmt.Printf("  mover:  %d arquivos (%.1f MB)\n", len(p.moves), float64(moveBytes)/(1<<20))
	fmt.Printf("  apagar: %d arquivos (%.1f MB)\n", len(p.deletes), float64(delBytes)/(1<<20))
	keys := make([]string, 0, len(reasons))
	for r := range reasons {
		keys = append(keys, r)
	}
	sort.Slice(keys, func(i, j int) bool {
		if reasons[keys[i]] != reasons[keys[j]] {
			return reasons[keys[i]] > reasons[keys[j]]
		}
		return keys[i] < keys[j]
	})
	for _, r := range keys {
		fmt.Printf("    - %-52s %5d\n", r, reasons[r])
	}
	fmt.Println()
}

func (p *plan) listActions() {
	for _, a := range p.moves {
		fmt.Printf("  MOVE   %-70s -> %-60s (%s)\n", a.Rel, a.To, a.Reason)
	}
	for _, a := range p.deletes {
		fmt.Printf("  DELETE %-70s (%s)\n", a.Rel, a.Reason)
	}
	fmt.Println()
}

// ---- aplicar ----
func (p *plan) applyActions() error {
	for _, a := range p.moves {
		src := filepath.Join(p.dir, filepath.FromSlash(a.Rel))
		dst := filepath.Join(p.dir, filepath.FromSlash(a.To))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return fmt.Errorf("movendo %s: %w", a.Rel, err)
		}
		if err := os.Rename(src, dst); err != nil {
			return fmt.Errorf("movendo %s -> %s: %w", a.Rel, a.To, err)
		}
	}
	for _, a := range p.deletes {
		pth := filepath.Join(p.dir, filepath.FromSlash(a.Rel))
		if err := os.Remove(pth); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("apagando %s: %w", a.Rel, err)
		}
	}
	p.pruneEmptyDirs()
	return nil
}

// pruneEmptyDirs remove diretórios vazios dentro da part (inclusive
// filelist/zone vazio), sem remover a raiz.
func (p *plan) pruneEmptyDirs() {
	var dirs []string
	_ = filepath.WalkDir(p.dir, func(abs string, d fs.DirEntry, err error) error {
		if err == nil && d != nil && d.IsDir() && abs != p.dir {
			dirs = append(dirs, abs)
		}
		return nil
	})
	sort.Slice(dirs, func(i, j int) bool { return len(dirs[i]) > len(dirs[j]) })
	for _, d := range dirs {
		_ = os.Remove(d) // só remove se estiver vazio
	}
}

func writeManifest(root string, payload map[string]any) error {
	dir := filepath.Join(root, "_cleanup")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	name := "manifest-" + time.Now().Format("20060102-150405") + ".json"
	return os.WriteFile(filepath.Join(dir, name), raw, 0o644)
}
