package filelist

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	fl "ffresources/internal/families/white/codecs/filelist"
	"ffresources/internal/families/white/codecs/whitebin"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	logging "ffresources/internal/shared/logging"
)

// ReferencePlatform é a plataforma cuja árvore em data/ serve de LISTA DE
// ESPERADOS: o que existe em data/steam/partN é o conjunto que o app sabe
// servir, e popular outra plataforma = extrair exatamente esses caminhos.
const ReferencePlatform = "steam"

// PopulateResult é o resumo de um "popular data".
type PopulateResult struct {
	Part string `json:"part"`
	// Referenced é quantos caminhos a lista de referência tinha.
	Referenced int `json:"referenced"`
	// Found é quantos desses a plataforma ativa realmente tem (em algum
	// índice dela).
	Found int `json:"found"`
	// Missing é quantos NÃO existem na plataforma ativa (a diferença entre
	// as versões — não é erro, é informação).
	Missing int `json:"missing"`
	// Written é quantos foram gravados agora (os que já existiam foram
	// pulados).
	Written int `json:"written"`
	Skipped int `json:"skipped"`
	// MissingPaths é a amostra dos que não existem (para a UI avisar).
	MissingPaths []string `json:"missingPaths,omitempty"`
}

// PopulateDataFromReference completa data/<plataforma>/partN extraindo os
// arquivos que a lista de referência (data/steam/partN) tem.
//
// Por que uma lista em vez de "extrair tudo": as plataformas NÃO têm os
// mesmos arquivos. Medido no XIII-2: PS3 2521 vs X360 2753 textos — o X360
// tem ~230 que o PS3 não tem. Extrair "tudo" de cada dump encheria data/ com
// caminho que o app não sabe servir; extrair só os da lista mantém as três
// plataformas comparáveis e completas no mesmo conjunto.
//
// skip-for-existing: o que já está em data/<plataforma>/partN não é regravado
// — a função apenas COMPLETA a lista. force=true sobrescreve.
//
// ATENÇÃO — FALTA CONFIRMAÇÃO DO USUÁRIO: a lista assume que os arquivos de
// data/steam/partN são OS MESMOS nas três plataformas. Para o TEXTO (.ztr) a
// medição mostrou que sim (PS3 ⊂ X360 no XIII-2, igualdade no XIII); para
// IMAGEM e os demais binários isso AINDA NÃO FOI CONFIRMADO. Enquanto não
// for, popular outra plataforma a partir desta lista pode extrair arquivo
// que a plataforma tem com outro conteúdo — o índice é o mesmo caminho (tirado
// o infixo), os bytes podem diferir.
func (FilelistService) PopulateDataFromReference(part string, force bool) (PopulateResult, error) {
	return (FilelistService{}).PopulateDataFromReferencePlatform(part, ReferencePlatform, force)
}

// PopulateDataFromReferencePlatform é a PopulateDataFromReference com a
// plataforma de referência explícita.
func (FilelistService) PopulateDataFromReferencePlatform(part, refPlatform string, force bool) (PopulateResult, error) {
	part = config.NormalizePart(part)
	res := PopulateResult{Part: part, MissingPaths: []string{}}
	op := logging.StartLongOperation("filelist.populate",
		core.TextOperationFields(part, "filelist", "binary", "data", nil))
	defer func() {
		op.Finish(nil, logging.Counts{Total: res.Referenced, Processed: res.Found, Written: res.Written})
	}()

	// 1) A lista de esperados, lida da árvore de referência.
	want := referencePaths(refPlatform, part)
	res.Referenced = len(want)
	if len(want) == 0 {
		return res, fmt.Errorf("filelist: lista de referência vazia em data/%s/%s", refPlatform, part)
	}

	// 2) Os índices da plataforma ATIVA, para achar de onde extrair.
	p := parts.Get(part)
	disc := DiscoverPart(p)
	if len(disc.Indexes) == 0 {
		return res, fmt.Errorf("filelist: nenhum índice encontrado para %s na plataforma ativa", part)
	}
	dataDir, err := config.PartRoot("data", part)
	if err != nil {
		return res, err
	}

	// 3) Para cada caminho esperado: um índice que o tenha, e a extração (que pula
	// o que já existe, salvo force).
	//
	// O "já existe"  conferido no caminho NATIVO (com o infixo da plataforma),
	// que  o que a extrao escreve. Conferir no da referncia (com .win32) nunca
	// bateria para arquivo com token, e o skip regravaria toda vez.
	sort.Strings(want)
	for _, rel := range want {
		idx, zone, native := indexHolding(p, disc.Indexes, rel)
		if idx == nil {
			res.Missing++
			if len(res.MissingPaths) < 20 {
				res.MissingPaths = append(res.MissingPaths, rel)
			}
			continue
		}
		target := filepath.Join(dataDir, filepath.FromSlash(native))
		if !force {
			if _, err := os.Stat(target); err == nil {
				res.Skipped++
				continue
			}
		}
		if err := extractOneEntry(part, dataDir, zone, idx, native, force); err != nil {
			res.Missing++
			if len(res.MissingPaths) < 20 {
				res.MissingPaths = append(res.MissingPaths, rel+" => "+err.Error())
			}
			continue
		}
		res.Found++
		res.Written++
	}
	return res, nil
}

