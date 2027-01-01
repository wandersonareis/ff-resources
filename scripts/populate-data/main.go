// populate-data materializa data/<plataforma> (+ complemento data/common) a
// partir da lista congelada embutida da plataforma e dos containers
// disponíveis — o MESMO motor/classificação do "Popular dados" do app
// (internal/families/ffx/populate), por CLI.
//
// Uso (da raiz do repo):
//
//	go run ./scripts/populate-data -platform nsw -root <romfs>
//	go run ./scripts/populate-data -platform nsw -root <romfs> -preview
//
// Defaults: -dest apps/ffx/bin/data/<plataforma> e -common
// apps/ffx/bin/data/common (a classificação estrita plataforma × common do
// app; o que é idêntico nas 4 listas — ex.: macrodic do FFX — vai para
// data/common e a leitura do app combina data/<plataforma> + data/common).
// -no-common grava tudo em -dest, como o DestRoot explícito do app.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/ffx/populate"
	"ffresources/internal/families/ffx/profile/common"
	sharedpop "ffresources/internal/shared/populate"
)

func main() {
	platformStr := flag.String("platform", "", "steam|ps3|ps4|nsw")
	root := flag.String("root", "", "raiz dos containers da plataforma (dump/romfs/PS3_GAME ou USRDIR)")
	dest := flag.String("dest", "", "destino da árvore (default: apps/ffx/bin/data/<plataforma>)")
	commonDest := flag.String("common", "", "complemento comum (default: apps/ffx/bin/data/common)")
	noCommon := flag.Bool("no-common", false, "desliga o complemento common (tudo vai para -dest)")
	preview := flag.Bool("preview", false, "só análise (não grava)")
	flag.Parse()

	platLabel := strings.ToLower(strings.TrimSpace(*platformStr))
	switch platLabel {
	case "steam", "ps3", "ps4", "nsw":
	default:
		fmt.Fprintf(os.Stderr, "plataforma desconhecida: %q (use steam, ps3, ps4 ou nsw)\n", *platformStr)
		os.Exit(2)
	}
	if strings.TrimSpace(*root) == "" {
		fmt.Fprintln(os.Stderr, "uso: -platform steam|ps3|ps4|nsw -root <raiz dos containers> [-dest <dir>] [-common <dir>] [-no-common] [-preview]")
		os.Exit(2)
	}
	platform := common.ParsePlatform(platLabel)

	base := filepath.Join("apps", "ffx", "bin", "data")
	destPath := strings.TrimSpace(*dest)
	if destPath == "" {
		destPath = filepath.Join(base, platform.String())
	}
	commonPath := strings.TrimSpace(*commonDest)
	if commonPath == "" {
		commonPath = filepath.Join(base, "common")
	}
	if *noCommon {
		commonPath = ""
	}

	roots := []string{*root}
	var looseRoots []string
	if platform == common.PlatformPS3 {
		eff := common.EffectiveRoot(*root, platform)
		roots = []string{eff, *root}
		looseRoots = []string{eff}
	}

	env := common.NewEnv(common.EnvConfig{Platform: platform})
	if *preview {
		res, err := populate.PreviewList(env, platform, populate.ListOptions{
			Roots:      roots,
			LooseRoots: looseRoots,
			Dest:       destPath,
			CommonDest: commonPath,
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, "populate-data:", err)
			os.Exit(1)
		}
		printResult("preview", platform, destPath, commonPath, res)
		return
	}
	res, err := populate.PopulateList(env, platform, destPath, populate.ListOptions{
		Roots:      roots,
		LooseRoots: looseRoots,
		CommonDest: commonPath,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "populate-data:", err)
		os.Exit(1)
	}
	printResult("populate", platform, destPath, commonPath, res)
	if len(res.Failed) > 0 {
		os.Exit(1)
	}
}

func printResult(mode string, platform common.Platform, dest, commonDest string, res sharedpop.Result) {
	fmt.Printf("%s %s: total=%d found=%d missing=%d divergent=%d\n",
		mode, platform, res.Total, res.Found, res.Missing, res.Divergent)
	fmt.Printf("  plataforma: dest=%s written=%d repaired=%d existing=%d existC=%d\n",
		dest, res.Written-res.CommonWritten, res.Repaired-res.CommonRepaired,
		res.Existing-res.CommonExisting, res.ExistingCorrupt)
	if res.CommonTotal > 0 {
		fmt.Printf("  common: dest=%s total=%d written=%d repaired=%d existing=%d overrides=%d\n",
			commonDest, res.CommonTotal, res.CommonWritten, res.CommonRepaired, res.CommonExisting, res.Overrides)
	}
	var bytes int64
	if mode == "preview" {
		fmt.Printf("  toWrite=%d bytesToWrite=%d\n", res.ToWrite, res.BytesToWrite)
	} else {
		bytes = res.BytesWritten
		fmt.Printf("  bytesWritten=%d\n", bytes)
	}
	for _, s := range res.MissingList {
		fmt.Printf("  missing ex.: %s\n", s)
	}
	for _, s := range res.CorruptList {
		fmt.Printf("  nao-pristine ex.: %s\n", s)
	}
	for _, s := range res.DivergentList {
		fmt.Printf("  divergente ex.: %s\n", s)
	}
	for _, s := range res.Failed {
		fmt.Printf("  falha: %s\n", s)
	}
}
