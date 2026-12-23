package textkey

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"sync"
)

// PlatformDedupeVersion identifica o contrato do dedupe de PLATAFORMA:
//
//	v1: agrupa pela IDENTIDADE da chave (todos os campos exceto platform e
//	    xxh64). Identidade igual com o MESMO xxh64 em duas ou mais
//	    plataformas é portável (canônica + aliases, ou uma entrada common);
//	    identidade igual com hashes diferentes é divergência; hash igual
//	    com identidade diferente é ContentOnly.
//
// A versão é do DEDUPE DE PLATAFORMA, não da chave: o formato gtk1 (Prefix)
// continua o mesmo, e a camada é independente do dedupe de conteúdo
// (DedupeVersion) e combinável com ele.
const PlatformDedupeVersion = 1

// CommonPlatform é o token reservado da plataforma sintética usada no modo
// common para representar conteúdo portável entre plataformas reais. Não é
// uma plataforma de entrada: Add a rejeita (ErrPlatformReserved) e a
// configuração a ignora.
const CommonPlatform = "common"

// Erros sentinela do dedupe de plataforma, para errors.Is.
var (
	// ErrPlatformUnknown indica que key.Platform não faz parte da
	// configuração do PlatformDedupe.
	ErrPlatformUnknown = errors.New("textkey: plataforma desconhecida")
	// ErrPlatformReserved indica que key.Platform é o token reservado
	// CommonPlatform, que não pode ser plataforma de entrada.
	ErrPlatformReserved = errors.New("textkey: plataforma reservada")
)

// contentScope é o escopo de CONTEÚDO usado para colisão e para o
// diagnóstico ContentOnly: title+version+part+locale+xxh64. Platform, path,
// order, variant e raw ficam de fora: o mesmo texto em paths diferentes tem o
// mesmo escopo, mas jogos, versões, parts e locales diferentes nunca se
// misturam.
type contentScope struct {
	Title   string
	Version string
	Part    string
	Locale  string
	XXH64   string
}

func contentScopeOf(k Key) contentScope {
	return contentScope{
		Title:   k.Title,
		Version: k.Version,
		Part:    k.Part,
		Locale:  k.Locale,
		XXH64:   k.XXH64,
	}
}

func (s contentScope) String() string {
	return fmt.Sprintf("%s|%s|%s|%s|%s", s.Title, s.Version, s.Part, s.Locale, s.XXH64)
}

// identityScope é a identidade da chave: todos os campos exceto platform e
// xxh64 (title, version, part, locale, path, variant, order, raw e o par
// src/dst opcional). É comparável para servir de chave de mapa.
type identityScope struct {
	Title   string
	Version string
	Part    string
	Locale  string
	Path    string
	Variant string
	Order   uint64
	Raw     string
	HasPair bool
	Src     string
	Dst     string
}

func identityScopeOf(k Key) identityScope {
	id := identityScope{
		Title:   k.Title,
		Version: k.Version,
		Part:    k.Part,
		Locale:  k.Locale,
		Path:    k.Path,
		Variant: k.Variant,
		Order:   k.Order,
		Raw:     k.Raw,
	}
	if k.HasPair() {
		id.HasPair = true
		id.Src, id.Dst = *k.Src, *k.Dst
	}
	return id
}

// identityKey devolve a chave representante da identidade: todos os campos
// preservados, platform e xxh64 zerados. Serve para diagnóstico e ordenação.
func identityKey(k Key) Key {
	rep := k
	rep.Platform = ""
	rep.XXH64 = ""
	return rep
}

// PlatformDedupe deduplica TEXTO entre plataformas: a primeira plataforma da
// configuração é a ORIGEM e as seguintes são COMPLEMENTOS (a ordem recebida é
// preservada no resultado). Nomes vazios, repetidos ou iguais ao token
// reservado CommonPlatform são ignorados.
//
// A portabilidade exige IDENTIDADE igual (todos os campos da Key exceto
// platform e xxh64) E xxh64 igual entre plataformas. Identidade igual com
// hashes diferentes é divergência (nunca reduzida). Hash igual com identidade
// diferente é ContentOnly (conteúdo compartilhado, nunca reduzido).
//
// Por padrão, um grupo portável vira uma entrada canônica (preferência à
// origem, empate pelo menor Key.String()) e as demais chaves viram aliases
// dela. Com WithCommonPlatform, o grupo vira UMA entrada com
// Platform = CommonPlatform e a lista das plataformas reais.
//
// É uma camada independente do dedupe de conteúdo. A ordem recomendada de uso
// é PRIMEIRO o dedupe de plataforma (Result/ByPlatform) e DEPOIS o de conteúdo
// (Builder/ContentPool), que interna o texto uma vez e transforma as chaves
// repetidas em referências.
//
// Todos os métodos são seguros para uso concorrente (mutex interno); a API não
// cria goroutines.
type PlatformDedupe struct {
	mu         sync.RWMutex
	origin     string
	platforms  []string
	index      map[string]int
	common     bool
	contents   map[contentScope]string
	identities map[identityScope]*identityGroup
}

