package portability_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"ffresources/internal/shared/textkey"
)

// sourceReport resume uma fonte lida (um arquivo/árvore de plataforma).
type sourceReport struct {
	Game       string   `json:"game"`
	Unit       string   `json:"unit,omitempty"`
	Platform   string   `json:"platform"`
	Label      string   `json:"label,omitempty"`
	Root       string   `json:"root,omitempty"`
	Files      int      `json:"files,omitempty"`
	Lines      int      `json:"lines"`
	Keys       int      `json:"keys,omitempty"`
	Pool       int      `json:"pool,omitempty"`
	Skipped    int      `json:"skippedNoLanguage,omitempty"`
	ReadErr    int      `json:"readErrors,omitempty"`
	ParseErr   int      `json:"parseErrors,omitempty"`
	DecodeBad  int      `json:"decodeFallback,omitempty"`
	BinNonText int      `json:"binNonText,omitempty"`
	NoZTR      int      `json:"noZtr,omitempty"`
	WPDMulti   int      `json:"wpdMulti,omitempty"`
	IDShort    int      `json:"idShort,omitempty"`
	Discs      int      `json:"discs,omitempty"`
	Variants   []string `json:"variants,omitempty"`
	Elapsed    float64  `json:"-"`
	Note       string   `json:"-"`
}

type dictionaryStat struct {
	Keys int `json:"keys"`
	Pool int `json:"pool"`
}

// hashPairReport é o cruzamento no método do levantamento: união de hashes por
// plataforma e interseção global (sem separar locale).
type hashPairReport struct {
	Unit              string  `json:"unit,omitempty"`
	Origin            string  `json:"origin"`
	Complement        string  `json:"complement"`
	Shared            int     `json:"shared"`
	OriginHashes      int     `json:"originHashes"`
	ComplementHashes  int     `json:"complementHashes"`
	PercentOrigin     float64 `json:"percentOrigin"`
	PercentComplement float64 `json:"percentComplement"`
}

func hashPairs(platforms []string, sets map[string]map[string]struct{}) []hashPairReport {
	return hashPairsFor("", platforms, sets)
}

func hashPairsFor(unit string, platforms []string, sets map[string]map[string]struct{}) []hashPairReport {
	out := make([]hashPairReport, 0, len(platforms))
	for i, origin := range platforms {
		if len(sets[origin]) == 0 {
			continue
		}
		for _, complement := range platforms[i+1:] {
			if len(sets[complement]) == 0 {
				continue
			}
			shared := 0
			for h := range sets[origin] {
				if _, ok := sets[complement][h]; ok {
					shared++
				}
			}
			out = append(out, hashPairReport{
				Unit:              unit,
				Origin:            origin,
				Complement:        complement,
				Shared:            shared,
				OriginHashes:      len(sets[origin]),
				ComplementHashes:  len(sets[complement]),
				PercentOrigin:     round2(pct(shared, len(sets[origin]))),
				PercentComplement: round2(pct(shared, len(sets[complement]))),
			})
		}
	}
	return out
}

// gameReport é o resultado agregado de um jogo.
type gameReport struct {
	Title                string
	Origin               string
	PlatformOrder        []string
	PlatformLabels       map[string]string
	Sources              []sourceReport
	Units                []unitReport
	Hashes               map[string]int
	UnitHashes           map[string]map[string]int
	HashPairs            []hashPairReport
	PlatformDictionaries map[string]dictionaryStat
	Content              contentReport
	Divergence           divergenceReport
}

// artifact é o documento JSON gravado em docs/platform-portability.json.
type artifact struct {
	KeyPrefix             string            `json:"keyPrefix"`
	PlatformDedupeVersion int               `json:"platformDedupeVersion"`
	ContentDedupeVersion  int               `json:"contentDedupeVersion"`
	Isolation             isolationArtifact `json:"isolation"`
	Games                 []gameArtifact    `json:"games"`
}

