// Comando one-off: cobertura do PS4 (dump MULTI) contra a árvore PC/Steam.
//
// É READ-ONLY: abre as partes FFX_Data_P*.psarc / FFX-2_Data_P*.psarc como um
// conjunto (primeira parte ganha), lê texto/LocKit/macrodic e amostra as
// texturas GNM. Não escreve em nenhuma raiz.
//
// Uso:
//
//	go run ./scripts/ps4cov -pc <raiz PC> -ps4 <raiz do dump> [-game ffx|ffx2]
//	  [-lang us] [-out ps4cov-out] [-part 0] [-images 200]
//
// Exemplo:
//
//	go run ./scripts/ps4cov `
//	  -pc "F:\ff-resources\apps\ffx\bin\data\steam" `
//	  -ps4 "D:\Anime\hgfgnr\...\Final.Fantasy.X.X-2.HD.Remaster.MULTI.PS4-PRELUDE" `
//	  -images 200
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/families/ffx/codecs/ddsphyre"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/platform/psarc"
)

var (
	pcRoot  string
	ps4Root string
	outDir  string
	lang    string
	game    string
	part    int
	images  int
)

func main() {
	flag.StringVar(&pcRoot, "pc", "", "raiz da árvore PC/Steam (contém ffx_ps2 e ffx_data)")
	flag.StringVar(&ps4Root, "ps4", "", "raiz do dump do PS4 (eboot.bin + FFX_Data_P*.psarc)")
	flag.StringVar(&outDir, "out", "ps4cov-out", "diretório de saída")
	flag.StringVar(&lang, "lang", "us", "idioma do texto (us, de, fr, it, sp, jp)")
	flag.StringVar(&game, "game", "ffx", "ffx | ffx2")
	flag.IntVar(&part, "part", 0, "abre só a parte N (0 = todas)")
	flag.IntVar(&images, "images", 200, "máximo de texturas GNM comparadas (0 = só texto)")
	flag.Parse()

	if pcRoot == "" || ps4Root == "" {
		flag.Usage()
		os.Exit(2)
	}
	version, tree := common.GameVersionFFX, "ffx"
	if strings.EqualFold(game, "ffx2") || strings.EqualFold(game, "ffx-2") {
		version, tree = common.GameVersionFFX2, "ffx2"
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fatalf("%v\n", err)
	}

	paths := common.PS4PartPaths(ps4Root, version)
	if part > 0 {
		paths = nil
		for _, p := range common.PS4PartPaths(ps4Root, version) {
			if n, ok := common.PS4PartNumber(p); ok && n == part {
				paths = []string{p}
				break
			}
		}
	}
	if len(paths) == 0 {
		fatalf("nenhuma parte %s em %s\n", common.PS4DataBaseName(version), ps4Root)
	}
	set, err := psarc.OpenSet(paths)
	if err != nil {
		fatalf("abrindo partes: %v\n", err)
	}
	defer set.Close()

	var md strings.Builder
	fmt.Fprintf(&md, "# Cobertura PS4 × PC (Steam)\n\n")
	fmt.Fprintf(&md, "PC: `%s`  \nPS4: `%s`  \nPartes: %d (%d entradas)\n\n",
		pcRoot, ps4Root, set.Parts(), set.EntriesCount())

	analyzeText(&md, set, tree)
	if images > 0 {
		analyzeImages(&md, set, version, images)
	}
	mdPath := filepath.Join(outDir, "coverage-ps4.md")
	if err := os.WriteFile(mdPath, []byte(md.String()), 0o644); err != nil {
		fatalf("%v\n", err)
	}
	fmt.Printf("Relatório: %s\n", mdPath)
}

