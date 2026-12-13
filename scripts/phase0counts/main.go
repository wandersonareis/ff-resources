package main

// Diagnóstico read-only ("Fase 0" do alinhamento por chave): contagens por
// idioma e casamento posicional × por chave (SourceKey) entre plataformas,
// lendo as fontes como o app lê (SourceData, incl. overlay PSARC).
//
// Uso:
//
//	go run ./scripts/phase0counts [-steam <raiz>] [-ps3 <raiz>] [-ps4 <raiz>]
//
// As raízes default são as do config local do autor; ajuste pelas flags.

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	ffxencoding "ffresources/internal/families/ffx/codecs/encoding"
	"ffresources/internal/families/ffx/codecs/event"
	"ffresources/internal/families/ffx/codecs/helpfile"
	"ffresources/internal/families/ffx/profile/common"
)

var platforms = []struct {
	name     string
	root     string
	platform common.Platform
}{
	{"steam", `F:\ff-resources\apps\ffx\bin\data\steam`, common.PlatformSteam},
	{"ps3", `D:\Mestre\Compressed\Final Fantasy X  X2 HD Remaster\Final Fantasy X  X2 HD Remaster\PS3_GAME\USRDIR`, common.PlatformPS3},
	{"ps4", `D:\Anime\hgfngrnr\Final.Fantasy.X.X-2.HD.Remaster.MULTI.PS4-PRELUDE`, common.PlatformPS4},
}

var details = map[string]bool{"luca0100": true, "nagi0000": true, "credits": true}

// data[platform][id][lang] = textos (nil = arquivo do idioma ausente)
var data = map[string]map[string]map[string][]string{}

func setup(root string, p common.Platform) {
	root = common.EffectiveRoot(root, p)
	common.SetGameFilesRoot(root)
	common.SetCurrentPlatform(p)
	common.SetCurrentGameVersion(common.GameVersionFFX)
	common.SetModsRoot(os.TempDir())
	common.SetModsEnabled(false)
	common.ReopenPsarcForRoot(root, common.GameVersionFFX)
}

