package main

// Diagnóstico read-only ("Fase 0" do alinhamento por chave): contagens por
// idioma e casamento posicional × por chave (SourceKey) entre plataformas,
// lendo as fontes como o app lê (SourceData, incl. overlay PSARC; NSW via
// archive .vbf do dump).
//
// Uso:
//
//	go run ./scripts/phase0counts [-game ffx|ffx2] [-steam <raiz>] [-ps3 <raiz>] [-ps4 <raiz>] [-nsw <romfs>]
//
// As raízes default são as do config local do autor; ajuste pelas flags.
// Raiz vazia (ex.: -nsw "") pula a plataforma.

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
	"ffresources/internal/families/ffx/codecs/vbf"
	"ffresources/internal/families/ffx/profile/common"
)

var platforms = []struct {
	name     string
	root     string
	platform common.Platform
	nsw      bool
}{
	{"steam", `F:\ff-resources\apps\ffx\bin\data\steam`, common.PlatformSteam, false},
	{"ps3", `D:\Mestre\Compressed\Final Fantasy X  X2 HD Remaster\Final Fantasy X  X2 HD Remaster\PS3_GAME\USRDIR`, common.PlatformPS3, false},
	{"ps4", `D:\Anime\hgfngrnr\Final.Fantasy.X.X-2.HD.Remaster.MULTI.PS4-PRELUDE`, common.PlatformPS4, false},
	{"nsw", `C:\Users\wande\AppData\Roaming\yuzu\dump\0100FE500D0CA000\romfs`, common.PlatformNSW, true},
}

var (
	version     = common.GameVersionFFX
	gameName    = "ffx"
	archives    []*vbf.Archive // NSW: [jogo, Common_Data]
	presentPlat []string
)

var details = map[string]bool{"luca0100": true, "nagi0000": true, "credits": true}

var currentEnv *common.Env

// data[platform][id][lang] = textos (nil = arquivo do idioma ausente)
var data = map[string]map[string]map[string][]string{}

func setup(root string, p common.Platform, isNSW bool) {
	if isNSW {
		// Dump NSW (romfs do yuzu): textos nos .vbf em data/ — o do jogo
		// primeiro, o outro jogo e Common_Data.vbf depois (eventos
		// compartilhados entre FFX e FFX-2 podem viver fora do archive do jogo).
		gameVBF, otherVBF := "FFX_Data.vbf", "FFX2_Data.vbf"
		if version == common.GameVersionFFX2 {
			gameVBF, otherVBF = otherVBF, gameVBF
		}
		for _, name := range []string{gameVBF, otherVBF, "Common_Data.vbf"} {
			path := filepath.Join(root, "data", name)
			a, err := vbf.Open(path)
			if err != nil {
				panic(fmt.Sprintf("abrir %s: %v", path, err))
			}
			archives = append(archives, a)
			fmt.Printf("NSW archive %s: %d entradas, %d em %s, %d em common_data/%s\n", path, a.Len(), len(a.FilesUnder(usEventsDir())), usEventsDir(), len(a.FilesUnder("common_data/"+usEventsDir())), usEventsDir())
		}
		return
	}
	root = common.EffectiveRoot(root, p)
	currentEnv = common.NewEnv(common.EnvConfig{
		Root: root, Platform: p, Version: version, ModsEnabled: false, ModsRoot: os.TempDir(),
	}).ReopenPSARC()
}

func closeNSW() {
	for _, a := range archives {
		_ = a.Close()
	}
	archives = nil
}

func usEventsDir() string {
	return filepath.ToSlash(filepath.Join(common.GetLocalizationRootForVersion(version, "us"), "event", "obj_ps3"))
}

