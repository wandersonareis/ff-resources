package textkey

import (
	"errors"
	"math/rand"
	"reflect"
	"slices"
	"strconv"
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

// ff13PlatformKey monta uma chave FF13 válida com identidade
// (path/order/raw) controlada.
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

func commonFor(t *testing.T, result PlatformResult, path string) CommonEntry {
	t.Helper()
	for _, entry := range result.Common {
		if entry.Key.Path == path {
			return entry
		}
	}
	t.Fatalf("common do path %q ausente: %#v", path, result.Common)
	return CommonEntry{}
}

func bucketFor(t *testing.T, buckets []PlatformEntries, platform string) PlatformEntries {
	t.Helper()
	for _, bucket := range buckets {
		if bucket.Platform == platform {
			return bucket
		}
	}
	t.Fatalf("plataforma %q ausente dos buckets: %#v", platform, buckets)
	return PlatformEntries{}
}

// Regra 2: linha idêntica em steam/ps3 (mesmo path/order/raw/variant/locale/
// hash). No modo padrão: 1 canônica (origem) + 1 alias. No modo common: 1
// entrada common com o conjunto das plataformas.
func TestPlatformDedupeIdenticalLine(t *testing.T) {
	const text = "Olá, mundo!"
	steam := platformTestKey("steam", ffxPathPC, text)
	steam.Order = 7
	steam.Variant = "v"
	ps3 := steam
	ps3.Platform = "ps3"

	t.Run("padrão", func(t *testing.T) {
		d := NewPlatformDedupe("steam", "ps3")
		mustAddPlatform(t, d, ps3, text) // origem não é a primeira inserida
		mustAddPlatform(t, d, steam, text)

		result := d.Result()
		if result.CommonMode || len(result.Common) != 0 {
			t.Fatalf("modo padrão não pode ter Common: %#v", result.Common)
		}
		if len(result.Canonical) != 1 || result.Canonical[0].Key.String() != steam.String() {
			t.Fatalf("canônica = %#v, quer a origem %q", result.Canonical, steam)
		}
		if len(result.Aliases) != 1 || result.Aliases[0].Key.String() != ps3.String() {
			t.Fatalf("aliases = %#v, quer o ps3", result.Aliases)
		}
		if result.Aliases[0].Canonical.String() != steam.String() {
			t.Fatalf("alias aponta para %q, quer %q", result.Aliases[0].Canonical, steam)
		}
		if len(result.Specifics) != 0 || len(result.Divergences) != 0 || len(result.ContentOnly) != 0 {
			t.Fatalf("resultado inesperado: %#v", result)
		}
		stats := statsFor(t, result, "ps3")
		if stats.Portable != 1 || stats.OriginUnique != 1 || stats.ComplementUnique != 1 {
			t.Fatalf("stats = %#v", stats)
		}
		if stats.PortablePercentOrigin != 100 || stats.PortablePercentComplement != 100 {
			t.Fatalf("percentuais = (%v, %v), quer (100, 100)",
				stats.PortablePercentOrigin, stats.PortablePercentComplement)
		}
	})

	t.Run("common", func(t *testing.T) {
		d := NewPlatformDedupe("steam", "ps3").WithCommonPlatform()
		mustAddPlatform(t, d, ps3, text)
		mustAddPlatform(t, d, steam, text)

		result := d.Result()
		if !result.CommonMode {
			t.Fatal("CommonMode = false, quer true")
		}
		if len(result.Canonical) != 0 || len(result.Aliases) != 0 {
			t.Fatalf("modo common não pode ter canônica/alias: %#v / %#v", result.Canonical, result.Aliases)
		}
		if len(result.Common) != 1 {
			t.Fatalf("%d entradas common, quer 1: %#v", len(result.Common), result.Common)
		}
		common := result.Common[0]
		if common.Key.Platform != CommonPlatform {
			t.Fatalf("Platform = %q, quer %q", common.Key.Platform, CommonPlatform)
		}
		if want := []string{"steam", "ps3"}; !slices.Equal(common.Platforms, want) {
			t.Fatalf("Platforms = %v, quer %v", common.Platforms, want)
		}
		if common.Text != text {
			t.Fatalf("texto = %q, quer %q", common.Text, text)
		}
		if want := []string{"steam", "ps3"}; !slices.Equal(result.CommonPlatforms(), want) {
			t.Fatalf("CommonPlatforms() = %v, quer %v", result.CommonPlatforms(), want)
		}
		// Regra 7: ByPlatform expande common para cada plataforma do conjunto.
		buckets := result.ByPlatform()
		if len(buckets) != 2 {
			t.Fatalf("%d buckets, quer 2: %#v", len(buckets), buckets)
		}
		for platform, want := range map[string]Key{"steam": steam, "ps3": ps3} {
			bucket := bucketFor(t, buckets, platform)
			if len(bucket.Entries) != 1 || bucket.Entries[0].Key.String() != want.String() {
				t.Fatalf("bucket %s = %#v, quer a chave real %q", platform, bucket.Entries, want)
			}
		}
	})
}

// Regra 5: mesmo texto/hash com identidade diferente (luca0100 com order
// diferente) → ContentOnly, nunca common/alias, e 0 portáveis.
func TestPlatformDedupeContentOnly(t *testing.T) {
	steam := ff13PlatformKey("steam", ff13Path, 10, "luca0100", "luca0100")
	ps3 := ff13PlatformKey("ps3", ff13Path, 20, "luca0100", "luca0100")

	for _, commonMode := range []bool{false, true} {
		name := "padrão"
		if commonMode {
			name = "common"
		}
		t.Run(name, func(t *testing.T) {
			d := NewPlatformDedupe("steam", "ps3")
			if commonMode {
				d.WithCommonPlatform()
			}
			mustAddPlatform(t, d, steam, "luca0100")
			mustAddPlatform(t, d, ps3, "luca0100")

			result := d.Result()
			if len(result.Canonical) != 0 || len(result.Aliases) != 0 || len(result.Common) != 0 {
				t.Fatalf("ContentOnly foi reduzido: %#v / %#v / %#v",
					result.Canonical, result.Aliases, result.Common)
			}
			if len(result.ContentOnly) != 1 {
				t.Fatalf("%d grupos ContentOnly, quer 1: %#v", len(result.ContentOnly), result.ContentOnly)
			}
			group := result.ContentOnly[0]
			if group.Hash != steam.XXH64 || group.Text != "luca0100" {
				t.Fatalf("grupo = %#v", group)
			}
			if want := []string{"steam", "ps3"}; !slices.Equal(group.Platforms, want) {
				t.Fatalf("Platforms = %v, quer %v", group.Platforms, want)
			}
			if len(group.Entries) != 2 {
				t.Fatalf("%d entradas, quer 2", len(group.Entries))
			}
			// As duas entradas reais continuam específicas das suas plataformas.
			if got := len(specificFor(t, result, "steam").Entries); got != 1 {
				t.Fatalf("específicos steam = %d, quer 1", got)
			}
			if got := len(specificFor(t, result, "ps3").Entries); got != 1 {
				t.Fatalf("específicos ps3 = %d, quer 1", got)
			}
			stats := statsFor(t, result, "ps3")
			if stats.Portable != 0 || stats.ContentOnly != 1 {
				t.Fatalf("stats = %#v, quer 0 portáveis e 1 ContentOnly", stats)
			}
		})
	}
}

// Regra 4: mesma identidade com hashes diferentes → divergência, 2 entradas
// reais, nunca common/alias. Também registra mais de um hash na mesma
// plataforma.
func TestPlatformDedupeIdentityDivergence(t *testing.T) {
	t.Run("entre plataformas", func(t *testing.T) {
		d := NewPlatformDedupe("pc", "ps3").WithCommonPlatform()
		pc := ff13PlatformKey("pc", ff13Path, 5, "ZTR-1", "Hello!")
		ps3 := ff13PlatformKey("ps3", ff13Path, 5, "ZTR-1", "Hi!")
		mustAddPlatform(t, d, pc, "Hello!")
		mustAddPlatform(t, d, ps3, "Hi!")

		result := d.Result()
		if len(result.Common) != 0 || len(result.Canonical) != 0 || len(result.Aliases) != 0 {
			t.Fatalf("divergência foi reduzida: %#v / %#v / %#v",
				result.Common, result.Canonical, result.Aliases)
		}
		if len(result.Divergences) != 1 {
			t.Fatalf("%d divergências, quer 1: %#v", len(result.Divergences), result.Divergences)
		}
		divergence := result.Divergences[0]
		if divergence.Identity.Platform != "" || divergence.Identity.XXH64 != "" {
			t.Fatalf("identidade deveria zerar platform/xxh64: %#v", divergence.Identity)
		}
		if want := []string{"pc", "ps3"}; !slices.Equal(divergence.Platforms, want) {
			t.Fatalf("Platforms = %v, quer %v", divergence.Platforms, want)
		}
		if len(divergence.Hashes) != 2 || divergence.WithinPlatform {
			t.Fatalf("divergência = %#v", divergence)
		}
		if got := len(specificFor(t, result, "pc").Entries); got != 1 {
			t.Fatalf("específicos pc = %d, quer 1", got)
		}
		if got := len(specificFor(t, result, "ps3").Entries); got != 1 {
			t.Fatalf("específicos ps3 = %d, quer 1", got)
		}
		stats := statsFor(t, result, "ps3")
		if stats.Portable != 0 || stats.Divergent != 1 {
			t.Fatalf("stats = %#v, quer 0 portáveis e 1 divergente", stats)
		}
	})

	t.Run("dentro da plataforma", func(t *testing.T) {
		d := NewPlatformDedupe("pc", "ps3")
		first := ff13PlatformKey("pc", ff13Path, 5, "ZTR-1", "Hello!")
		second := ff13PlatformKey("pc", ff13Path, 5, "ZTR-1", "Hi!")
		mustAddPlatform(t, d, first, "Hello!")
		mustAddPlatform(t, d, second, "Hi!")

		result := d.Result()
		if len(result.Divergences) != 1 || !result.Divergences[0].WithinPlatform {
			t.Fatalf("divergências = %#v, quer 1 com WithinPlatform", result.Divergences)
		}
		if want := []string{"pc"}; !slices.Equal(result.Divergences[0].Platforms, want) {
			t.Fatalf("Platforms = %v, quer %v", result.Divergences[0].Platforms, want)
		}
		if got := len(specificFor(t, result, "pc").Entries); got != 2 {
			t.Fatalf("específicos pc = %d, quer 2 (nada colapsado)", got)
		}
	})
}

// Regra 2 + teste obrigatório: 3 plataformas. Idêntica nas 3 → 1 common com as
// 3; idêntica em 2 (complementos) → common com as 2 e a terceira específica.
func TestPlatformDedupeThreePlatforms(t *testing.T) {
	d := NewPlatformDedupe("pc", "ps3", "ps4").WithCommonPlatform()

	all := platformTestKey("pc", ffxPathPC, "nas três")
	allPS3, allPS4 := all, all
	allPS3.Platform, allPS4.Platform = "ps3", "ps4"

	two := platformTestKey("ps3", "ffx_ps2/ffx/master/new_uspc/help/now_help/now_help.sps2", "nas duas")
	twoPS4 := two
	twoPS4.Platform = "ps4"

	lone := platformTestKey("pc", "ffx_ps2/ffx/master/new_uspc/menu/menu.bin", "só no pc")

	for _, item := range []struct {
		key  Key
		text string
	}{
		{allPS4, "nas três"}, {two, "nas duas"}, {all, "nas três"},
		{lone, "só no pc"}, {twoPS4, "nas duas"}, {allPS3, "nas três"},
	} {
		mustAddPlatform(t, d, item.key, item.text)
	}

	result := d.Result()
	if len(result.Common) != 2 {
		t.Fatalf("%d entradas common, quer 2: %#v", len(result.Common), result.Common)
	}
	if got := commonFor(t, result, ffxPathPC); !slices.Equal(got.Platforms, []string{"pc", "ps3", "ps4"}) {
		t.Fatalf("common das três = %v, quer [pc ps3 ps4]", got.Platforms)
	}
	if got := commonFor(t, result, two.Path); !slices.Equal(got.Platforms, []string{"ps3", "ps4"}) {
		t.Fatalf("common das duas = %v, quer [ps3 ps4]", got.Platforms)
	}
	if got := len(specificFor(t, result, "pc").Entries); got != 1 {
		t.Fatalf("específicos pc = %d, quer 1", got)
	}
	for _, specific := range result.Specifics {
		if specific.Platform == "ps3" {
			t.Fatalf("ps3 não deveria ter específicos: %#v", specific)
		}
	}
	if want := []string{"pc", "ps3", "ps4"}; !slices.Equal(result.CommonPlatforms(), want) {
		t.Fatalf("CommonPlatforms() = %v, quer %v", result.CommonPlatforms(), want)
	}

	// Portabilidade por identidade: 1 portável, 1 só-origem, 1 só-complemento.
	stats := statsFor(t, result, "ps3")
	if stats.Portable != 1 || stats.OriginOnly != 1 || stats.ComplementOnly != 1 {
		t.Fatalf("stats = %#v", stats)
	}
	if stats.OriginUnique != 2 || stats.ComplementUnique != 2 {
		t.Fatalf("únicos = %#v, quer 2 e 2", stats)
	}
	if stats.PortablePercentOrigin != 50 || stats.PortablePercentComplement != 50 {
		t.Fatalf("percentuais = (%v, %v), quer (50, 50)",
			stats.PortablePercentOrigin, stats.PortablePercentComplement)
	}
}

// Regra 8/origem: a origem é a primeira da CONFIGURAÇÃO, não a primeira
// inserida; a ordem dos stats segue a configuração.
func TestPlatformDedupeOriginFollowsConfiguration(t *testing.T) {
	d := NewPlatformDedupe("pc", "ps3", "ps4")
	const text = "compartilhado"
	key := platformTestKey("pc", ffxPathPC, text)
	for _, platform := range []string{"ps4", "ps3"} {
		other := key
		other.Platform = platform
		mustAddPlatform(t, d, other, text)
	}
	mustAddPlatform(t, d, key, text)

	result := d.Result()
	if len(result.Canonical) != 1 || result.Canonical[0].Key.Platform != "pc" {
		t.Fatalf("canônica = %#v, quer a origem pc", result.Canonical)
	}
	if len(result.Stats) != 2 || result.Stats[0].Complement != "ps3" || result.Stats[1].Complement != "ps4" {
		t.Fatalf("Stats fora da ordem configurada: %#v", result.Stats)
	}
	for _, stats := range result.Stats {
		if stats.Portable != 1 || stats.PortablePercentOrigin != 100 {
			t.Fatalf("stats %s = %#v", stats.Complement, stats)
		}
	}
}

// Regra 8: determinismo total com inserção embaralhada, nos dois modos.
func TestPlatformDedupeDeterministic(t *testing.T) {
	type line struct {
		key  Key
		text string
	}
	portable := platformTestKey("pc", ffxPathPC, "portátil")
	portablePS3, portablePS4 := portable, portable
	portablePS3.Platform, portablePS4.Platform = "ps3", "ps4"

	two := platformTestKey("ps3", "ffx_ps2/ffx/master/new_uspc/help/now_help/now_help.sps2", "par")
	twoPS4 := two
	twoPS4.Platform = "ps4"

	divergentPC := ff13PlatformKey("pc", ff13Path, 5, "ZTR-1", "hash um")
	divergentPS3 := ff13PlatformKey("ps3", ff13Path, 5, "ZTR-1", "hash dois")

	contentPC := ff13PlatformKey("pc", "txtres/resident/book/txtres", 10, "ZTR-2", "conteúdo")
	contentPS3 := ff13PlatformKey("ps3", "txtres/resident/book/txtres", 20, "ZTR-2", "conteúdo")

	lines := []line{
		{portable, "portátil"},
		{portablePS3, "portátil"},
		{portablePS4, "portátil"},
		{two, "par"},
		{twoPS4, "par"},
		{platformTestKey("pc", "ffx_ps2/ffx/master/new_uspc/menu/menu.bin", "só pc"), "só pc"},
		{divergentPC, "hash um"},
		{divergentPS3, "hash dois"},
		{contentPC, "conteúdo"},
		{contentPS3, "conteúdo"},
	}

	build := func(common bool, order []line) PlatformResult {
		d := NewPlatformDedupe("pc", "ps3", "ps4")
		if common {
			d.WithCommonPlatform()
		}
		for _, item := range order {
			mustAddPlatform(t, d, item.key, item.text)
		}
		return d.Result()
	}

	rng := rand.New(rand.NewSource(11))
	for _, common := range []bool{false, true} {
		want := build(common, lines)
		for seed := 0; seed < 10; seed++ {
			shuffled := slices.Clone(lines)
			rng.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
			if got := build(common, shuffled); !reflect.DeepEqual(got, want) {
				t.Fatalf("common=%v seed=%d: Result() divergiu:\n  veio %#v\n  quer %#v", common, seed, got, want)
			}
		}
	}
}

// Regra 6: common é reservado e não é plataforma de entrada (a Key aceita o
// campo, o PlatformDedupe não).
func TestPlatformDedupeCommonInputRejected(t *testing.T) {
	d := NewPlatformDedupe("pc", "ps3")
	key := platformTestKey(CommonPlatform, ffxPathPC, "texto")
	if err := key.Validate(); err != nil {
		t.Fatalf("a Key deveria aceitar platform dinâmica: %v", err)
	}
	err := d.Add(key, "texto")
	if !errors.Is(err, ErrPlatformReserved) {
		t.Fatalf("Add(common): err = %v, quer ErrPlatformReserved", err)
	}

	// O token reservado não entra na configuração mesmo se citado.
	configured := NewPlatformDedupe("pc", CommonPlatform, "ps3")
	if want := []string{"pc", "ps3"}; !slices.Equal(configured.Platforms(), want) {
		t.Fatalf("Platforms() = %v, quer %v", configured.Platforms(), want)
	}
}

// Regra 1: title/version/part/locale diferentes nunca casam (nem ContentOnly,
// porque o contentScope também difere).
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
			if len(result.Canonical) != 0 || len(result.Aliases) != 0 || len(result.Common) != 0 {
				t.Fatalf("escopos diferentes casaram: %#v", result)
			}
			if len(result.ContentOnly) != 0 {
				t.Fatalf("escopos diferentes não podem ser ContentOnly: %#v", result.ContentOnly)
			}
			if stats := statsFor(t, result, "ps3"); stats.Portable != 0 {
				t.Fatalf("stats = %#v, quer 0 portáveis", stats)
			}
		})
	}
}

