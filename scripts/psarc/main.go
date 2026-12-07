// Comando: lista, extrai e reempacota PSARC (FFX HD de PS3), sem exigir a
// extração para o app (o overlay do app lê direto; este CLI é para inspeção
// e para o build do FFX_Data.psarc a partir do mods/).
//
// Uso:
//
//	go run ./scripts/psarc list    -in <FFX_Data.psarc> [-filter <substr>]
//	go run ./scripts/psarc extract -in <FFX_Data.psarc> -out <dir> [-filter <substr>]
//	go run ./scripts/psarc build   -in <FFX_Data.psarc> -mods <mods> -out <novo.psarc> [-only <substr>] [-dry-run] [-skip-missing=true]
//
// O build copia VERBATIM os blocos das entradas intocadas e recomprime só as
// substituídas (mods/ffx_ps2/... e mods/ffx_data/... casam com os nomes do
// archive sem caixa).
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/platform/psarc"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "list":
		cmdList(os.Args[2:])
	case "extract":
		cmdExtract(os.Args[2:])
	case "build":
		cmdBuild(os.Args[2:])
	default:
		usage()
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `uso:
  psarc list    -in <psarc> [-filter <substr>]
  psarc extract -in <psarc> -out <dir> [-filter <substr>]
  psarc build   -in <psarc> -mods <mods> -out <novo.psarc> [-only <substr>] [-dry-run] [-skip-missing=true]
`)
	os.Exit(2)
}

func cmdList(args []string) {
	fs := flag.NewFlagSet("list", flag.ExitOnError)
	in := fs.String("in", "", "PSARC")
	filter := fs.String("filter", "", "substring do nome (case-insensitive)")
	fs.Parse(args)
	if *in == "" {
		usage()
	}
	a, err := psarc.Open(*in)
	if err != nil {
		fail("%v", err)
	}
	defer a.Close()
	n := 0
	for _, e := range a.EntriesByName() {
		if *filter != "" && !strings.Contains(strings.ToLower(e.Name), strings.ToLower(*filter)) {
			continue
		}
		fmt.Printf("%10d  %s\n", e.Size, e.Name)
		n++
	}
	fmt.Printf("\n%d entrada(s) (de %d)\n", n, a.Header.FilesCount)
}

func cmdExtract(args []string) {
	fs := flag.NewFlagSet("extract", flag.ExitOnError)
	in := fs.String("in", "", "PSARC")
	out := fs.String("out", "", "diretório de saída")
	filter := fs.String("filter", "", "substring do nome (case-insensitive)")
	fs.Parse(args)
	if *in == "" || *out == "" {
		usage()
	}
	a, err := psarc.Open(*in)
	if err != nil {
		fail("%v", err)
	}
	defer a.Close()
	n, err := a.ExtractAll(*out, *filter)
	if err != nil {
		fail("%v", err)
	}
	fmt.Printf("%d arquivo(s) extraído(s) para %s\n", n, *out)
}

func cmdBuild(args []string) {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	in := fs.String("in", "", "PSARC pristine")
	mods := fs.String("mods", "", "árvore do mods/ (ffx_ps2, ffx_data, ffx-2_data)")
	out := fs.String("out", "", "PSARC de saída")
	only := fs.String("only", "", "substring do caminho relativo (case-insensitive)")
	dry := fs.Bool("dry-run", false, "só resolve/casa os nomes, sem escrever")
	skipMissing := fs.Bool("skip-missing", true, "ignora arquivos do mods que não existem no archive")
	fs.Parse(args)
	if *in == "" || *mods == "" || *out == "" {
		usage()
	}
	a, err := psarc.Open(*in)
	if err != nil {
		fail("%v", err)
	}
	defer a.Close()

	replacements := map[string][]byte{}
	var matched, skipped int
	var missing []string
	walkErr := filepath.WalkDir(*mods, func(p string, d os.DirEntry, err error) error {
		if err != nil || d == nil || d.IsDir() {
			return nil
		}
		rel, rerr := filepath.Rel(*mods, p)
		if rerr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		top := strings.SplitN(strings.ToLower(rel), "/", 2)[0]
		switch top {
		case "ffx_ps2", "ffx_data", "ffx-2_data":
		default:
			return nil // images/, translated/, edits/, rar, etc.
		}
		if *only != "" && !strings.Contains(strings.ToLower(rel), strings.ToLower(*only)) {
			return nil
		}
		idx, ok := a.Lookup(rel)
		if !ok {
			skipped++
			if len(missing) < 20 {
				missing = append(missing, rel)
			}
			return nil
		}
		data, rerr := os.ReadFile(p)
		if rerr != nil {
			return fmt.Errorf("lendo %s: %w", p, rerr)
		}
		replacements[a.Entries[idx].Name] = data
		matched++
		return nil
	})
	if walkErr != nil {
		fail("%v", walkErr)
	}

	fmt.Printf("substituições casadas=%d ignoradas(sem entrada)=%d\n", matched, skipped)
	for _, m := range missing {
		fmt.Printf("  ignorado: %s\n", m)
	}
	if matched == 0 {
		fail("nenhum arquivo do mods casou com o PSARC")
	}
	if *dry {
		names := make([]string, 0, len(replacements))
		for n := range replacements {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			fmt.Printf("  %s\n", n)
		}
		return
	}
	if !*skipMissing && skipped > 0 {
		fail("%d arquivo(s) do mods não existem no archive (use -skip-missing)", skipped)
	}
	n, err := psarc.BuildReplace(*in, replacements, *out)
	if err != nil {
		fail("%v", err)
	}
	fmt.Printf("PSARC gerado: %s (%d entrada(s) substituída(s))\n", *out, n)
}

func fail(f string, a ...any) {
	fmt.Fprintf(os.Stderr, f+"\n", a...)
	os.Exit(1)
}
