// POPULAR data/<plataforma>/partN (com complemento data/common/partN) — por
// lista congelada, no modelo do FFX.
//
// Cada (plataforma, part) tem sua lista EMBUTIDA PRÓPRIA e INDEPENDENTE
// (populate/lists/<plataforma>-<part>.bin.gz, codec compartilhado
// internal/shared/populate): caminho NATIVO da plataforma (token
// .win32/.ps3/.x360 real), size+xxh64 pristine lidos do container/instalação
// da PRÓPRIA plataforma. Sem common persistido: a classificação estrita
// (presente nas 3 plataformas da part com mesmo caminho lógico + Size + Hash)
// é calculada em runtime e separa o que vai para data/common/partN do que
// fica em data/<plataforma>/partN. Arquivo de imagem já existente permanece
// conforme a seleção de tradução (data/steam); só textos novos úteis
// validados no codec entram numa atualização de lista.
//
// O motor (preview/populate por complemento com hash na fonte e no destino)
// é o compartilhado; aqui ficam o embutimento das 9 listas, a construção do
// índice da part (descoberta de filelists → mapa por caminho sem token de
// plataforma), a classificação common × plataforma e as fachadas
// Preview/PopulateData.
//
// PARIDADE DE ÁUDIO: uma lista por (plataforma, part) cobre a árvore extraída
// (rels neutros compartilhados). A separação por áudio (u/c no part1/2, a/v no
// part3) é responsabilidade do populate; validação completa no Steam
// (2026-12) achou 81.351/81.353 rels da interseção idênticos byte a byte,
// 0 casos de diferença só de cabeçalho e 2 divergências reais (1 texto no
// part1 e 1 XGR no part3), além de milhares de rels exclusivos por sigla.
package filelist

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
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
	// CommonDest é o destino dos arquivos classificados como common
	// (data/common/partN); vazio quando não há candidatos comuns.
	CommonDest     string `json:"commonDest,omitempty"`
	CommonTotal    int    `json:"commonTotal,omitempty"`
	CommonWritten  int    `json:"commonWritten,omitempty"`
	CommonRepaired int    `json:"commonRepaired,omitempty"`
	Overrides      int    `json:"overrides,omitempty"`
}

