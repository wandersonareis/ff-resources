package portability_test

import (
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"ffresources/internal/shared/textkey"
)

// unitSpec descreve uma unidade de comparação: uma versão do FFX ou uma part do
// FF13, com as plataformas na ORDEM de configuração (a primeira é a origem).
type unitSpec struct {
	game      string
	unit      string
	platforms []string
	origin    string
	labels    map[string]string
	// normalizedVariant liga o diagnóstico de identidade com a variante
	// normalizada para o idioma (só FF13 part3).
	normalizedVariant bool
}

func (s unitSpec) pairName(complement string) string {
	return labelOf(s.labels, s.origin) + "→" + labelOf(s.labels, complement)
}

func labelOf(labels map[string]string, platform string) string {
	if l := labels[platform]; l != "" {
		return l
	}
	return platform
}

// platformSignature é a assinatura comutativa da classificação do
// PlatformResult: contagens + soma/XOR dos hashes das entradas por categoria.
// Duas execuções com a mesma assinatura classificaram o corpus do mesmo jeito,
// independentemente da ordem de inserção.
type platformSignature struct {
	counts map[string]int
	sums   map[string]uint64
	xors   map[string]uint64
}

func newPlatformSignature() *platformSignature {
	return &platformSignature{
		counts: map[string]int{},
		sums:   map[string]uint64{},
		xors:   map[string]uint64{},
	}
}

func (s *platformSignature) add(category, id string) {
	s.counts[category]++
	h := textkey.ContentHash(id)
	v, _ := strconv.ParseUint(h, 16, 64)
	s.sums[category] += v
	s.xors[category] ^= v
}

func (s *platformSignature) compare(t *testing.T, other *platformSignature) {
	t.Helper()
	if !reflect.DeepEqual(s.counts, other.counts) {
		t.Fatalf("classificação mudou ao embaralhar a inserção (contagens):\n  original %v\n  embaralhada %v", s.counts, other.counts)
	}
	if !reflect.DeepEqual(s.sums, other.sums) || !reflect.DeepEqual(s.xors, other.xors) {
		t.Fatalf("classificação mudou ao embaralhar a inserção (hashes):\n  original %v/%v\n  embaralhada %v/%v",
			s.sums, s.xors, other.sums, other.xors)
	}
}

// signatureOf resume o PlatformResult por categoria.
func signatureOf(t *testing.T, result textkey.PlatformResult) *platformSignature {
	t.Helper()
	sig := newPlatformSignature()
	sig.add("origin", result.Origin)
	sig.add("platforms", strings.Join(result.Platforms, ","))
	for _, entry := range result.Canonical {
		sig.add("canonical", entry.Key.String())
	}
	for _, alias := range result.Aliases {
		sig.add("alias:"+alias.Platform, alias.Key.String()+"→"+alias.Canonical.String())
	}
	for _, specific := range result.Specifics {
		for _, entry := range specific.Entries {
			sig.add("specific:"+specific.Platform, entry.Key.String())
		}
	}
	for _, divergence := range result.Divergences {
		sig.add("divergence", divergence.Identity.String()+"#"+strings.Join(divergence.Hashes, ","))
		if divergence.WithinPlatform {
			sig.add("divergence-within", divergence.Identity.String())
		}
	}
	for _, stats := range result.Stats {
		sig.add("stats:"+stats.Complement, fmt.Sprintf("%d|%d|%d|%d|%d",
			stats.Portable, stats.OriginOnly, stats.ComplementOnly, stats.OriginUnique, stats.ComplementUnique))
	}
	return sig
}

// pairReport é o PairStats achatado para o relatório.
type pairReport struct {
	Origin               string  `json:"origin"`
	Complement           string  `json:"complement"`
	Portable             int     `json:"portable"`
	OriginOnly           int     `json:"originOnly"`
	ComplementOnly       int     `json:"complementOnly"`
	OriginUnique         int     `json:"originUnique"`
	ComplementUnique     int     `json:"complementUnique"`
	PercentOrigin        float64 `json:"percentOrigin"`
	PercentComplement    float64 `json:"percentComplement"`
	PortableHashes       int     `json:"portableHashes"`
	OriginOnlyHashes     int     `json:"originOnlyHashes"`
	ComplementOnlyHashes int     `json:"complementOnlyHashes"`
	DivergentIdentities  int     `json:"divergentIdentities"`
}