func analyzeText(md *strings.Builder, set *psarc.Set, tree string) {
	root := "ffx_ps2/" + tree + "/master/new_" + lang + "pc"
	dir := filepath.Join(pcRoot, "ffx_ps2", tree, "master", "new_"+lang+"pc")
	fmt.Fprintf(md, "## Texto — `%s`\n\n", root)
	fmt.Fprintf(md, "| status | arquivos |\n|---|---|\n")

	var same, diff, onlyPS4, onlyPC int
	ps4Files := map[string]bool{}
	for _, name := range set.FilesUnder(root) {
		if !strings.HasSuffix(strings.ToLower(name), ".bin") {
			continue
		}
		rel := strings.TrimPrefix(name, root+"/")
		ps4Files[rel] = true
		ps4, err := set.Read(name)
		if err != nil {
			continue
		}
		pc, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil {
			onlyPS4++
			continue
		}
		if bytes.Equal(sum(ps4), sum(pc)) {
			same++
		} else {
			diff++
		}
	}
	if _, err := os.Stat(dir); err == nil {
		_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, werr error) error {
			if werr != nil || d == nil || d.IsDir() {
				return nil
			}
			if !strings.HasSuffix(strings.ToLower(d.Name()), ".bin") {
				return nil
			}
			rel, rerr := filepath.Rel(dir, p)
			if rerr != nil {
				return nil
			}
			if !ps4Files[strings.ToLower(filepath.ToSlash(rel))] {
				onlyPC++
			}
			return nil
		})
	}
	fmt.Fprintf(md, "| iguais | %d |\n| diferentes | %d |\n| só PS4 | %d |\n| só PC | %d |\n\n",
		same, diff, onlyPS4, onlyPC)

	macro := root + "/menu/macrodic.dcp"
	if a, err := set.Read(macro); err == nil {
		b, err := os.ReadFile(filepath.Join(dir, "menu", "macrodic.dcp"))
		if err == nil {
			fmt.Fprintf(md, "- `macrodic.dcp`: %d bytes, %s\n", len(a), eq(a, b))
		}
	}

	var lockit []string
	for _, name := range set.FilesUnder("ffx_data/gamedata/ps3data/lockit") {
		if !strings.HasSuffix(strings.ToLower(name), ".bin") {
			continue
		}
		ps4, err := set.Read(name)
		if err != nil {
			continue
		}
		pc, err := os.ReadFile(filepath.Join(pcRoot, filepath.FromSlash(name)))
		if err != nil {
			lockit = append(lockit, filepath.Base(name)+": só no PS4")
			continue
		}
		lockit = append(lockit, fmt.Sprintf("%s: %d bytes, %s", filepath.Base(name), len(ps4), eq(ps4, pc)))
	}
	if len(lockit) > 0 {
		sort.Strings(lockit)
		fmt.Fprintf(md, "\n### LocKit\n\n")
		for _, l := range lockit {
			fmt.Fprintf(md, "- %s\n", l)
		}
	}
	fmt.Fprintln(md)
}

