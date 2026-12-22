package textkey

import (
	"errors"
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"testing"
)

const (
	ffxPathPC  = "ffx_ps2/ffx/master/new_uspc/event/obj_ps3/az/azit0000/azit0000.bin"
	ffxPathPS3 = "FFX_Data/GameData/PS3Data/LocKit/FFX_LOC_KIT_PS3_US.BIN"
	ff13Path   = "zone/z004/txtres/ac/ac_bodm_230/txtres"
)

// platformTestKey monta uma chave FFX válida para o dedupe de plataforma.
func platformTestKey(platform, path, text string) Key {
	return Key{
		Title:    "FFX",
		Version:  "HD",
		Platform: platform,
		Locale:   "us",
		Path:     path,
		Order:    1,
		XXH64:    ContentHash(text),
		Raw:      text,
	}
}

// ff13PlatformKey monta uma chave FF13 válida com identidade (path/order/raw)
// controlada, para o caso de divergência.
func ff13PlatformKey(platform, path string, order uint64, raw, text string) Key {
	return Key{
		Title:    "FF13",
		Version:  "1",
		Platform: platform,
		Part:     "part1",
		Locale:   "us",
		Path:     path,
		Order:    order,
		XXH64:    ContentHash(text),
		Raw:      raw,
	}
}

func mustAddPlatform(t *testing.T, d *PlatformDedupe, key Key, text string) {
	t.Helper()
	if err := d.Add(key, text); err != nil {
		t.Fatalf("Add(%s): %v", key, err)
	}
}

func specificFor(t *testing.T, result PlatformResult, platform string) PlatformSpecific {
	t.Helper()
	for _, specific := range result.Specifics {
		if specific.Platform == platform {
			return specific
		}
	}
	t.Fatalf("plataforma %q ausente dos específicos: %#v", platform, result.Specifics)
	return PlatformSpecific{}
}

func statsFor(t *testing.T, result PlatformResult, complement string) PairStats {
	t.Helper()
	for _, stats := range result.Stats {
		if stats.Complement == complement {
			return stats
		}
	}
	t.Fatalf("complemento %q ausente das estatísticas: %#v", complement, result.Stats)
	return PairStats{}
}

// 1. Mesmo texto (hash) na origem e nos complementos: uma canônica (da
// origem) + aliases, e 100% portável em cada par.
func TestPlatformDedupePortable(t *testing.T) {
	d := NewPlatformDedupe("pc", "ps3", "ps4")
	text := "Olá, mundo!"
	paths := map[string]string{
		"pc":  ffxPathPC,
		"ps3": ffxPathPS3,
		"ps4": "FFX_Data/GameData/PS4Data/LocKit/FFX_LOC_KIT_PS4_US.BIN",
	}
	// Inserção fora da ordem configurada de propósito.
	for _, platform := range []string{"ps4", "ps3", "pc"} {
		mustAddPlatform(t, d, platformTestKey(platform, paths[platform], text), text)
	}

	result := d.Result()
	if result.Version != PlatformDedupeVersion || result.Origin != "pc" {
		t.Fatalf("cabeçalho = %#v", result)
	}
	if want := []string{"pc", "ps3", "ps4"}; !slices.Equal(result.Platforms, want) {
		t.Fatalf("Platforms() = %v, quer %v", result.Platforms, want)
	}
	if len(result.Canonical) != 1 {
		t.Fatalf("%d canônicas, quer 1: %#v", len(result.Canonical), result.Canonical)
	}
	canonical := result.Canonical[0]
	if canonical.Key.Platform != "pc" || canonical.Text != text {
		t.Fatalf("canônica = %#v, quer a chave da origem com %q", canonical, text)
	}
	if len(result.Aliases) != 2 {
		t.Fatalf("%d aliases, quer 2: %#v", len(result.Aliases), result.Aliases)
	}
	for _, alias := range result.Aliases {
		if alias.Canonical.String() != canonical.Key.String() {
			t.Fatalf("alias %q aponta para %q, quer %q",
				alias.Key, alias.Canonical, canonical.Key)
		}
	}
	if len(result.Specifics) != 0 {
		t.Fatalf("específicos = %#v, quer vazio", result.Specifics)
	}
	if len(result.Divergences) != 0 {
		t.Fatalf("divergências = %#v, quer vazio", result.Divergences)
	}
	if len(result.Stats) != 2 || result.Stats[0].Complement != "ps3" || result.Stats[1].Complement != "ps4" {
		t.Fatalf("Stats fora da ordem configurada: %#v", result.Stats)
	}
	for _, stats := range result.Stats {
		if stats.Portable != 1 || stats.OriginOnly != 0 || stats.ComplementOnly != 0 {
			t.Fatalf("stats %s: %#v", stats.Complement, stats)
		}
		if stats.OriginUnique != 1 || stats.ComplementUnique != 1 {
			t.Fatalf("únicos %s: %#v", stats.Complement, stats)
		}
		if stats.PortablePercentOrigin != 100 || stats.PortablePercentComplement != 100 {
			t.Fatalf("percentuais %s = (%v, %v), quer (100, 100)",
				stats.Complement, stats.PortablePercentOrigin, stats.PortablePercentComplement)
		}
	}
}

