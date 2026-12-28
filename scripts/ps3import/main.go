// Comando: importa a tradução existente (mods/ do PC) nos binários de texto
// do PS3, gerando uma árvore de saída com os .bin traduzidos.
//
// O casamento é pelo HASH DO TEXTO-FONTE (o mesmo eixo do artefato v2), então
// a tradução é reaproveitada mesmo quando a linha mudou de posição entre as
// revisões/plataformas. É o passo que antecede o repack do FFX_Data.psarc:
// aqui saem os binários; o PSARC é montado depois com pristine + esta árvore.
//
// Uso:
//
//	go run ./scripts/ps3import -pc <raiz PC> -ps3 <raiz PS3> -out <árvore de saída> [-langs us] [-macrodic <dcp>]
//
// Exemplo:
//
//	go run ./scripts/ps3import ^
//	  -pc "<worktree>\apps\ffx\bin\data\steam" ^
//	  -ps3 "D:\Mestre\Compressed\ExtractedPSARC" ^
//	  -out "<worktree>\ps3-traduzido"
package main

import (
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/ffx/appcore"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
)

var (
	pcRoot   string
	ps3Root  string
	outRoot  string
	langsCSV string
	macrod   string
)

// targetLang é o idioma alvo da tradução no modelo do app (v2: linha própria).
const targetLang = "br"

func main() {
	flag.StringVar(&pcRoot, "pc", "", "raiz da árvore PC/Steam (data com ffx_ps2 e mods)")
	flag.StringVar(&ps3Root, "ps3", "", "raiz da árvore PS3 (pristine, contém ffx_ps2)")
	flag.StringVar(&outRoot, "out", "ps3-traduzido", "árvore de saída com os .bin traduzidos")
	flag.StringVar(&langsCSV, "langs", "us", "idiomas a processar (ex.: us,de)")
	flag.StringVar(&macrod, "macrodic", "", "macrodic.dcp (padrão: <pc>/ffx_ps2/ffx/master/new_uspc/menu/macrodic.dcp)")
	flag.Parse()
	if pcRoot == "" || ps3Root == "" {
		flag.Usage()
		os.Exit(2)
	}
	if macrod == "" {
		macrod = filepath.Join(pcRoot, "ffx_ps2", "ffx", "master", "new_uspc", "menu", "macrodic.dcp")
	}
	if _, err := os.Stat(macrod); err != nil {
		fatalf("macrodic não encontrado: %s (use -macrodic)\n", macrod)
	}
	if err := os.MkdirAll(outRoot, 0o755); err != nil {
		fatalf("%v\n", err)
	}
	env := common.NewEnv(common.EnvConfig{Root: pcRoot, Platform: common.PlatformSteam, ModsEnabled: true})

	masterPC, okPC := resolveCI(pcRoot, "ffx_ps2", "ffx", "master")
	masterPS3, okPS3 := resolveCI(ps3Root, "ffx_ps2", "ffx", "master")
	if !okPC || !okPS3 {
		fatalf("árvore ffx_ps2/ffx/master ausente em uma das raízes\n")
	}

	var logRows [][]string
	logRows = append(logRows, []string{"file", "status", "output", "reason"})
	var totalApplied, totalUnchanged, totalIgnored, totalErrors int

	for l := range strings.SplitSeq(langsCSV, ",") {
		l = strings.TrimSpace(strings.ToLower(l))
		if l == "" {
			continue
		}
		pcDir := filepath.Join(masterPC, "new_"+l+"pc")
		ps3Dir := filepath.Join(masterPS3, "new_"+l+"pc")
		if _, err := os.Stat(pcDir); err != nil {
			fmt.Printf("[%s] sem %s no PC; ignorado\n", l, pcDir)
			continue
		}
		if _, err := os.Stat(ps3Dir); err != nil {
			fmt.Printf("[%s] sem %s no PS3; ignorado\n", l, ps3Dir)
			continue
		}

		tm, conflicts := buildTM(env, pcDir)
		fmt.Printf("[%s] TM: %d textos (conflitos de hash: %d)\n", l, len(tm), conflicts)

		var applied, unchanged, ignored, errs int
		for rel := range walkFiles(ps3Dir) {
			base := strings.ToLower(filepath.Base(rel))
			if strings.HasPrefix(rel, "event/obj_psv/") || strings.Contains(rel, "/gxm/") ||
				strings.Contains(rel, "/gnm/") || strings.HasSuffix(base, "_page.sps2") {
				continue
			}
			src := filepath.Join(ps3Dir, rel)
			outDir := filepath.Join(outRoot, "ffx_ps2", "ffx", "master", "new_"+l+"pc", filepath.Dir(rel))
			if err := os.MkdirAll(outDir, 0o755); err != nil {
				fatalf("%v\n", err)
			}
			res, err := appcore.ImportTargetsFromTM(context.Background(), env, appcore.TMImportRequest{
				Binaries: []string{src}, Targets: tm, Version: appcore.AutoVersion,
				OutDir: outDir, Collision: appcore.CollisionOverwrite, MacrodicPath: macrod,
			})
			if err != nil {
				errs++
				logRows = append(logRows, []string{rel, "request_error", "", err.Error()})
				fmt.Printf("  [erro] %s: %v\n", rel, err)
				continue
			}
			o := res.Outcomes[0]
			switch o.Status {
			case appcore.StatusWritten, appcore.StatusOverwritten:
				if sameFile(src, o.Output) {
					os.Remove(o.Output)
					unchanged++
					logRows = append(logRows, []string{rel, "unchanged", "", ""})
					continue
				}
				applied++
				logRows = append(logRows, []string{rel, "applied", o.Output, ""})
			case appcore.StatusIgnored:
				ignored++
				logRows = append(logRows, []string{rel, "ignored", "", o.Reason})
			default:
				errs++
				logRows = append(logRows, []string{rel, "error", "", o.Reason})
				fmt.Printf("  [erro] %s: %s\n", rel, o.Reason)
			}
		}
		fmt.Printf("[%s] aplicados=%d inalterados=%d ignorados=%d erros=%d\n", l, applied, unchanged, ignored, errs)
		totalApplied += applied
		totalUnchanged += unchanged
		totalIgnored += ignored
		totalErrors += errs
	}

	logPath := filepath.Join(outRoot, "ps3import-log.csv")
	if err := writeCSV(logPath, logRows); err != nil {
		fatalf("%v\n", err)
	}
	fmt.Printf("\nTotal: aplicados=%d inalterados=%d ignorados=%d erros=%d\n", totalApplied, totalUnchanged, totalIgnored, totalErrors)
	fmt.Printf("Árvore traduzida: %s\nLog: %s\n", outRoot, logPath)
	if totalApplied == 0 {
		fmt.Println("Nenhum binário traduzido. Confira -pc/-ps3/mods e o macrodic.")
	}
}