type isolationArtifact struct {
	Worktree string `json:"worktree"`
	Branch   string `json:"branch"`
	Reason   string `json:"reason"`
}

type gameArtifact struct {
	Title                string                    `json:"title"`
	Origin               string                    `json:"origin"`
	Platforms            []platformArtifact        `json:"platforms"`
	Units                []unitReport              `json:"units"`
	Pairs                []pairReport              `json:"pairs"`
	Hashes               map[string]int            `json:"uniqueHashes"`
	UnitHashes           map[string]map[string]int `json:"uniqueHashesByUnit,omitempty"`
	HashUnionPairs       []hashPairReport          `json:"hashUnionPairs"`
	PlatformDictionaries map[string]dictionaryStat `json:"platformDictionaries"`
	Content              contentReport             `json:"contentDedupe"`
	Divergences          divergenceReport          `json:"divergences"`
	Sources              []sourceReport            `json:"sources"`
}

type platformArtifact struct {
	Platform        string         `json:"platform"`
	Label           string         `json:"label"`
	Origin          bool           `json:"origin"`
	Lines           int            `json:"lines"`
	DedupedKeys     int            `json:"dedupedKeys"`
	SpecificEntries int            `json:"specificEntries"`
	UniqueHashes    int            `json:"uniqueHashes"`
	Dictionary      dictionaryStat `json:"dictionary"`
}

// sumPairs soma os PairStats das unidades: os escopos de conteúdo são
// disjuntos por unidade (version/part entram no escopo), então as contagens
// somam e os percentuais são recalculados.
func sumPairs(units []unitReport) []pairReport {
	type acc struct{ portable, originOnly, complementOnly, portableHashes, originHashes, complementHashes, divergent int }
	order := []string{}
	m := map[string]*acc{}
	for _, unit := range units {
		for _, pair := range unit.Pairs {
			id := pair.Origin + "|" + pair.Complement
			a := m[id]
			if a == nil {
				a = &acc{}
				m[id] = a
				order = append(order, id)
			}
			a.portable += pair.Portable
			a.originOnly += pair.OriginOnly
			a.complementOnly += pair.ComplementOnly
			a.portableHashes += pair.PortableHashes
			a.originHashes += pair.OriginOnlyHashes
			a.complementHashes += pair.ComplementOnlyHashes
			a.divergent += pair.DivergentIdentities
		}
	}
	out := make([]pairReport, 0, len(order))
	for _, id := range order {
		a := m[id]
		origin, complement, _ := strings.Cut(id, "|")
		out = append(out, pairReport{
			Origin:               origin,
			Complement:           complement,
			Portable:             a.portable,
			OriginOnly:           a.originOnly,
			ComplementOnly:       a.complementOnly,
			OriginUnique:         a.portable + a.originOnly,
			ComplementUnique:     a.portable + a.complementOnly,
			PercentOrigin:        round2(pct(a.portable, a.portable+a.originOnly)),
			PercentComplement:    round2(pct(a.portable, a.portable+a.complementOnly)),
			PortableHashes:       a.portableHashes,
			OriginOnlyHashes:     a.originHashes,
			ComplementOnlyHashes: a.complementHashes,
			DivergentIdentities:  a.divergent,
		})
	}
	return out
}

