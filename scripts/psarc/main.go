// Comando: lista, extrai e reempacota PSARC (FFX HD de PS3), sem exigir a
// extração para o app (o overlay do app lê direto; este CLI é para inspeção
// e para o build do FFX_Data.psarc a partir do mods/).
//
// Uso:
//
//	go run ./scripts/psarc list    -in <FFX_Data.psarc> [-filter <substr>]
//	go run ./scripts/psarc extract -in <FFX_Data.psarc> -out <dir> [-filter <substr>]
//	go run ./scripts/psarc build   -in <FFX_Data.psarc> -mods <mods> -out <novo.psarc> [-platform ps3] [-only <substr>] [-dry-run] [-skip-missing=true]
//
// O build copia VERBATIM os blocos das entradas intocadas e recomprime só as
// substituídas (mods/ffx_ps2/... e mods/ffx_data/... casam com os nomes do
// archive sem caixa). O `build-set` faz o mesmo sobre as PARTES do PS4
// (FFX_Data_P1..P13), reescrevendo só as partes alteradas e copiando as
// demais.
//
// O layout de mods é POR PLATAFORMA (<mods>/<plataforma>/{ffx_ps2,ffx_data,
// ffx-2_data}, com os artefatos (exports, translated, images)
// fora do subtree do jogo): `-mods` aceita o ModsRoot (o subtree do PS3 é achado
// sozinho) ou o subtree da plataforma já apontado; `-platform` força qual
// subtree usar.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/families/ffx/profile/common"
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
	case "build-set":
		cmdBuildSet(os.Args[2:])
	case "verify":
		cmdVerify(os.Args[2:])
	default:
		usage()
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `uso:
  psarc list      -in <psarc> [-filter <substr>]
  psarc extract   -in <psarc> -out <dir> [-filter <substr>]
  psarc build     -in <psarc> -mods <mods> -out <novo.psarc> [-platform ps3|steam] [-only <substr>] [-dry-run] [-skip-missing=true]
  psarc build-set -in <psarc|pasta> -mods <mods> -out <dir> [-platform ps3|ps4|steam] [-game ffx|ffx2] [-only <substr>] [-only-changed] [-verify] [-deep] [-dry-run]
  psarc verify    -in <psarc|pasta> [-game ffx|ffx2]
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
	mods := fs.String("mods", "", "raiz dos mods (ModsRoot ou o subtree da plataforma)")
	out := fs.String("out", "", "PSARC de saída")
	platform := fs.String("platform", "", "subtree da plataforma dentro do -mods (default: ps3 quando existir)")
	only := fs.String("only", "", "substring do caminho relativo (case-insensitive)")
	dry := fs.Bool("dry-run", false, "só resolve/casa os nomes, sem escrever")
	skipMissing := fs.Bool("skip-missing", true, "ignora arquivos do mods que não existem no archive")
	fs.Parse(args)
	if *in == "" || *mods == "" || *out == "" {
		usage()
	}
	// A fonte solta da plataforma (ex.: FFX_Data/.../LocKit) é relativa à
	// pasta do jogo (USRDIR), que é o diretório do archive informado.
	env := common.NewEnv(common.EnvConfig{Root: filepath.Dir(*in), Platform: common.PlatformPS3, ModsEnabled: false})
	modsDir := resolveModsDir(*mods, *platform)
	if modsDir != filepath.Clean(*mods) {
		fmt.Printf("mods: usando o subtree da plataforma %s\n", modsDir)
	}
	a, err := psarc.Open(*in)
	if err != nil {
		fail("%v", err)
	}
	defer a.Close()

	replacements := map[string][]byte{}
	var matched, skipped int
	var missing []string
	var loose []string
	loosePath := map[string]string{}
	walkErr := filepath.WalkDir(modsDir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d == nil || d.IsDir() {
			return nil
		}
		rel, rerr := filepath.Rel(modsDir, p)
		if rerr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		top, _, _ := strings.Cut(strings.ToLower(rel), "/")
		switch top {
		case "ffx_ps2", "ffx_data", "ffx-2_data":
		default:
			return nil // images/, translated/, exports/, rar, etc.
		}
		if *only != "" && !strings.Contains(strings.ToLower(rel), strings.ToLower(*only)) {
			return nil
		}
		idx, ok := a.Lookup(rel)
		if !ok {
			loc := env.ResolveSourceLocation(rel)
			if loc.Exists && !loc.Psarc {
				loose = append(loose, rel)
				loosePath[rel] = p
				return nil
			}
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

	fmt.Printf("substituições casadas=%d soltas=%d ignoradas(sem entrada)=%d\n", matched, len(loose), skipped)
	for _, m := range missing {
		fmt.Printf("  ignorado: %s\n", m)
	}
	for _, l := range loose {
		fmt.Printf("  solto (fora do PSARC, copiado ao lado): %s\n", l)
	}
	if matched == 0 && len(loose) == 0 {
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
	for _, rel := range loose {
		data, rerr := os.ReadFile(loosePath[rel])
		if rerr != nil {
			fail("lendo solto %s: %v", rel, rerr)
		}
		dest := filepath.Join(filepath.Dir(*out), filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			fail("criando %s: %v", filepath.Dir(dest), err)
		}
		if err := os.WriteFile(dest, data, 0o644); err != nil {
			fail("gravando solto %s: %v", dest, err)
		}
		fmt.Printf("  solto gravado: %s\n", dest)
	}
}

func fail(f string, a ...any) {
	fmt.Fprintf(os.Stderr, f+"\n", a...)
	os.Exit(1)
}

// ---- build-set / verify (PS4 multi-parte, PS3 de uma parte) ----------------

// resolveParts resolve o -in em uma lista de partes: um arquivo, uma pasta com
// FFX_Data_P*.psarc / FFX-2_Data_P*.psarc (PS4) ou o arquivo único do PS3.
func resolveParts(in string, version common.GameVersion) []string {
	info, err := os.Stat(in)
	if err != nil {
		fail("%v", err)
	}
	if !info.IsDir() {
		return []string{in}
	}
	if parts := common.PS4PartPaths(in, version); len(parts) > 0 {
		return parts
	}
	if p, ok := common.PS3PsarcPath(in, version); ok {
		return []string{p}
	}
	fail("nenhum PSARC de %s em %s", common.PS4DataBaseName(version), in)
	return nil
}

// scanMods coleta os arquivos do subtree do jogo (ffx_ps2/ffx_data/ffx-2_data)
// para substituição, separando os que vivem FORA do archive (soltos) e os
// ignorados. exports/, translated/, images/ e o resto ficam de fora.
func scanMods(env *common.Env, modsDir, only string, lookup func(string) (string, bool)) (map[string][]byte, []string, []string, error) {
	replacements := map[string][]byte{}
	var loose, missing []string
	err := filepath.WalkDir(modsDir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d == nil || d.IsDir() {
			return nil
		}
		rel, rerr := filepath.Rel(modsDir, p)
		if rerr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		top, _, _ := strings.Cut(strings.ToLower(rel), "/")
		switch top {
		case "ffx_ps2", "ffx_data", "ffx-2_data":
		default:
			return nil // images/, translated/, exports/ etc.
		}
		if only != "" && !strings.Contains(strings.ToLower(rel), strings.ToLower(only)) {
			return nil
		}
		name, ok := lookup(rel)
		if !ok {
			if loc := env.ResolveSourceLocation(rel); loc.Exists && !loc.Psarc {
				loose = append(loose, rel)
				return nil
			}
			missing = append(missing, rel)
			return nil
		}
		data, rerr := os.ReadFile(p)
		if rerr != nil {
			return fmt.Errorf("lendo %s: %w", p, rerr)
		}
		replacements[name] = data
		return nil
	})
	return replacements, loose, missing, err
}

func cmdBuildSet(args []string) {
	fs := flag.NewFlagSet("build-set", flag.ExitOnError)
	in := fs.String("in", "", "uma parte .psarc ou a pasta do jogo (PS4: FFX_Data_P*.psarc)")
	mods := fs.String("mods", "", "raiz dos mods (ModsRoot ou o subtree da plataforma)")
	out := fs.String("out", "", "pasta de saída do conjunto")
	platform := fs.String("platform", "", "subtree dentro do -mods (default: ps3/ps4 quando existir)")
	game := fs.String("game", "ffx", "ffx | ffx2")
	only := fs.String("only", "", "substring do caminho relativo (case-insensitive)")
	onlyChanged := fs.Bool("only-changed", false, "grava só as partes alteradas (não copia as intocadas)")
	verify := fs.Bool("verify", true, "verifica a estrutura da saída")
	deep := fs.Bool("deep", false, "verificação profunda: compara os blocos intocados com a fonte")
	dry := fs.Bool("dry-run", false, "só resolve/casa os nomes, sem escrever")
	fs.Parse(args)
	if *in == "" || *mods == "" || *out == "" {
		usage()
	}
	version := common.GameVersionFFX
	if strings.EqualFold(*game, "ffx2") || strings.EqualFold(*game, "ffx-2") {
		version = common.GameVersionFFX2
	}
	modsDir := resolveModsDir(*mods, *platform)
	if modsDir != filepath.Clean(*mods) {
		fmt.Printf("mods: usando o subtree da plataforma %s\n", modsDir)
	}
	// Fonte solta (LocKit etc.) relativa à raiz do jogo.
	gameRoot := *in
	if st, serr := os.Stat(*in); serr == nil && !st.IsDir() {
		gameRoot = filepath.Dir(*in)
	}
	env := common.NewEnv(common.EnvConfig{Root: gameRoot, Platform: common.PlatformPS3, Version: version, ModsEnabled: false})

	parts := resolveParts(*in, version)
	set, err := psarc.OpenSet(parts)
	if err != nil {
		fail("%v", err)
	}
	defer set.Close()
	fmt.Printf("partes: %d (%d entradas)\n", set.Parts(), set.EntriesCount())
	for _, skipped := range set.Skipped() {
		fmt.Printf("  ignorada: %s: %v\n", skipped.Path, skipped.Err)
	}

	replacements, loose, missing, err := scanMods(env, modsDir, *only, func(rel string) (string, bool) {
		a, local, ok := set.Owner(rel)
		if !ok || local <= 0 {
			return "", false
		}
		return a.Entries[local].Name, true
	})
	if err != nil {
		fail("%v", err)
	}
	fmt.Printf("substituições=%d soltas=%d ignoradas(sem entrada)=%d\n", len(replacements), len(loose), len(missing))
	const maxShown = 20
	for i, m := range missing {
		if i >= maxShown {
			fmt.Printf("  … e mais %d\n", len(missing)-maxShown)
			break
		}
		fmt.Printf("  ignorado: %s\n", m)
	}
	for _, l := range loose {
		fmt.Printf("  solto (fora do PSARC, copiado ao lado): %s\n", l)
	}
	if len(replacements) == 0 && len(loose) == 0 {
		fail("nenhum arquivo do mods casou com o conjunto")
	}
	planned := set.PlannedBytes(replacements, !*onlyChanged)
	fmt.Printf("previsto: %s em %s (só alteradas=%v)\n", humanBytes(planned), *out, *onlyChanged)
	if *dry {
		return
	}
	res, err := set.BuildSet(replacements, *out, psarc.SetBuildOptions{
		Verify: *verify, VerifyDeep: *deep,
		CopyUntouched: !*onlyChanged,
	})
	if err != nil {
		fail("%v", err)
	}
	for _, rel := range loose {
		src := filepath.Join(modsDir, filepath.FromSlash(rel))
		data, rerr := os.ReadFile(src)
		if rerr != nil {
			fail("lendo solto %s: %v", src, rerr)
		}
		dest := filepath.Join(*out, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			fail("criando %s: %v", filepath.Dir(dest), err)
		}
		if err := os.WriteFile(dest, data, 0o644); err != nil {
			fail("gravando solto %s: %v", dest, err)
		}
		fmt.Printf("  solto gravado: %s\n", dest)
	}
	fmt.Printf("gravado: %s (%d entrada(s) substituída(s), %d parte(s) reescrita(s), %d copiada(s), %d pulada(s), %d solto(s))\n",
		humanBytes(res.BytesWritten), res.Replaced, len(res.Parts), len(res.Copied), len(res.Skipped), len(loose))
}

func humanBytes(n int64) string {
	const (
		mb = 1 << 20
		gb = 1 << 30
	)
	if n >= gb {
		return fmt.Sprintf("%.2f GB", float64(n)/gb)
	}
	return fmt.Sprintf("%.1f MB", float64(n)/mb)
}

func cmdVerify(args []string) {
	fs := flag.NewFlagSet("verify", flag.ExitOnError)
	in := fs.String("in", "", "uma parte .psarc ou a pasta do jogo")
	game := fs.String("game", "ffx", "ffx | ffx2")
	fs.Parse(args)
	if *in == "" {
		usage()
	}
	version := common.GameVersionFFX
	if strings.EqualFold(*game, "ffx2") || strings.EqualFold(*game, "ffx-2") {
		version = common.GameVersionFFX2
	}
	parts := resolveParts(*in, version)
	set, err := psarc.OpenSet(parts)
	if err != nil {
		fail("%v", err)
	}
	defer set.Close()
	bad := 0
	for _, a := range set.Archives() {
		rep := psarc.InspectLayout(a)
		align := "contíguo"
		if rep.Layout.AlignMultiBlock > 0 {
			align = fmt.Sprintf("alinhado %d", rep.Layout.AlignMultiBlock)
		}
		status := "ok"
		if !rep.OK() {
			status = "divergente"
			bad++
		}
		fmt.Printf("%-24s %s: %d entradas, %d multi-bloco, %d padding (%s), %s\n",
			filepath.Base(a.Path()), align, rep.Entries, rep.MultiBlock, rep.Padded,
			humanBytes(rep.PaddingBytes), status)
		for _, issue := range rep.Issues {
			fmt.Printf("  ! %s\n", issue)
		}
	}
	for _, skipped := range set.Skipped() {
		fmt.Printf("  ignorada: %s: %v\n", skipped.Path, skipped.Err)
	}
	if bad > 0 {
		os.Exit(1)
	}
}

// resolveModsDir resolve a raiz do overlay a empacotar. Formas aceitas:
//
//	<ModsRoot>              → <ModsRoot>/<plataforma> (auto: ps3 quando
//	                          existe, senão steam), o subtree por plataforma;
//	<ModsRoot>/<plataforma> → a própria pasta;
//	outra pasta com ffx_ps2/ffx_data/ffx-2_data → ela mesma.
func resolveModsDir(root, platform string) string {
	root = filepath.Clean(root)
	platform = strings.ToLower(strings.TrimSpace(platform))
	if platform == "" {
		for _, candidate := range []string{"ps3", "ps4", "steam"} {
			if hasOverlayDirs(filepath.Join(root, candidate)) {
				platform = candidate
				break
			}
		}
	}
	if platform != "" {
		if dir := filepath.Join(root, platform); hasOverlayDirs(dir) {
			return dir
		}
	}
	return root
}

// hasOverlayDirs diz se dir tem alguma das raízes do overlay do jogo.
func hasOverlayDirs(dir string) bool {
	for _, name := range []string{"ffx_ps2", "ffx_data", "ffx-2_data"} {
		if st, err := os.Stat(filepath.Join(dir, name)); err == nil && st.IsDir() {
			return true
		}
	}
	return false
}