func pairReports(t *testing.T, result textkey.PlatformResult) []pairReport {
	t.Helper()
	out := make([]pairReport, 0, len(result.Stats))
	for _, stats := range result.Stats {
		out = append(out, pairReport{
			Origin:               stats.Origin,
			Complement:           stats.Complement,
			Portable:             stats.Portable,
			OriginOnly:           stats.OriginOnly,
			ComplementOnly:       stats.ComplementOnly,
			OriginUnique:         stats.OriginUnique,
			ComplementUnique:     stats.ComplementUnique,
			PercentOrigin:        round2(stats.PortablePercentOrigin),
			PercentComplement:    round2(stats.PortablePercentComplement),
			PortableHashes:       len(stats.PortableHashes),
			OriginOnlyHashes:     len(stats.OriginOnlyHashes),
			ComplementOnlyHashes: len(stats.ComplementOnlyHashes),
		})
	}
	return out
}

// divergenceReport resume as identidades divergentes (mesma identidade fina,
// hashes diferentes).
type divergenceReport struct {
	Total            int            `json:"total"`
	WithinPlatform   int            `json:"withinPlatform"`
	ByPair           map[string]int `json:"byPair"`
	NormalizedByPair map[string]int `json:"normalizedByPair,omitempty"`
}

func newDivergenceReport() divergenceReport {
	return divergenceReport{ByPair: map[string]int{}}
}

func (r *divergenceReport) add(other divergenceReport) {
	if r.ByPair == nil {
		r.ByPair = map[string]int{}
	}
	r.Total += other.Total
	r.WithinPlatform += other.WithinPlatform
	for k, v := range other.ByPair {
		r.ByPair[k] += v
	}
	if other.NormalizedByPair != nil {
		if r.NormalizedByPair == nil {
			r.NormalizedByPair = map[string]int{}
		}
		for k, v := range other.NormalizedByPair {
			r.NormalizedByPair[k] += v
		}
	}
}

// divergenceOf conta as identidades divergentes por par de plataformas: um par
// entra quando as duas plataformas têm a identidade com conjuntos de hashes
// diferentes.
func divergenceOf(result textkey.PlatformResult, labels map[string]string) divergenceReport {
	rep := newDivergenceReport()
	for _, divergence := range result.Divergences {
		rep.Total++
		if divergence.WithinPlatform {
			rep.WithinPlatform++
		}
		perPlatform := map[string]map[string]struct{}{}
		for _, entry := range divergence.Entries {
			set := perPlatform[entry.Key.Platform]
			if set == nil {
				set = map[string]struct{}{}
				perPlatform[entry.Key.Platform] = set
			}
			set[entry.Key.XXH64] = struct{}{}
		}
		for i, a := range result.Platforms {
			if perPlatform[a] == nil {
				continue
			}
			for _, b := range result.Platforms[i+1:] {
				if perPlatform[b] == nil {
					continue
				}
				if !sameHashSet(perPlatform[a], perPlatform[b]) {
					rep.ByPair[labelOf(labels, a)+"→"+labelOf(labels, b)]++
				}
			}
		}
	}
	return rep
}

func sameHashSet(a, b map[string]struct{}) bool {
	if len(a) != len(b) {
		return false
	}
	for h := range a {
		if _, ok := b[h]; !ok {
			return false
		}
	}
	return true
}

// contentScope é o escopo do pool de conteúdo: um pool por title+version+part
// (o locale entra na tupla do ContentPool). Jogos, versões e parts NUNCA
// compartilham pool.
type contentScope struct {
	Title   string
	Version string
	Part    string
}

func (s contentScope) String() string { return s.Title + "|" + s.Version + "|" + s.Part }

type contentScopeReport struct {
	Title    string `json:"title"`
	Version  string `json:"version"`
	Part     string `json:"part"`
	Entries  int    `json:"entries"`
	Literals int    `json:"literals"`
	Refs     int    `json:"refs"`
	Pool     int    `json:"pool"`
}

type contentReport struct {
	Entries     int                  `json:"entries"`
	Literals    int                  `json:"literals"`
	Refs        int                  `json:"refs"`
	PoolEntries int                  `json:"poolEntries"`
	Reduction   float64              `json:"reduction"`
	Scopes      []contentScopeReport `json:"scopes"`
}

func (r *contentReport) add(other contentReport) {
	r.Entries += other.Entries
	r.Literals += other.Literals
	r.Refs += other.Refs
	r.PoolEntries += other.PoolEntries
	for _, scope := range other.Scopes {
		merged := false
		for i := range r.Scopes {
			if r.Scopes[i].Title == scope.Title && r.Scopes[i].Version == scope.Version && r.Scopes[i].Part == scope.Part {
				r.Scopes[i].Entries += scope.Entries
				r.Scopes[i].Literals += scope.Literals
				r.Scopes[i].Refs += scope.Refs
				r.Scopes[i].Pool += scope.Pool
				merged = true
				break
			}
		}
		if !merged {
			r.Scopes = append(r.Scopes, scope)
		}
	}
	r.Reduction = 0
	if r.Entries > 0 {
		r.Reduction = round2(1 - ratio(r.PoolEntries, r.Entries))
	}
}

