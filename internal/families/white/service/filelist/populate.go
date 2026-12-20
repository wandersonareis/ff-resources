// POPULAR data/<plataforma>/partN — por lista congelada, no modelo do FFX.
//
// A lista de esperados de cada (plataforma, part) é um artefato EMBUTIDO
// (populate/lists/<plataforma>-<part>.bin.gz, codec compartilhado
// internal/shared/populate), gerado uma vez por scripts/populate-list-ff13
// a partir dos caminhos da árvore data/steam/partN de referência procurados
// na instalação da plataforma — já com o caminho NATIVO dela (token
// .win32/.ps3/.x360 real) e size+xxh64 pristine DAQUELA plataforma. Em
// runtime o populate depende só da lista embutida e dos índices da
// instalação ativa: app novo e vazio popula qualquer plataforma sem a
// árvore steam em disco, e container com tradução inserida é recusado
// arquivo a arquivo pela divergência de hash (o filelist/whitebin não tem
// hash de conteúdo interno algum para se apoiar).
//
// O motor (preview/populate por complemento com hash na fonte e no
// destino) é o compartilhado; aqui ficam o embutimento das 9 listas, a
// construção do índice da part (descoberta de filelists → mapa por caminho
// sem token de plataforma) e as fachadas Preview/PopulateData.
//
// PARIDADE DE ÁUDIO (validação 2026-12-19, instalações steam): há UMA lista
// por (plataforma, part) — ela cobre os DOIS filelists de áudio (u/c no
// part1/2, a/v no part3), mas o gerador indexa com "primeira ocorrência
// ganha" (sem noção de áudio). Validação opt-in: FF13_AUDIO_PARITY=1 go test
// -run TestAudioListParityReal (amostra por hash com FF13_AUDIO_PARITY_LIMIT;
// extração tolerante a pânico). Achados: os filelists de áudio indexam
// CONJUNTOS DE RELS DIFERENTES por design — o áudio de idioma (u=en, c=jp)
// traz conteúdo específico (part1: ~18,7k rels só-em-u e ~18,7k só-em-c;
// part2: ~24k/~24k; part3 a/v: ~22,5k/~22,6k) — e os rels COMPARTILHADOS
// (neutros) são idênticos entre os dois áudios (amostra de 300 por part,
// xxh64, 0 diferenças). A lista única vale para a árvore extraída
// data/<plataforma>/partN (rels neutros compartilhados); os rels específicos
// de idioma não são extraídos para data/. PENDENTE DE VALIDAÇÃO FUTURA: a
// amostra cobre 900 dos ~81k rels compartilhados — se uma amostra maior
// revelar divergência nos neutros, OU se um dia for preciso extrair arquivo
// de áudio específico, a lista passa a precisar de versão POR SIGLA. Os
// discos de console validados (EUA) NÃO têm áudio japonês (só u/a) — a
// paridade é um fenômeno do steam (dois áudios).
package filelist

import (
	"embed"
	"fmt"
	"os"
	"strings"

	fl "ffresources/internal/families/white/codecs/filelist"
	"ffresources/internal/families/white/codecs/whitebin"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	logging "ffresources/internal/shared/logging"
	sharedpop "ffresources/internal/shared/populate"
)

//go:embed populate/lists/steam-part1.bin.gz populate/lists/steam-part2.bin.gz populate/lists/steam-part3.bin.gz populate/lists/ps3-part1.bin.gz populate/lists/ps3-part2.bin.gz populate/lists/ps3-part3.bin.gz populate/lists/x360-part1.bin.gz populate/lists/x360-part2.bin.gz populate/lists/x360-part3.bin.gz
var populateListFS embed.FS

// PopulateResult é o resumo de um "popular data" (preview ou populate).
type PopulateResult struct {
	Part     string `json:"part"`
	Platform string `json:"platform"`
	Dest     string `json:"dest"`
	// Total é o tamanho da lista congelada da (plataforma, part).
	Total int `json:"total"`
	// Found é quantos da lista existem na instalação ativa.
	Found int `json:"found"`
	// Missing é quantos da lista NÃO existem na instalação ativa.
	Missing int `json:"missing"`
	// Written/Repaired são os gravados agora (populate).
	Written  int `json:"written"`
	Repaired int `json:"repaired"`
	// Skipped é quantos já existiam pristine no destino (tamanho+hash).
	Skipped int `json:"skipped"`
	// ExistingCorrupt é quantos existiam não-pristine (tamanho/hash): no
	// preview seriam reparados; no populate, foram.
	ExistingCorrupt int `json:"existingCorrupt,omitempty"`
	// ToWrite é quantos o preview estima gravar (ausentes+não-pristine).
	ToWrite int `json:"toWrite,omitempty"`
	// Bytes é a soma gravada (populate) ou estimada (preview).
	Bytes int64 `json:"bytes"`
	// Divergent é quantos a fonte entregou com hash ≠ lista (instalação
	// não-pristine) e por isso NÃO foram escritos.
	Divergent int `json:"divergent,omitempty"`
	// Amostras cappeadas para a UI.
	MissingPaths   []string `json:"missingPaths,omitempty"`
	CorruptPaths   []string `json:"corruptPaths,omitempty"`
	DivergentPaths []string `json:"divergentPaths,omitempty"`
	Failed         []string `json:"failed,omitempty"`
	SourceKind     string   `json:"sourceKind,omitempty"`
}

