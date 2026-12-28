// Comando one-off: relatório de cobertura de tradução entre duas árvores do
// FFX HD — PC/Steam (data do app) e PS3 (extração do FFX_Data.psarc).
//
// É READ-ONLY: não escreve em nenhuma das árvores, não recompila container,
// não precisa de PSARC nem de GCM no app. Serve para responder "o que está
// traduzido entre as plataformas e o que falta" antes de adaptar.
//
// Texto: compara arquivo a arquivo e, nos que diferem, row a row pelo
// hash/texto-fonte (o mesmo eixo do formato v2). Gera a lista de linhas
// alteradas/novas/removidas para revisão manual e marca quais novas já
// existem em outro lugar da árvore PC (cobertura de TM).
//
// Imagem: casa as texturas pela pasta de plataforma (d3d11 ↔ GCM) e compara
// metadados + payload, desembaralhando Morton quando o GCM é não comprimido.
//
// Uso:
//
//	go run ./scripts/platformcov -pc <raiz PC> -ps3 <raiz PS3> [-out <dir>] [-lang us] [-macrodic <dcp>]
//
// Exemplo:
//
//	go run ./scripts/platformcov ^
//	  -pc "F:\ff-resources\apps\ffx\bin\data\steam" ^
//	  -ps3 "D:\Mestre\Compressed\ExtractedPSARC" ^
//	  -out ".\platformcov-out"
package main

import (
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"ffresources/internal/families/ffx/appcore"
	"ffresources/internal/families/ffx/codecs/ddsphyre"
	"ffresources/internal/families/ffx/codecs/gcm"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/shared/dto"
)

var (
	pcRoot  string
	ps3Root string
	outDir  string
	lang    string
	macrod  string
	env     *common.Env
)

var langs = []string{"uspc", "depc", "frpc", "itpc", "sppc", "jppc", "chpc", "krpc"}

func main() {
	flag.StringVar(&pcRoot, "pc", "", "raiz da árvore PC/Steam (contém ffx_ps2 e ffx_data)")
	flag.StringVar(&ps3Root, "ps3", "", "raiz da árvore PS3 (contém ffx_ps2 e FFX_Data)")
	flag.StringVar(&outDir, "out", "platformcov-out", "diretório de saída do relatório")
	flag.StringVar(&lang, "lang", "us", "idioma da revisão row a row (us, de, fr, it, sp, jp, ch, kr)")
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
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fatalf("%v\n", err)
	}
	env = common.NewEnv(common.EnvConfig{Root: pcRoot, Platform: common.PlatformSteam, Version: common.GameVersionFFX, ModsEnabled: true})

	md := newMarkdown()
	md.h1("Cobertura PC (Steam) x PS3")
	md.p(fmt.Sprintf("PC: `%s`  \nPS3: `%s`", pcRoot, ps3Root))

	textStats := analyzeText(md)
	analyzeTextRows(md)
	analyzeImages(md)

	mdPath := filepath.Join(outDir, "coverage.md")
	if err := md.write(mdPath); err != nil {
		fatalf("%v\n", err)
	}
	fmt.Printf("\nRelatório: %s\n", mdPath)
	_ = textStats
}

// ---------------- texto: arquivo a arquivo ----------------

type fileHash struct {
	size int64
	hash string
}