// 2. Texto só da origem e texto só de um complemento: específicos isolados,
// nunca colapsados.
func TestPlatformDedupeSpecificIsolated(t *testing.T) {
	d := NewPlatformDedupe("pc", "ps3")
	const originText, complementText = "só no pc", "só no ps3"
	mustAddPlatform(t, d, platformTestKey("pc", ffxPathPC, originText), originText)
	mustAddPlatform(t, d, platformTestKey("ps3", ffxPathPS3, complementText), complementText)

	result := d.Result()
	if len(result.Canonical) != 0 || len(result.Aliases) != 0 {
		t.Fatalf("conteúdo isolado não pode colapsar: %#v / %#v", result.Canonical, result.Aliases)
	}
	pc := specificFor(t, result, "pc")
	if !pc.Origin || len(pc.Entries) != 1 || pc.Entries[0].Text != originText {
		t.Fatalf("específico pc = %#v", pc)
	}
	ps3 := specificFor(t, result, "ps3")
	if ps3.Origin || len(ps3.Entries) != 1 || ps3.Entries[0].Text != complementText {
		t.Fatalf("específico ps3 = %#v", ps3)
	}
	stats := statsFor(t, result, "ps3")
	if stats.Portable != 0 || stats.OriginOnly != 1 || stats.ComplementOnly != 1 {
		t.Fatalf("stats = %#v", stats)
	}
	if stats.OriginUnique != 1 || stats.ComplementUnique != 1 {
		t.Fatalf("únicos = %#v", stats)
	}
	if stats.PortablePercentOrigin != 0 || stats.PortablePercentComplement != 0 {
		t.Fatalf("percentuais = (%v, %v), quer (0, 0)",
			stats.PortablePercentOrigin, stats.PortablePercentComplement)
	}
}