// populateListName monta o nome do artefato da (plataforma, part): a
// plataforma pelo subdir de dados (win32 → "steam").
func populateListName(platform common.Platform, part string) string {
	return common.DataSubdir(platform) + "-" + config.NormalizePart(part) + ".bin.gz"
}

// LoadPopulateList lê, descomprime e valida a lista embutida da
// (plataforma, part). Falha fechada (sharedpop.ErrListInvalid); combinação
// ainda não gerada (placeholder vazio) devolve erro explicativo próprio.
func LoadPopulateList(platform common.Platform, part string) ([]sharedpop.Entry, error) {
	name := "populate/lists/" + populateListName(platform, part)
	blob, err := populateListFS.ReadFile(name)
	if err != nil {
		return nil, fmt.Errorf("%w: lendo %s: %v", sharedpop.ErrListInvalid, name, err)
	}
	if len(blob) == 0 {
		return nil, fmt.Errorf("lista do populate ainda não gerada para %s/%s (rode scripts/populate-list-ff13 com um dump pristine e commite o .bin)", common.DataSubdir(platform), config.NormalizePart(part))
	}
	return sharedpop.DecodeList(blob)
}

// stripPlatformToken tira o segmento ".win32"/".ps3"/".x360" do caminho.
func stripPlatformToken(rel string) string {
	for _, tok := range []string{".win32", ".ps3", ".x360"} {
		rel = strings.ReplaceAll(rel, tok, ".")
	}
	return rel
}

// populateKey é a chave de casamento do índice: caminho normalizado, sem o
// token de plataforma e em minúsculas — "title0.win32.imgb" (referência
// steam) e "title0.ps3.imgb" (instalação PS3) são o MESMO arquivo.
func populateKey(rel string) string {
	return stripPlatformToken(strings.ToLower(config.NormalizeInternalPath(rel)))
}

// PlatformCandidates devolve os caminhos candidatos de um arquivo da
// referência steam dentro da instalação da plataforma: o path com o token
// trocado primeiro, o original como fallback. Usado SÓ na geração da lista
// (scripts/populate-list-ff13); em runtime a lista já traz o path nativo.
func PlatformCandidates(platform common.Platform, steamRel string) []string {
	tok := "." + platform.String() + "."
	if platform == common.PlatformPS3 || platform == common.PlatformX360 {
		if swapped := strings.Replace(steamRel, ".win32.", tok, 1); swapped != steamRel {
			return []string{swapped, steamRel}
		}
	}
	return []string{steamRel}
}

// BuildPopulateIndex monta o mapa caminho→Ref da part a partir dos índices
// (filelists) descobertos: gameRoot vazio usa a instalação da plataforma
// ATIVA (com a cópia de índices em data/); informado, indexa só aquela
// instalação (gerador de listas). Primeira ocorrência ganha; índice
// embutido sem a cadeia do pai não entra (não há como lê-lo/escrevê-lo).
//
// Instalação multi-disco (part1 x360): a descoberta combinada perde discos
// (o mapa de pares por chave colide entre eles), então cada disco é
// indexado sozinho e os mapas são fundidos na ordem dos discos — e, na
// plataforma ativa, a descoberta normal entra por último como complemento
// (cópia de índices em data/).
func BuildPopulateIndex(part, gameRoot string) (*sharedpop.MapIndex, error) {
	return BuildPopulateIndexFor(part, config.Platform(), gameRoot)
}

