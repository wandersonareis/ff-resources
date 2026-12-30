// Command importmulti chama o PREVIEW (load) do import multi-escopo sem
// aplicar nada. Serve de diagnóstico quando o appmenu não abre (run:server):
// lê a mesma config/data/mods do app e imprime o retorno de
// PreviewImportMulti — formatos, plataformas/versões detectadas, escopos,
// avisos e erros.
//
// Uso:
//
//	go run ./scripts/importmulti -app ff13
//	go run ./scripts/importmulti -app ffx -format strings
//
// Flags opcionais: -config, -data, -mods, -format, -platforms (vírgula),
// -versions (vírgula), -max-errors (0 = todos), -json (só o JSON do preview).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/families/ffx/profile/common"
	ffxservices "ffresources/internal/families/ffx/service"
	whitetext "ffresources/internal/families/white/service/text"
	"ffresources/internal/shared/dto"
)

func main() {
	// O preview roda o lint das rows e emite diagnósticos por log; o script
	// só precisa do resumo do retorno (warnings/errors são impressos abaixo).
	if os.Getenv("LOG_LEVEL") == "" {
		_ = os.Setenv("LOG_LEVEL", "error")
	}
	app := flag.String("app", "ff13", "app: ff13 ou ffx")
	configPath := flag.String("config", "", "config do app (default: apps/<app>/... )")
	dataRoot := flag.String("data", "", "raiz data/ do app (default: apps/<app>/bin/data)")
	modsRoot := flag.String("mods", "", "raiz mods/ do app (default: apps/<app>/bin/data/mods)")
	format := flag.String("format", "", "formato de texto (vazio = mais recente)")
	platformsFlag := flag.String("platforms", "", "plataformas separadas por vírgula (vazio = detectadas)")
	versionsFlag := flag.String("versions", "", "versões/parts separadas por vírgula (vazio = detectadas)")
	maxErrors := flag.Int("max-errors", 30, "máximo de erros/avisos impressos (0 = todos)")
	jsonOnly := flag.Bool("json", false, "imprime só o JSON do preview")
	flag.Parse()

	platforms := splitList(*platformsFlag)
	versions := splitList(*versionsFlag)

	switch strings.ToLower(strings.TrimSpace(*app)) {
	case "ff13", "white", "pulse":
		runFF13(*configPath, *dataRoot, *modsRoot, *format, platforms, versions, *maxErrors, *jsonOnly)
	case "ffx", "spira":
		runFFX(*configPath, *dataRoot, *modsRoot, *format, platforms, versions, *maxErrors, *jsonOnly)
	default:
		fatalf("app desconhecido: %q (use ff13 ou ffx)", *app)
	}
}

func splitList(v string) []string {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	var out []string
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "importmulti: "+format+"\n", args...)
	os.Exit(1)
}

func runFF13(configPath, dataRoot, modsRoot, format string, platforms, versions []string, maxErrors int, jsonOnly bool) {
	if configPath == "" {
		configPath = filepath.Join("apps", "ff13", "ff13.config.json")
	}
	if dataRoot == "" {
		dataRoot = filepath.Join("apps", "ff13", "bin", "data")
	}
	if modsRoot == "" {
		modsRoot = filepath.Join(dataRoot, "mods")
	}
	if abs, err := filepath.Abs(configPath); err == nil {
		configPath = abs
	}
	if abs, err := filepath.Abs(dataRoot); err == nil {
		dataRoot = abs
	}
	if abs, err := filepath.Abs(modsRoot); err == nil {
		modsRoot = abs
	}
	// As mesmas variáveis que o app/testes usam para apontar config e raízes.
	_ = os.Setenv("FF_RESOURCES_CONFIG", configPath)
	_ = os.Setenv("FF_RESOURCES_DATA", dataRoot)
	_ = os.Setenv("FF_RESOURCES_MODS", modsRoot)

	svc := whitetext.NewTextService(nil)
	preview, err := svc.PreviewImportMulti(format, platforms, versions)
	if err != nil {
		fatalf("PreviewImportMulti: %v", err)
	}
	if jsonOnly {
		printJSON(preview)
		return
	}
	fmt.Printf("app=ff13 config=%s data=%s mods=%s\n", configPath, dataRoot, modsRoot)
	printPreview(preview, maxErrors)
}