func analyzeText(md *markdown) map[string]bool {
	md.h2("Texto — arquivos")
	md.p("Comparação byte a byte de `ffx_ps2/ffx/master/new_<lang>/`.")

	type langStat struct{ pc, ps3, both, same, diff, onlyPC, onlyPS3 int }
	stats := map[string]*langStat{}
	var filesCSV [][]string
	filesCSV = append(filesCSV, []string{"lang", "file", "pc_size", "ps3_size", "status"})

	differing := map[string]bool{}
	for _, l := range langs {
		masterPC, okPC := resolveCI(pcRoot, "ffx_ps2", "ffx", "master")
		masterPS3, okPS3 := resolveCI(ps3Root, "ffx_ps2", "ffx", "master")
		if !okPC || !okPS3 {
			continue
		}
		a := walkHashes(filepath.Join(masterPC, "new_"+l))
		b := walkHashes(filepath.Join(masterPS3, "new_"+l))
		st := &langStat{pc: len(a), ps3: len(b)}
		for rel, fa := range a {
			fb, ok := b[rel]
			if !ok {
				st.onlyPC++
				filesCSV = append(filesCSV, []string{l, rel, i64(fa.size), "", "only_pc"})
				continue
			}
			st.both++
			if fa.size == fb.size && fa.hash == fb.hash {
				st.same++
				continue
			}
			st.diff++
			filesCSV = append(filesCSV, []string{l, rel, i64(fa.size), i64(fb.size), "different"})
			if l == "uspc" && lang == "us" {
				differing[rel] = true
			}
		}
		for rel, fb := range b {
			if _, ok := a[rel]; !ok {
				st.onlyPS3++
				filesCSV = append(filesCSV, []string{l, rel, "", i64(fb.size), "only_ps3"})
			}
		}
		stats[l] = st
	}

	md.table(
		[]string{"lang", "PC", "PS3", "comuns", "iguais", "diferem", "só PC", "só PS3"},
		func() [][]string {
			var rows [][]string
			var tot [7]int
			for _, l := range langs {
				st := stats[l]
				if st == nil {
					continue
				}
				rows = append(rows, []string{l, itoa(st.pc), itoa(st.ps3), itoa(st.both), itoa(st.same), itoa(st.diff), itoa(st.onlyPC), itoa(st.onlyPS3)})
				tot[0] += st.pc
				tot[1] += st.ps3
				tot[2] += st.both
				tot[3] += st.same
				tot[4] += st.diff
				tot[5] += st.onlyPC
				tot[6] += st.onlyPS3
			}
			rows = append(rows, []string{"TOTAL", itoa(tot[0]), itoa(tot[1]), itoa(tot[2]), itoa(tot[3]), itoa(tot[4]), itoa(tot[5]), itoa(tot[6])})
			return rows
		}(),
	)
	writeCSV(filepath.Join(outDir, "text-files.csv"), filesCSV)
	globalDiffering = differing
	return differing
}

// ---------------- texto: row a row no idioma de revisão ----------------

var globalDiffering map[string]bool