func analyzeImages(md *strings.Builder, set *psarc.Set, version common.GameVersion, limit int) {
	root := ddsphyre.RootForVersion(version) + "/gamedata/ps3data"
	fmt.Fprintf(md, "## Imagens GNM — amostra de %d\n\n", limit)
	fmt.Fprintf(md, "| métrica | valor |\n|---|---|\n")

	names := make([]string, 0, limit)
	for _, name := range set.FilesUnder(root) {
		if strings.HasSuffix(strings.ToLower(name), ddsphyre.Suffix) && strings.Contains(name, "/gnm/") {
			names = append(names, name)
		}
	}
	// Prioriza as texturas que têm gêmea no PC: a árvore PC pode ser
	// parcial (ex.: sem battle/), e a amostra precisa medir o layout, não
	// contar "sem par".
	pcPathOf := func(name string) string {
		return filepath.Join(pcRoot, filepath.FromSlash(strings.Replace(name, "/gnm/", "/d3d11/", 1)))
	}
	sort.SliceStable(names, func(i, j int) bool {
		_, erri := os.Stat(pcPathOf(names[i]))
		_, errj := os.Stat(pcPathOf(names[j]))
		if (erri == nil) != (errj == nil) {
			return erri == nil
		}
		return names[i] < names[j]
	})
	if len(names) > limit {
		names = names[:limit]
	}

	var parsed, missingPC, metaDiff, exact, layoutOK, layoutBad, notComparable, contentDiff, unparsable int
	var unparsableList, suspectList, metaDiffList []string
	for _, name := range names {
		raw, err := set.Read(name)
		if err != nil {
			unparsable++
			unparsableList = append(unparsableList, filepath.Base(name)+": leitura")
			continue
		}
		tex, err := ddsphyre.Parse(raw)
		if err != nil {
			unparsable++
			unparsableList = append(unparsableList, filepath.Base(name)+": "+err.Error())
			continue
		}
		parsed++
		pcPath := filepath.Join(pcRoot, filepath.FromSlash(strings.Replace(name, "/gnm/", "/d3d11/", 1)))
		pcRaw, err := os.ReadFile(pcPath)
		if err != nil {
			missingPC++
			continue
		}
		pcTex, err := ddsphyre.Parse(pcRaw)
		if err != nil {
			unparsable++
			unparsableList = append(unparsableList, filepath.Base(name)+" (PC): "+err.Error())
			continue
		}
		if tex.Width != pcTex.Width || tex.Height != pcTex.Height || tex.Format != pcTex.Format {
			metaDiff++
			metaDiffList = append(metaDiffList, fmt.Sprintf("%s: GNM %dx%d %s × PC %dx%d %s",
				filepath.Base(name), tex.Width, tex.Height, tex.Format, pcTex.Width, pcTex.Height, pcTex.Format))
			continue
		}
		gdds, err := tex.ExtractToDDS()
		if err != nil {
			unparsable++
			unparsableList = append(unparsableList, filepath.Base(name)+": "+err.Error())
			continue
		}
		pdds, err := pcTex.ExtractToDDS()
		if err != nil {
			unparsable++
			unparsableList = append(unparsableList, filepath.Base(name)+" (PC): "+err.Error())
			continue
		}
		gp, pp := gdds[128:], pdds[128:]
		if len(gp) != len(pp) {
			metaDiff++
			metaDiffList = append(metaDiffList, fmt.Sprintf("%s: payload %d × %d", filepath.Base(name), len(gp), len(pp)))
			continue
		}
		if tex.Format == ddsphyre.FormatARGB8 {
			if bytes.Equal(gp, pp) {
				exact++
			}
			continue
		}
		if tex.Format == ddsphyre.FormatA8 || tex.Format == ddsphyre.FormatL8 {
			if bytes.Equal(gp, pp) {
				exact++
			}
			continue
		}
		blockSize := 16
		if tex.Format == ddsphyre.FormatDXT1 {
			blockSize = 8
		}
		unique, misplaced, content := uniqueBlockPositions(gp, pp, blockSize)
		contentDiff += content
		blocks := len(gp) / blockSize
		if unique < 100 || content > blocks/100 {
			// A gêmea do PC não é o mesmo conteúdo (idioma/versão) ou tem
			// poucos blocos únicos: não dá para julgar o layout.
			notComparable++
			continue
		}
		if misplaced*100 <= unique {
			layoutOK++
		} else {
			layoutBad++
			suspectList = append(suspectList, fmt.Sprintf("%s (%s %dx%d, %d/%d fora de lugar)",
				filepath.Base(name), tex.Format, tex.Width, tex.Height, misplaced, unique))
		}
	}

	fmt.Fprintf(md, "| texturas na amostra | %d |\n", len(names))
	fmt.Fprintf(md, "| parse GNM OK | %d |\n", parsed)
	fmt.Fprintf(md, "| sem gêmea no PC | %d |\n", missingPC)
	fmt.Fprintf(md, "| metadados diferentes | %d |\n", metaDiff)
	fmt.Fprintf(md, "| ARGB8 idênticas | %d |\n", exact)
	fmt.Fprintf(md, "| DXT layout OK (>99%% blocos únicos) | %d |\n", layoutOK)
	fmt.Fprintf(md, "| DXT layout suspeito | %d |\n", layoutBad)
	fmt.Fprintf(md, "| DXT não comparáveis (conteúdo divergente) | %d |\n", notComparable)
	fmt.Fprintf(md, "| blocos DXT só no PS4/PC | %d |\n", contentDiff)
	fmt.Fprintf(md, "| não decodificadas | %d |\n", unparsable)

	for _, list := range []struct {
		title string
		items []string
	}{
		{"Não decodificadas", unparsableList},
		{"Metadados diferentes", metaDiffList},
		{"Layout suspeito", suspectList},
	} {
		if len(list.items) == 0 {
			continue
		}
		fmt.Fprintf(md, "\n### %s\n\n", list.title)
		for i, item := range list.items {
			if i >= 15 {
				fmt.Fprintf(md, "- … e mais %d\n", len(list.items)-15)
				break
			}
			fmt.Fprintf(md, "- %s\n", item)
		}
	}
}

// uniqueBlockPositions compara os blocos DXT por conteúdo: um bloco cujo
// conteúdo existe UMA vez no PC tem de estar na mesma posição. Devolve
// (únicos comuns, fora de lugar, blocos do PS4 ausentes no PC).
func uniqueBlockPositions(gp, pp []byte, blockSize int) (unique, misplaced, content int) {
	if blockSize <= 0 {
		return 0, 0, 0
	}
	pos := make(map[string]int, len(pp)/blockSize)
	for i := 0; i+blockSize <= len(pp); i += blockSize {
		k := string(pp[i : i+blockSize])
		if _, ok := pos[k]; ok {
			pos[k] = -1
			continue
		}
		pos[k] = i / blockSize
	}
	for i := 0; i+blockSize <= len(gp); i += blockSize {
		p, ok := pos[string(gp[i:i+blockSize])]
		if !ok {
			content++
			continue
		}
		if p < 0 {
			continue
		}
		unique++
		if p != i/blockSize {
			misplaced++
		}
	}
	return unique, misplaced, content
}

func sum(b []byte) []byte {
	h := sha256.Sum256(b)
	return []byte(hex.EncodeToString(h[:]))
}

func eq(a, b []byte) string {
	if bytes.Equal(sum(a), sum(b)) {
		return "idêntico"
	}
	return "diferente"
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format, args...)
	os.Exit(1)
}