// identityGroup reúne as entradas de uma identidade.
type identityGroup struct {
	entries map[string]PlatformEntry // por Key.String()
}

// NewPlatformDedupe configura o dedupe com a origem e os complementos na
// ordem dada. A ordem define a classificação (origem primeiro) e é preservada
// em PlatformResult.Platforms; repetições, nomes vazios e o token reservado
// CommonPlatform são ignorados.
func NewPlatformDedupe(origin string, complements ...string) *PlatformDedupe {
	d := &PlatformDedupe{
		origin:     origin,
		index:      make(map[string]int, 1+len(complements)),
		contents:   make(map[contentScope]string),
		identities: make(map[identityScope]*identityGroup),
	}
	configured := make([]string, 0, 1+len(complements))
	configured = append(configured, origin)
	configured = append(configured, complements...)
	for _, platform := range configured {
		if platform == "" || platform == CommonPlatform {
			continue
		}
		if _, ok := d.index[platform]; ok {
			continue
		}
		d.index[platform] = len(d.platforms)
		d.platforms = append(d.platforms, platform)
	}
	return d
}

// Origin devolve a plataforma de origem configurada.
func (d *PlatformDedupe) Origin() string { return d.origin }

// Platforms devolve as plataformas reais na ordem configurada (origem
// primeiro).
func (d *PlatformDedupe) Platforms() []string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return slices.Clone(d.platforms)
}

// WithCommonPlatform liga o modo common: grupos portáveis viram UMA entrada
// com Platform = CommonPlatform e a lista das plataformas reais, em vez de
// canônica + aliases. Devolve d para encadeamento.
//
// O modo só afeta Result/ByPlatform (não o que foi registrado) e pode ser
// ligado antes ou depois de Add.
func (d *PlatformDedupe) WithCommonPlatform() *PlatformDedupe {
	d.mu.Lock()
	d.common = true
	d.mu.Unlock()
	return d
}

// CommonMode informa se o modo common está ligado.
func (d *PlatformDedupe) CommonMode() bool {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.common
}

// Add registra key com o texto text. A plataforma vem de key.Platform e
// precisa ser uma plataforma real da configuração (ErrPlatformUnknown);
// CommonPlatform é rejeitada (ErrPlatformReserved) e key precisa ser válida
// (Key.Validate).
//
// O mesmo contentScope com texto diferente devolve ErrHashCollision sem
// alterar o que já foi registrado. Re-adicionar a mesma chave com o mesmo texto
// é idempotente.
func (d *PlatformDedupe) Add(key Key, text string) error {
	if key.Platform == CommonPlatform {
		return fmt.Errorf("%w: %q é sintética; a entrada precisa de plataforma real",
			ErrPlatformReserved, key.Platform)
	}
	if err := key.Validate(); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, ok := d.index[key.Platform]; !ok {
		return fmt.Errorf("%w: %q (configuradas: %v)", ErrPlatformUnknown, key.Platform, d.platforms)
	}

	scope := contentScopeOf(key)
	if stored, ok := d.contents[scope]; ok && stored != text {
		return fmt.Errorf("%w: escopo %s já armazena %q, veio %q",
			ErrHashCollision, scope, stored, text)
	}
	d.contents[scope] = text

	id := key.String()
	identity := identityScopeOf(key)
	group, ok := d.identities[identity]
	if !ok {
		group = &identityGroup{entries: make(map[string]PlatformEntry)}
		d.identities[identity] = group
	}
	group.entries[id] = PlatformEntry{Key: key, Text: text}
	return nil
}

// PlatformEntry é uma ocorrência de chave + texto em uma plataforma.
type PlatformEntry struct {
	Key  Key
	Text string
}

