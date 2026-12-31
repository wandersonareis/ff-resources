package filelist

// LEITURA DE UMA UNIDADE DE TEXTO A PARTIR DO FILELIST.
//
// A árvore Filelist e a árvore /data são FONTES diferentes: o filelist é o
// dado validado do jogo (índice + white bin); /data é a extração, que pode
// estar velha, incompleta ou corrompida. Quando a folha veio do filelist, a
// unidade é montada com as entradas do PRÓPRIO índice — nunca com o que está
// em data/partN.

import (
	"ffresources/internal/families/white/profile/common"
	"fmt"
	"path/filepath"
	"sort"

	fl "ffresources/internal/families/white/codecs/filelist"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
)

// ResolveFilelistTextUnit monta a unidade a partir do índice `root` (caminho
// em disco, "pai#virtual" ou "zone:z000"). `unitID` é o id da unidade
// ("<dir>/<base>"); `indexPath` é o caminho clicado e só serve de preferência
// quando o índice repete o mesmo idioma em mais de uma entrada.
func ResolveFilelistTextUnit(env *common.Env, part, root, indexPath, unitID string) (*core.TextUnit, error) {
	p := parts.Get(part)
	idx, zone, err := ResolveFilelistIndex(env, p, root)
	if err != nil {
		return nil, err
	}
	if idx == nil || idx.Coll == nil {
		return nil, fmt.Errorf("filelist: índice não carregado (%s)", root)
	}
	if idx.Container == "" {
		return nil, fmt.Errorf("filelist: índice sem white bin (%s)", root)
	}
	dir, base, err := core.UnitScope(unitID)
	if err != nil {
		return nil, err
	}

	files := map[string]core.UnitFile{}
	preferred := normalizeInsertRel(indexPath)
	variant := core.IndexVariant(env, p, idx)
	for ci := range idx.Coll.Chunks {
		for ei := range idx.Coll.Chunks[ci].Entries {
			entryPath := fl.EntryPath(idx.Coll.Chunks[ci].Entries[ei].FileInfo)
			dataPath := core.FilelistDataPath(zone, entryPath)
			id, lang, ok := core.FilelistUnitID(dataPath)
			if !ok || id != unitID {
				continue
			}
			// O primeiro de cada idioma vence; o caminho clicado tem
			// precedência quando o índice repete a mesma língua.
			if _, exists := files[lang]; exists &&
				(preferred == "" || normalizeInsertRel(entryPath) != preferred) {
				continue
			}
			files[lang] = core.UnitFile{
				Rel:       dataPath,
				Container: core.ContainerOfExt(entryPath),
				Source: core.UnitSource{
					Rel:     dataPath,
					Bin:     idx.Container,
					Coll:    idx.Coll,
					VPath:   entryPath,
					Variant: variant,
				},
			}
		}
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("filelist: unidade %s não encontrada em %s", unitID, root)
	}
	// O filelist é uma fonte de CONSULTA e não pode ficar refém do source da
	// config: se a unidade não tem o source, abrimos com o idioma clicado (ou
	// o primeiro disponível) e o editor a trata como referência.
	source := env.DefaultLanguage()
	if _, ok := files[source]; !ok {
		_, clicked := core.ParseUnitFileName(filepath.Base(normalizeInsertRel(indexPath)))
		if _, ok := files[clicked]; ok && clicked != "" {
			source = clicked
		} else {
			langs := make([]string, 0, len(files))
			for lang := range files {
				if lang != "" {
					langs = append(langs, lang)
				}
			}
			sort.Strings(langs)
			if len(langs) > 0 {
				source = langs[0]
			}
		}
	}
	u := core.BuildUnitSource(dir, base, files, "", p.TextKind(unitID), source)
	if u.Primary == "" {
		return nil, fmt.Errorf("filelist: unidade %s sem arquivo _%s", unitID, source)
	}
	return u, nil
}