// buildArtifact consolida os relatórios dos jogos no documento gravável.
func buildArtifact(cfg runConfig, games []*gameReport) artifact {
	art := artifact{
		KeyPrefix:             textkey.Prefix,
		PlatformDedupeVersion: textkey.PlatformDedupeVersion,
		ContentDedupeVersion:  textkey.DedupeVersion,
		Isolation: isolationArtifact{
			Worktree: cfg.worktree,
			Branch:   "feat/generic-text-key",
			Reason:   "o pacote internal/shared/textkey ainda não está commitado",
		},
	}
	for _, game := range games {
		ga := gameArtifact{
			Title:                game.Title,
			Origin:               game.Origin,
			Units:                game.Units,
			Pairs:                sumPairs(game.Units),
			Hashes:               game.Hashes,
			UnitHashes:           game.UnitHashes,
			HashUnionPairs:       game.HashPairs,
			PlatformDictionaries: game.PlatformDictionaries,
			Content:              game.Content,
			Divergences:          game.Divergence,
			Sources:              game.Sources,
		}
		for _, platform := range game.PlatformOrder {
			pa := platformArtifact{
				Platform:     platform,
				Label:        labelOf(game.PlatformLabels, platform),
				Origin:       platform == game.Origin,
				UniqueHashes: game.Hashes[platform],
				Dictionary:   game.PlatformDictionaries[platform],
			}
			for _, unit := range game.Units {
				pa.Lines += unit.Lines[platform]
				pa.DedupedKeys += unit.DedupedKeys[platform]
				pa.SpecificEntries += unit.Specifics[platform]
			}
			ga.Platforms = append(ga.Platforms, pa)
		}
		art.Games = append(art.Games, ga)
	}
	return art
}

func writeArtifacts(t *testing.T, cfg runConfig, art artifact) {
	t.Helper()
	if err := os.MkdirAll(cfg.docsDir, 0o755); err != nil {
		t.Fatalf("criando %s: %v", cfg.docsDir, err)
	}
	jsonPath := filepath.Join(cfg.docsDir, "platform-portability.json")
	data, err := json.MarshalIndent(art, "", "  ")
	if err != nil {
		t.Fatalf("marshal do artefato: %v", err)
	}
	if err := os.WriteFile(jsonPath, append(data, '\n'), 0o644); err != nil {
		t.Fatalf("gravando %s: %v", jsonPath, err)
	}
	mdPath := filepath.Join(cfg.docsDir, "platform-portability.md")
	if err := os.WriteFile(mdPath, []byte(renderMarkdown(art)), 0o644); err != nil {
		t.Fatalf("gravando %s: %v", mdPath, err)
	}
	t.Logf("artefatos: %s, %s", jsonPath, mdPath)
}

// ---- formatação ----