// Colisão: mesmo contentScope com texto diferente é erro, nunca substituição.
func TestPlatformDedupeHashCollision(t *testing.T) {
	d := NewPlatformDedupe("pc", "ps3")
	hash := ContentHash("Hello!")
	first := platformTestKey("pc", ffxPathPC, "Hello!")
	first.XXH64 = hash
	second := platformTestKey("ps3", ffxPathPS3, "Olá!")
	second.XXH64 = hash

	mustAddPlatform(t, d, first, "Hello!")
	if err := d.Add(second, "Olá!"); !errors.Is(err, ErrHashCollision) {
		t.Fatalf("Add com texto diferente: err = %v, quer ErrHashCollision", err)
	}
	result := d.Result()
	if len(result.Aliases) != 0 || len(result.Common) != 0 {
		t.Fatalf("colisão virou redução: %#v", result)
	}
	if pc := specificFor(t, result, "pc"); len(pc.Entries) != 1 || pc.Entries[0].Text != "Hello!" {
		t.Fatalf("texto armazenado mudou: %#v", pc.Entries)
	}
}

// Plataforma fora da configuração → ErrPlatformUnknown.
func TestPlatformDedupeUnknownPlatform(t *testing.T) {
	d := NewPlatformDedupe("pc", "ps3")
	err := d.Add(platformTestKey("ps4", ffxPathPC, "texto"), "texto")
	if !errors.Is(err, ErrPlatformUnknown) {
		t.Fatalf("Add em plataforma não configurada: err = %v, quer ErrPlatformUnknown", err)
	}
}