// buildTM decodifica o pristine do PC (com o par de mods/) e monta
// Hash[us] → Text[br]. Usa o export do próprio app (o mesmo que projeta
// source/target), então a TM é exatamente a que o app usaria.
func buildTM(env *common.Env, pcDir string) (map[string]string, int) {
	tm := map[string]string{}
	conflicts := 0
	tmp, err := os.MkdirTemp("", "ps3import-tm-")
	if err != nil {
		fatalf("%v\n", err)
	}
	defer os.RemoveAll(tmp)

	for rel := range walkFiles(pcDir) {
		exp, err := appcore.ExportText(context.Background(), env, appcore.ExportRequest{
			Inputs: []string{filepath.Join(pcDir, rel)}, Kind: "", Format: appcore.FormatJSON,
			Version: appcore.AutoVersion, OutDir: tmp, Collision: appcore.CollisionOverwrite,
			MacrodicPath: macrod,
		})
		if err != nil || len(exp.Outcomes) == 0 || exp.Outcomes[0].Status != appcore.StatusWritten {
			continue
		}
		b, err := os.ReadFile(exp.Outcomes[0].Output)
		os.Remove(exp.Outcomes[0].Output)
		if err != nil {
			continue
		}
		var col map[string]dto.FileEntry
		if err := json.Unmarshal(b, &col); err != nil {
			continue
		}
		for _, entry := range col {
			for _, r := range entry.Rows {
				h := r.Hash[common.DefaultLocalization]
				t := r.Text[targetLang]
				if h == "" || strings.TrimSpace(t) == "" {
					continue
				}
				if old, ok := tm[h]; ok {
					if old != t {
						conflicts++
					}
					continue
				}
				tm[h] = t
			}
		}
	}
	return tm, conflicts
}

func walkFiles(root string) map[string]struct{} {
	out := map[string]struct{}{}
	filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		out[strings.ToLower(filepath.ToSlash(rel))] = struct{}{}
		return nil
	})
	return out
}

func resolveCI(root string, parts ...string) (string, bool) {
	cur := root
	for _, want := range parts {
		entries, err := os.ReadDir(cur)
		if err != nil {
			return "", false
		}
		found := ""
		for _, e := range entries {
			if e.IsDir() && strings.EqualFold(e.Name(), want) {
				found = e.Name()
				break
			}
		}
		if found == "" {
			return "", false
		}
		cur = filepath.Join(cur, found)
	}
	return cur, true
}

func sameFile(a, b string) bool {
	return hashFile(a) != "" && hashFile(a) == hashFile(b)
}

func hashFile(p string) string {
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func writeCSV(path string, rows [][]string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	if err := w.WriteAll(rows); err != nil {
		return err
	}
	w.Flush()
	return w.Error()
}

func fatalf(f string, a ...any) {
	fmt.Fprintf(os.Stderr, f, a...)
	os.Exit(1)
}
