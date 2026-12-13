// populate-list gera a lista congelada de uma plataforma
// (internal/families/ffx/populate/lists/<plataforma>.bin.gz).
//
// A lista nasce dos CAMINHOS da árvore data/steam de referência (a pristine
// da tradução em andamento, hoje em disco) procurados nos containers DA
// PLATAFORMA informada: o que entra é o caminho NATIVO resolvido (twin de
// imagem da plataforma, caixa real do solto do PS3, sem prefixo
// common_data/ do NSW) com size+xxh64 dos bytes pristine DAQUELA plataforma.
//
// Só entram FORMATOS COMPATÍVEIS COM O APP (service.IsServableRel — o mesmo
// matcher dos readers): texto servível e imagens .dds.phyre. Arquivos
// internos do runtime do jogo (texlist.txt, cache .ftc, áudio, vídeo) ficam
// fora mesmo existindo na referência e no container.
//
// EXCEÇÃO — pasta flash/*.swf: os .swf de gamedata/ps3data/flash/ (menu
// especial adicionado ao remaster) guardam as fontes de letras desse menu e
// são editáveis com o JPEXS Decompiler
// (https://github.com/jindrapetrik/jpexs-decompiler) para o trabalho de
// tradução dessas fontes; por isso entram na lista mesmo sem reader no app.
// Limite do formato: a fonte embutida só admite substituição/redesenho de
// glifos já existentes — não permite criar glifo novo nem adicionar
// caractere inexistente (texto do menu só com caracteres já presentes na
// fonte daquele .swf).
//
// Os idiomas da lista são os que o dump realmente tem: dumps de console
// ocidentais (ex.: PS3/PS4 NTSC) não trazem os idiomas CJK (ch/cn/jp/kr em
// graus variados) — o relatório missing por idioma mostra isso, e trocar a
// região do dump fonte muda a lista (regenere e commite o novo .bin).
//
// A lista é regenerável SOB DEMANDA com uma fonte de dados nova (outro dump
// = outra região/revisão): rode o script, confira o relatório e commite o
// .bin novo. Nenhum build do app roda esta geração — o .bin versionado é o
// artefato embarcado (go:embed em populate/list.go).
//
// Rode contra o dump ORIGINAL (pristine): PSARC recriado com tradução ou
// .vbf appendado por ferramenta externa congelariam hash de arquivo já
// traduzido. O relatório (found/missing por idioma, divergências steam)
// é a conferência antes de commitar o .bin.
//
// Uso (da raiz do repo):
//
//	go run ./scripts/populate-list -platform steam -root <pasta data do jogo steam>
//	go run ./scripts/populate-list -platform nsw   -root <romfs>
//	go run ./scripts/populate-list -platform ps4   -root <dump ps4>
//	go run ./scripts/populate-list -platform ps3   -root <PS3_GAME ou USRDIR>
package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/families/ffx/populate"
	"ffresources/internal/families/ffx/profile/common"
	ffxservice "ffresources/internal/families/ffx/service"

	xxhash "github.com/bouine-cache/xxhash/v3"
)

func main() {
	platformStr := flag.String("platform", "", "steam|ps3|ps4|nsw")
	steamData := flag.String("steam-data", "", "árvore de referência (default: apps/ffx/bin/data/steam)")
	root := flag.String("root", "", "raiz dos containers da plataforma (dump/romfs/usrdir)")
	out := flag.String("out", "", "saída (default: lists/<plataforma>.bin.gz no pacote populate)")
	flag.Parse()

	if *steamData == "" {
		*steamData = filepath.Join("apps", "ffx", "bin", "data", "steam")
	}
	if *out == "" {
		*out = filepath.Join("internal", "families", "ffx", "populate", "lists", *platformStr+".bin.gz")
	}
	platform := common.ParsePlatform(*platformStr)
	if *platformStr == "" || *root == "" {
		fmt.Fprintln(os.Stderr, "uso: -platform steam|ps3|ps4|nsw -root <dump> [-steam-data <dir>] [-out <arq>]")
		os.Exit(2)
	}
	// ParsePlatform é tolerante demais (desconhecido→steam); exige o literal.
	switch strings.ToLower(strings.TrimSpace(*platformStr)) {
	case "steam", "ps3", "ps4", "nsw":
	default:
		fmt.Fprintf(os.Stderr, "plataforma desconhecida: %q\n", *platformStr)
		os.Exit(2)
	}

	if err := run(platform, *steamData, *root, *out); err != nil {
		fmt.Fprintln(os.Stderr, "populate-list:", err)
		os.Exit(1)
	}
}