// contentDedupe aplica o dedupe de conteúdo v2 sobre o conjunto já
// deduplicado por plataforma (ByPlatform): uma pool por title+version+part,
// literais na primeira ocorrência e referências nas seguintes. Valida que toda
// célula resolve ao texto original no seu locale.
func contentDedupe(t *testing.T, buckets []textkey.PlatformEntries) contentReport {
	t.Helper()
	type scopeState struct {
		builder *textkey.Builder
		literal int
		refs    int
		entries int
	}
	states := map[contentScope]*scopeState{}
	stateFor := func(key textkey.Key) *scopeState {
		scope := contentScope{Title: key.Title, Version: key.Version, Part: key.Part}
		st := states[scope]
		if st == nil {
			st = &scopeState{builder: textkey.NewBuilder()}
			states[scope] = st
		}
		return st
	}

	var rep contentReport
	for _, bucket := range buckets {
		for _, entry := range bucket.Entries {
			st := stateFor(entry.Key)
			cell, err := st.builder.Add(entry.Key, entry.Text)
			if err != nil {
				t.Fatalf("dedupe de conteúdo: Add(%s): %v", entry.Key, err)
			}
			st.entries++
			if cell.IsLiteral() {
				st.literal++
			} else {
				st.refs++
			}
			got, err := st.builder.Dictionary().Resolve(entry.Key, entry.Key.Locale)
			if err != nil {
				t.Fatalf("dedupe de conteúdo: Resolve(%s, %q): %v", entry.Key, entry.Key.Locale, err)
			}
			if got != entry.Text {
				t.Fatalf("dedupe de conteúdo: Resolve(%s, %q) != texto original", entry.Key, entry.Key.Locale)
			}
		}
	}

	// Segunda passada: depois de todas as inserções, toda chave ainda resolve
	// ao texto original (nenhuma referência ficou órfã).
	for _, bucket := range buckets {
		for _, entry := range bucket.Entries {
			st := states[contentScope{Title: entry.Key.Title, Version: entry.Key.Version, Part: entry.Key.Part}]
			got, err := st.builder.Dictionary().Resolve(entry.Key, entry.Key.Locale)
			if err != nil {
				t.Fatalf("dedupe de conteúdo: Resolve final(%s): %v", entry.Key, err)
			}
			if got != entry.Text {
				t.Fatalf("dedupe de conteúdo: Resolve final(%s) != texto original", entry.Key)
			}
		}
	}

	for scope, st := range states {
		if st.builder.Dictionary().Len() != st.entries {
			t.Fatalf("pool %s: dicionário tem %d chaves, esperado %d (chaves não são deduplicadas)",
				scope, st.builder.Dictionary().Len(), st.entries)
		}
		if collisions := st.builder.Pool().HashCollisions(); len(collisions) != 0 {
			t.Fatalf("pool %s: %d colisões de hash", scope, len(collisions))
		}
		rep.Entries += st.entries
		rep.Literals += st.literal
		rep.Refs += st.refs
		rep.PoolEntries += st.builder.Pool().Len()
		rep.Scopes = append(rep.Scopes, contentScopeReport{
			Title: scope.Title, Version: scope.Version, Part: scope.Part,
			Entries: st.entries, Literals: st.literal, Refs: st.refs, Pool: st.builder.Pool().Len(),
		})
	}
	slices.SortFunc(rep.Scopes, func(a, b contentScopeReport) int {
		if c := strings.Compare(a.Title, b.Title); c != 0 {
			return c
		}
		if c := strings.Compare(a.Version, b.Version); c != 0 {
			return c
		}
		return strings.Compare(a.Part, b.Part)
	})
	if rep.Entries > 0 {
		rep.Reduction = round2(1 - ratio(rep.PoolEntries, rep.Entries))
	}
	return rep
}

// unitReport é o resultado de uma unidade (versão do FFX / part do FF13).
type unitReport struct {
	Unit           string           `json:"unit"`
	Lines          map[string]int   `json:"lines"`
	DedupedKeys    map[string]int   `json:"dedupedKeys"`
	Pairs          []pairReport     `json:"pairs"`
	Specifics      map[string]int   `json:"specifics"`
	Divergence     divergenceReport `json:"divergence"`
	Content        contentReport    `json:"content"`
	Canonical      int              `json:"canonical"`
	Aliases        int              `json:"aliases"`
	ElapsedSeconds float64          `json:"-"`
}