// 3. Caso FF13: mesma identidade (tudo exceto platform/xxh64) com hashes
// diferentes entre plataformas → divergência registrada e nada colapsado.
func TestPlatformDedupeIdentityDivergenceAcrossPlatforms(t *testing.T) {
	d := NewPlatformDedupe("pc", "ps3")
	pcKey := ff13PlatformKey("pc", ff13Path, 5, "ZTR-1", "Hello!")
	ps3Key := ff13PlatformKey("ps3", ff13Path, 5, "ZTR-1", "Hi!")
	mustAddPlatform(t, d, pcKey, "Hello!")
	mustAddPlatform(t, d, ps3Key, "Hi!")

	result := d.Result()
	if len(result.Canonical) != 0 || len(result.Aliases) != 0 {
		t.Fatalf("identidade divergente não pode colapsar: %#v / %#v", result.Canonical, result.Aliases)
	}
	if len(result.Divergences) != 1 {
		t.Fatalf("%d divergências, quer 1: %#v", len(result.Divergences), result.Divergences)
	}
	divergence := result.Divergences[0]
	if divergence.Identity.Platform != "" || divergence.Identity.XXH64 != "" {
		t.Fatalf("identidade deveria zerar platform/xxh64: %#v", divergence.Identity)
	}
	if divergence.Identity.Path != ff13Path || divergence.Identity.Order != 5 || divergence.Identity.Raw != "ZTR-1" {
		t.Fatalf("identidade = %#v", divergence.Identity)
	}
	if want := []string{"pc", "ps3"}; !slices.Equal(divergence.Platforms, want) {
		t.Fatalf("Platforms = %v, quer %v", divergence.Platforms, want)
	}
	wantHashes := []string{pcKey.XXH64, ps3Key.XXH64}
	slices.Sort(wantHashes)
	if !slices.Equal(divergence.Hashes, wantHashes) {
		t.Fatalf("Hashes = %v, quer %v", divergence.Hashes, wantHashes)
	}
	if len(divergence.Entries) != 2 {
		t.Fatalf("%d entradas na divergência, quer 2", len(divergence.Entries))
	}
	if divergence.WithinPlatform {
		t.Fatal("hashes estão em plataformas diferentes, não na mesma")
	}
	if got := len(specificFor(t, result, "pc").Entries); got != 1 {
		t.Fatalf("específicos pc = %d, quer 1", got)
	}
	if got := len(specificFor(t, result, "ps3").Entries); got != 1 {
		t.Fatalf("específicos ps3 = %d, quer 1", got)
	}
}

// 4. Mesma identidade com mais de um hash DENTRO da mesma plataforma →
// registrada (WithinPlatform).
func TestPlatformDedupeIdentityDivergenceWithinPlatform(t *testing.T) {
	d := NewPlatformDedupe("pc", "ps3")
	first := ff13PlatformKey("pc", ff13Path, 5, "ZTR-1", "Hello!")
	second := ff13PlatformKey("pc", ff13Path, 5, "ZTR-1", "Hi!")
	mustAddPlatform(t, d, first, "Hello!")
	mustAddPlatform(t, d, second, "Hi!")

	result := d.Result()
	if len(result.Divergences) != 1 {
		t.Fatalf("%d divergências, quer 1: %#v", len(result.Divergences), result.Divergences)
	}
	divergence := result.Divergences[0]
	if !divergence.WithinPlatform {
		t.Fatal("WithinPlatform = false, quer true (dois hashes na mesma plataforma)")
	}
	if want := []string{"pc"}; !slices.Equal(divergence.Platforms, want) {
		t.Fatalf("Platforms = %v, quer %v", divergence.Platforms, want)
	}
	if len(divergence.Hashes) != 2 {
		t.Fatalf("Hashes = %v, quer 2 distintos", divergence.Hashes)
	}
	if got := len(specificFor(t, result, "pc").Entries); got != 2 {
		t.Fatalf("específicos pc = %d, quer 2 (nada colapsado)", got)
	}
}

// 5. Mesmo hash em title/version/part/locale diferentes: NUNCA casa (sem
// mistura de jogos, versões, partes ou idiomas).
func TestPlatformDedupeScopeSeparation(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Key)
	}{
		{"title", func(k *Key) { k.Title = "FFX-2" }},
		{"version", func(k *Key) { k.Version = "v2" }},
		{"part", func(k *Key) { k.Part = "part2" }},
		{"locale", func(k *Key) { k.Locale = "br" }},
	}
	const text = "mesmo texto"
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := NewPlatformDedupe("pc", "ps3")
			origin := platformTestKey("pc", ffxPathPC, text)
			other := platformTestKey("ps3", ffxPathPS3, text)
			tc.mutate(&other)
			if other.XXH64 != origin.XXH64 {
				t.Fatal("o teste precisa manter o mesmo hash")
			}
			mustAddPlatform(t, d, origin, text)
			mustAddPlatform(t, d, other, text)

			result := d.Result()
			if len(result.Canonical) != 0 || len(result.Aliases) != 0 {
				t.Fatalf("escopos diferentes casaram: %#v / %#v", result.Canonical, result.Aliases)
			}
			stats := statsFor(t, result, "ps3")
			if stats.Portable != 0 || stats.OriginUnique != 1 || stats.ComplementUnique != 1 {
				t.Fatalf("stats = %#v", stats)
			}
		})
	}
}

