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
//	v1: agrupa por (title, version, part, locale, xxh64) e mantém uma entrada
//	    canônica por grupo portável, com as demais chaves como aliases.
//
// A versão é do DEDUPE DE PLATAFORMA, não da chave: o formato gtk1 (Prefix)
// continua o mesmo, e a camada é independente do dedupe de conteúdo
// (DedupeVersion) e combinável com ele.
const PlatformDedupeVersion = 1

// ErrPlatformUnknown indica que key.Platform não faz parte da configuração do
// PlatformDedupe.
var ErrPlatformUnknown = errors.New("textkey: plataforma desconhecida")

// contentScope é o escopo de CONTEÚDO que casa texto entre plataformas:
// title+version+part+locale+xxh64. Platform, path, order, variant e raw ficam
// de fora de propósito: o mesmo texto em paths diferentes casa (FFX), mas
// jogos, versões, parts e locales diferentes nunca se misturam.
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

// identityScope é a identidade fina do caso FF13: todos os campos da chave
// exceto platform e xxh64 (title, version, part, locale, path, variant, order,
// raw e o par src/dst opcional). É comparável para servir de chave de mapa.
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
// preservada no resultado). Nomes vazios ou repetidos são ignorados.
//
// O casamento usa o escopo de conteúdo (title, version, part, locale e
// xxh64), nunca path, order, variant ou raw: o mesmo texto em arquivos
// diferentes casa (FFX), mas jogos, versões, parts e idiomas diferentes nunca
// se misturam. Para cada grupo, uma entrada canônica é mantida (preferência à
// origem; empate pelo menor Key.String()) e as demais chaves viram aliases
// dela. Grupos sem a origem ficam específicos das plataformas que os têm.
//
// Em paralelo, a identidade fina do FF13 (todos os campos exceto platform e
// xxh64) é acompanhada: a mesma identidade com hashes diferentes vira
// divergência de identidade (nunca é colapsada), porque o texto não é 100%
// portável.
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
	groups     map[contentScope]*contentGroup
	identities map[identityScope]*identityGroup
}

// contentGroup reúne as entradas de um escopo de conteúdo. Como o escopo já
// inclui o xxh64, todas devem carregar o mesmo texto (text); diferença é
// colisão.
type contentGroup struct {
	text    string
	entries map[string]PlatformEntry // por Key.String()
}

// identityGroup reúne as entradas de uma identidade fina (FF13).
type identityGroup struct {
	entries map[string]PlatformEntry // por Key.String()
}