// Alias mapeia a chave não canônica de um grupo portável para a canônica
// (modo padrão). O texto é o mesmo do grupo e mora na entrada canônica.
type Alias struct {
	// Platform é key.Platform, repetido para facilitar o agrupamento.
	Platform  string
	Key       Key
	Canonical Key
}

// CommonEntry é uma entrada portável reduzida à plataforma reservada
// CommonPlatform (modo common).
type CommonEntry struct {
	// Key tem Platform = CommonPlatform e os demais campos da entrada
	// preferida do grupo (a da origem quando presente, senão o menor
	// Key.String()).
	Key  Key
	Text string
	// Platforms são as plataformas reais que compartilham a entrada, na
	// ordem configurada.
	Platforms []string
}

// PlatformSpecific agrupa o conteúdo que NÃO foi reduzido, por plataforma na
// ordem configurada: entradas exclusivas de uma plataforma, divergentes e
// ContentOnly mantêm a plataforma real.
type PlatformSpecific struct {
	Platform string
	// Origin indica que Platform é a origem da configuração.
	Origin  bool
	Entries []PlatformEntry
}

// IdentityDivergence registra uma identidade que aparece com mais de um hash
// (entre plataformas ou dentro da mesma plataforma). Nada é colapsado em
// common nem em alias: as entradas seguem com a plataforma real.
type IdentityDivergence struct {
	// Identity é a chave representante com Platform e XXH64 vazios.
	Identity Key
	// Platforms são as plataformas envolvidas, na ordem configurada.
	Platforms []string
	// Hashes são os xxh64 distintos, ordenados.
	Hashes []string
	// Entries são as ocorrências (chave + texto), ordenadas por Compare.
	Entries []PlatformEntry
	// WithinPlatform indica que ao menos uma plataforma tem mais de um hash.
	WithinPlatform bool
}

// ContentOnlyGroup registra conteúdo compartilhado por identidades
// DIFERENTES (mesmo contentScope: title, version, part, locale e xxh64) em
// plataformas diferentes. Nunca é reduzido a common nem a alias; as entradas
// continuam em PlatformSpecific com a plataforma real.
type ContentOnlyGroup struct {
	// Hash é o xxh64 compartilhado.
	Hash string
	// Text é o texto compartilhado.
	Text string
	// Platforms são as plataformas envolvidas, na ordem configurada.
	Platforms []string
	// Entries são as entradas reais (chave + texto), ordenadas por Compare.
	Entries []PlatformEntry
}

// PairStats compara a origem com UM complemento usando IDENTIDADES (nunca
// conteúdo): a portabilidade exige identidade igual e hash igual.
type PairStats struct {
	Origin     string
	Complement string

	// Identidades em relação ao par.
	Portable       int // nas duas plataformas, com o mesmo hash
	Divergent      int // nas duas, mas com hashes diferentes
	OriginOnly     int // só na origem
	ComplementOnly int // só no complemento

	// ContentOnly é o número de grupos ContentOnly que envolvem as duas
	// plataformas: conteúdo compartilhado, identidade diferente. Nunca conta
	// como portável.
	ContentOnly int

	// Únicos por plataforma: Portable + Divergent + (OriginOnly|ComplementOnly).
	OriginUnique     int
	ComplementUnique int

	// Percentual de Portable sobre os únicos de cada plataforma (0..100; 0
	// quando o denominador é 0).
	PortablePercentOrigin     float64
	PortablePercentComplement float64

	// Hashes distintos das identidades de cada categoria, ordenados.
	PortableHashes       []string
	OriginOnlyHashes     []string
	ComplementOnlyHashes []string
}

// PlatformResult é o resultado determinístico do dedupe de plataforma,
// independente da ordem de inserção.
type PlatformResult struct {
	// Version é PlatformDedupeVersion.
	Version int
	// Origin é a primeira plataforma da configuração.
	Origin string
	// Platforms são as plataformas reais, na ordem configurada.
	Platforms []string
	// CommonMode indica que a redução usa CommonPlatform.
	CommonMode bool

	// Canonical tem uma entrada por grupo portável no modo padrão,
	// ordenada por Compare. Vazio no modo common.
	Canonical []PlatformEntry
	// Aliases mapeia as chaves não canônicas dos grupos portáveis às
	// canônicas (modo padrão). Vazio no modo common.
	Aliases []Alias
	// Common tem uma entrada por grupo portável no modo common, ordenada
	// por Compare. Vazio no modo padrão.
	Common []CommonEntry

	// Specifics agrupa as entradas não reduzidas por plataforma.
	Specifics []PlatformSpecific
	// Divergences registra identidades com mais de um hash.
	Divergences []IdentityDivergence
	// ContentOnly registra conteúdo compartilhado por identidades
	// diferentes entre plataformas.
	ContentOnly []ContentOnlyGroup
	// Stats traz um par origem→complemento por complemento configurado.
	Stats []PairStats
}