func discoverIDs() []string {
	ids := map[string]bool{}
	addFromPath := func(name string) {
		if !strings.HasSuffix(strings.ToLower(name), ".bin") {
			return
		}
		parts := strings.Split(filepath.ToSlash(name), "/")
		if len(parts) >= 2 {
			ids[parts[len(parts)-2]] = true
		}
	}
	if len(archives) > 0 {
		for _, a := range archives {
			for _, e := range a.FilesUnder(usEventsDir()) {
				addFromPath(e.Path)
			}
			// Common_Data.vbf guarda os eventos sob common_data/<canônico>.
			for _, e := range a.FilesUnder("common_data/" + usEventsDir()) {
				addFromPath(e.Path)
			}
		}
	} else if set := currentEnv.ActivePsarc(); set != nil {
		for _, name := range set.FilesUnder(usEventsDir()) {
			addFromPath(name)
		}
	} else {
		root := filepath.Join(currentEnv.Root(), filepath.FromSlash(usEventsDir()))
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
	full := filepath.Join(common.GetLocalizationRootForVersion(version, lang), rel)
	var fields []*event.FieldString
	if len(archives) > 0 {
		var raw []byte
		for _, a := range archives {
			// Nome canônico e a forma do Common_Data.vbf (prefixo common_data/).
			for _, candidate := range []string{filepath.ToSlash(full), "common_data/" + filepath.ToSlash(full)} {
				if b, rerr := a.Read(candidate); rerr == nil {
					raw = b
					break
				}
			}
			if raw != nil {
				break
			}
		}
		if raw == nil {
			return nil
		}
		fields, err = event.FromFieldStringData(currentEnv, raw, ffxencoding.GetCharsetForLanguage(lang), version)
		if err != nil {
			return nil
		}
	} else {
		fields = event.ReadStringFileFrom(currentEnv, full, lang, version, common.SourceData)
	}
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
	n := min(len(b), len(a))
	for i := range n {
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
	gameFlag := flag.String("game", "ffx", "jogo: ffx | ffx2")
	flag.StringVar(&platforms[0].root, "steam", platforms[0].root, "raiz da árvore steam (extraída)")
	flag.StringVar(&platforms[1].root, "ps3", platforms[1].root, "raiz do dump PS3 (USRDIR ou PS3_GAME)")
	flag.StringVar(&platforms[2].root, "ps4", platforms[2].root, "raiz do dump PS4 (partes FFX_Data_P*.psarc)")
	flag.StringVar(&platforms[3].root, "nsw", platforms[3].root, "raiz do dump NSW (romfs, com data/*.vbf)")
	flag.Parse()
	if strings.EqualFold(*gameFlag, "ffx2") {
		version = common.GameVersionFFX2
		gameName = "ffx2"
	}
	if err := ffxencoding.PrepareVersionCharsets(version); err != nil {
		panic(err)
	}
	langs := common.SupportedLanguageCodes()
	fmt.Printf("jogo=%s idiomas: %v\n", gameName, langs)

	for _, pf := range platforms {
		if pf.root == "" {
			continue
		}
		presentPlat = append(presentPlat, pf.name)
		setup(pf.root, pf.platform, pf.nsw)
		ids := discoverIDs()
		fmt.Printf("\n=== %s: %d eventos (%s) ===\n", pf.name, len(ids), gameName)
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

		// 3) ajuda: segmentos por idioma nos 6 painéis (só FFX não-NSW;
		// no NSW os .sps2 vivem no .vbf, fora deste leitor)
		if version == common.GameVersionFFX && !pf.nsw {
			for _, name := range helpfile.HelpEntryNames() {
				parts := []string{}
				for _, lang := range langs {
					f, err := helpfile.ReadHelpFileFrom(currentEnv, version, lang, name, common.SourceData)
					if err == nil && f != nil {
						parts = append(parts, fmt.Sprintf("%s=%d", lang, len(f.Segments)))
					}
				}
				fmt.Printf(" HELP %s %s\n", name, strings.Join(parts, " "))
			}
		}

		// 4) loader corrigido: comprimento fundido == contagem do us da fonte
		if !pf.nsw {
			for _, id := range []string{"credits", "luca0100", "nagi0000"} {
				if per[id] == nil {
					continue
				}
				strs, lerr := event.ReadLocalizedEventStringsFrom(currentEnv, id, version, common.SourceData)
				if lerr != nil {
					fmt.Printf(" LOADER %s erro: %v\n", id, lerr)
					continue
				}
				fmt.Printf(" LOADER %s mergedLen=%d usCount=%d\n", id, len(strs), len(per[id]["us"]))
			}
		}
		if pf.nsw {
			closeNSW()
		}
	}
	if currentEnv != nil {
		currentEnv.Close()
	}

	// comparações cruzadas de plataformas
	names := presentPlat
	for ai := range names {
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
				var fileDiffs []struct {
					id string
					s  pairStats
				}
				for _, id := range ids {
					st := compareLang(data[A][id][lang], data[B][id][lang])
					add(st)
					if lang == "us" && A == "steam" && st.posDiff > 0 {
						fileDiffs = append(fileDiffs, struct {
							id string
							s  pairStats
						}{id, st})
					}
				}
				fmt.Printf(" [%s] files=%d countEq=%d posEq=%d (spaceOnly=%d) posDiff=%d | keyMatched=%d (diffIndex=%d) onlyA=%d onlyB=%d | posDiffKeyOK=%d posDiffKeyDead=%d | emptyA=%d emptyB=%d\n",
					lang, tot.filesBoth, tot.countEq, tot.posEqual, tot.posSpaceOnly, tot.posDiff,
					tot.keyMatched, tot.keyMatchedDiff, tot.keyOnlyA, tot.keyOnlyB,
					tot.posDiffKeyOK, tot.posDiffKeyDead, tot.emptyA, tot.emptyB)
				if len(fileDiffs) > 0 {
					sort.Slice(fileDiffs, func(i, j int) bool { return fileDiffs[i].s.posDiff > fileDiffs[j].s.posDiff })
					shown := 0
					for _, fd := range fileDiffs {
						if shown >= 8 {
							break
						}
						shown++
						fmt.Printf("  TOPDIFF %s×%s us %s posDiff=%d countA=%d countB=%d onlyA=%d onlyB=%d\n",
							A, B, fd.id, fd.s.posDiff, len(data[A][fd.id][lang]), len(data[B][fd.id][lang]), fd.s.keyOnlyA, fd.s.keyOnlyB)
						a, b := data[A][fd.id][lang], data[B][fd.id][lang]
						n := min(len(b), len(a))
						for i := range n {
							if baseOf(a[i]) != baseOf(b[i]) {
								fmt.Printf("    [%d] steam=%q %s=%q\n", i, trunc(a[i], 80), B, trunc(b[i], 80))
								break
							}
						}
					}
				}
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
		// diffs posicional us steam×demais (primeiros 12)
		for _, other := range names {
			if other == "steam" {
				continue
			}
			a, b := data["steam"][id]["us"], data[other][id]["us"]
			if a == nil || b == nil {
				continue
			}
			shown := 0
			n := min(len(b), len(a))
			// maxShownDiffs limita os diffs impressos por id: é um script
			// de diagnóstico, e despejar todos os diffs afogaria a saída.
			const maxShownDiffs = 12
			for i := 0; i < n && shown < maxShownDiffs; i++ {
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