// 6. Paths diferentes com o mesmo hash (FFX): casam.
func TestPlatformDedupeMatchesDifferentPaths(t *testing.T) {
	d := NewPlatformDedupe("steam", "ps3")
	const text = "fala do evento"
	origin := platformTestKey("steam", ffxPathPC, text)
	complement := platformTestKey("ps3", ffxPathPS3, text)
	mustAddPlatform(t, d, origin, text)
	mustAddPlatform(t, d, complement, text)

	result := d.Result()
	if len(result.Canonical) != 1 || result.Canonical[0].Key.String() != origin.String() {
		t.Fatalf("canônica = %#v, quer a chave da origem %q", result.Canonical, origin)
	}
	if len(result.Aliases) != 1 || result.Aliases[0].Key.String() != complement.String() {
		t.Fatalf("aliases = %#v, quer o path do complemento", result.Aliases)
	}
	if stats := statsFor(t, result, "ps3"); stats.Portable != 1 {
		t.Fatalf("stats = %#v, quer 1 portável", stats)
	}
}

// 7. Mesmo hash com textos diferentes → ErrHashCollision (nunca escolhe um
// em silêncio).
func TestPlatformDedupeHashCollision(t *testing.T) {
	d := NewPlatformDedupe("pc", "ps3")
	hash := ContentHash("Hello!")
	first := platformTestKey("pc", ffxPathPC, "Hello!")
	first.XXH64 = hash
	second := platformTestKey("ps3", ffxPathPS3, "Olá!")
	second.XXH64 = hash

	mustAddPlatform(t, d, first, "Hello!")
	err := d.Add(second, "Olá!")
	if !errors.Is(err, ErrHashCollision) {
		t.Fatalf("Add com texto diferente: err = %v, quer ErrHashCollision", err)
	}

	result := d.Result()
	if len(result.Aliases) != 0 {
		t.Fatalf("colisão virou alias: %#v", result.Aliases)
	}
	pc := specificFor(t, result, "pc")
	if len(pc.Entries) != 1 || pc.Entries[0].Text != "Hello!" {
		t.Fatalf("texto armazenado mudou: %#v", pc.Entries)
	}
}

// 8. Plataforma fora da configuração → ErrPlatformUnknown.
func TestPlatformDedupeUnknownPlatform(t *testing.T) {
	d := NewPlatformDedupe("pc", "ps3")
	err := d.Add(platformTestKey("ps4", ffxPathPC, "texto"), "texto")
	if !errors.Is(err, ErrPlatformUnknown) {
		t.Fatalf("Add em plataforma não configurada: err = %v, quer ErrPlatformUnknown", err)
	}
	if got := d.Result(); len(got.Canonical) != 0 || len(got.Specifics) != 0 {
		t.Fatalf("entrada rejeitada entrou no resultado: %#v", got)
	}
}

// 9. Determinismo: ordens de inserção embaralhadas produzem o MESMO Result()
// (canônicas, aliases, específicos, divergências e stats).
func TestPlatformDedupeDeterministic(t *testing.T) {
	type line struct {
		key  Key
		text string
	}
	lines := []line{
		{platformTestKey("pc", ffxPathPC, "portátil"), "portátil"},
		{platformTestKey("ps3", ffxPathPS3, "portátil"), "portátil"},
		{platformTestKey("ps4", "FFX_Data/GameData/PS4Data/LocKit/FFX_LOC_KIT_PS4_US.BIN", "portátil"), "portátil"},
		{platformTestKey("pc", "ffx_ps2/ffx/master/new_uspc/help/now_help/now_help.sps2", "só pc"), "só pc"},
		{platformTestKey("ps3", "FFX_Data/GameData/PS3Data/LocKit/FFX_LOC_KIT_PS3_JP.BIN", "só ps3"), "só ps3"},
		{platformTestKey("ps4", "FFX_Data/GameData/PS4Data/LocKit/FFX_LOC_KIT_PS4_JP.BIN", "só ps4"), "só ps4"},
		{ff13PlatformKey("pc", ff13Path, 5, "ZTR-1", "divergente pc"), "divergente pc"},
		{ff13PlatformKey("ps3", ff13Path, 5, "ZTR-1", "divergente ps3"), "divergente ps3"},
		{ff13PlatformKey("ps3", "txtres/resident/book/txtres", 9, "ZTR-2", "só ps3 ff13"), "só ps3 ff13"},
	}

	build := func(order []line) PlatformResult {
		d := NewPlatformDedupe("pc", "ps3", "ps4")
		for _, item := range order {
			mustAddPlatform(t, d, item.key, item.text)
		}
		return d.Result()
	}

	want := build(lines)
	rng := rand.New(rand.NewSource(7))
	for seed := 0; seed < 10; seed++ {
		shuffled := slices.Clone(lines)
		rng.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
		if got := build(shuffled); !reflect.DeepEqual(got, want) {
			t.Fatalf("seed %d: Result() divergiu da ordem original:\n  veio %#v\n  quer %#v", seed, got, want)
		}
	}
}