// identityView é a leitura ordenada de um identityGroup no Result.
type identityView struct {
	identity  identityScope
	entries   []PlatformEntry
	platforms []string // ordem configurada
	hashes    []string // ordenados
	rep       Key      // identityKey da primeira entrada
	canonical PlatformEntry
}

// portable exige uma única hash e ao menos duas plataformas.
func (v identityView) portable() bool { return len(v.hashes) == 1 && len(v.platforms) >= 2 }

// divergent indica mais de um hash para a mesma identidade.
func (v identityView) divergent() bool { return len(v.hashes) > 1 }

// Result devolve o resultado determinístico (independente da ordem de
// inserção): portáveis reduzidos (common ou canônica + aliases), específicos
// por plataforma, divergências de identidade, ContentOnly e estatísticas por
// par origem→complemento.
func (d *PlatformDedupe) Result() PlatformResult {
	d.mu.RLock()
	defer d.mu.RUnlock()

	result := PlatformResult{
		Version:    PlatformDedupeVersion,
		Origin:     d.origin,
		Platforms:  slices.Clone(d.platforms),
		CommonMode: d.common,
	}

	views := d.viewsLocked()
	specifics := make(map[string][]PlatformEntry, len(d.platforms))
	lone := make([]identityView, 0, len(views))
	for _, view := range views {
		switch {
		case view.divergent():
			result.Divergences = append(result.Divergences, divergenceOf(view))
			addSpecifics(specifics, view.entries)
		case view.portable() && d.common:
			key := view.canonical.Key
			key.Platform = CommonPlatform
			result.Common = append(result.Common, CommonEntry{
				Key:       key,
				Text:      view.entries[0].Text,
				Platforms: slices.Clone(view.platforms),
			})
		case view.portable():
			result.Canonical = append(result.Canonical, view.canonical)
			for _, entry := range view.entries {
				if entry.Key.String() == view.canonical.Key.String() {
					continue
				}
				result.Aliases = append(result.Aliases, Alias{
					Platform:  entry.Key.Platform,
					Key:       entry.Key,
					Canonical: view.canonical.Key,
				})
			}
		default:
			addSpecifics(specifics, view.entries)
			lone = append(lone, view)
		}
	}

	slices.SortFunc(result.Aliases, func(a, b Alias) int {
		if c := cmp.Compare(d.index[a.Platform], d.index[b.Platform]); c != 0 {
			return c
		}
		if c := Compare(a.Key, b.Key); c != 0 {
			return c
		}
		return Compare(a.Canonical, b.Canonical)
	})
	slices.SortFunc(result.Common, func(a, b CommonEntry) int {
		return Compare(a.Key, b.Key)
	})

	for _, platform := range d.platforms {
		entries := specifics[platform]
		if len(entries) == 0 {
			continue
		}
		slices.SortFunc(entries, comparePlatformEntry)
		result.Specifics = append(result.Specifics, PlatformSpecific{
			Platform: platform,
			Origin:   platform == d.origin,
			Entries:  entries,
		})
	}

	result.ContentOnly = d.contentOnlyLocked(lone)
	result.Stats = d.statsLocked(views, result.ContentOnly)
	return result
}

// viewsLocked monta as identidades ordenadas pela identidade representante.
func (d *PlatformDedupe) viewsLocked() []identityView {
	views := make([]identityView, 0, len(d.identities))
	for identity, group := range d.identities {
		entries := make([]PlatformEntry, 0, len(group.entries))
		platforms := make(map[string]struct{}, len(group.entries))
		hashes := make(map[string]struct{}, len(group.entries))
		for _, entry := range group.entries {
			entries = append(entries, entry)
			platforms[entry.Key.Platform] = struct{}{}
			hashes[entry.Key.XXH64] = struct{}{}
		}
		slices.SortFunc(entries, comparePlatformEntry)
		views = append(views, identityView{
			identity:  identity,
			entries:   entries,
			platforms: orderedPlatforms(platforms, d.platforms),
			hashes:    sortedHashes(hashes),
			rep:       identityKey(entries[0].Key),
			canonical: canonicalEntry(entries, d.origin),
		})
	}
	slices.SortFunc(views, func(a, b identityView) int {
		return Compare(a.rep, b.rep)
	})
	return views
}