// BuildPopulateIndexFor é BuildPopulateIndex para uma plataforma EXPLÍCITA:
// gameRoot vazio usa a instalação configurada daquela (part, plataforma) e
// a resolução de discos usa o marcador dela — sem trocar a plataforma ativa
// do processo (a tela pode popular qualquer plataforma sem fechar/abrir).
func BuildPopulateIndexFor(part string, platform common.Platform, gameRoot string) (*sharedpop.MapIndex, error) {
	p := parts.Get(config.NormalizePart(part))
	ix := sharedpop.NewMapIndex(populateKey)
	active := platform == config.Platform()

	root := strings.TrimSpace(gameRoot)
	if root == "" {
		root = config.GameRootFor(p.ID(), platform.String())
	}
	if discos := config.ResolveDiscosFor(p.ID(), root, platform); len(discos) > 1 {
		for _, discRoot := range discos {
			discIx, err := BuildPopulateIndexFor(p.ID(), platform, discRoot)
			if err != nil {
				continue // disco ilegível não invalida os demais
			}
			for _, ref := range discIx.Refs() {
				ix.Add(ref)
			}
			// Os Refs fundidos capturam container/coleção por valor via
			// closure e o whitebin abre o bin a cada leitura — fechar o
			// índice-fonte (sem closers aqui) não afeta as leituras.
			discIx.Close()
		}
		if strings.TrimSpace(gameRoot) == "" && active {
			if actIx, err := buildPopulateIndexDiscovery(p, DiscoverPart(p)); err == nil {
				for _, ref := range actIx.Refs() {
					ix.Add(ref)
				}
				actIx.Close()
			}
		}
		if ix.Len() == 0 {
			return nil, fmt.Errorf("filelist: nenhum índice encontrado para %s (raiz %q)", p.ID(), strings.TrimSpace(gameRoot))
		}
		return ix, nil
	}

	var disc PartDiscovery
	switch {
	case strings.TrimSpace(gameRoot) != "":
		if active {
			disc = DiscoverPartAt(p, gameRoot)
		} else {
			disc = discoverPartFor(p, liveFilelistLoader{part: p.ID()}, gameRoot, platform)
		}
	case active:
		disc = DiscoverPart(p)
	default:
		disc = DiscoverPartForPlatform(p, platform)
	}
	return buildPopulateIndexDiscovery(p, disc)
}

// buildPopulateIndexDiscovery é o corpo de BuildPopulateIndex para uma
// descoberta já feita.
func buildPopulateIndexDiscovery(p parts.Part, disc PartDiscovery) (*sharedpop.MapIndex, error) {
	ix := sharedpop.NewMapIndex(populateKey)
	for _, cand := range disc.Indexes {
		if cand == nil || cand.Coll == nil || cand.Container == "" {
			continue
		}
		if cand.Level > 0 && (cand.ParentIndex == nil || cand.IndexBin == "") {
			continue
		}
		idx := cand
		zone := core.ZoneOfIndex(idx)
		for ci := range idx.Coll.Chunks {
			for ei := range idx.Coll.Chunks[ci].Entries {
				ep := core.FilelistDataPath(zone, fl.EntryPath(idx.Coll.Chunks[ci].Entries[ei].FileInfo))
				if ep == "" {
					continue
				}
				// O índice guarda o caminho SEM o prefixo de zona; a
				// extração usa o caminho nativo com o token da plataforma.
				entry := config.NormalizeInternalPath(ep)
				if zone != "" {
					entry = strings.TrimPrefix(entry, "zone/"+zone+"/")
				}
				container, coll, ent := idx.Container, idx.Coll, entry
				ix.Add(&sharedpop.Ref{
					NativeRel: ep,
					Read: func() ([]byte, error) {
						return whitebin.ExtractBytes(container, ent, coll)
					},
				})
			}
		}
	}
	if ix.Len() == 0 {
		return nil, fmt.Errorf("filelist: nenhum índice encontrado para %s", p.ID())
	}
	return ix, nil
}

// ReferencePaths enumera os caminhos internos de data/<plataforma>/partN
// que a plataforma tem — a matéria-prima da lista de referência do gerador.
// A pasta filelist/ (cópia dos ÍNDICES) fica fora: não é conteúdo.
func ReferencePaths(refPlatform, part string) []string {
	root := config.PlatformPartRoot(refPlatform, "data", config.NormalizePart(part))
	paths, err := sharedpop.ReferencePaths(root, func(rel string) bool {
		return rel != "filelist" && !strings.HasPrefix(rel, "filelist/")
	})
	if err != nil || root == "" {
		return nil
	}
	return paths
}

// populateDest resolve o destino na plataforma EXPLÍCITA (sem criar).
func populateDest(platform common.Platform, part string) string {
	return config.PlatformPartRoot(platform.String(), "data", config.NormalizePart(part))
}