func run(platform common.Platform, steamData, root, out string) error {
	refs, err := steamPaths(steamData)
	if err != nil {
		return err
	}
	// Só formatos compatíveis com o app (o predicado dos readers): o resto da
	// referência (texlist.txt, .ftc, artefatos de extração) nunca vai para
	// data/ pelo populate. Exceção: flash/*.swf (fontes do menu especial do
	// remaster, editáveis no JPEXS) entra mesmo sem reader no app.
	servable := refs[:0]
	skipped := 0
	for _, rel := range refs {
		if ffxservice.IsServableRel(rel) || isFlashSwf(rel) {
			servable = append(servable, rel)
		} else {
			skipped++
		}
	}
	fmt.Printf("referência steam: %d caminhos em %s (%d compatíveis c/ o app, %d fora da lista)\n",
		len(refs), steamData, len(servable), skipped)
	refs = servable

	looseRoots := []string(nil)
	containerRoot := root
	if platform == common.PlatformPS3 {
		containerRoot = common.EffectiveRoot(root, platform)
		looseRoots = []string{containerRoot}
	}
	ix, err := populate.BuildIndex(platform, []string{containerRoot}, looseRoots)
	if err != nil {
		return fmt.Errorf("indexando %s: %w", root, err)
	}
	defer ix.Close()
	fmt.Printf("índice %s: %d arquivos em containers/soltos de %s\n", platform, ix.Len(), containerRoot)
	if platform == common.PlatformPS3 {
		fmt.Printf("  (soltos varridos em %s: FFX_Data/FFX-2_Data)\n", containerRoot)
	}

	entries := make([]populate.ListEntry, 0, len(refs))
	seenNative := map[string]bool{}
	missingByLang := map[string]int{}
	var missingSample []string
	readErrors := 0
	var readErrorSample []string
	crossMismatch := 0
	var crossSample []string

	for _, rel := range refs {
		var ref *populate.Ref
		var ok bool
		for _, cand := range populate.SteamCandidates(platform, rel) {
			if ref, ok = ix.Lookup(cand); ok {
				break
			}
		}
		if !ok {
			missingByLang[langOf(rel)]++
			if len(missingSample) < 10 {
				missingSample = append(missingSample, rel)
			}
			continue
		}
		data, rerr := ref.Read()
		if rerr != nil {
			// Entrada ilegível no container (índice aponta fora do arquivo
			// etc.): fica fora da lista e é reportada — nunca aborta a geração.
			readErrors++
			missingByLang[langOf(rel)]++
			if len(readErrorSample) < 10 {
				readErrorSample = append(readErrorSample, fmt.Sprintf("%s (%s): %v", rel, ref.NativeRel(), rerr))
			}
			continue
		}
		hash := xxhash.Sum64(data)
		if seenNative[ref.NativeRel()] {
			continue
		}
		seenNative[ref.NativeRel()] = true
		entries = append(entries, populate.ListEntry{Rel: ref.NativeRel(), Size: uint64(len(data)), Hash: hash})

		// Auditoria steam: a árvore de referência em disco tem que bater com
		// o container; divergência é reportada (a lista usa o container).
		if platform == common.PlatformSteam {
			if diskData, derr := os.ReadFile(filepath.Join(steamData, filepath.FromSlash(rel))); derr == nil {
				if xxhash.Sum64(diskData) != hash {
					crossMismatch++
					if len(crossSample) < 10 {
						crossSample = append(crossSample, rel)
					}
				}
			}
		}
	}

	blob, err := populate.EncodeList(entries)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(out, blob, 0o644); err != nil {
		return err
	}

	missingTotal := 0
	for _, n := range missingByLang {
		missingTotal += n
	}
	fmt.Printf("lista %s: %d entradas -> %s (%d bytes)\n", platform, len(entries), out, len(blob))
	fmt.Printf("found=%d missing=%d\n", len(entries), missingTotal)
	if len(missingByLang) > 0 {
		langs := make([]string, 0, len(missingByLang))
		for l := range missingByLang {
			langs = append(langs, l)
		}
		sort.Strings(langs)
		for _, l := range langs {
			fmt.Printf("  missing[%s]=%d\n", l, missingByLang[l])
		}
		for _, s := range missingSample {
			fmt.Printf("  missing ex.: %s\n", s)
		}
	}
	if platform == common.PlatformSteam {
		fmt.Printf("cross-check data/steam × .vbf: divergentes=%d\n", crossMismatch)
		for _, s := range crossSample {
			fmt.Printf("  divergente ex.: %s\n", s)
		}
	}
	if readErrors > 0 {
		fmt.Printf("erros de leitura no container: %d\n", readErrors)
		for _, s := range readErrorSample {
			fmt.Printf("  erro ex.: %s\n", s)
		}
	}
	return nil
}

// isFlashSwf reconhece os .swf da pasta flash/ do jogo (fontes do menu
// especial do remaster): exceção documentada à regra de servibilidade —
// editáveis externamente com o JPEXS Decompiler
// (https://github.com/jindrapetrik/jpexs-decompiler).
func isFlashSwf(rel string) bool {
	lower := strings.ToLower(strings.ReplaceAll(rel, "\\", "/"))
	return strings.HasSuffix(lower, ".swf") && strings.Contains(lower, "/flash/")
}

// steamPaths enumera os arquivos da árvore de referência (só as raízes do
// jogo), como paths relativos com "/".
func steamPaths(root string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d == nil || d.IsDir() {
			return nil
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			return rerr
		}
		relSlash := filepath.ToSlash(rel)
		switch strings.Split(relSlash, "/")[0] {
		case "ffx_ps2", "ffx_data", "ffx-2_data":
			out = append(out, relSlash)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("varrendo %s: %w", root, err)
	}
	sort.Strings(out)
	return out, nil
}

// langOf extrai o idioma de um path da referência para o relatório
// (new_<lang>pc ou sufixo _<lang>.bin do lockit; "outro" no resto).
func langOf(rel string) string {
	for _, seg := range strings.Split(rel, "/") {
		lower := strings.ToLower(seg)
		if strings.HasPrefix(lower, "new_") && strings.HasSuffix(lower, "pc") {
			return strings.TrimSuffix(strings.TrimPrefix(lower, "new_"), "pc")
		}
	}
	lower := strings.ToLower(rel)
	if strings.Contains(lower, "loc_kit") {
		if i := strings.LastIndex(lower, "_"); i >= 0 {
			return strings.TrimSuffix(lower[i+1:], ".bin")
		}
	}
	return "outro"
}
