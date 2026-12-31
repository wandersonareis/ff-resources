// Command textimport chama o PROBE/SCAN do import de texto apontado SEM
// aplicar/gravar nada. Serve de diagnóstico quando o appmenu não abre (o
// appmenu é Wails puro e não funciona no `run:server`).
//
// Uso:
//
//	go run ./scripts/textimport -app ff13 -binary "C:\...\txtres_us.ztr"
//	go run ./scripts/textimport -app ff13 -binary "C:\...\txtres_us.ztr" -text "C:\...\texto.json"
//	go run ./scripts/textimport -app ff13 -folder apps/ff13/bin/data/mods
//	go run ./scripts/textimport -app ff13 -folder apps/ff13/bin/data/mods \
//	  -text-folder apps/ff13/bin/data/mods/translated/text
//	go run ./scripts/textimport -app ffx -folder apps/ffx/bin/data/mods/steam
//
// `-json` imprime o DTO cru (mesmo contrato da tela /w/#text-import).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"ffresources/internal/families/ffx/appcore"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/white/service/pointedtext"
	"ffresources/internal/shared/dto"
)

func main() {
	app := flag.String("app", "ff13", "app: ff13 ou ffx")
	binary := flag.String("binary", "", "binário apontado (aba Arquivo)")
	text := flag.String("text", "", "texto apontado (opcional; vazio tenta o lado do binário)")
	folder := flag.String("folder", "", "pasta dos binários (aba Pasta)")
	textFolder := flag.String("text-folder", "", "pasta dos textos (fallback da aba Pasta)")
	jsonOnly := flag.Bool("json", false, "imprime só o JSON do DTO")
	maxList := flag.Int("max-list", 12, "máximo de itens de lista impressos (0 = todos)")
	flag.Parse()

	if strings.TrimSpace(*binary) == "" && strings.TrimSpace(*folder) == "" {
		fatalf("informe -binary (aba Arquivo) ou -folder (aba Pasta)")
	}
	if strings.TrimSpace(*binary) != "" && strings.TrimSpace(*folder) != "" {
		fatalf("use -binary ou -folder, não os dois")
	}

	switch strings.ToLower(strings.TrimSpace(*app)) {
	case "ff13", "white", "pulse":
		runFF13(*binary, *text, *folder, *textFolder, *jsonOnly, *maxList)
	case "ffx", "spira":
		runFFX(*binary, *text, *folder, *textFolder, *jsonOnly, *maxList)
	default:
		fatalf("app desconhecido: %q (use ff13 ou ffx)", *app)
	}
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "textimport: "+format+"\n", args...)
	os.Exit(1)
}

func runFF13(binary, text, folder, textFolder string, jsonOnly bool, maxList int) {
	if strings.TrimSpace(binary) != "" {
		probe, err := pointedtext.Probe(dto.PointedTextImportProbeRequest{Binary: binary, Text: text})
		if jsonOnly {
			printJSON(probe)
		} else {
			printProbe(probe)
		}
		if err != nil {
			os.Exit(1)
		}
		return
	}
	scan, err := pointedtext.ScanFolder(folder, textFolder)
	if jsonOnly {
		printJSON(scan)
	} else {
		printScan(scan, maxList)
	}
	if err != nil {
		os.Exit(1)
	}
}

func runFFX(binary, text, folder, textFolder string, jsonOnly bool, maxList int) {
	env := common.NewEnv(common.EnvConfig{
		Platform: common.PlatformSteam,
		Version:  common.GameVersionFFX,
	})
	if strings.TrimSpace(binary) != "" {
		probe, err := appcore.ProbePointedText(env, dto.PointedTextImportProbeRequest{Binary: binary, Text: text})
		if jsonOnly {
			printJSON(probe)
		} else {
			printProbe(probe)
		}
		if err != nil {
			os.Exit(1)
		}
		return
	}
	scan, err := appcore.ScanPointedText(env, dto.PointedTextImportScanRequest{Directory: folder, TextDirectory: textFolder})
	if jsonOnly {
		printJSON(scan)
	} else {
		printScan(scan, maxList)
	}
	if err != nil {
		os.Exit(1)
	}
}

func printJSON(v any) {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fatalf("json: %v", err)
	}
	fmt.Println(string(raw))
}

func printProbe(p dto.PointedTextImportProbe) {
	fmt.Printf("binário: %s (%s)\n", p.Binary.Path, validity(p.Binary.Valid))
	if p.Binary.Format != "" {
		fmt.Printf("  formato=%s plataforma=%s versão=%s part=%s variante=%s idioma=%s\n",
			p.Binary.Format, p.Binary.Platform, p.Binary.Version, p.Binary.Part, p.Binary.Variant, p.Binary.Locale)
	}
	if p.Binary.Error != "" {
		fmt.Printf("  erro: %s\n", p.Binary.Error)
	}
	if p.AutoText != "" {
		fmt.Printf("texto ao lado: %s\n", p.AutoText)
	}
	if p.NeedsText {
		fmt.Println("texto necessário: true (nenhum texto compatível ao lado)")
	}
	if p.Text != nil {
		fmt.Printf("texto: %s (%s, %s)\n", p.Text.Path, p.Text.Format, compatible(p.Text.Compatible))
		if p.Text.Error != "" {
			fmt.Printf("  erro: %s\n", p.Text.Error)
		}
		if p.Text.Reason != "" {
			fmt.Printf("  motivo: %s\n", p.Text.Reason)
		}
		if p.Text.MatchedRows > 0 {
			fmt.Printf("  linhas casadas: %d\n", p.Text.MatchedRows)
		}
	}
	if p.Pair != nil {
		fmt.Println("pareado: 1:1 (Importar disponível)")
	}
	printGTK(p.Gtk, "")
	printIssues(p.Warnings, p.Errors)
}