func discoverIDs() []string {
	ids := map[string]bool{}
	if set := common.ActivePsarc(); set != nil {
		for _, name := range set.FilesUnder("ffx_ps2/ffx/master/new_uspc/event/obj_ps3") {
			if !strings.HasSuffix(strings.ToLower(name), ".bin") {
				continue
			}
			parts := strings.Split(filepath.ToSlash(name), "/")
			if len(parts) >= 2 {
				ids[strings.TrimSuffix(parts[len(parts)-2], "")] = true
				ids[parts[len(parts)-2]] = true
			}
		}
	} else {
		root := filepath.Join(common.GameFilesRoot, "ffx_ps2", "ffx", "master", "new_uspc", "event", "obj_ps3")
		entries, err := os.ReadDir(root)
		if err != nil {
			panic(err)
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			sub, _ := os.ReadDir(filepath.Join(root, e.Name()))
			for _, s := range sub {
				if s.IsDir() {
					if _, err := os.Stat(filepath.Join(root, e.Name(), s.Name(), s.Name()+".bin")); err == nil {
						ids[s.Name()] = true
					}
				}
			}
		}
	}
	out := make([]string, 0, len(ids))
	for id := range ids {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

func readLang(id, lang string) []string {
	rel, err := event.EventRelPath(id)
	if err != nil {
		return nil
	}
	full := filepath.Join(common.GetLocalizationRootForVersion(common.GameVersionFFX, lang), rel)
	fields := event.ReadStringFileFrom(full, lang, common.GameVersionFFX, common.SourceData)
	if fields == nil {
		return nil
	}
	out := make([]string, len(fields))
	for i, f := range fields {
		out[i] = f.GetRegularString()
	}
	return out
}

// keysOf devolve a chave de cada posição ("" quando o texto é vazio).
func keysOf(texts []string) []string {
	counts := map[string]int{}
	out := make([]string, len(texts))
	for i, t := range texts {
		out[i] = common.SourceKey(t, "", counts)
	}
	return out
}

func baseOf(t string) string { return common.SourceKeyBase(t) }

type pairStats struct {
	filesBoth      int
	countEq        int
	posEqual       int // normalized equal at same index (incl both empty)
	posSpaceOnly   int // raw differ, normalized equal
	posDiff        int // normalized differ at same index
	keyMatched     int
	keyMatchedDiff int // key matched at different index
	keyOnlyA       int
	keyOnlyB       int
	posDiffKeyOK   int // positional differ but key matched elsewhere
	posDiffKeyDead int // positional differ and key absent on other side (real revision)
	emptyA         int
	emptyB         int
}

func compareLang(a []string, b []string) pairStats {
	var s pairStats
	if a == nil || b == nil {
		return s
	}
	s.filesBoth++
	if len(a) == len(b) {
		s.countEq++
	}
	ka, kb := keysOf(a), keysOf(b)
	posB := map[string]int{}
	for i, k := range kb {
		if k != "" {
			posB[k] = i
		}
	}
	inB := map[string]bool{}
	for _, k := range kb {
		if k != "" {
			inB[k] = true
		}
	}
	inA := map[string]bool{}
	for _, k := range ka {
		if k != "" {
			inA[k] = true
		}
	}
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		switch {
		case baseOf(a[i]) == baseOf(b[i]):
			s.posEqual++
			if a[i] != b[i] {
				s.posSpaceOnly++
			}
		default:
			s.posDiff++
			if ka[i] != "" && inB[ka[i]] {
				s.posDiffKeyOK++
			} else if ka[i] != "" {
				s.posDiffKeyDead++
			}
		}
	}
	for i, k := range ka {
		if k == "" {
			s.emptyA++
			continue
		}
		if j, ok := posB[k]; ok {
			s.keyMatched++
			if j != i {
				s.keyMatchedDiff++
			}
		} else {
			s.keyOnlyA++
		}
	}
	for _, k := range kb {
		if k == "" {
			s.emptyB++
			continue
		}
		if !inA[k] {
			s.keyOnlyB++
		}
	}
	return s
}

func main() {
	flag.StringVar(&platforms[0].root, "steam", platforms[0].root, "raiz da árvore steam (extraída)")
	flag.StringVar(&platforms[1].root, "ps3", platforms[1].root, "raiz do dump PS3 (USRDIR ou PS3_GAME)")
	flag.StringVar(&platforms[2].root, "ps4", platforms[2].root, "raiz do dump PS4 (partes FFX_Data_P*.psarc)")
	flag.Parse()
	if err := ffxencoding.PrepareVersionCharsets(common.GameVersionFFX); err != nil {
		panic(err)
	}
	langs := common.SupportedLanguageCodes()
	fmt.Printf("idiomas: %v\n", langs)

	for _, pf := range platforms {
		setup(pf.root, pf.platform)
		ids := discoverIDs()
		fmt.Printf("\n=== %s: %d eventos (ffx) ===\n", pf.name, len(ids))
		per := map[string]map[string][]string{}
		for _, id := range ids {
			per[id] = map[string][]string{}
			for _, lang := range langs {
				per[id][lang] = readLang(id, lang)
			}
		}
		data[pf.name] = per

		// 1) divergência de contagem dentro da plataforma (por idioma vs us)
		divFiles := 0
		for _, id := range ids {
			us := per[id]["us"]
			if us == nil {
				continue
			}
			bad := []string{}
			for _, lang := range langs {
				if lang == "us" {
					continue
				}
				if per[id][lang] != nil && len(per[id][lang]) != len(us) {
					bad = append(bad, fmt.Sprintf("%s=%d", lang, len(per[id][lang])))
				}
			}
			if len(bad) > 0 {
				divFiles++
				fmt.Printf(" COUNT-DIFF %s us=%d %s\n", id, len(us), strings.Join(bad, " "))
			}
		}
		fmt.Printf(" arquivos com contagem divergente entre idiomas: %d/%d\n", divFiles, len(ids))

		// 2) vazios e duplicatas no us
		emptyUs, dupFiles := 0, 0
		for _, id := range ids {
			us := per[id]["us"]
			seen := map[string]int{}
			dup := false
			for _, t := range us {
				if baseOf(t) == "" {
					emptyUs++
					continue
				}
				b := baseOf(t)
				seen[b]++
				if seen[b] > 1 {
					dup = true
				}
			}
			if dup {
				dupFiles++
			}
		}
		fmt.Printf(" us vazias: %d rows; arquivos com us duplicado: %d\n", emptyUs, dupFiles)

		// 3) ajuda: segmentos por idioma nos 6 painéis
		for _, name := range helpfile.HelpEntryNames() {
			parts := []string{}
			for _, lang := range langs {
				f, err := helpfile.ReadHelpFileFrom(common.GameVersionFFX, lang, name, common.SourceData)
				if err == nil && f != nil {
					parts = append(parts, fmt.Sprintf("%s=%d", lang, len(f.Segments)))
				}
			}
			fmt.Printf(" HELP %s %s\n", name, strings.Join(parts, " "))
		}
	}
	common.ClosePsarcArchive()

	// comparações cruzadas de plataformas
	names := []string{"steam", "ps3", "ps4"}
	for ai := 0; ai < len(names); ai++ {
		for bi := ai + 1; bi < len(names); bi++ {
			A, B := names[ai], names[bi]
			fmt.Printf("\n=== %s × %s (pristine × pristine) ===\n", A, B)
			ids := []string{}
			for id := range data[A] {
				if _, ok := data[B][id]; ok {
					ids = append(ids, id)
				}
			}
			sort.Strings(ids)
			fmt.Printf(" arquivos comuns: %d\n", len(ids))
			for _, lang := range langs {
				var tot pairStats
				add := func(s pairStats) {
					tot.filesBoth += s.filesBoth
					tot.countEq += s.countEq
					tot.posEqual += s.posEqual
					tot.posSpaceOnly += s.posSpaceOnly
					tot.posDiff += s.posDiff
					tot.keyMatched += s.keyMatched
					tot.keyMatchedDiff += s.keyMatchedDiff
					tot.keyOnlyA += s.keyOnlyA
					tot.keyOnlyB += s.keyOnlyB
					tot.posDiffKeyOK += s.posDiffKeyOK
					tot.posDiffKeyDead += s.posDiffKeyDead
					tot.emptyA += s.emptyA
					tot.emptyB += s.emptyB
				}
				for _, id := range ids {
					add(compareLang(data[A][id][lang], data[B][id][lang]))
				}
				fmt.Printf(" [%s] files=%d countEq=%d posEq=%d (spaceOnly=%d) posDiff=%d | keyMatched=%d (diffIndex=%d) onlyA=%d onlyB=%d | posDiffKeyOK=%d posDiffKeyDead=%d | emptyA=%d emptyB=%d\n",
					lang, tot.filesBoth, tot.countEq, tot.posEqual, tot.posSpaceOnly, tot.posDiff,
					tot.keyMatched, tot.keyMatchedDiff, tot.keyOnlyA, tot.keyOnlyB,
					tot.posDiffKeyOK, tot.posDiffKeyDead, tot.emptyA, tot.emptyB)
			}
		}
	}

	// detalhes
	for _, id := range []string{"credits", "luca0100", "nagi0000"} {
		fmt.Printf("\n=== detalhe %s ===\n", id)
		for _, pn := range names {
			per, ok := data[pn][id]
			if !ok {
				fmt.Printf(" %s: ausente\n", pn)
				continue
			}
			parts := []string{}
			for _, lang := range langs {
				if per[lang] == nil {
					parts = append(parts, lang+"=ausente")
				} else {
					parts = append(parts, fmt.Sprintf("%s=%d", lang, len(per[lang])))
				}
			}
			fmt.Printf(" %s: %s\n", pn, strings.Join(parts, " "))
		}
		// diffs posicional us steam×ps3 e steam×ps4 (primeiros 12)
		for _, other := range []string{"ps3", "ps4"} {
			a, b := data["steam"][id]["us"], data[other][id]["us"]
			if a == nil || b == nil {
				continue
			}
			shown := 0
			n := len(a)
			if len(b) < n {
				n = len(b)
			}
			for i := 0; i < n && shown < 12; i++ {
				if baseOf(a[i]) != baseOf(b[i]) {
					fmt.Printf(" us diff steam×%s [%d] steam=%q %s=%q\n", other, i, trunc(a[i], 90), other, trunc(b[i], 90))
					shown++
				}
			}
			if len(a) != len(b) {
				fmt.Printf(" us count steam=%d %s=%d (cauda: steam[%d:]=%v %s[%d:]=%v)\n",
					len(a), other, len(b), n, tailQ(a, n), other, n, tailQ(b, n))
			}
		}
	}
	_ = details
}

func trunc(s string, n int) string {
	if len(s) > n {
		return s[:n] + "…"
	}
	return s
}

func tailQ(v []string, from int) []string {
	if from >= len(v) {
		return nil
	}
	out := []string{}
	for _, t := range v[from:] {
		out = append(out, trunc(t, 60))
	}
	return out
}