// canonicalEntry escolhe a entrada canônica do grupo: primeiro as da origem,
// depois o menor Key.String().
func canonicalEntry(entries []PlatformEntry, origin string) PlatformEntry {
	best := entries[0]
	for _, entry := range entries[1:] {
		if betterCanonical(entry, best, origin) {
			best = entry
		}
	}
	return best
}

func betterCanonical(a, b PlatformEntry, origin string) bool {
	aOrigin := a.Key.Platform == origin
	bOrigin := b.Key.Platform == origin
	if aOrigin != bOrigin {
		return aOrigin
	}
	return a.Key.String() < b.Key.String()
}

func comparePlatformEntry(a, b PlatformEntry) int { return Compare(a.Key, b.Key) }

func addSpecifics(dst map[string][]PlatformEntry, entries []PlatformEntry) {
	for _, entry := range entries {
		dst[entry.Key.Platform] = append(dst[entry.Key.Platform], entry)
	}
}

// orderedPlatforms devolve o conjunto na ordem configurada.
func orderedPlatforms(set map[string]struct{}, order []string) []string {
	out := make([]string, 0, len(set))
	for _, platform := range order {
		if _, ok := set[platform]; ok {
			out = append(out, platform)
		}
	}
	return out
}

// divergenceOf monta a divergência de uma identidade com mais de um hash.
func divergenceOf(view identityView) IdentityDivergence {
	perPlatform := make(map[string]map[string]struct{}, len(view.platforms))
	for _, entry := range view.entries {
		if perPlatform[entry.Key.Platform] == nil {
			perPlatform[entry.Key.Platform] = make(map[string]struct{})
		}
		perPlatform[entry.Key.Platform][entry.Key.XXH64] = struct{}{}
	}
	within := false
	for _, hashes := range perPlatform {
		if len(hashes) > 1 {
			within = true
			break
		}
	}
	return IdentityDivergence{
		Identity:       view.rep,
		Platforms:      slices.Clone(view.platforms),
		Hashes:         slices.Clone(view.hashes),
		Entries:        view.entries,
		WithinPlatform: within,
	}
}

// contentOnlyLocked agrupa entradas não reduzidas (lone) que compartilham o
// contentScope em plataformas diferentes. Identidades portáveis e divergentes
// ficam de fora: as categorias nunca se sobrepõem.
func (d *PlatformDedupe) contentOnlyLocked(lone []identityView) []ContentOnlyGroup {
	byScope := make(map[contentScope][]PlatformEntry, len(lone))
	for _, view := range lone {
		entry := view.entries[0]
		scope := contentScopeOf(entry.Key)
		byScope[scope] = append(byScope[scope], entry)
	}
	out := make([]ContentOnlyGroup, 0, len(byScope))
	for scope, entries := range byScope {
		platforms := make(map[string]struct{}, len(entries))
		for _, entry := range entries {
			platforms[entry.Key.Platform] = struct{}{}
		}
		if len(platforms) < 2 {
			continue
		}
		slices.SortFunc(entries, comparePlatformEntry)
		out = append(out, ContentOnlyGroup{
			Hash:      scope.XXH64,
			Text:      d.contents[scope],
			Platforms: orderedPlatforms(platforms, d.platforms),
			Entries:   entries,
		})
	}
	slices.SortFunc(out, func(a, b ContentOnlyGroup) int {
		if c := cmp.Compare(a.Hash, b.Hash); c != 0 {
			return c
		}
		return Compare(a.Entries[0].Key, b.Entries[0].Key)
	})
	return out
}