// referencePaths devolve os caminhos internos (relativos a data/<part>) que a
// plataforma de referência tem. A pasta filelist/ é a cópia dos ÍNDICES, não
// conteúdo: fica fora da lista.
func referencePaths(refPlatform, part string) []string {
	root := config.PlatformPartRoot(refPlatform, "data", part)
	if root == "" {
		return nil
	}
	var out []string
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d == nil || d.IsDir() {
			return nil
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if rel == "filelist" || strings.HasPrefix(rel, "filelist/") {
			return nil
		}
		out = append(out, rel)
		return nil
	})
	return out
}

// indexHolding acha o índice (e a zona) que contém o caminho interno, e
// devolve o caminho NATIVO da entrada (com o infixo da plataforma).
//
// A comparação é SEM o token de plataforma: a lista de referência (Steam) tem
// "title0.win32.imgb" e a instalação PS3 tem "title0.ps3.imgb" — é o MESMO
// arquivo com o infixo da plataforma. Sem tirar o token, nada casaria.
//
// O caminho devolvido é o do ÍNDICE (nativo): é ele que a extração usa para
// nomear o arquivo em data/<plataforma>/partN.
func indexHolding(p parts.Part, indexes []*core.FilelistIndex, rel string) (idx *core.FilelistIndex, zone, native string) {
	norm := stripPlatformToken(config.NormalizeInternalPath(rel))
	for _, cand := range indexes {
		if cand == nil || cand.Coll == nil || cand.Container == "" {
			continue
		}
		// Índice embutido sem a cadeia do pai não tem como ser gravado.
		if cand.Level > 0 && (cand.ParentIndex == nil || cand.IndexBin == "") {
			continue
		}
		zone := core.ZoneOfIndex(cand)
		for ci := range cand.Coll.Chunks {
			for ei := range cand.Coll.Chunks[ci].Entries {
				ep := core.FilelistDataPath(zone, fl.EntryPath(cand.Coll.Chunks[ci].Entries[ei].FileInfo))
				if stripPlatformToken(config.NormalizeInternalPath(ep)) == norm {
					return cand, zone, ep
				}
			}
		}
	}
	return nil, "", ""
}

// stripPlatformToken tira o segmento ".win32"/".ps3"/".x360" do caminho.
func stripPlatformToken(rel string) string {
	for _, tok := range []string{".win32", ".ps3", ".x360"} {
		rel = strings.ReplaceAll(rel, tok, ".")
	}
	return rel
}

// extractOneEntry extrai UMA entrada (caminho NATIVO, com o infixo da
// plataforma) para data/<plataforma>/partN.
//
// Vai direto ao white bin: as camadas de seleção (IndexEntries/Select) remontam
// o caminho com o idioma da árvore, e aqui o que interessa é só o arquivo.
func extractOneEntry(part, dataDir, zone string, idx *core.FilelistIndex, rel string, force bool) error {
	dst := filepath.Join(dataDir, filepath.FromSlash(rel))
	if !force {
		if _, err := os.Stat(dst); err == nil {
			return nil
		}
	}
	// O índice guarda o caminho SEM o prefixo de zona.
	entry := config.NormalizeInternalPath(rel)
	if zone != "" {
		entry = strings.TrimPrefix(entry, "zone/"+zone+"/")
	}
	raw, err := whitebin.ExtractBytes(idx.Container, entry, idx.Coll)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dst, raw, 0o644)
}