// processUnit roda o pipeline completo de uma unidade: dedupe de plataforma,
// validações, dedupe de conteúdo e checagem de determinismo por embaralhamento.
func processUnit(t *testing.T, spec unitSpec, cache *lineCache, log *rawLog) unitReport {
	t.Helper()
	start := time.Now()
	rep := unitReport{
		Unit:        spec.unit,
		Lines:       map[string]int{},
		DedupedKeys: map[string]int{},
		Specifics:   map[string]int{},
	}
	complements := spec.platforms[1:]

	newDedupe := func(label string) *textkey.PlatformDedupe {
		dedupe := textkey.NewPlatformDedupe(spec.origin, complements...)
		if got := dedupe.Platforms(); !slices.Equal(got, spec.platforms) {
			t.Fatalf("%s: PlatformDedupe.Platforms() = %v, quer %v", label, got, spec.platforms)
		}
		if dedupe.Origin() != spec.origin {
			t.Fatalf("%s: origem = %q, quer %q (primeira da ordem)", label, dedupe.Origin(), spec.origin)
		}
		return dedupe
	}
	add := func(dedupe *textkey.PlatformDedupe, key textkey.Key, text string) error {
		if err := dedupe.Add(key, text); err != nil {
			return fmt.Errorf("PlatformDedupe.Add(%s): %w", key, err)
		}
		return nil
	}
	finish := func(label string, dedupe *textkey.PlatformDedupe) (textkey.PlatformResult, *platformSignature) {
		result := dedupe.Result()
		if result.Origin != spec.origin {
			t.Fatalf("%s: PlatformResult.Origin = %q, quer %q", label, result.Origin, spec.origin)
		}
		if !slices.Equal(result.Platforms, spec.platforms) {
			t.Fatalf("%s: PlatformResult.Platforms = %v, quer %v", label, result.Platforms, spec.platforms)
		}
		for _, entry := range result.Canonical {
			if entry.Key.Platform != spec.origin {
				t.Fatalf("%s: canônica fora da origem: %s", label, entry.Key)
			}
		}
		return result, signatureOf(t, result)
	}

	dedupe := newDedupe(spec.game + "/" + spec.unit)
	for _, platform := range spec.platforms {
		n, err := cache.read(spec.unit, platform, func(key textkey.Key, text string) error {
			return add(dedupe, key, text)
		})
		if err != nil {
			t.Fatalf("%s/%s: %v", spec.unit, platform, err)
		}
		rep.Lines[platform] += n
	}
	result, sig := finish(spec.game+"/"+spec.unit, dedupe)
	rep.Canonical = len(result.Canonical)
	rep.Aliases = len(result.Aliases)
	rep.Pairs = pairReports(t, result)
	rep.Divergence = divergenceOf(result, spec.labels)
	for i := range rep.Pairs {
		label := labelOf(spec.labels, rep.Pairs[i].Origin) + "→" + labelOf(spec.labels, rep.Pairs[i].Complement)
		rep.Pairs[i].DivergentIdentities = rep.Divergence.ByPair[label]
	}
	byPlatform := result.ByPlatform()
	for _, bucket := range byPlatform {
		rep.DedupedKeys[bucket.Platform] = len(bucket.Entries)
	}
	for _, specific := range result.Specifics {
		rep.Specifics[specific.Platform] += len(specific.Entries)
	}

	// Caso conhecido do FF13: a identidade compartilhada com hash diferente
	// aparece como divergência e nunca é colapsada (as entradas divergentes
	// ficam nos específicos, não em canônicas/aliases).
	if spec.game == "FF13" && spec.unit == "part2" {
		if len(rep.Divergence.ByPair) == 0 {
			t.Fatalf("part2: nenhuma divergência de identidade entre plataformas (caso conhecido sumiu): %+v", rep.Divergence)
		}
		assertNeverCollapsed(t, result, spec)
	}

	// Dedupe de conteúdo sobre o conjunto deduplicado por plataforma.
	rep.Content = contentDedupe(t, byPlatform)

	// Diagnóstico do part3: a sigla de áudio (a/v no Steam, u no console) é
	// normalizada para o idioma antes de comparar as identidades.
	if spec.normalizedVariant {
		rep.Divergence.NormalizedByPair = normalizedVariantPairs(t, spec, cache)
	}

	// Determinismo: reconstrói com a inserção embaralhada e compara a
	// classificação e os pools de conteúdo. O corpus é recarregado do cache
	// para não manter duas cópias do resultado em memória.
	lines := loadUnitLines(t, cache, spec)
	rng := rand.New(rand.NewSource(42))
	rng.Shuffle(len(lines), func(i, j int) { lines[i], lines[j] = lines[j], lines[i] })
	shuffled := newDedupe(spec.game + "/" + spec.unit + "/embaralhado")
	for _, line := range lines {
		if err := add(shuffled, line.key, line.text); err != nil {
			t.Fatalf("inserção embaralhada: %v", err)
		}
	}
	shuffledResult, shuffledSig := finish(spec.game+"/"+spec.unit+"/embaralhado", shuffled)
	sig.compare(t, shuffledSig)
	shuffledContent := contentDedupe(t, shuffledResult.ByPlatform())
	if shuffledContent.PoolEntries != rep.Content.PoolEntries {
		t.Fatalf("pool de conteúdo mudou ao embaralhar: %d != %d", shuffledContent.PoolEntries, rep.Content.PoolEntries)
	}
	byScope := func(r contentReport) map[string]int {
		out := map[string]int{}
		for _, s := range r.Scopes {
			out[s.Title+"|"+s.Version+"|"+s.Part] = s.Pool
		}
		return out
	}
	if !reflect.DeepEqual(byScope(rep.Content), byScope(shuffledContent)) {
		t.Fatalf("pools por escopo mudaram ao embaralhar:\n  %v\n  %v", byScope(rep.Content), byScope(shuffledContent))
	}

	rep.ElapsedSeconds = time.Since(start).Seconds()
	log.printf("%s/%s: %s em %.1fs (canônicas=%d aliases=%d específicos=%d divergências=%d conteúdo=%d/%d)\n",
		spec.game, spec.unit, describeLines(rep.Lines), rep.ElapsedSeconds,
		rep.Canonical, rep.Aliases, totalSpecifics(rep.Specifics), rep.Divergence.Total,
		rep.Content.PoolEntries, rep.Content.Entries)
	return rep
}