// populateListName monta o nome do artefato da (plataforma, part): a
// plataforma pelo subdir de dados (win32 → "steam").
func populateListName(platform common.Platform, part string) string {
	return common.DataSubdir(platform) + "-" + common.NormalizePartID(part) + ".bin.gz"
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
		return nil, fmt.Errorf("lista do populate ainda não gerada para %s/%s (rode scripts/populate-list-ff13 com um dump pristine e commite o .bin)", common.DataSubdir(platform), common.NormalizePartID(part))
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
func BuildPopulateIndex(env *common.Env, part, gameRoot string) (*sharedpop.MapIndex, error) {
	return BuildPopulateIndexFor(env, part, env.Platform(), gameRoot)
}

// BuildPopulateIndexFor é BuildPopulateIndex para uma plataforma EXPLÍCITA:
// gameRoot vazio usa a instalação configurada daquela (part, plataforma) e
// a resolução de discos usa o marcador dela — sem trocar a plataforma ativa
// do processo (a tela pode popular qualquer plataforma sem fechar/abrir).
func BuildPopulateIndexFor(env *common.Env, part string, platform common.Platform, gameRoot string) (*sharedpop.MapIndex, error) {
	p := parts.Get(common.NormalizePartID(part))
	ix := sharedpop.NewMapIndex(populateKey)
	active := platform == env.Platform()

	root := strings.TrimSpace(gameRoot)
	if root == "" {
		root = env.GameRootFor(p.ID(), platform.String())
	}
	if discos := config.ResolveDiscosFor(p.ID(), root, platform); len(discos) > 1 {
		for _, discRoot := range discos {
			discIx, err := BuildPopulateIndexFor(env, p.ID(), platform, discRoot)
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
			if actIx, err := buildPopulateIndexDiscovery(p, DiscoverPart(env, p)); err == nil {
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
			disc = DiscoverPartAt(env, p, gameRoot)
		} else {
			disc = discoverPartFor(env, p, liveFilelistLoader{part: p.ID()}, gameRoot, platform)
		}
	case active:
		disc = DiscoverPart(env, p)
	default:
		disc = DiscoverPartForPlatform(env, p, platform)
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
func ReferencePaths(env *common.Env, refPlatform, part string) []string {
	root := env.PlatformPartRoot(refPlatform, "data", common.NormalizePartID(part))
	paths, err := sharedpop.ReferencePaths(root, func(rel string) bool {
		return rel != "filelist" && !strings.HasPrefix(rel, "filelist/")
	})
	if err != nil || root == "" {
		return nil
	}
	return paths
}

// populateDest resolve o destino na plataforma EXPLÍCITA (sem criar).
func populateDest(env *common.Env, platform common.Platform, part string) string {
	return env.PlatformPartRoot(platform.String(), "data", common.NormalizePartID(part))
}

func toPopulateResult(part string, platform common.Platform, dest, commonDest string, res sharedpop.Result, preview bool) PopulateResult {
	out := PopulateResult{
		Part:            common.NormalizePartID(part),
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
	out.CommonTotal = res.CommonTotal
	out.CommonWritten = res.CommonWritten
	out.CommonRepaired = res.CommonRepaired
	out.Overrides = res.Overrides
	if res.CommonTotal > 0 {
		out.CommonDest = commonDest
	}
	return out
}

// commonSplitPlatforms são todas as plataformas cujas listas da mesma part
// alimentam a classificação estrita de common (presente em todas + Size/Hash
// iguais).
var commonSplitPlatforms = []common.Platform{common.PlatformWin32, common.PlatformPS3, common.PlatformX360}

// splitEntriesPart separa as entradas da lista da (plataforma, part) em
// (plataforma, common) comparando com as listas congeladas das outras
// plataformas da mesma part via populateKey. Sem lista comum persistida: a
// classificação é mecânica em runtime.
func splitEntriesPart(part string, platform common.Platform, entries []sharedpop.Entry) (platformEntries, commonEntries []sharedpop.Entry, err error) {
	all := make([][]sharedpop.Entry, 0, len(commonSplitPlatforms))
	for _, pl := range commonSplitPlatforms {
		list, lerr := LoadPopulateList(pl, part)
		if lerr != nil {
			return nil, nil, lerr
		}
		all = append(all, list)
	}
	_ = platform
	platformEntries, commonEntries = sharedpop.SplitCommon(entries, all, func(rel string) string {
		return populateKey(rel)
	})
	return platformEntries, commonEntries, nil
}

// commonDestForExplicit deriva o irmão data/common/partN a partir de um
// destino explícito data/<plataforma>/partN. Fora desse formato devolve ""
// (common desligado para o destino, preservando testes com pasta solta).
func commonDestForExplicit(dest, part string) string {
	part = common.NormalizePartID(part)
	clean := filepath.Clean(dest)
	if !strings.EqualFold(filepath.Base(clean), part) {
		return ""
	}
	platDir := filepath.Dir(clean)
	base := filepath.Dir(platDir)
	if base == "" || base == platDir {
		return ""
	}
	name := strings.ToLower(filepath.Base(platDir))
	switch name {
	case "steam", "ps3", "x360":
		return filepath.Join(base, "common", part)
	}
	return ""
}

// resolveCommonDestFor usa a derivação oficial da config quando o destino é o
// caminho padrão da (plataforma, part); para destinos explícitos (testes)
// deriva o irmão common/<part> do formato data/<plataforma>/partN.
func resolveCommonDestFor(env *common.Env, platform common.Platform, part, dest string) string {
	if platformDest := populateDest(env, platform, part); platformDest != "" &&
		strings.EqualFold(filepath.Clean(dest), filepath.Clean(platformDest)) {
		return env.PlatformCommonPartRoot(platform, part)
	}
	return commonDestForExplicit(dest, part)
}

// resolvePopulatePlatform interpreta a plataforma pedida pela tela:
// vazia = a ativa; qualquer valor é normalizado (steam ≡ win32).
func resolvePopulatePlatform(env *common.Env, platform string) common.Platform {
	if strings.TrimSpace(platform) == "" {
		return env.Platform()
	}
	return common.ParsePlatform(platform)
}

// PreviewPopulateDataTo é o núcleo do preview com destino EXPLÍCITO: conta o
// que o populate faria em dest, SEM gravar. A fachada do serviço passa o
// destino configurado; testes/scripts passam o caminho direto.
func PreviewPopulateDataTo(env *common.Env, part string, platform common.Platform, dest string) (PopulateResult, error) {
	part = common.NormalizePartID(part)
	entries, err := LoadPopulateList(platform, part)
	if err != nil {
		return PopulateResult{}, err
	}
	platformEntries, commonEntries, err := splitEntriesPart(part, platform, entries)
	if err != nil {
		return PopulateResult{}, err
	}
	ix, err := BuildPopulateIndexFor(env, part, platform, "")
	if err != nil {
		return PopulateResult{}, err
	}
	defer ix.Close()
	commonDest := resolveCommonDestFor(env, platform, part, dest)
	if len(commonEntries) > 0 && commonDest == "" {
		return PopulateResult{}, fmt.Errorf("destino common não resolvido para %s", dest)
	}
	res, err := sharedpop.PreviewSplit(platformEntries, commonEntries, ix, dest, commonDest)
	if err != nil {
		return PopulateResult{}, err
	}
	return toPopulateResult(part, platform, dest, commonDest, res, true), nil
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
func PopulateDataTo(env *common.Env, part string, platform common.Platform, dest string) (PopulateResult, error) {
	part = common.NormalizePartID(part)
	if strings.TrimSpace(dest) == "" {
		return PopulateResult{}, fmt.Errorf("destino vazio para %s/%s", platform, part)
	}
	entries, err := LoadPopulateList(platform, part)
	if err != nil {
		return PopulateResult{}, err
	}
	platformEntries, commonEntries, err := splitEntriesPart(part, platform, entries)
	if err != nil {
		return PopulateResult{}, err
	}
	commonDest := resolveCommonDestFor(env, platform, part, dest)
	if len(commonEntries) > 0 && commonDest == "" {
		return PopulateResult{}, fmt.Errorf("destino common não resolvido para %s", dest)
	}
	ix, err := BuildPopulateIndexFor(env, part, platform, "")
	if err != nil {
		return PopulateResult{}, err
	}
	defer ix.Close()
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return PopulateResult{}, err
	}
	res, err := sharedpop.PopulateSplit(platformEntries, commonEntries, ix, dest, commonDest, sharedpop.Options{})
	if err != nil {
		return PopulateResult{}, err
	}
	out := toPopulateResult(part, platform, dest, commonDest, res, false)
	InvalidateFilelistCaches(env)
	// O common mudou: invalida a coleção/search também.
	core.InvalidateCollection(env, part)
	return out, nil
}

// PopulateDataCompleteTo materializa a lista INTEIRA na pasta da plataforma
// (sem separar common) — layout válido de "plataforma completa" usado por
// fixtures e por quem quer uma árvore autocontida. O app usa a divisão
// mecânica via PopulateDataTo/PopulateData.
func PopulateDataCompleteTo(env *common.Env, part string, platform common.Platform, dest string) (PopulateResult, error) {
	part = common.NormalizePartID(part)
	if strings.TrimSpace(dest) == "" {
		return PopulateResult{}, fmt.Errorf("destino vazio para %s/%s", platform, part)
	}
	entries, err := LoadPopulateList(platform, part)
	if err != nil {
		return PopulateResult{}, err
	}
	ix, err := BuildPopulateIndexFor(env, part, platform, "")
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
	InvalidateFilelistCaches(env)
	core.InvalidateCollection(env, part)
	return toPopulateResult(part, platform, dest, "", res, false), nil
}

// PreviewPopulateData conta o que o populate da part faria na plataforma
// pedida (vazia = a ativa), SEM gravar: total da lista, encontrados na
// instalação, já pristine no destino, não-pristine a reparar e faltantes.
func (FilelistService) PreviewPopulateData(part, platformName string) (PopulateResult, error) {
	env := FilelistService{}.env()
	platform := resolvePopulatePlatform(env, platformName)
	part = common.NormalizePartID(part)
	return PreviewPopulateDataTo(env, part, platform, populateDest(env, platform, part))
}

// PopulateData materializa por complemento a árvore pristine de
// data/<plataforma>/partN a partir da lista embutida e da instalação da
// plataforma pedida (vazia = a ativa). É a fachada do menu/tela: o destino
// sai do config; o núcleo parametrizado é PopulateDataTo.
func (FilelistService) PopulateData(part, platformName string) (out PopulateResult, retErr error) {
	env := FilelistService{}.env()
	platform := resolvePopulatePlatform(env, platformName)
	part = common.NormalizePartID(part)
	op := logging.StartLongOperation("filelist.populate",
		core.TextOperationFields(part, "filelist", "binary", "data", nil))
	defer func() {
		op.Finish(retErr, logging.Counts{Total: out.Total, Processed: out.Found, Written: out.Written + out.Repaired})
	}()
	return PopulateDataTo(env, part, platform, populateDest(env, platform, part))
}
