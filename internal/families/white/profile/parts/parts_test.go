package parts

import (
	"testing"

	"ffresources/internal/families/white/profile/common"
)

// TestPairKeys garante que cada jogo pareia filelist <-> white bin com a sua
// propria convencao (part1 normaliza _img/imgu; part3 mantem _a/_v).
func TestPairKeys(t *testing.T) {
	cases := []struct {
		part string
		a    string
		b    string
	}{
		{"part1", "filelistu.win32.bin", "white_imgu.win32.bin"},
		{"part1", "filelistc.win32.bin", "white_imgc.win32.bin"},
		{"part1", "filelist_scru.win32.bin", "white_scru.win32.bin"},
		{"part1", "zone/filelist_z000u.win32.bin", "zone/white_z000u_img.win32.bin"},
		{"part2", "filelist_patch_c.win32.bin", "white_patch_c.win32.bin"},
		{"part2", "filelistu.win32.bin", "white_imgu.win32.bin"},
		{"part3", "filelist_p0000000img_a.win32.bin", "white_p0000000img_a.win32.bin"},
	}
	for _, c := range cases {
		p := Get(c.part)
		ka, okA := p.PairKey(c.a)
		kb, okB := p.PairKey(c.b)
		if !okA || !okB {
			t.Fatalf("%s: PairKey falhou em %q/%q", c.part, c.a, c.b)
		}
		if ka != kb {
			t.Errorf("%s: %q=%q != %q=%q", c.part, c.a, ka, c.b, kb)
		}
	}
}

// TestPart3SiglasConsoles: o LR usa a/v no Steam e índice único u nos
// consoles (PS3 e Xbox 360); o sufixo de variante segue a mesma convenção.
func TestPart3SiglasConsoles(t *testing.T) {
	p := Get("part3")
	for _, platform := range []common.Platform{common.PlatformPS3, common.PlatformX360} {
		got := p.Siglas(platform)
		if len(got) != 1 || got[0] != common.LangU {
			t.Errorf("Siglas(part3, %s) = %v, quer [u]", platform, got)
		}
		if suffix := p.VariantSuffix(common.LangU, platform); suffix != "_u" {
			t.Errorf("VariantSuffix(part3, u, %s) = %q, quer _u", platform, suffix)
		}
		if gotSigla := p.SiglaOf("filelist2u."+platform.String()+".bin", platform); gotSigla != common.LangU {
			t.Errorf("SiglaOf(part3, filelist2u.%s) = %q, quer u", platform, gotSigla)
		}
	}
	if got := p.Siglas(common.PlatformWin32); len(got) != 2 || got[0] != "a" || got[1] != "v" {
		t.Errorf("Siglas(part3, steam) = %v, quer [a v]", got)
	}
	if suffix := p.VariantSuffix("a", common.PlatformWin32); suffix != "_a" {
		t.Errorf("VariantSuffix(part3, a, steam) = %q, quer _a", suffix)
	}
}

// TestLanguageOf documenta o idioma do ÍNDICE por part: part1/part2 usam o
// sufixo "u"/"c"; o part3 usa o par "a"/"v" (o idioma vem da chave do par).
func TestLanguageOf(t *testing.T) {
	cases := []struct {
		part string
		file string
		want string
	}{
		{"part1", "filelistu.win32.bin", "u"},
		{"part1", "filelistc.win32.bin", "c"},
		{"part1", "filelist_scru.win32.bin", "u"},
		{"part2", "filelist_patch_c.win32.bin", "c"},
		{"part3", "filelist_p0000000img_a.win32.bin", "u"},
		{"part3", "filelist_p0000000img_v.win32.bin", "c"},
		{"part1", "filelist_scrap.win32.bin", ""},
	}
	for _, c := range cases {
		if got := Get(c.part).LanguageOf(c.file, common.PlatformWin32); got != c.want {
			t.Errorf("%s: LanguageOf(%q) = %q, quer %q", c.part, c.file, got, c.want)
		}
	}
}

// TestNormalizedPart confere o id canonico das parts.
func TestNormalizedPart(t *testing.T) {
	cases := map[string]string{
		"part1":   "part1",
		"part2":   "part2",
		"part3":   "part3",
		" PART3 ": "part3",
		"lixo":    "part1",
		"":        "part1",
	}
	for in, want := range cases {
		if got := NormalizedPart(in); got != want {
			t.Errorf("NormalizedPart(%q) = %q, quer %q", in, got, want)
		}
	}
}

// TestKeepZoneEntry reproduz a regra do Pulse: no part1, "bg/loc" de outra
// zona nao aparece no indice de zona.
func TestKeepZoneEntry(t *testing.T) {
	p1 := Get("part1")
	if p1.KeepZoneEntry("zone/filelist_z000c.win32.bin", "bg/loc005/m000/bin/block000.win32.imgb") {
		t.Error("part1 deveria descartar bg/loc de outra zona")
	}
	if !p1.KeepZoneEntry("zone/filelist_z000c.win32.bin", "bg/loc000/m000/bin/block000.win32.imgb") {
		t.Error("part1 deveria manter bg/loc da propria zona")
	}
	if !p1.KeepZoneEntry("zone/filelist_z000c.win32.bin", "ac/ability.bin") {
		t.Error("part1 deveria manter entradas normais")
	}
	if !Get("part2").KeepZoneEntry("zone/filelist_z0000c.win32.bin", "bg/loc005/m000/x.imgb") {
		t.Error("part2 nao filtra bg/loc")
	}
}

// TestPartLayouts documenta as pastas que cada part usa: mudar isso e uma
// decisao por jogo, nao um if global.
func TestPartLayouts(t *testing.T) {
	const root = `C:\game`
	for _, id := range []string{"part1", "part2", "part3"} {
		p := Get(id)
		if p.DataDir(root) == "" || len(p.FilelistDirs()) == 0 {
			t.Fatalf("%s: layout incompleto", id)
		}
	}
	if got := Get("part1").DataDir(root); got != `C:\game\white_data` {
		t.Errorf("part1 DataDir=%q", got)
	}
	if got := Get("part2").DataDir(root); got != `C:\game\alba_data` {
		t.Errorf("part2 DataDir=%q", got)
	}
	if got := Get("part3").DataDir(root); got != `C:\game\weiss_data` {
		t.Errorf("part3 DataDir=%q", got)
	}
}