func analyzeTextRows(md *markdown) {
	langDir := "new_" + lang + "pc"
	md.h2(fmt.Sprintf("Texto — revisão row a row (%s)", langDir))

	masterPC, okPC := resolveCI(pcRoot, "ffx_ps2", "ffx", "master")
	masterPS3, okPS3 := resolveCI(ps3Root, "ffx_ps2", "ffx", "master")
	if !okPC || !okPS3 {
		md.p("Árvore ffx_ps2 ausente em uma das raízes; revisão row a row ignorada.")
		return
	}
	pcDir := filepath.Join(masterPC, langDir)
	ps3Dir := filepath.Join(masterPS3, langDir)

	// base de TM: todos os textos do PC no idioma (multiset normalizado) e
	// as traduções já feitas em mods/ (source hash → target). O JSON é o
	// artefato multilíngue: a tradução vem em Text[target] ("br"), e não no
	// campo Target (que só existe na projeção strings/PO).
	targetLang := common.DefaultTargetLocalization
	pcStrings := map[string]int{}
	tm := map[string]string{}
	tmByText := map[string]string{}
	tmConflicts := 0
	var conflictCSV [][]string
	conflictCSV = append(conflictCSV, []string{"file", "source", "target_1", "target_2"})
	pcFiles := walkHashes(pcDir)
	for rel := range pcFiles {
		for _, r := range textsRows(filepath.Join(pcDir, rel)) {
			s := r.Text[common.DefaultLocalization]
			if strings.TrimSpace(s) == "" {
				continue
			}
			pcStrings[norm(s)]++
			target := r.Text[targetLang]
			if strings.TrimSpace(target) == "" {
				continue
			}
			key := r.Hash[common.DefaultLocalization]
			if key == "" {
				key = "t:" + norm(s)
			}
			if old, ok := tm[key]; ok {
				if old != target {
					tmConflicts++
					conflictCSV = append(conflictCSV, []string{rel, s, old, target})
				}
				continue
			}
			tm[key] = target
			tmByText[norm(s)] = target
		}
	}
	writeCSV(filepath.Join(outDir, "translation-conflicts.csv"), conflictCSV)
	md.p(fmt.Sprintf("Strings distintas na árvore PC (%s): **%d**. Traduções em `mods/`: **%d** (conflitos de hash: %d — ver `translation-conflicts.csv`).",
		langDir, len(pcStrings), len(tm), tmConflicts))

	var reviewCSV [][]string
	reviewCSV = append(reviewCSV, []string{"file", "index", "name", "status", "tm", "text"})
	var shiftsCSV [][]string
	shiftsCSV = append(shiftsCSV, []string{"file", "index", "name", "pc_text", "ps3_text"})

	var totalSame, totalPs3Only, tmCovered, needsReview, totalPcOnly, positionalChanged, decodeErrors int
	var samples []string
	for rel := range globalDiffering {
		a := textsRows(filepath.Join(pcDir, rel))
		b := textsRows(filepath.Join(ps3Dir, rel))
		if a == nil || b == nil {
			decodeErrors++
			reviewCSV = append(reviewCSV, []string{rel, "", "", "decode_error", "", ""})
			continue
		}

		// Multiset (conteúdo): mede o retrabalho real de tradução,
		// independente de a linha ter mudado de posição.
		left := map[string]int{}
		for _, r := range a {
			if s := r.Text[common.DefaultLocalization]; strings.TrimSpace(s) != "" {
				left[norm(s)]++
			}
		}
		for _, r := range b {
			s := r.Text[common.DefaultLocalization]
			if strings.TrimSpace(s) == "" {
				continue
			}
			n := norm(s)
			if left[n] > 0 {
				left[n]--
				totalSame++
				continue
			}
			totalPs3Only++
			status, note := "new", ""
			if pcStrings[n] > 0 {
				status, note = "new_tm", "tm_elsewhere"
				tmCovered++
			} else {
				needsReview++
				if len(samples) < 25 {
					samples = append(samples, rel+" | "+trim(s))
				}
			}
			reviewCSV = append(reviewCSV, []string{rel, itoa(r.Index), r.Name, status, note, s})
		}
		for _, n := range left {
			totalPcOnly += n
		}
		// Cada texto do PC que sobrou no multiset não existe em nenhuma
		// posição do PS3 (removido ou reescrito).
		rem := make(map[string]int, len(left))
		maps.Copy(rem, left)
		for _, r := range a {
			s := r.Text[common.DefaultLocalization]
			if strings.TrimSpace(s) == "" {
				continue
			}
			n := norm(s)
			if rem[n] > 0 {
				rem[n]--
				reviewCSV = append(reviewCSV, []string{rel, itoa(r.Index), r.Name, "removed", "", s})
			}
		}

		// Estrutural (mesma posição): sinaliza reordenação/inserção, que
		// quebra o import posicional (Index+Name) entre plataformas.
		byKeyA := map[string]dto.TextRow{}
		byKeyB := map[string]dto.TextRow{}
		for _, r := range a {
			byKeyA[rowKey(r)] = r
		}
		for _, r := range b {
			byKeyB[rowKey(r)] = r
		}
		keys := map[string]bool{}
		for k := range byKeyA {
			keys[k] = true
		}
		for k := range byKeyB {
			keys[k] = true
		}
		var sortedKeys []string
		for k := range keys {
			sortedKeys = append(sortedKeys, k)
		}
		sort.Strings(sortedKeys)
		for _, k := range sortedKeys {
			ra, inA := byKeyA[k]
			rb, inB := byKeyB[k]
			if !inA || !inB {
				continue
			}
			ta := ra.Text[common.DefaultLocalization]
			tb := rb.Text[common.DefaultLocalization]
			if ta != tb {
				positionalChanged++
				shiftsCSV = append(shiftsCSV, []string{rel, itoa(rb.Index), rb.Name, ta, tb})
			}
		}
	}

	md.p(fmt.Sprintf(
		"Conteúdo (multiset): **%d** iguais, **%d** só no PS3, **%d** só no PC (removidas).",
		totalSame, totalPs3Only, totalPcOnly))
	md.p(fmt.Sprintf(
		"Das %d do PS3: **%d** já existem em outro lugar do PC (TM) e **%d** não têm correspondência — retrabalho real para revisão manual.",
		totalPs3Only, tmCovered, needsReview))
	md.p(fmt.Sprintf(
		"Estrutural (mesma posição): **%d** linhas com texto diferente; %d arquivo(s) não decodificaram. É o sinal do risco do import posicional entre plataformas.",
		positionalChanged, decodeErrors))
	if len(samples) > 0 {
		md.h3("Amostra das linhas sem correspondência")
		for _, s := range samples {
			md.li("`" + trim(s) + "`")
		}
	}
	writeCSV(filepath.Join(outDir, "text-review.csv"), reviewCSV)
	writeCSV(filepath.Join(outDir, "text-shifts.csv"), shiftsCSV)
	md.p(fmt.Sprintf("Lista de revisão: `%s`. Deslocamentos estruturais: `%s`.",
		filepath.Join(outDir, "text-review.csv"), filepath.Join(outDir, "text-shifts.csv")))

	analyzeTranslation(md, ps3Dir, pcStrings, tm, tmByText)
}

