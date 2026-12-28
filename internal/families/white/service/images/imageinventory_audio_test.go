package images

// Emissão POR ÁUDIO da árvore /data: um arquivo indexado nos filelists de
// áudio vira UM NÓ POR ÁUDIO (Variant), cada um só quando há data referente a
// ele. O Modded reflete o mods da própria variante (precedência [v, neutro]).
// Membership vazia (arquivo fora de qualquer índice) → nó NEUTRO único (legado).
// A membership é INJETADA (ImageDataEntriesWithMembership) para o teste não
// depender de instalação.

import (
	"path/filepath"
	"testing"

	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/service/servicetest"
)

func TestImageDataEntriesPerAudio(t *testing.T) {
	servicetest.EnableMods(t)
	mods := servicetest.PlatformDataRoot(t)
	data := servicetest.PlatformDataRoot(t)
	t.Setenv("FF_RESOURCES_MODS", mods)
	t.Setenv("FF_RESOURCES_DATA", data)

	const rel = "vfx/event/ev_t/veffs.win32.xfv"
	const pair = "vfx/event/ev_t/veffs.win32.imgb"
	all := map[string]bool{rel: true, pair: true}

	// Tradução só do áudio u: o nó u fica Modded, o c não.
	servicetest.WriteFile(t, filepath.Join(mods, "part1_u", filepath.FromSlash(rel)), []byte("u-bytes"))

	membership := map[string][]string{rel: {"u", "c"}}
	entries := ImageDataEntriesWithMembership(config.LoadEnv(), "part1", all, membership)

	count := 0
	seen := map[string]bool{}
	moddedByVariant := map[string]bool{}
	containerByVariant := map[string]bool{}
	for _, e := range entries {
		if e.ID != rel {
			continue
		}
		count++
		seen[e.Variant] = true
		moddedByVariant[e.Variant] = e.Modded
		containerByVariant[e.Variant] = e.ImageContainer
		if e.Pair != pair {
			t.Errorf("nó %q: Pair esperava %q, veio %q", e.Variant, pair, e.Pair)
		}
	}
	if count != 2 {
		t.Fatalf("esperava 2 nós (u e c) para %s, veio %d", rel, count)
	}
	if !seen["u"] || !seen["c"] {
		t.Errorf("esperava nós u e c, veio %v", seen)
	}
	if !moddedByVariant["u"] {
		t.Error("nó u deveria estar Modded (tradução em part1_u)")
	}
	if moddedByVariant["c"] {
		t.Error("nó c NÃO deveria estar Modded (sem tradução em part1_c)")
	}
	if !containerByVariant["u"] || !containerByVariant["c"] {
		t.Error("nós de container deveriam ter ImageContainer=true")
	}
}

// TestImageDataEntriesSingleAudio: arquivo indexado num áudio só → UM nó (a
// sigla do índice), não o par completo — "cada um apenas se houver data
// referente a ele".
func TestImageDataEntriesSingleAudio(t *testing.T) {
	servicetest.EnableMods(t)
	mods := servicetest.PlatformDataRoot(t)
	data := servicetest.PlatformDataRoot(t)
	t.Setenv("FF_RESOURCES_MODS", mods)
	t.Setenv("FF_RESOURCES_DATA", data)

	const rel = "vfx/event/ev_t/veffs.win32.xfv"
	const pair = "vfx/event/ev_t/veffs.win32.imgb"
	all := map[string]bool{rel: true, pair: true}
	membership := map[string][]string{rel: {"u"}} // só o áudio u indexa

	entries := ImageDataEntriesWithMembership(config.LoadEnv(), "part1", all, membership)
	count := 0
	for _, e := range entries {
		if e.ID == rel {
			count++
			if e.Variant != "u" {
				t.Errorf("esperava Variant u, veio %q", e.Variant)
			}
		}
	}
	if count != 1 {
		t.Fatalf("esperava 1 nó (só u), veio %d", count)
	}
}

// TestImageDataEntriesNeutralWhenNoMembership: arquivo fora de qualquer índice
// → nó NEUTRO único (Variant ""), comportamento legado.
func TestImageDataEntriesNeutralWhenNoMembership(t *testing.T) {
	servicetest.EnableMods(t)
	mods := servicetest.PlatformDataRoot(t)
	data := servicetest.PlatformDataRoot(t)
	t.Setenv("FF_RESOURCES_MODS", mods)
	t.Setenv("FF_RESOURCES_DATA", data)

	const rel = "vfx/event/ev_t/veffs.win32.xfv"
	const pair = "vfx/event/ev_t/veffs.win32.imgb"
	all := map[string]bool{rel: true, pair: true}

	entries := ImageDataEntriesWithMembership(config.LoadEnv(), "part1", all, nil)
	count := 0
	for _, e := range entries {
		if e.ID == rel {
			count++
			if e.Variant != "" {
				t.Errorf("esperava Variant vazio (neutro), veio %q", e.Variant)
			}
		}
	}
	if count != 1 {
		t.Fatalf("esperava 1 nó neutro, veio %d", count)
	}
}