// Texto exclusivo de cada plataforma: específicos isolados, sem redução.
func TestPlatformDedupeSpecificIsolated(t *testing.T) {
	d := NewPlatformDedupe("pc", "ps3")
	mustAddPlatform(t, d, platformTestKey("pc", ffxPathPC, "só no pc"), "só no pc")
	mustAddPlatform(t, d, platformTestKey("ps3", ffxPathPS3, "só no ps3"), "só no ps3")

	result := d.Result()
	if len(result.Common) != 0 || len(result.Canonical) != 0 || len(result.Aliases) != 0 {
		t.Fatalf("conteúdo isolado foi reduzido: %#v", result)
	}
	if got := len(specificFor(t, result, "pc").Entries); got != 1 {
		t.Fatalf("específicos pc = %d, quer 1", got)
	}
	if got := len(specificFor(t, result, "ps3").Entries); got != 1 {
		t.Fatalf("específicos ps3 = %d, quer 1", got)
	}
	stats := statsFor(t, result, "ps3")
	if stats.Portable != 0 || stats.OriginOnly != 1 || stats.ComplementOnly != 1 {
		t.Fatalf("stats = %#v", stats)
	}
}

// Regra 7 + dedupe de conteúdo: ByPlatform expande common e o Builder/Pool
// interna literais na origem e referências nos demais, resolvendo por locale.
func TestPlatformDedupeFeedsContentPool(t *testing.T) {
	d := NewPlatformDedupe("pc", "ps3").WithCommonPlatform()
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
	}{{usPS3, "Hello!"}, {brPC, "Olá!"}, {usPC, "Hello!"}, {brPS3, "Olá!"}} {
		mustAddPlatform(t, d, item.key, item.text)
	}

	literals := make(map[string]bool)
	builder := NewBuilder()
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
		t.Fatalf("canônicas da origem deveriam ser literais: %#v", literals)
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