// analyzeTranslation mede a cobertura da TRADUÇÃO sobre o pristine do PS3:
// para cada linha do PS3, procura a tradução já feita no mods/ do PC pelo
// hash do texto-fonte (a mesma chave do import v2). É a lista do "o que está
// traduzido e o que eu preciso" na plataforma de destino.
//
// Ficam fora: event/obj_psv (variante Vita, não usada pelo PS3), páginas de
// help GXM (Vita) e o que não decodifica (skip list/nome fora do padrão).
func analyzeTranslation(md *markdown, ps3Dir string, pcSources map[string]int, tm, tmByText map[string]string) {
	md.h2("Tradução — cobertura sobre o pristine PS3")
	files := walkHashes(ps3Dir)

	var csvRows [][]string
	csvRows = append(csvRows, []string{"file", "index", "name", "status", "source"})
	var previewCSV [][]string
	previewCSV = append(previewCSV, []string{"file", "index", "name", "status", "source_ps3", "translation"})

	type cov struct{ total, translated int }
	byDir := map[string]*cov{}
	var total, translated, missing, missingNewSource, missingUntranslated int
	var samples []string
	for rel := range files {
		base := strings.ToLower(filepath.Base(rel))
		if strings.HasPrefix(rel, "event/obj_psv/") || strings.Contains(rel, "/gxm/") || strings.Contains(rel, "/gnm/") ||
			strings.HasSuffix(base, "_page.sps2") {
			// obj_psv/GXM/GNM = variantes Vita/PS4; *_page.sps2 = dados de
			// layout da página de help (imagem), não texto traduzível.
			continue
		}
		rows := textsRows(filepath.Join(ps3Dir, rel))
		if rows == nil {
			continue
		}
		top, _, _ := strings.Cut(rel, "/")
		c := byDir[top]
		if c == nil {
			c = &cov{}
			byDir[top] = c
		}
		for _, r := range rows {
			s := r.Text[common.DefaultLocalization]
			if strings.TrimSpace(s) == "" {
				continue
			}
			total++
			c.total++
			key := r.Hash[common.DefaultLocalization]
			if key == "" {
				key = "t:" + norm(s)
			}
			t, ok := tm[key]
			if !ok {
				t, ok = tmByText[norm(s)]
			}
			if !ok || t == "" {
				missing++
				note := "untranslated"
				if pcSources[norm(s)] == 0 {
					note = "new_source"
					missingNewSource++
				} else {
					missingUntranslated++
				}
				csvRows = append(csvRows, []string{rel, itoa(r.Index), r.Name, note, s})
				previewCSV = append(previewCSV, []string{rel, itoa(r.Index), r.Name, note, s, ""})
				if len(samples) < 20 {
					samples = append(samples, fmt.Sprintf("[%s] %s | %s", note, rel, trim(s)))
				}
				continue
			}
			translated++
			c.translated++
			previewCSV = append(previewCSV, []string{rel, itoa(r.Index), r.Name, "translated", s, t})
		}
	}
	writeCSV(filepath.Join(outDir, "translation-missing.csv"), csvRows)
	writeCSV(filepath.Join(outDir, "translation-preview.csv"), previewCSV)

	md.p(fmt.Sprintf("Linhas do PS3 (sem `obj_psv`/GXM): **%d**. Traduzidas por TM (hash do texto-fonte): **%d** (%.1f%%). Faltando: **%d** (%d `untranslated` + %d `new_source`).",
		total, translated, pct(translated, total), missing, missingUntranslated, missingNewSource))

	var keys []string
	for k := range byDir {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var rows [][]string
	for _, k := range keys {
		c := byDir[k]
		rows = append(rows, []string{k, itoa(c.translated), itoa(c.total), fmt.Sprintf("%.1f%%", pct(c.translated, c.total))})
	}
	md.table([]string{"diretório", "traduzidas", "total", "%"}, rows)
	if len(samples) > 0 {
		md.h3("Amostra do que falta")
		for _, s := range samples {
			md.li("`" + s + "`")
		}
	}
	md.p(fmt.Sprintf("Lista completa: `%s` (`status=untranslated` = texto do PC ainda sem tradução; `new_source` = texto novo do PS3, sem correspondência no PC).",
		filepath.Join(outDir, "translation-missing.csv")))
	md.p(fmt.Sprintf("Preview lado a lado (fonte PS3 + tradução da TM): `%s`.",
		filepath.Join(outDir, "translation-preview.csv")))
}

// ---------------- imagens ----------------

func analyzeImages(md *markdown) {
	md.h2("Imagens — .dds.phyre")
	pcData, okPC := resolveCI(pcRoot, "ffx_data", "gamedata", "ps3data")
	ps3Data, okPS3 := resolveCI(ps3Root, "FFX_Data", "GameData", "PS3Data")
	if !okPC || !okPS3 {
		// a raiz PS3 pode já ser o PS3Data (extração parcial)
		if p, ok := resolveCI(ps3Root, "GameData", "PS3Data"); ok {
			ps3Data, okPS3 = p, true
		}
	}
	if !okPC || !okPS3 {
		md.p("Árvore de texturas ausente em uma das raízes; comparação ignorada.")
		return
	}

	pc := collectImages(pcData, true)
	ps3 := collectImages(ps3Data, false)
	md.p(fmt.Sprintf("PC: **%d** texturas; PS3: **%d** texturas; comuns (por pasta de plataforma): **%d**.",
		len(pc), len(ps3), countCommon(pc, ps3)))

	// Texturas já modificadas em mods/: o data/ do projeto antigo foi
	// sobrescrito em vários casos, então elas NÃO são comparáveis com o
	// pristine do PS3 e ficam fora da conta (o relatório de imagem precisa
	// separar "diferente de verdade" de "já modificado aqui").
	var mods map[string]string
	if modsRoot, ok := resolveCI(pcRoot, "mods"); ok {
		if modsData, ok := resolveCI(modsRoot, "ffx_data", "gamedata", "ps3data"); ok {
			mods = collectImages(modsData, true)
		}
	}

	var ids []string
	for id := range pc {
		if _, ok := ps3[id]; ok {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)

	var csvRows [][]string
	csvRows = append(csvRows, []string{"id", "asset", "status", "pc_format", "pc_size", "pc_mips", "ps3_format", "ps3_size", "ps3_mips", "pc_path", "ps3_path"})

	var identical, morton, different, metaMismatch, parseErr, modified, dataEqMods, modsOverlay int
	var diffs []string
	for _, id := range ids {
		if mods != nil {
			if mp, ok := mods[id]; ok {
				modified++
				if hashFile(pc[id]) == hashFile(mp) {
					dataEqMods++
				} else {
					modsOverlay++
				}
				csvRows = append(csvRows, []string{id, "", "modified_in_mods", "", "", "", "", "", "", pc[id], mp})
				continue
			}
		}
		p, errPC := ddsphyre.ParseFile(pc[id])
		g, errPS3 := gcm.ParseFile(ps3[id])
		if errPC != nil || errPS3 != nil {
			parseErr++
			csvRows = append(csvRows, []string{id, "", "parse_error", "", "", "", "", "", "", pc[id], ps3[id]})
			continue
		}
		pcLevels := int(p.MipmapCount) + 1
		meta := strings.EqualFold(p.Format, g.Format) && p.Width == g.Width && p.Height == g.Height && pcLevels == int(g.MipLevels)
		status := ""
		switch {
		case !meta:
			metaMismatch++
			status = "meta_mismatch"
		case len(p.Payload) == len(g.Payload) && hashBytes(p.Payload) == hashBytes(g.Payload):
			identical++
			status = "identical"
		case !g.Linear && hashBytes(p.Payload) == hashBytes(g.Unswizzled()):
			morton++
			status = "equal_after_morton"
		default:
			different++
			status = "different"
		}
		if status != "identical" && status != "equal_after_morton" {
			if len(diffs) < 25 {
				diffs = append(diffs, fmt.Sprintf("%s — %s (PC %s %dx%d m%d | PS3 %s %dx%d m%d)",
					id, status, p.Format, p.Width, p.Height, pcLevels, g.Format, g.Width, g.Height, g.MipLevels))
			}
		}
		asset := g.AssetPath
		if asset == "" {
			asset = p.AssetPath
		}
		csvRows = append(csvRows, []string{
			id, asset, status,
			p.Format, itoa(int(p.Width)) + "x" + itoa(int(p.Height)), itoa(pcLevels),
			g.Format, itoa(int(g.Width)) + "x" + itoa(int(g.Height)), itoa(int(g.MipLevels)),
			pc[id], ps3[id],
		})
	}
	writeCSV(filepath.Join(outDir, "image-review.csv"), csvRows)

	analysed := len(ids) - modified
	md.table([]string{"resultado", "qtd"}, [][]string{
		{"comuns (por pasta de plataforma)", itoa(len(ids))},
		{"modificadas em mods/ (fora da comparação)", itoa(modified)},
		{"  das quais data/ já sobrescrito com mods/", itoa(dataEqMods)},
		{"  das quais só overlay em mods/", itoa(modsOverlay)},
		{"analisadas (pristine PC)", itoa(analysed)},
		{"idênticas (byte a byte)", itoa(identical)},
		{"iguais após desembaralhar Morton", itoa(morton)},
		{"diferentes (payload)", itoa(different)},
		{"metadados divergentes", itoa(metaMismatch)},
		{"erro de parse", itoa(parseErr)},
		{"só no PC", itoa(len(pc) - countCommon(pc, ps3))},
		{"só no PS3", itoa(len(ps3) - countCommon(pc, ps3))},
	})
	if modified > 0 {
		md.p(fmt.Sprintf("**%d** texturas comuns têm par em `mods/` (em %d o `data/` desta árvore já está sobrescrito). Elas não entram na comparação pristine e estão marcadas como `modified_in_mods` no CSV.",
			modified, dataEqMods))
	}
	if len(diffs) > 0 {
		md.h3("Amostra das diferenças")
		for _, d := range diffs {
			md.li("`" + d + "`")
		}
	}
	md.p(fmt.Sprintf("Lista completa: `%s`.", filepath.Join(outDir, "image-review.csv")))
}

// ---------------- decode de texto ----------------

func textsRows(path string) []dto.TextRow {
	d, err := appcore.DetectFile(path)
	if err != nil {
		return nil
	}
	dir, err := os.MkdirTemp("", "platformcov-")
	if err != nil {
		return nil
	}
	defer os.RemoveAll(dir)
	exp, err := appcore.ExportText(context.Background(), env, appcore.ExportRequest{
		Inputs: []string{path}, Kind: d.Kind, Format: appcore.FormatJSON,
		Version: appcore.AutoVersion, OutDir: dir,
		Collision: appcore.CollisionOverwrite, MacrodicPath: macrod,
	})
	if err != nil || len(exp.Outcomes) == 0 || exp.Outcomes[0].Status != appcore.StatusWritten {
		return nil
	}
	raw, err := os.ReadFile(exp.Outcomes[0].Output)
	if err != nil {
		return nil
	}
	var col map[string]dto.FileEntry
	if err := json.Unmarshal(raw, &col); err != nil {
		return nil
	}
	var rows []dto.TextRow
	for _, e := range col {
		rows = append(rows, e.Rows...)
	}
	return rows
}

func rowKey(r dto.TextRow) string {
	return strconv.Itoa(r.Index) + "\x00" + r.Name
}

// ---------------- helpers ----------------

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

func walkHashes(root string) map[string]fileHash {
	out := map[string]fileHash{}
	filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		out[strings.ToLower(filepath.ToSlash(rel))] = fileHash{size: info.Size(), hash: hashFile(p)}
		return nil
	})
	return out
}