type ffxConfigJSON struct {
	Locations       map[string]string `json:"Locations"`
	GameVersion     string            `json:"GameVersion"`
	EnableMods      *bool             `json:"EnableMods"`
	GameExeLocation string            `json:"GameExeLocation"`
	Platform        string            `json:"Platform"`
}

func runFFX(configPath, dataRoot, modsRoot, format string, platforms, versions []string, maxErrors int, jsonOnly bool) {
	if configPath == "" {
		configPath = filepath.Join("apps", "ffx", "bin", "config", "config.json")
	}
	raw, err := os.ReadFile(configPath)
	if err != nil {
		fatalf("lendo config FFX %s: %v", configPath, err)
	}
	var rc ffxConfigJSON
	if err := json.Unmarshal(raw, &rc); err != nil {
		fatalf("config FFX inválida %s: %v", configPath, err)
	}
	binDir := filepath.Dir(filepath.Dir(configPath)) // <bin>/config/config.json
	dataFlag := dataRoot != ""
	if dataRoot == "" {
		dataRoot = filepath.Join(binDir, "data")
	}
	if modsRoot == "" {
		modsRoot = strings.TrimSpace(rc.Locations["ModsLocation"])
	}
	if modsRoot == "" {
		modsRoot = filepath.Join(dataRoot, "mods")
	}
	if abs, err := filepath.Abs(dataRoot); err == nil {
		dataRoot = abs
	}
	modsExplicit := modsRoot != "" && modsRoot != filepath.Join(binDir, "data", "mods")
	if abs, err := filepath.Abs(modsRoot); err == nil {
		modsRoot = abs
	}

	version := common.GameVersionFFX
	if strings.TrimSpace(rc.GameVersion) != "" {
		if v, err := common.ParseGameVersionStrict(rc.GameVersion); err == nil {
			version = v
		}
	}
	platform := common.ParsePlatform(rc.Platform)
	effectiveRoot := func(loc string, p common.Platform) string {
		if strings.TrimSpace(loc) == "" {
			return ""
		}
		return common.EffectiveRoot(loc, p)
	}
	gameDir := ""
	if platform == common.PlatformSteam {
		gameDir = filepath.Join(dataRoot, common.PlatformSteam.String())
	} else {
		loc := strings.TrimSpace(rc.Locations[common.PlatformLocationKey(platform)])
		if dataFlag && loc == "" {
			loc = filepath.Join(dataRoot, platform.String())
		}
		gameDir = effectiveRoot(loc, platform)
	}
	translatedRoot := strings.TrimSpace(rc.Locations["TranslateLocation"])
	exportsRoot := strings.TrimSpace(rc.Locations["ExportsLocation"])
	if dataFlag || modsExplicit {
		translatedRoot = common.DefaultTranslatedDir(modsRoot)
		exportsRoot = common.DefaultExportsDir(modsRoot)
	} else {
		if translatedRoot == "" {
			translatedRoot = common.DefaultTranslatedDir(modsRoot)
		}
		if exportsRoot == "" {
			exportsRoot = common.DefaultExportsDir(modsRoot)
		}
	}
	enableMods := true
	if rc.EnableMods != nil {
		enableMods = *rc.EnableMods
	}
	platformLocs := map[string]string{}
	for _, p := range common.ConfigurablePlatforms() {
		if p == common.PlatformSteam && dataFlag {
			platformLocs[p.String()] = filepath.Join(dataRoot, p.String())
			continue
		}
		platformLocs[p.String()] = strings.TrimSpace(rc.Locations[common.PlatformLocationKey(p)])
	}
	cfg := common.EnvConfig{
		Root:              gameDir,
		Platform:          platform,
		Version:           version,
		ModsEnabled:       enableMods,
		ModsRoot:          modsRoot,
		ExportsRoot:       exportsRoot,
		TranslatedRoot:    translatedRoot,
		GameExeLocation:   rc.GameExeLocation,
		NSWTitleSegment:   common.ResolveNSWTitleSegment(rc.GameExeLocation),
		PlatformLocations: platformLocs,
		DataCommonDir:     filepath.Join(dataRoot, "common"),
	}
	env := common.NewEnv(cfg).ReopenPSARC()
	defer env.Close()
	svc := ffxservices.NewMetadataServiceForEnv(env, nil)
	preview, err := svc.PreviewImportMulti(format, platforms, versions)
	if err != nil {
		fatalf("PreviewImportMulti: %v", err)
	}
	if jsonOnly {
		printJSON(preview)
		return
	}
	fmt.Printf("app=ffx config=%s data=%s mods=%s platform=%s version=%s root=%s\n",
		configPath, dataRoot, modsRoot, platform, version, gameDir)
	printPreview(preview, maxErrors)
}