// Cem linhas repetidas entre duas plataformas: uma common por identidade,
// chaves distintas e 100% portável.
func TestPlatformDedupeHundredFiles(t *testing.T) {
	const n = 100
	d := NewPlatformDedupe("pc", "ps3").WithCommonPlatform()
	for i := 0; i < n; i++ {
		text := "linha repetida"
		path := "zone/z004/txtres/ac/ac_bodm_230/arquivo_" + strconv.Itoa(i) + "/txtres"
		pc := ff13PlatformKey("pc", path, uint64(i), text, text)
		ps3 := ff13PlatformKey("ps3", path, uint64(i), text, text)
		mustAddPlatform(t, d, pc, text)
		mustAddPlatform(t, d, ps3, text)
	}

	result := d.Result()
	if len(result.Common) != n {
		t.Fatalf("%d common, quer %d", len(result.Common), n)
	}
	seen := make(map[string]struct{}, n)
	for _, entry := range result.Common {
		if len(entry.Platforms) != 2 {
			t.Fatalf("common sem as duas plataformas: %#v", entry)
		}
		if _, dup := seen[entry.Key.Path]; dup {
			t.Fatalf("common repetida: %s", entry.Key.Path)
		}
		seen[entry.Key.Path] = struct{}{}
	}
	stats := statsFor(t, result, "ps3")
	if stats.Portable != n || stats.OriginUnique != n || stats.ComplementUnique != n {
		t.Fatalf("stats = %#v, quer %d portáveis", stats, n)
	}
	if stats.PortablePercentOrigin != 100 || stats.PortablePercentComplement != 100 {
		t.Fatalf("percentuais = (%v, %v), quer (100, 100)",
			stats.PortablePercentOrigin, stats.PortablePercentComplement)
	}
}