// NewPlatformDedupe configura o dedupe com a origem e os complementos na
// ordem dada. A ordem define a classificação (origem primeiro) e é preservada
// em PlatformResult.Platforms; repetições e nomes vazios são ignorados.
func NewPlatformDedupe(origin string, complements ...string) *PlatformDedupe {
	d := &PlatformDedupe{
		origin:     origin,
		index:      make(map[string]int, 1+len(complements)),
		groups:     make(map[contentScope]*contentGroup),
		identities: make(map[identityScope]*identityGroup),
	}
	configured := make([]string, 0, 1+len(complements))
	configured = append(configured, origin)
	configured = append(configured, complements...)
	for _, platform := range configured {
		if platform == "" {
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

// Platforms devolve as plataformas na ordem configurada (origem primeiro).
func (d *PlatformDedupe) Platforms() []string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return slices.Clone(d.platforms)
}

// Add registra key com o texto text. A plataforma vem de key.Platform e
// precisa estar na configuração (ErrPlatformUnknown); key precisa ser válida
// (Key.Validate).
//
// O mesmo escopo de conteúdo com texto diferente devolve ErrHashCollision sem
// alterar o que já foi registrado. Re-adicionar a mesma chave com o mesmo texto
// é idempotente.
func (d *PlatformDedupe) Add(key Key, text string) error {
	if err := key.Validate(); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, ok := d.index[key.Platform]; !ok {
		return fmt.Errorf("%w: %q (configuradas: %v)", ErrPlatformUnknown, key.Platform, d.platforms)
	}

	scope := contentScopeOf(key)
	group, ok := d.groups[scope]
	if !ok {
		group = &contentGroup{text: text, entries: make(map[string]PlatformEntry)}
		d.groups[scope] = group
	} else if group.text != text {
		return fmt.Errorf("%w: escopo %s já armazena %q, veio %q",
			ErrHashCollision, scope, group.text, text)
	}
	id := key.String()
	if _, ok := group.entries[id]; !ok {
		group.entries[id] = PlatformEntry{Key: key, Text: text}
	}

	identity := identityScopeOf(key)
	identGroup, ok := d.identities[identity]
	if !ok {
		identGroup = &identityGroup{entries: make(map[string]PlatformEntry)}
		d.identities[identity] = identGroup
	}
	identGroup.entries[id] = PlatformEntry{Key: key, Text: text}
	return nil
}

// PlatformEntry é uma ocorrência de chave + texto em uma plataforma.
type PlatformEntry struct {
	Key  Key
	Text string
}

// Alias mapeia a chave não canônica de um grupo portável para a canônica.
// O texto é o mesmo do grupo (sem colisão), então mora na entrada canônica.
type Alias struct {
	// Platform é key.Platform, repetido para facilitar o agrupamento.
	Platform  string
	Key       Key
	Canonical Key
}

// PlatformSpecific agrupa o conteúdo que não é portável com a origem: existe
// só na origem, ou só em complementos (sem a origem). As entradas mantêm as
// chaves distintas de cada plataforma, ordenadas por Compare.
type PlatformSpecific struct {
	Platform string
	// Origin indica que Platform é a origem da configuração.
	Origin  bool
	Entries []PlatformEntry
}

// IdentityDivergence registra uma identidade fina (FF13: todos os campos da
// chave exceto platform e xxh64) que aparece com mais de um hash. Nada é
// colapsado: as entradas seguem específicas das suas plataformas.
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

// PairStats compara a origem com UM complemento.
type PairStats struct {
	Origin     string
	Complement string

	// Contagens de GRUPOS de conteúdo (escopo + hash).
	Portable       int // nos dois
	OriginOnly     int // só na origem
	ComplementOnly int // só no complemento

	// Únicos por plataforma: Portable + (OriginOnly|ComplementOnly).
	OriginUnique     int
	ComplementUnique int

	// Percentual de Portable sobre os únicos de cada plataforma (0..100; 0
	// quando o denominador é 0).
	PortablePercentOrigin     float64
	PortablePercentComplement float64

	// Hashes distintos de cada categoria, ordenados. O texto de cada hash
	// mora nas entradas (canônicas/específicas).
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
	// Platforms são todas as plataformas, na ordem configurada.
	Platforms []string
	// Canonical tem uma entrada por grupo portável (origem + ao menos um
	// complemento), ordenada por Compare.
	Canonical []PlatformEntry
	// Aliases mapeia as chaves não canônicas dos grupos portáveis às
	// canônicas.
	Aliases []Alias
	// Specifics agrupa o conteúdo não portável, por plataforma na ordem
	// configurada.
	Specifics []PlatformSpecific
	// Divergences registra identidades finas com mais de um hash.
	Divergences []IdentityDivergence
	// Stats traz um par origem→complemento por complemento configurado.
	Stats []PairStats
}

// groupView é a leitura ordenada de um contentGroup no Result.
type groupView struct {
	scope     contentScope
	text      string
	entries   []PlatformEntry
	platforms []string // ordem configurada
	hasOrigin bool
	canonical PlatformEntry
}

// Result devolve o resultado determinístico (independente da ordem de
// inserção): canônicos ordenados por chave, aliases ordenados, específicos por
// plataforma na ordem configurada, divergências de identidade e estatísticas
// por par origem→complemento.
func (d *PlatformDedupe) Result() PlatformResult {
	d.mu.RLock()
	defer d.mu.RUnlock()

	result := PlatformResult{
		Version:   PlatformDedupeVersion,
		Origin:    d.origin,
		Platforms: slices.Clone(d.platforms),
	}

	views := make([]groupView, 0, len(d.groups))
	for scope, group := range d.groups {
		entries := make([]PlatformEntry, 0, len(group.entries))
		platforms := make(map[string]struct{}, len(group.entries))
		for _, entry := range group.entries {
			entries = append(entries, entry)
			platforms[entry.Key.Platform] = struct{}{}
		}
		slices.SortFunc(entries, comparePlatformEntry)
		ordered := make([]string, 0, len(platforms))
		for _, platform := range d.platforms {
			if _, ok := platforms[platform]; ok {
				ordered = append(ordered, platform)
			}
		}
		_, hasOrigin := platforms[d.origin]
		views = append(views, groupView{
			scope:     scope,
			text:      group.text,
			entries:   entries,
			platforms: ordered,
			hasOrigin: hasOrigin,
			canonical: canonicalEntry(entries, d.origin),
		})
	}
	slices.SortFunc(views, func(a, b groupView) int {
		return Compare(a.canonical.Key, b.canonical.Key)
	})

	specifics := make(map[string][]PlatformEntry, len(d.platforms))
	for _, view := range views {
		if view.hasOrigin && len(view.platforms) > 1 {
			result.Canonical = append(result.Canonical, PlatformEntry{
				Key:  view.canonical.Key,
				Text: view.text,
			})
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
			continue
		}
		for _, entry := range view.entries {
			specifics[entry.Key.Platform] = append(specifics[entry.Key.Platform], entry)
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

	result.Divergences = d.divergencesLocked()
	result.Stats = d.statsLocked(views)
	return result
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

// divergencesLocked monta as identidades com mais de um hash, ordenadas pela
// identidade representante.
func (d *PlatformDedupe) divergencesLocked() []IdentityDivergence {
	out := make([]IdentityDivergence, 0, len(d.identities))
	for _, group := range d.identities {
		entries := make([]PlatformEntry, 0, len(group.entries))
		hashes := make(map[string]struct{}, len(group.entries))
		perPlatform := make(map[string]map[string]struct{}, len(d.platforms))
		for _, entry := range group.entries {
			entries = append(entries, entry)
			hashes[entry.Key.XXH64] = struct{}{}
			if perPlatform[entry.Key.Platform] == nil {
				perPlatform[entry.Key.Platform] = make(map[string]struct{})
			}
			perPlatform[entry.Key.Platform][entry.Key.XXH64] = struct{}{}
		}
		if len(hashes) <= 1 {
			continue
		}
		slices.SortFunc(entries, comparePlatformEntry)
		platforms := make([]string, 0, len(perPlatform))
		for _, platform := range d.platforms {
			if _, ok := perPlatform[platform]; ok {
				platforms = append(platforms, platform)
			}
		}
		hashList := make([]string, 0, len(hashes))
		for hash := range hashes {
			hashList = append(hashList, hash)
		}
		slices.Sort(hashList)
		within := false
		for _, platformHashes := range perPlatform {
			if len(platformHashes) > 1 {
				within = true
				break
			}
		}
		divergence := IdentityDivergence{
			Identity:       identityKey(entries[0].Key),
			Platforms:      platforms,
			Hashes:         hashList,
			Entries:        entries,
			WithinPlatform: within,
		}
		out = append(out, divergence)
	}
	slices.SortFunc(out, func(a, b IdentityDivergence) int {
		return Compare(a.Identity, b.Identity)
	})
	return out
}

// statsLocked compara a origem com cada complemento sobre os grupos de
// conteúdo.
func (d *PlatformDedupe) statsLocked(views []groupView) []PairStats {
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
			case hasOrigin && hasComplement:
				pair.Portable++
				portable[view.scope.XXH64] = struct{}{}
			case hasOrigin:
				pair.OriginOnly++
				originOnly[view.scope.XXH64] = struct{}{}
			case hasComplement:
				pair.ComplementOnly++
				complementOnly[view.scope.XXH64] = struct{}{}
			}
		}
		pair.OriginUnique = pair.Portable + pair.OriginOnly
		pair.ComplementUnique = pair.Portable + pair.ComplementOnly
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
// deduplicadas por plataforma (canônicas, aliases e específicas) com o texto
// resolvido. É a entrada do dedupe de CONTEÚDO: a ordem recomendada é primeiro
// o dedupe de plataforma e depois o de conteúdo, alimentando um
// Builder/ContentPool com estas entradas (canônica antes do alias) para que o
// pool interna o texto uma vez e os aliases virem referências. Plataformas sem
// entradas ficam de fora.
func (r PlatformResult) ByPlatform() []PlatformEntries {
	texts := make(map[string]string, len(r.Canonical))
	for _, entry := range r.Canonical {
		texts[entry.Key.String()] = entry.Text
	}
	out := make([]PlatformEntries, 0, len(r.Platforms))
	for _, platform := range r.Platforms {
		bucket := PlatformEntries{Platform: platform, Origin: platform == r.Origin}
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
