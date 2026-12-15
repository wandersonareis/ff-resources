// populate-list-ff13 gera a lista congelada de uma (plataforma, part) do
// FF13 (internal/families/white/service/filelist/populate/lists/
// <plataforma>-<part>.bin.gz), no mesmo modelo do populate-list do FFX.
//
// A lista nasce dos CAMINHOS da árvore data/steam/partN de referência
// (apps/ff13/bin/data/steam/<part>, cwd-relative) procurados na instalação
// DA PLATAFORMA informada: o que entra é o caminho NATIVO resolvido (token
// .win32/.ps3/.x360 real) com size+xxh64 dos bytes pristine DAQUELA
// instalação. A pasta filelist/ da referência (cópia dos índices) nunca
// entra — não é conteúdo.
//
// Rode contra a instalação ORIGINAL (pristine): instalação com tradução
// inserida (filelist/whitebin regravados) congelaria hash de arquivo já
// traduzido. O relatório (found/missing/erros) é a conferência antes de
// commitar o .bin — missing é a diferença real entre as versões (arquivo
// que só existe no Steam), não erro.
//
// -source reference (só steam): congela os bytes da PRÓPRIA árvore de
// referência data/steam/<part> em vez dos da instalação. É o caso do
// part1 steam, cuja instalação está com a tradução inserida e a árvore
// data/ é a pristine: a lista fica com o hash pristine e, em runtime, o
// populate a partir da instalação traduzida recusa os divergentes
// arquivo a arquivo — nunca sobrescreve a árvore pristine com tradução.
//
// Uso (da raiz do repo):
//
//	go run ./scripts/populate-list-ff13 -platform steam -part part1 -root <instalação steam>
//	go run ./scripts/populate-list-ff13 -platform ps3   -part part2 -root <dump PS3>
//	go run ./scripts/populate-list-ff13 -platform x360  -part part3 -root <dump X360>
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/service/filelist"
	sharedpop "ffresources/internal/shared/populate"

	xxhash "github.com/bouine-cache/xxhash/v3"
)

func main() {
	platformStr := flag.String("platform", "", "steam|ps3|x360")
	partStr := flag.String("part", "", "part1|part2|part3")
	root := flag.String("root", "", "raiz da instalação da plataforma")
	steamData := flag.String("steam-data", "", "árvore de referência (default: apps/ff13/bin/data/steam/<part>)")
	source := flag.String("source", "install", "install (bytes da instalação) ou reference (bytes da árvore steam; só steam)")
	out := flag.String("out", "", "saída (default: lists/<plataforma>-<part>.bin.gz no pacote filelist)")
	flag.Parse()

	platform := common.ParsePlatform(*platformStr)
	// O marcador de disco (filelistu.<token>.bin) depende da plataforma
	// CORRENTE global: sem isto, gerar para ps3/x360 com o processo em
	// win32 não reconhece disco nenhum. Um processo é uma plataforma.
	common.SetCurrentPlatform(platform)
	switch strings.ToLower(strings.TrimSpace(*platformStr)) {
	case "steam", "win32", "ps3", "x360":
	default:
		fmt.Fprintf(os.Stderr, "plataforma desconhecida: %q\n", *platformStr)
		os.Exit(2)
	}
	part := strings.ToLower(strings.TrimSpace(*partStr))
	switch part {
	case "part1", "part2", "part3":
	default:
		fmt.Fprintf(os.Stderr, "part desconhecida: %q (use part1, part2 ou part3)\n", *partStr)
		os.Exit(2)
	}
	if strings.TrimSpace(*root) == "" {
		fmt.Fprintln(os.Stderr, "uso: -platform steam|ps3|x360 -part partN -root <instalação> [-steam-data <dir>] [-out <arq>]")
		os.Exit(2)
	}
	if *steamData == "" {
		*steamData = filepath.Join("apps", "ff13", "bin", "data", "steam", part)
	}
	if *out == "" {
		*out = filepath.Join("internal", "families", "white", "service", "filelist", "populate", "lists",
			common.DataSubdir(platform)+"-"+part+".bin.gz")
	}
	if *source != "install" && *source != "reference" {
		fmt.Fprintf(os.Stderr, "-source inválido: %q (use install ou reference)\n", *source)
		os.Exit(2)
	}
	if *source == "reference" && platform != common.PlatformWin32 {
		fmt.Fprintln(os.Stderr, "-source reference só vale para steam")
		os.Exit(2)
	}
	if err := run(platform, part, *root, *steamData, *out, *source == "reference"); err != nil {
		fmt.Fprintln(os.Stderr, "populate-list-ff13:", err)
		os.Exit(1)
	}
}