func printScan(s dto.PointedTextImportScan, maxList int) {
	fmt.Printf("pasta de binários: %s\n", s.Directory)
	if s.TextDirectory != "" {
		fmt.Printf("pasta de textos:   %s\n", s.TextDirectory)
	}
	equal := s.CompatibleBinaries > 0 && s.CompatibleBinaries == s.CompatibleTexts
	fmt.Printf("binários compatíveis: %d\n", s.CompatibleBinaries)
	fmt.Printf("textos compatíveis:   %d (pares casados: %d)\n", s.CompatibleTexts, s.PairedBinaries)
	if equal {
		fmt.Println("igualdade: verde (1:1)")
	} else {
		missing := s.CompatibleBinaries - s.PairedBinaries
		extra := s.CompatibleTexts - s.PairedBinaries
		fmt.Printf("igualdade: diferente (faltam %d binário(s) sem texto; sobram %d texto(s) extra(s))\n", max0(missing), max0(extra))
	}
	if s.NeedsTextFolder {
		fmt.Println("pasta de textos necessária: true")
	}
	if s.TextFoundLocally {
		fmt.Println("texto ao lado dos binários: sim")
		if s.TextDirectory == "" {
			fmt.Println("textos compatíveis encontrados localmente")
		}
	}
	if len(s.Versions) > 0 {
		fmt.Printf("versões (info):     %s\n", strings.Join(s.Versions, ", "))
	}
	if len(s.Platforms) > 0 {
		fmt.Printf("plataformas (info): %s\n", strings.Join(s.Platforms, ", "))
	}
	printGTK(s.Gtk, "")
	printIssues(s.Warnings, s.Errors)

	if len(s.Texts) > 0 {
		fmt.Printf("textos (%d):\n", len(s.Texts))
		for i, t := range s.Texts {
			if maxList > 0 && i >= maxList {
				fmt.Printf("  ... (+%d)\n", len(s.Texts)-maxList)
				break
			}
			state := "sem par"
			if t.Compatible {
				state = fmt.Sprintf("compatível (%d unidade(s), %d binário(s))", t.MatchedUnits, t.MatchedBinaries)
			} else if t.Error != "" {
				state = "inválido: " + t.Error
			} else if t.Reason != "" {
				state = t.Reason
			}
			fmt.Printf("  - %s [%s, %s] — %s\n", t.Name, t.Format, versionLabel(t.FormatVersion), state)
		}
	}
	if len(s.Binaries) > 0 {
		fmt.Printf("binários (%d%s):\n", s.CompatibleBinaries, truncated(s.BinariesTruncated))
		for i, b := range s.Binaries {
			if maxList > 0 && i >= maxList {
				fmt.Printf("  ... (+%d)\n", len(s.Binaries)-maxList)
				break
			}
			pair := "sem texto"
			if b.TextName != "" {
				pair = "texto: " + b.TextName
			}
			fmt.Printf("  - %s [%s / %s] — %s\n", b.Name, b.Platform, b.Version, pair)
		}
	}
}

func printGTK(gtk []dto.PointedTextGtkInfo, indent string) {
	if len(gtk) == 0 {
		return
	}
	fmt.Printf("%sGTK casada (%d):\n", indent, len(gtk))
	for _, g := range gtk {
		fmt.Printf("%s  - %s\n", indent, g.Label)
	}
}

func printIssues(warnings, errors []string) {
	if len(errors) > 0 {
		fmt.Printf("erros (%d):\n", len(errors))
		for _, e := range errors {
			fmt.Printf("  - %s\n", e)
		}
	}
	if len(warnings) > 0 {
		fmt.Printf("avisos (%d):\n", len(warnings))
		for _, w := range warnings {
			fmt.Printf("  - %s\n", w)
		}
	}
}

func validity(ok bool) string {
	if ok {
		return "válido"
	}
	return "inválido"
}

func compatible(ok bool) string {
	if ok {
		return "compatível"
	}
	return "incompatível"
}

func versionLabel(v int) string {
	if v <= 0 {
		return "versão desconhecida"
	}
	if v < 4 {
		return fmt.Sprintf("v%d legado", v)
	}
	return fmt.Sprintf("v%d", v)
}

func max0(v int) int {
	if v < 0 {
		return 0
	}
	return v
}

func truncated(t bool) string {
	if t {
		return ", lista parcial"
	}
	return ""
}