// 10. Combinação com o dedupe de conteúdo: o resultado de plataforma alimenta
// o Builder/ContentPool, com literais na canônica, refs nos aliases e
// resolução por locale.
func TestPlatformDedupeFeedsContentPool(t *testing.T) {
	d := NewPlatformDedupe("pc", "ps3")
	hash := ContentHash("Hello!")
	makeKey := func(platform, path, locale, text string) Key {
		key := platformTestKey(platform, path, text)
		key.Locale = locale
		key.XXH64 = hash
		return key
	}
	usPC := makeKey("pc", ffxPathPC, "us", "Hello!")
	brPC := makeKey("pc", ffxPathPC, "br", "Olá!")
	usPS3 := makeKey("ps3", ffxPathPS3, "us", "Hello!")
	brPS3 := makeKey("ps3", ffxPathPS3, "br", "Olá!")
	for _, item := range []struct {
		key  Key
		text string
	}{{usPC, "Hello!"}, {usPS3, "Hello!"}, {brPC, "Olá!"}, {brPS3, "Olá!"}} {
		mustAddPlatform(t, d, item.key, item.text)
	}

	builder := NewBuilder()
	literals := make(map[string]bool)
	for _, bucket := range d.Result().ByPlatform() {
		for _, entry := range bucket.Entries {
			cell, err := builder.Add(entry.Key, entry.Text)
			if err != nil {
				t.Fatalf("Builder.Add(%s): %v", entry.Key, err)
			}
			literals[entry.Key.String()] = cell.IsLiteral()
		}
	}
	if !literals[usPC.String()] || !literals[brPC.String()] {
		t.Fatalf("canônicas deveriam ser literais: %#v", literals)
	}
	if literals[usPS3.String()] || literals[brPS3.String()] {
		t.Fatalf("aliases deveriam ser referências: %#v", literals)
	}
	if got := builder.Pool().Len(); got != 2 {
		t.Fatalf("pool tem %d conteúdos, quer 2 (us e br)", got)
	}

	dict := builder.Dictionary()
	cases := []struct {
		key    Key
		locale string
		want   string
	}{
		{usPS3, "us", "Hello!"},
		{brPS3, "br", "Olá!"},
		{usPS3, "br", "Olá!"}, // mesmo hash resolve o texto do locale pedido
		{brPC, "us", "Hello!"},
	}
	for _, tc := range cases {
		got, err := dict.Resolve(tc.key, tc.locale)
		if err != nil {
			t.Fatalf("Resolve(%s, %q): %v", tc.key, tc.locale, err)
		}
		if got != tc.want {
			t.Fatalf("Resolve(%s, %q) = %q, quer %q", tc.key, tc.locale, got, tc.want)
		}
	}
}