// statsLocked compara a origem com cada complemento sobre identidades.
func (d *PlatformDedupe) statsLocked(views []identityView, contentOnly []ContentOnlyGroup) []PairStats {
	stats := make([]PairStats, 0, len(d.platforms))
	for _, complement := range d.platforms {
		if complement == d.origin {
			continue
		}
		pair := PairStats{Origin: d.origin, Complement: complement}
		portable := make(map[string]struct{})
		originOnly := make(map[string]struct{})
		complementOnly := make(map[string]struct{})
		for _, view := range views {
			hasOrigin := slices.Contains(view.platforms, d.origin)
			hasComplement := slices.Contains(view.platforms, complement)
			switch {
			case hasOrigin && hasComplement && len(view.hashes) == 1:
				pair.Portable++
				portable[view.hashes[0]] = struct{}{}
			case hasOrigin && hasComplement:
				pair.Divergent++
			case hasOrigin:
				pair.OriginOnly++
				for _, hash := range view.hashes {
					originOnly[hash] = struct{}{}
				}
			case hasComplement:
				pair.ComplementOnly++
				for _, hash := range view.hashes {
					complementOnly[hash] = struct{}{}
				}
			}
		}
		for _, group := range contentOnly {
			if slices.Contains(group.Platforms, d.origin) && slices.Contains(group.Platforms, complement) {
				pair.ContentOnly++
			}
		}
		pair.OriginUnique = pair.Portable + pair.Divergent + pair.OriginOnly
		pair.ComplementUnique = pair.Portable + pair.Divergent + pair.ComplementOnly
		pair.PortableHashes = sortedHashes(portable)
		pair.OriginOnlyHashes = sortedHashes(originOnly)
		pair.ComplementOnlyHashes = sortedHashes(complementOnly)
		pair.PortablePercentOrigin = percent(pair.Portable, pair.OriginUnique)
		pair.PortablePercentComplement = percent(pair.Portable, pair.ComplementUnique)
		stats = append(stats, pair)
	}
	return stats
}

func sortedHashes(set map[string]struct{}) []string {
	out := make([]string, 0, len(set))
	for hash := range set {
		out = append(out, hash)
	}
	slices.Sort(out)
	return out
}

func percent(part, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(part) * 100 / float64(total)
}

// PlatformEntries reúne as entradas resolvidas de uma plataforma.
type PlatformEntries struct {
	Platform string
	Origin   bool
	Entries  []ResolvedEntry
}

// ByPlatform devolve, por plataforma na ordem configurada, as entradas já
// deduplicadas por plataforma com o texto resolvido. No modo common, cada
// entrada common é expandida para todas as plataformas do seu conjunto
// (reconstruindo a chave real). É a entrada do dedupe de CONTEÚDO: a ordem
// recomendada é primeiro o dedupe de plataforma e depois o de conteúdo,
// alimentando um Builder/ContentPool com estas entradas para que o pool
// interna o texto uma vez e as repetições virem referências. Plataformas sem
// entradas ficam de fora.
func (r PlatformResult) ByPlatform() []PlatformEntries {
	texts := make(map[string]string, len(r.Canonical))
	for _, entry := range r.Canonical {
		texts[entry.Key.String()] = entry.Text
	}
	out := make([]PlatformEntries, 0, len(r.Platforms))
	for _, platform := range r.Platforms {
		bucket := PlatformEntries{Platform: platform, Origin: platform == r.Origin}
		for _, common := range r.Common {
			if !slices.Contains(common.Platforms, platform) {
				continue
			}
			key := common.Key
			key.Platform = platform
			bucket.Entries = append(bucket.Entries, ResolvedEntry{Key: key, Text: common.Text})
		}
		for _, entry := range r.Canonical {
			if entry.Key.Platform == platform {
				bucket.Entries = append(bucket.Entries, ResolvedEntry{Key: entry.Key, Text: entry.Text})
			}
		}
		for _, alias := range r.Aliases {
			if alias.Platform == platform {
				bucket.Entries = append(bucket.Entries, ResolvedEntry{
					Key:  alias.Key,
					Text: texts[alias.Canonical.String()],
				})
			}
		}
		for _, specific := range r.Specifics {
			if specific.Platform != platform {
				continue
			}
			for _, entry := range specific.Entries {
				bucket.Entries = append(bucket.Entries, ResolvedEntry{Key: entry.Key, Text: entry.Text})
			}
		}
		if len(bucket.Entries) > 0 {
			out = append(out, bucket)
		}
	}
	return out
}

// CommonPlatforms devolve a união das plataformas reais reduzidas a
// CommonPlatform, na ordem configurada.
func (r PlatformResult) CommonPlatforms() []string {
	set := make(map[string]struct{})
	for _, entry := range r.Common {
		for _, platform := range entry.Platforms {
			set[platform] = struct{}{}
		}
	}
	return orderedPlatforms(set, r.Platforms)
}