func fmtInt(n int) string {
	s := strconv.Itoa(n)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

func fmtPct(v float64) string {
	return strings.ReplaceAll(strconv.FormatFloat(v, 'f', 1, 64), ".", ",") + "%"
}

func fmtReduction(v float64) string {
	return strings.ReplaceAll(strconv.FormatFloat(v, 'f', 3, 64), ".", ",")
}

func mdTable(b *strings.Builder, header []string, rows [][]string) {
	b.WriteString("| " + strings.Join(header, " | ") + " |\n")
	b.WriteString("|" + strings.Repeat("---|", len(header)) + "\n")
	for _, row := range rows {
		b.WriteString("| " + strings.Join(row, " | ") + " |\n")
	}
	b.WriteString("\n")
}

// renderMarkdown gera o documento humano a partir do mesmo artefato do JSON.
func renderMarkdown(art artifact) string {
	var b strings.Builder
	b.WriteString("# Portabilidade de texto entre plataformas (`gtk1`)\n\n")
	b.WriteString("**Estado:** teste único de portabilidade entre plataformas das chaves `gtk1` e das camadas de dedupe do pacote `internal/shared/textkey`, gated por `TEXTKEY_PORTABILITY=1`.\n")
	b.WriteString("Nada de dado de jogo entra no worktree/git: as árvores materializadas e os caches de linhas ficam em `%TEMP%\\opencode\\platform-portability` (ou `TEXTKEY_PORTABILITY_TMP`) e este documento só leva contagens e percentuais.\n\n")
	b.WriteString("**Isolamento:** o teste roda no worktree `" + art.Isolation.Worktree + "` (branch `" + art.Isolation.Branch + "`) porque " + art.Isolation.Reason + ".\n\n")
	b.WriteString(fmt.Sprintf("**Versões:** dedupe de plataforma v%d (`PlatformDedupeVersion`), dedupe de conteúdo v%d (`DedupeVersion`), prefixo `%s`.\n\n",
		art.PlatformDedupeVersion, art.ContentDedupeVersion, art.KeyPrefix))

	b.WriteString("## 1. Plataformas por jogo\n\n")
	var rows [][]string
	for _, game := range art.Games {
		var platforms, complements []string
		for _, p := range game.Platforms {
			platforms = append(platforms, p.Label)
			if !p.Origin {
				complements = append(complements, p.Label)
			}
		}
		rows = append(rows, []string{
			game.Title,
			strings.Join(platforms, ", "),
			labelOfGame(game, game.Origin),
			strings.Join(complements, ", "),
			fmtInt(totalLines(game)),
		})
	}
	mdTable(&b, []string{"jogo", "plataformas", "origem", "complementos", "linhas"}, rows)
	b.WriteString("No FF13 o PC é a plataforma `win32` (rótulo `steam` nas tabelas) e as demais são `ps3` e `x360`; o FF13 é lido por part (`part1`..`part3`), cada uma com as três plataformas. No FFX as plataformas são `steam`, `ps3`, `ps4` e `nsw`, lidas por versão (`ffx`, `ffx2`, `lastmiss`, `eternalcalm`).\n\n")

	b.WriteString("### 1.1 Fontes lidas\n\n")
	rows = rows[:0]
	for _, game := range art.Games {
		for _, src := range game.Sources {
			rows = append(rows, []string{
				game.Title,
				orDash(src.Unit),
				orDash(src.Label),
				fmtInt(src.Lines),
				optionalInt(src.Files),
				optionalInt(src.Skipped),
				optionalInt(src.ReadErr),
				optionalInt(src.BinNonText),
				optionalInt(src.NoZTR),
				optionalInt(src.ParseErr),
				optionalInt(src.DecodeBad),
			})
		}
	}
	mdTable(&b, []string{"jogo", "unidade", "plataforma", "linhas", "arquivos", "puladas sem idioma", "erros de leitura", ".bin não-texto", "WPD sem ZTR", "erros de parse", "decode fallback"}, rows)
	b.WriteString("Contadores por fonte, sem mascarar: `erros de leitura` conta `ReadSource` que falhou, `.bin não-texto` conta `.bin` que não é WPD, `WPD sem ZTR` conta `.bin` WPD sem registro ZTR e `decode fallback` conta linhas decodificadas como bytes crus. O levantamento de referência registrava **110 arquivos ilegíveis no FF13 part1/x360** e **9 `.bin` não-texto no PS3**; os contadores acima são desta execução (arquivos com o mesmo problema podem cair em categorias diferentes conforme o leitor).\n\n")

	b.WriteString("## 2. Portabilidade por par\n\n")
	for _, game := range art.Games {
		b.WriteString("### " + game.Title + "\n\n")
		for _, unit := range game.Units {
			b.WriteString("#### " + unit.Unit + "\n\n")
			rows = rows[:0]
			for _, pair := range unit.Pairs {
				rows = append(rows, []string{
					labelOfGame(game, pair.Origin) + "→" + labelOfGame(game, pair.Complement),
					fmtInt(pair.Portable),
					fmtPct(pair.PercentOrigin),
					fmtPct(pair.PercentComplement),
					fmtInt(pair.OriginOnly),
					fmtInt(pair.ComplementOnly),
					fmtInt(pair.DivergentIdentities),
				})
			}
			mdTable(&b, []string{"par", "grupos portáteis", "% origem", "% complemento", "só origem", "só complemento", "identidades divergentes"}, rows)
		}
		b.WriteString("**Agregado do jogo:**\n\n")
		rows = rows[:0]
		for _, pair := range game.Pairs {
			rows = append(rows, []string{
				labelOfGame(game, pair.Origin) + "→" + labelOfGame(game, pair.Complement),
				fmtInt(pair.Portable),
				fmtPct(pair.PercentOrigin),
				fmtPct(pair.PercentComplement),
				fmtInt(pair.OriginOnly),
				fmtInt(pair.ComplementOnly),
			})
		}
		mdTable(&b, []string{"par", "grupos portáteis", "% origem", "% complemento", "só origem", "só complemento"}, rows)
	}

	b.WriteString("## 3. Cruzamento com o levantamento (união de hashes)\n\n")
	b.WriteString("Método do levantamento de referência: união de hashes por plataforma e interseção global, sem separar locale. Serve para cruzar os números; a tabela da seção 2 é a medida por grupo de conteúdo (locale-aware).\n\n")
	for _, game := range art.Games {
		rows = rows[:0]
		for _, pair := range game.HashUnionPairs {
			rows = append(rows, []string{
				orDash(pair.Unit),
				labelOfGame(game, pair.Origin) + "→" + labelOfGame(game, pair.Complement),
				fmtInt(pair.Shared),
				fmtPct(pair.PercentOrigin),
				fmtPct(pair.PercentComplement),
				fmtInt(pair.OriginHashes),
				fmtInt(pair.ComplementHashes),
			})
		}
		b.WriteString("### " + game.Title + "\n\n")
		mdTable(&b, []string{"unidade", "par", "hashes compartilhados", "% origem", "% complemento", "hashes origem", "hashes complemento"}, rows)
	}

	b.WriteString("## 4. Textos específicos de plataforma\n\n")
	b.WriteString("Entradas que não são portáveis com a origem: só existem na origem, ou só em complementos (sem a origem). Nunca são colapsadas.\n\n")
	for _, game := range art.Games {
		rows = rows[:0]
		for _, unit := range game.Units {
			for _, p := range game.Platforms {
				if n := unit.Specifics[p.Platform]; n > 0 {
					rows = append(rows, []string{unit.Unit, p.Label, fmtInt(n)})
				}
			}
		}
		b.WriteString("### " + game.Title + "\n\n")
		mdTable(&b, []string{"unidade", "plataforma", "entradas específicas"}, rows)
	}

	b.WriteString("## 5. Caso FF13: mesma identidade, hash diferente\n\n")
	b.WriteString("A identidade fina do FF13 é a chave sem `platform` e sem `xxh64` (title, version, part, locale, path, variant, order, raw). Quando a mesma identidade aparece em plataformas diferentes com hashes diferentes, o texto NÃO é 100% portável: o `PlatformDedupe` registra a divergência e mantém as entradas nos específicos, nunca as colapsa em canônica/alias.\n\n")
	for _, game := range art.Games {
		if game.Title != "FF13" {
			continue
		}
		rows = rows[:0]
		for _, unit := range game.Units {
			rows = append(rows, []string{
				unit.Unit,
				fmtInt(unit.Divergence.Total),
				fmtInt(unit.Divergence.WithinPlatform),
				formatPairs(unit.Divergence.ByPair),
				formatPairs(unit.Divergence.NormalizedByPair),
			})
		}
		mdTable(&b, []string{"part", "divergências", "dentro da mesma plataforma", "por par (variante bruta)", "por par (variante→idioma)"}, rows)
	}
	b.WriteString("O part3 usa siglas de áudio diferentes no Steam (`a`/`v`) e no console (`u`): com a variante bruta as identidades nem casam, então a coluna normalizada repete o agrupamento com a sigla convertida para o idioma. O part2 é o caso conhecido que aparece com a variante bruta.\n\n")

	b.WriteString("## 6. Dedupe de plataforma + conteúdo\n\n")
	b.WriteString("### 6.1 Plataforma v1 (`PlatformResult`)\n\n")
	rows = rows[:0]
	for _, game := range art.Games {
		var canonical, aliases, specifics, divergences int
		for _, unit := range game.Units {
			canonical += unit.Canonical
			aliases += unit.Aliases
			specifics += totalSpecifics(unit.Specifics)
			divergences += unit.Divergence.Total
		}
		rows = append(rows, []string{game.Title, fmtInt(canonical), fmtInt(aliases), fmtInt(specifics), fmtInt(divergences)})
	}
	mdTable(&b, []string{"jogo", "canônicas", "aliases", "específicos", "divergências"}, rows)

	b.WriteString("### 6.2 Conteúdo v2 (`ContentPool`/`Builder`)\n\n")
	b.WriteString("Aplicado sobre o conjunto deduplicado por plataforma (canônicas + aliases + específicas, via `ByPlatform`), com uma pool por `title+version+part` (o locale entra na tupla do pool): jogos, versões e parts nunca compartilham pool.\n\n")
	rows = rows[:0]
	for _, game := range art.Games {
		rows = append(rows, []string{
			game.Title,
			fmtInt(game.Content.Entries),
			fmtInt(game.Content.Literals),
			fmtInt(game.Content.Refs),
			fmtInt(game.Content.PoolEntries),
			fmtReduction(game.Content.Reduction),
		})
	}
	mdTable(&b, []string{"jogo", "entradas", "literais", "refs", "entradas de pool", "redução"}, rows)
	for _, game := range art.Games {
		rows = rows[:0]
		for _, scope := range game.Content.Scopes {
			rows = append(rows, []string{
				scope.Title + "/" + scope.Version + "/" + orDash(scope.Part),
				fmtInt(scope.Entries),
				fmtInt(scope.Literals),
				fmtInt(scope.Refs),
				fmtInt(scope.Pool),
			})
		}
		b.WriteString("#### " + game.Title + " por escopo\n\n")
		mdTable(&b, []string{"escopo (title/version/part)", "entradas", "literais", "refs", "pool"}, rows)
	}

	b.WriteString("## 7. Resumo consolidado\n\n")
	rows = rows[:0]
	var totalAll int
	for _, game := range art.Games {
		totalAll += totalLines(game)
		var origin, complement string
		for _, pair := range game.Pairs {
			origin += fmtPct(pair.PercentOrigin) + " "
			complement += fmtPct(pair.PercentComplement) + " "
		}
		rows = append(rows, []string{
			game.Title,
			fmtInt(totalLines(game)),
			fmtInt(sumHashes(game)),
			strings.TrimSpace(origin),
			strings.TrimSpace(complement),
			fmtInt(game.Content.PoolEntries),
			fmtReduction(game.Content.Reduction),
		})
	}
	mdTable(&b, []string{"jogo", "linhas", "hashes únicos (soma das plataformas)", "% origem por par", "% complemento por par", "pool de conteúdo", "redução"}, rows)
	b.WriteString("**Total de linhas lidas:** " + fmtInt(totalAll) + ".\n\n")

	b.WriteString("## 8. Observações\n\n")
	b.WriteString("- As chaves `gtk1` existem no pacote `internal/shared/textkey`, mas **não há ligação com o app**: nenhum serviço, tela ou formato de exportação as consome. Este teste valida o pacote contra o corpus e **não muda isso**.\n")
	b.WriteString("- **Colisão de hash** aqui é a mesma tupla `(locale, xxh64)` com texto diferente (o contrato do `ContentPool`); o mesmo hash em locales diferentes é o compartilhamento source/target previsto pelo desenho. Nenhuma colisão foi aceita: o teste falha se `PlatformDedupe.Add`, `ContentPool.Intern` ou `Dictionary.Add` acusarem.\n")
	b.WriteString("- **Textos vazios**: no FFX linhas de texto vazias são puladas; no FF13 toda linha do `.ztr` entra (inclusive vazia), como no levantamento de referência. Linhas com o mesmo ID lógico repetido são idempotentes no dicionário.\n")
	b.WriteString("- O `order` é ordinal dentro do escopo: `TextRow.Index` no FFX, o índice da linha no `.ztr` no FF13. O `variant` é vazio no FFX e a sigla de áudio no FF13; o `raw` é o `Name` da row no FFX e o ID do ZTR no FF13.\n")
	b.WriteString("- A leitura de cada plataforma do FFX roda em processo próprio (`TestFFXReadHelper`): o estado global dos readers do FFX não é resetável entre plataformas na mesma execução (ler duas plataformas juntas muda a contagem de linhas). O FF13 é lido no mesmo processo, como no levantamento de referência.\n")
	b.WriteString("- Os números da seção 3 são o método do levantamento de referência (união de hashes por plataforma, interseção global): devem casar com ele. Os da seção 2 agrupam por `(title, version, part, locale, xxh64)` e contam cada grupo uma vez — um hash que aparece em vários locales conta em cada um, por isso os percentuais diferem dos da seção 3.\n\n")

	b.WriteString("## 9. Reprodução\n\n")
	b.WriteString("Da raiz do worktree, com as fontes reais disponíveis:\n\n")
	b.WriteString("```powershell\n")
	b.WriteString("$env:TEXTKEY_PORTABILITY=1\n")
	b.WriteString("go test ./internal/shared/textkey/portability -run TestPlatformPortability -v -timeout 120m\n")
	b.WriteString("```\n\n")
	b.WriteString("Saídas opcionais por ambiente:\n\n")
	mdTable(&b, []string{"env", "default", "função"}, [][]string{
		{"TEXTKEY_FFX_CONFIG", "`F:\\ff-resources\\apps\\ffx\\bin\\config\\config.json`", "config do FFX (steam/ps3/ps4)"},
		{"TEXTKEY_FFX_NSW_DUMP", "`C:\\Users\\wande\\AppData\\Roaming\\yuzu\\dump\\0100FE500D0CA000`", "dump do NSW (title ID na pasta)"},
		{"TEXTKEY_FF13_CONFIG", "`F:\\ff-resources\\apps\\ff13\\ff13.config.json`", "config do FF13 (part1..3 × steam/ps3/x360)"},
		{"TEXTKEY_FF13_PART3_X360", "`D:\\Mestre\\Compressed\\Lightning Returns - Final Fantasy XIII (USA) (Xbox 360)`", "raiz explícita do part3 x360"},
		{"TEXTKEY_PORTABILITY_TMP", "`%TEMP%\\opencode\\platform-portability`", "árvores materializadas, cache e log bruto (fora do worktree)"},
		{"TEXTKEY_PORTABILITY_DOCS", "`<worktree>\\docs`", "destino dos artefatos"},
		{"TEXTKEY_PORTABILITY_GAMES", "`ffx,ff13`", "subconjunto de jogos"},
	})
	return b.String()
}

func totalLines(game gameArtifact) int {
	n := 0
	for _, p := range game.Platforms {
		n += p.Lines
	}
	return n
}

func sumHashes(game gameArtifact) int {
	n := 0
	for _, v := range game.Hashes {
		n += v
	}
	return n
}

func labelOfGame(game gameArtifact, platform string) string {
	for _, p := range game.Platforms {
		if p.Platform == platform {
			return p.Label
		}
	}
	return platform
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

func optionalInt(n int) string {
	if n == 0 {
		return "-"
	}
	return fmtInt(n)
}

func formatPairs(m map[string]int) string {
	if len(m) == 0 {
		return "0"
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sortStrings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%d", k, m[k]))
	}
	return strings.Join(parts, ", ")
}

// sortHashPairs deixa o relatório determinístico (mapas de hash não têm ordem).
func sortHashPairs(pairs []hashPairReport) {
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].Unit != pairs[j].Unit {
			return pairs[i].Unit < pairs[j].Unit
		}
		if pairs[i].Origin != pairs[j].Origin {
			return pairs[i].Origin < pairs[j].Origin
		}
		return pairs[i].Complement < pairs[j].Complement
	})
}