// 11. Cem arquivos repetidos entre plataformas: chaves distintas, uma
// canônica por grupo, aliases corretos e 100% portável.
func TestPlatformDedupeHundredFiles(t *testing.T) {
	const n = 100
	d := NewPlatformDedupe("pc", "ps3")
	for i := 0; i < n; i++ {
		text := fmt.Sprintf("linha %03d", i)
		path := fmt.Sprintf("zone/z004/txtres/ac/ac_bodm_230/arquivo_%03d/txtres", i)
		mustAddPlatform(t, d, ff13PlatformKey("pc", path, uint64(i), text, text), text)
		mustAddPlatform(t, d, ff13PlatformKey("ps3", path, uint64(i), text, text), text)
	}

	result := d.Result()
	if len(result.Canonical) != n {
		t.Fatalf("%d canônicas, quer %d", len(result.Canonical), n)
	}
	if len(result.Aliases) != n {
		t.Fatalf("%d aliases, quer %d", len(result.Aliases), n)
	}
	canonical := make(map[string]struct{}, n)
	for _, entry := range result.Canonical {
		if entry.Key.Platform != "pc" {
			t.Fatalf("canônica fora da origem: %s", entry.Key)
		}
		canonical[entry.Key.String()] = struct{}{}
	}
	seen := make(map[string]struct{}, 2*n)
	for _, alias := range result.Aliases {
		if _, ok := canonical[alias.Canonical.String()]; !ok {
			t.Fatalf("alias %s aponta para canônica desconhecida %s", alias.Key, alias.Canonical)
		}
		if alias.Platform != "ps3" {
			t.Fatalf("alias fora do complemento: %s", alias.Key)
		}
		if _, dup := seen[alias.Key.String()]; dup {
			t.Fatalf("alias repetido: %s", alias.Key)
		}
		seen[alias.Key.String()] = struct{}{}
	}
	if len(seen) != n {
		t.Fatalf("%d chaves distintas nos aliases, quer %d", len(seen), n)
	}
	stats := statsFor(t, result, "ps3")
	if stats.Portable != n || stats.OriginUnique != n || stats.ComplementUnique != n {
		t.Fatalf("stats = %#v, quer %d portáveis de %d", stats, n, n)
	}
	if stats.PortablePercentOrigin != 100 || stats.PortablePercentComplement != 100 {
		t.Fatalf("percentuais = (%v, %v), quer (100, 100)",
			stats.PortablePercentOrigin, stats.PortablePercentComplement)
	}
}

// 12. A origem é a primeira da CONFIGURAÇÃO, não a primeira inserida: a
// classificação segue a configuração.
func TestPlatformDedupeOriginFollowsConfiguration(t *testing.T) {
	d := NewPlatformDedupe("pc", "ps3", "ps4")
	const text = "compartilhado"
	mustAddPlatform(t, d, platformTestKey("ps4", "path/d", text), text)
	mustAddPlatform(t, d, platformTestKey("ps3", "path/c", text), text)
	mustAddPlatform(t, d, platformTestKey("pc", "path/a", text), text)

	result := d.Result()
	if len(result.Canonical) != 1 || result.Canonical[0].Key.Platform != "pc" {
		t.Fatalf("canônica = %#v, quer a plataforma de origem (pc)", result.Canonical)
	}
	for _, alias := range result.Aliases {
		if alias.Canonical.Platform != "pc" {
			t.Fatalf("alias %s aponta para %s, quer a origem", alias.Key, alias.Canonical)
		}
	}

	// Um grupo só de complementos (sem a origem) continua específico, mesmo
	// com a origem configurada.
	d2 := NewPlatformDedupe("pc", "ps3", "ps4")
	const other = "sem a origem"
	mustAddPlatform(t, d2, platformTestKey("ps4", "path/f", other), other)
	mustAddPlatform(t, d2, platformTestKey("ps3", "path/e", other), other)
	other2 := d2.Result()
	if len(other2.Canonical) != 0 || len(other2.Aliases) != 0 {
		t.Fatalf("grupo sem origem colapsou: %#v / %#v", other2.Canonical, other2.Aliases)
	}
	if got := len(specificFor(t, other2, "ps3").Entries); got != 1 {
		t.Fatalf("específicos ps3 = %d, quer 1", got)
	}
	if got := len(specificFor(t, other2, "ps4").Entries); got != 1 {
		t.Fatalf("específicos ps4 = %d, quer 1", got)
	}
}