func collectImages(root string, pc bool) map[string]string {
	out := map[string]string{}
	filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() || !strings.HasSuffix(strings.ToLower(p), ".dds.phyre") {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		id := strings.ToLower(filepath.ToSlash(rel))
		if pc {
			id = strings.ReplaceAll(id, "/d3d11/", "/gcm/")
		}
		out[id] = p
		return nil
	})
	return out
}

func countCommon(a, b map[string]string) int {
	n := 0
	for k := range a {
		if _, ok := b[k]; ok {
			n++
		}
	}
	return n
}

func hashFile(p string) string {
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func hashBytes(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func norm(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), " ")
}

func writeCSV(path string, rows [][]string) {
	f, err := os.Create(path)
	if err != nil {
		fatalf("%v\n", err)
	}
	defer f.Close()
	w := csv.NewWriter(f)
	_ = w.WriteAll(rows)
	w.Flush()
}

func i64(v int64) string { return strconv.FormatInt(v, 10) }
func itoa(v int) string  { return strconv.Itoa(v) }

func pct(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) * 100 / float64(b)
}

func trim(s string) string {
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\n", "\\n")
	if len(s) > 120 {
		s = s[:120] + "..."
	}
	return s
}

func fatalf(f string, a ...any) {
	fmt.Fprintf(os.Stderr, f, a...)
	os.Exit(1)
}

// ---------------- markdown mínimo ----------------

type markdown struct{ b strings.Builder }

func newMarkdown() *markdown { return &markdown{} }

func (m *markdown) h1(s string) { m.b.WriteString("# " + s + "\n\n") }
func (m *markdown) h2(s string) { m.b.WriteString("## " + s + "\n\n") }
func (m *markdown) h3(s string) { m.b.WriteString("### " + s + "\n\n") }
func (m *markdown) p(s string)  { m.b.WriteString(s + "\n\n") }
func (m *markdown) li(s string) { m.b.WriteString("- " + s + "\n") }

func (m *markdown) table(header []string, rows [][]string) {
	m.b.WriteString("| " + strings.Join(header, " | ") + " |\n")
	m.b.WriteString("|" + strings.Repeat("---|", len(header)) + "\n")
	for _, r := range rows {
		m.b.WriteString("| " + strings.Join(r, " | ") + " |\n")
	}
	m.b.WriteString("\n")
}

func (m *markdown) write(path string) error {
	return os.WriteFile(path, []byte(m.b.String()), 0o644)
}