func run(platform common.Platform, part, root, steamData, out string, fromReference bool) error {
	refs, err := sharedpop.ReferencePaths(steamData, func(rel string) bool {
		return rel != "filelist" && !strings.HasPrefix(rel, "filelist/")
	})
	if err != nil {
		return err
	}
	fmt.Printf("referência steam %s: %d caminhos em %s\n", part, len(refs), steamData)

	ix, err := filelist.BuildPopulateIndex(part, root)
	if err != nil {
		return fmt.Errorf("indexando %s: %w", root, err)
	}
	defer ix.Close()
	fmt.Printf("índice %s/%s: %d arquivos em %s\n", common.DataSubdir(platform), part, ix.Len(), root)

	var entries []sharedpop.Entry
	var missing, readErrors []string
	if fromReference {
		// Bytes da própria árvore de referência (pristine); a instalação
		// entra só para o cross-check logo abaixo.
		for _, rel := range refs {
			data, rerr := os.ReadFile(filepath.Join(steamData, filepath.FromSlash(rel)))
			if rerr != nil {
				readErrors = append(readErrors, fmt.Sprintf("%s: %v", rel, rerr))
				continue
			}
			entries = append(entries, sharedpop.Entry{Rel: rel, Size: uint64(len(data)), Hash: xxhash.Sum64(data)})
		}
	} else {
		entries, missing, readErrors = sharedpop.BuildEntries(refs, ix, func(rel string) []string {
			return filelist.PlatformCandidates(platform, rel)
		})
	}

	// maxExamplesShown limita os exemplos impressos por categoria (amostra
	// de divergentes coletada aqui e missing/erros de leitura no resumo):
	// as contagens completas vão nos resumos, não na listagem de exemplos.
	const maxExamplesShown = 10

	crossMismatch := 0
	var crossSample []string
	if platform == common.PlatformWin32 {
		byRel := make(map[string]sharedpop.Entry, len(entries))
		for _, e := range entries {
			byRel[e.Rel] = e
		}
		for _, rel := range refs {
			e, ok := byRel[rel]
			if !ok {
				continue
			}
			if fromReference {
				// Compara a lista (referência) com os bytes da instalação.
				ref, found := ix.Lookup(rel)
				if !found {
					crossMismatch++
					if len(crossSample) < maxExamplesShown {
						crossSample = append(crossSample, rel+" (ausente na instalação)")
					}
					continue
				}
				instData, ierr := ref.Read()
				if ierr != nil || xxhash.Sum64(instData) != e.Hash {
					crossMismatch++
					if len(crossSample) < maxExamplesShown {
						crossSample = append(crossSample, rel)
					}
				}
				continue
			}
			diskData, derr := os.ReadFile(filepath.Join(steamData, filepath.FromSlash(rel)))
			if derr == nil && xxhash.Sum64(diskData) != e.Hash {
				crossMismatch++
				if len(crossSample) < maxExamplesShown {
					crossSample = append(crossSample, rel)
				}
			}
		}
	}

	blob, err := sharedpop.EncodeList(entries)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(out, blob, 0o644); err != nil {
		return err
	}

	fmt.Printf("lista %s/%s: %d entradas -> %s (%d bytes)\n", common.DataSubdir(platform), part, len(entries), out, len(blob))
	fmt.Printf("found=%d missing=%d readErrors=%d\n", len(entries), len(missing), len(readErrors))
	for _, s := range missing[:min(len(missing), maxExamplesShown)] {
		fmt.Printf("  missing ex.: %s\n", s)
	}
	for _, s := range readErrors[:min(len(readErrors), maxExamplesShown)] {
		fmt.Printf("  erro de leitura: %s\n", s)
	}
	if platform == common.PlatformWin32 {
		fmt.Printf("cross-check data/steam × instalação: divergentes=%d\n", crossMismatch)
		for _, s := range crossSample {
			fmt.Printf("  divergente ex.: %s\n", s)
		}
	}
	return nil
}