func toPopulateResult(part string, platform common.Platform, dest string, res sharedpop.Result, preview bool) PopulateResult {
	out := PopulateResult{
		Part:            config.NormalizePart(part),
		Platform:        common.DataSubdir(platform),
		Dest:            dest,
		Total:           res.Total,
		Found:           res.Found,
		Missing:         res.Missing,
		Written:         res.Written,
		Repaired:        res.Repaired,
		Skipped:         res.Existing,
		ExistingCorrupt: res.ExistingCorrupt,
		Divergent:       res.Divergent,
		MissingPaths:    res.MissingList,
		CorruptPaths:    res.CorruptList,
		DivergentPaths:  res.DivergentList,
		Failed:          res.Failed,
		SourceKind:      "list",
	}
	if preview {
		out.ToWrite = res.ToWrite
		out.Bytes = res.BytesToWrite
	} else {
		out.Bytes = res.BytesWritten
	}
	return out
}

// resolvePopulatePlatform interpreta a plataforma pedida pela tela:
// vazia = a ativa; qualquer valor é normalizado (steam ≡ win32).
func resolvePopulatePlatform(platform string) common.Platform {
	if strings.TrimSpace(platform) == "" {
		return config.Platform()
	}
	return common.ParsePlatform(platform)
}

// PreviewPopulateDataTo é o núcleo do preview com destino EXPLÍCITO: conta o
// que o populate faria em dest, SEM gravar. A fachada do serviço passa o
// destino configurado; testes/scripts passam o caminho direto.
func PreviewPopulateDataTo(part string, platform common.Platform, dest string) (PopulateResult, error) {
	part = config.NormalizePart(part)
	entries, err := LoadPopulateList(platform, part)
	if err != nil {
		return PopulateResult{}, err
	}
	ix, err := BuildPopulateIndexFor(part, platform, "")
	if err != nil {
		return PopulateResult{}, err
	}
	defer ix.Close()
	res, err := sharedpop.Preview(entries, ix, dest)
	if err != nil {
		return PopulateResult{}, err
	}
	return toPopulateResult(part, platform, dest, res, true), nil
}

// PopulateDataTo é o núcleo de "popular data" com destino EXPLÍCITO:
// materializa por complemento a árvore pristine de dest a partir da lista
// embutida da (part, plataforma) e da instalação dessa plataforma.
// Pristine é pulado (tamanho+hash), não-pristine é reparado, e fonte com
// hash divergente (instalação com tradução inserida) é recusada arquivo a
// arquivo. Ao fim, os caches de filelist são invalidados.
//
// A fachada PopulateData do serviço passa o destino configurado
// (data/<plataforma>/partN); testes e scripts chamam esta função com o
// caminho direto — sem refatoração em cascata.
func PopulateDataTo(part string, platform common.Platform, dest string) (PopulateResult, error) {
	part = config.NormalizePart(part)
	if strings.TrimSpace(dest) == "" {
		return PopulateResult{}, fmt.Errorf("destino vazio para %s/%s", platform, part)
	}
	entries, err := LoadPopulateList(platform, part)
	if err != nil {
		return PopulateResult{}, err
	}
	ix, err := BuildPopulateIndexFor(part, platform, "")
	if err != nil {
		return PopulateResult{}, err
	}
	defer ix.Close()
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return PopulateResult{}, err
	}
	res, err := sharedpop.Populate(entries, ix, dest, sharedpop.Options{})
	if err != nil {
		return PopulateResult{}, err
	}
	out := toPopulateResult(part, platform, dest, res, false)
	InvalidateFilelistCaches()
	return out, nil
}

// PreviewPopulateData conta o que o populate da part faria na plataforma
// pedida (vazia = a ativa), SEM gravar: total da lista, encontrados na
// instalação, já pristine no destino, não-pristine a reparar e faltantes.
func (FilelistService) PreviewPopulateData(part, platformName string) (PopulateResult, error) {
	platform := resolvePopulatePlatform(platformName)
	part = config.NormalizePart(part)
	return PreviewPopulateDataTo(part, platform, populateDest(platform, part))
}

// PopulateData materializa por complemento a árvore pristine de
// data/<plataforma>/partN a partir da lista embutida e da instalação da
// plataforma pedida (vazia = a ativa). É a fachada do menu/tela: o destino
// sai do config; o núcleo parametrizado é PopulateDataTo.
func (FilelistService) PopulateData(part, platformName string) (out PopulateResult, retErr error) {
	platform := resolvePopulatePlatform(platformName)
	part = config.NormalizePart(part)
	op := logging.StartLongOperation("filelist.populate",
		core.TextOperationFields(part, "filelist", "binary", "data", nil))
	defer func() {
		op.Finish(retErr, logging.Counts{Total: out.Total, Processed: out.Found, Written: out.Written + out.Repaired})
	}()
	return PopulateDataTo(part, platform, populateDest(platform, part))
}