func describeLines(lines map[string]int) string {
	keys := make([]string, 0, len(lines))
	for k := range lines {
		keys = append(keys, k)
	}
	sortStrings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%d", k, lines[k]))
	}
	return strings.Join(parts, " ")
}

func totalSpecifics(specifics map[string]int) int {
	n := 0
	for _, v := range specifics {
		n += v
	}
	return n
}

// assertNeverCollapsed confirma que o dedupe de plataforma nunca colapsa
// hashes diferentes: um alias sempre aponta para uma canônica do MESMO hash (e
// locale), e toda entrada de uma identidade divergente continua presente em
// alguma categoria (canônica, alias ou específica).
func assertNeverCollapsed(t *testing.T, result textkey.PlatformResult, spec unitSpec) {
	t.Helper()
	canonical := map[string]bool{}
	for _, entry := range result.Canonical {
		canonical[entry.Key.String()] = true
	}
	aliases := map[string]bool{}
	for _, alias := range result.Aliases {
		aliases[alias.Key.String()] = true
		if alias.Key.XXH64 != alias.Canonical.XXH64 {
			t.Fatalf("%s: alias %s foi colapsado na canônica de hash diferente %s", spec.unit, alias.Key, alias.Canonical)
		}
		if alias.Key.Locale != alias.Canonical.Locale {
			t.Fatalf("%s: alias %s foi colapsado na canônica de locale diferente %s", spec.unit, alias.Key, alias.Canonical)
		}
	}
	specifics := map[string]bool{}
	for _, specific := range result.Specifics {
		for _, entry := range specific.Entries {
			specifics[entry.Key.String()] = true
		}
	}
	for _, divergence := range result.Divergences {
		for _, entry := range divergence.Entries {
			id := entry.Key.String()
			if !canonical[id] && !aliases[id] && !specifics[id] {
				t.Fatalf("%s: entrada da identidade divergente %s sumiu do resultado", spec.unit, entry.Key)
			}
		}
	}
}

// loadUnitLines recarrega o corpus da unidade inteiro em memória.
func loadUnitLines(t *testing.T, cache *lineCache, spec unitSpec) []cachedLine {
	t.Helper()
	var out []cachedLine
	for _, platform := range spec.platforms {
		lines, err := cache.readAll(spec.unit, platform)
		if err != nil {
			t.Fatalf("recarregando %s/%s: %v", spec.unit, platform, err)
		}
		out = append(out, lines...)
	}
	return out
}