func printJSON(v any) {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fatalf("marshal: %v", err)
	}
	fmt.Println(string(raw))
}

func printPreview(p dto.MultiImportPreview, maxErrors int) {
	fmt.Printf("root: %s\n", p.Root)
	fmt.Printf("format: %q\n", p.Format)
	fmt.Printf("available_formats: %d\n", len(p.AvailableFormats))
	for _, f := range p.AvailableFormats {
		fmt.Printf("  - %s (%d arquivo(s), newest=%d)\n", f.Format, f.Files, f.Newest)
	}
	fmt.Printf("detected platforms: %v\n", p.Platforms)
	fmt.Printf("platform_options: %v\n", p.PlatformOptions)
	fmt.Printf("detected versions: %v\n", p.Versions)
	fmt.Printf("version_options: %v\n", p.VersionOptions)
	rowsTotal := 0
	for _, a := range p.Availability {
		rowsTotal += a.Rows
	}
	fmt.Printf("availability: %d par(es), %d linha(s)%s\n", len(p.Availability), rowsTotal, availabilitySummary(p.Availability))

	fmt.Printf("\nscopes: %d\n", len(p.Scopes))
	withErr, withReason := 0, 0
	for _, sc := range p.Scopes {
		if sc.Error != "" {
			withErr++
		}
		if sc.Reason != "" {
			withReason++
		}
		line := fmt.Sprintf("  %s/%s: aplicados=%d alterados=%d unidades=%d linhas=%d pulados=%d conflitos=%d",
			sc.Platform, sc.Version, sc.Applied, sc.Changed, sc.Units, sc.Rows, sc.Skipped, sc.Conflicts)
		if sc.Error != "" {
			line += " ERRO=" + sc.Error
		}
		if sc.Reason != "" {
			line += " motivo=" + sc.Reason
		}
		fmt.Println(line)
	}
	fmt.Printf("scopes com erro=%d, com motivo=%d\n", withErr, withReason)

	fmt.Printf("\nwarnings: %d\n", len(p.Warnings))
	printMessages(p.Warnings, maxErrors, "aviso")
	fmt.Printf("\nerrors: %d\n", len(p.Errors))
	printMessages(p.Errors, maxErrors, "erro")
}

func availabilitySummary(list []dto.MultiImportAvailability) string {
	if len(list) == 0 {
		return ""
	}
	// agrupa por plataforma/versão? só mostra os primeiros para não poluir.
	var parts []string
	for i, a := range list {
		if i >= 16 {
			parts = append(parts, fmt.Sprintf("(+%d)", len(list)-i))
			break
		}
		parts = append(parts, fmt.Sprintf("%s/%s:%d/%du", a.Platform, a.Version, a.Rows, a.Units))
	}
	return " [" + strings.Join(parts, ", ") + "]"
}

// printMessages agrupa mensagens idênticas e imprime até max (0 = todas).
func printMessages(msgs []string, max int, label string) {
	if len(msgs) == 0 {
		return
	}
	counts := map[string]int{}
	for _, m := range msgs {
		counts[m]++
	}
	uniq := make([]string, 0, len(counts))
	for m := range counts {
		uniq = append(uniq, m)
	}
	sort.Slice(uniq, func(i, j int) bool {
		if counts[uniq[i]] != counts[uniq[j]] {
			return counts[uniq[i]] > counts[uniq[j]]
		}
		return uniq[i] < uniq[j]
	})
	limit := len(uniq)
	if max > 0 && limit > max {
		limit = max
	}
	for i := 0; i < limit; i++ {
		fmt.Printf("  [%s x%d] %s\n", label, counts[uniq[i]], uniq[i])
	}
	if limit < len(uniq) {
		fmt.Printf("  ... (%d %s(s) único(s) a mais; use -max-errors 0)\n", len(uniq)-limit, label)
	}
}
