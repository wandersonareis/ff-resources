package text

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"

	"ffresources/internal/families/white"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	loggingService "ffresources/internal/shared/logging"
)

// ScanTextUnits varre data/partN e devolve as UNIDADES de texto: arquivos
// .ztr soltos e containers .bin WPD que tenham um registro .ztr. Os arquivos
// do mesmo diretorio com o mesmo nome-base formam uma unidade.
//
// A pasta filelist/ fica de fora: os indices copies moram no grupo
// "Filelist" da arvore, nao em /data.
func ScanTextUnits(dataDir string, part parts.Part) ([]white.TextUnitSummary, error) {
	units, _, err := ScanDataDir(dataDir, part)
	if err != nil {
		return nil, err
	}
	out := make([]white.TextUnitSummary, 0, len(units))
	for _, u := range units {
		out = append(out, u.Summary(part.ID()))
	}
	return out, nil
}

// ScanDataDir varre data/partN UMA vez e devolve as UNIDADES de texto e os
// ARQUIVOS QUE NAO ENTRARAM EM NENHUMA UNIDADE (os "fora do escopo": imagem,
// script, indice... — o app nao os decodifica).
//
// A regra de unidade mora em um lugar so (ParseUnitFileName + BuildUnit +
// DetectContainer): quem quiser o inventario completo (a colecao de data)
// reaproveita esta varredura em vez de reescreve-la.
//
// Um arquivo de TEXTO sem primario "_us" (o "_ck" fora do catalogo) tambem
// fica fora do escopo: ele existe, mas nao e editavel — nao ha o que mostrar.
func ScanDataDir(dataDir string, part parts.Part) ([]*core.TextUnit, []string, error) {
	// dir -> base -> idioma -> arquivo
	byDir := map[string]map[string]map[string]core.UnitFile{}
	// todos os arquivos vistos (a varredura inteira), para saber o que sobrou
	// fora das unidades.
	allRels := make([]string, 0, 256)
	err := filepath.WalkDir(dataDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, rerr := filepath.Rel(dataDir, path)
		if rerr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == "filelist" {
				return fs.SkipDir
			}
			return nil
		}
		allRels = append(allRels, rel)
		dir, file := core.SplitRel(rel)
		base, lang := core.ParseUnitFileName(file)
		container, ok := core.DetectContainer(path, rel)
		if !ok {
			return nil
		}
		bases := byDir[dir]
		if bases == nil {
			bases = map[string]map[string]core.UnitFile{}
			byDir[dir] = bases
		}
		langs := bases[base]
		if langs == nil {
			langs = map[string]core.UnitFile{}
			bases[base] = langs
		}
		// Desempate: dois arquivos do mesmo idioma (o .ztr solto e o .bin
		// WPD) — o .ztr solto ganha.
		if prev, exists := langs[lang]; exists && prev.Container == "ztr" {
			return nil
		}
		langs[lang] = core.UnitFile{
			Rel:       rel,
			Container: container,
			Source:    core.UnitSource{Root: dataDir, Rel: rel},
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	units := make([]*core.TextUnit, 0, len(byDir))
	inUnit := make(map[string]bool, len(allRels))
	for dir, bases := range byDir {
		for base, files := range bases {
			id := core.UnitID(dir, base)
			u := core.BuildUnit(dir, base, files, part.EntryType(id), part.TextKind(id))
			if u.Primary == "" {
				loggingService.Warn("unidade de texto sem arquivo padrão ignorada")
				// A unidade ignorada NAO e "fora do escopo": escondemos os
				// arquivos dela do inventario de /data para nao aparecerem
				// como imagem/texto sem editor.
				for _, f := range files {
					inUnit[f.Rel] = true
				}
				continue
			}
			for _, f := range files {
				inUnit[f.Rel] = true
			}
			units = append(units, u)
		}
	}
	sort.Slice(units, func(i, j int) bool { return units[i].ID < units[j].ID })

	others := make([]string, 0, 16)
	for _, rel := range allRels {
		if !inUnit[rel] {
			others = append(others, rel)
		}
	}
	sort.Strings(others)
	return units, others, nil
}

// FillUnitVariant completa a METADATA das fontes da unidade com a sigla de
// áudio do índice quando ela veio inteira de data/ (o disco não carrega a
// variante). Não muda bytes nem cria diretório; o neutro continua legado.
func FillUnitVariant(part string, unit *core.TextUnit) {
	if unit == nil || core.UnitVariant(unit) != "" {
		return
	}
	idx := filelist.PartSources(parts.Get(part))
	if idx == nil {
		return
	}
	if unit.Sources == nil {
		unit.Sources = map[string]core.UnitFile{}
	}
	for lang, src := range idx.UnitsOf(unit.ID) {
		uf, ok := unit.Sources[lang]
		if !ok || uf.Source.Variant != "" {
			continue
		}
		uf.Source.Variant = src.Variant
		unit.Sources[lang] = uf
	}
}

// ResolveTextUnit resolve "<dir>/<base>" listando a pasta e casando
// "<base>_<lang>.ztr|.bin" + "<base>.ztr|.bin" — sem varrer a arvore
// inteira (e o que GetTextEntry/ApplyTextCollection usam).
//
// Só data/partN: os arquivos que o importador extraiu.
func ResolveTextUnit(dataDir string, p parts.Part, unitID string) (*core.TextUnit, error) {
	dir, base, err := core.UnitScope(unitID)
	if err != nil {
		return nil, err
	}
	return core.BuildResolvedUnit(unitID, dir, base, collectUnitFiles(dataDir, dir, base), p)
}

// ResolveUnit resolve "<dir>/<base>" com o WHITE BIN como reserva.
//
// Os arquivos vêm de data/partN quando estão lá (o caso normal: o
// importador extraiu os .ztr e os arquivos traduzidos) e do white bin
// quando não estão — o filelist tem TODOS os arquivos do jogo, data/partN
// tem só os extraídos.
func ResolveUnit(dataDir string, p parts.Part, id string) (*core.TextUnit, error) {
	return ResolveUnitLazy(dataDir, p, id, func() *core.SourceIndex { return filelist.PartSources(p) })
}

// ResolveUnitWithSources é o ResolveUnit com o índice de fontes injetado
// (o teste monta o seu).
func ResolveUnitWithSources(dataDir string, p parts.Part, src *core.SourceIndex, id string) (*core.TextUnit, error) {
	return ResolveUnitLazy(dataDir, p, id, func() *core.SourceIndex { return src })
}

// ResolveUnitLazy resolve a unidade: primeiro data/partN e, só se ela não
// estiver completa ali, o WHITE BIN.
//
// A fonte do white bin é preguiçosa: a árvore /data (que tem tudo em
// data/partN) não paga a montagem do índice de fontes.
func ResolveUnitLazy(dataDir string, p parts.Part, id string, sources func() *core.SourceIndex) (*core.TextUnit, error) {
	dir, base, err := core.UnitScope(id)
	if err != nil {
		return nil, err
	}
	files := collectUnitFiles(dataDir, dir, base)
	if u, err := core.BuildResolvedUnit(id, dir, base, files, p); err == nil {
		return u, nil
	}
	// A unidade não está completa em data/ (ou não existe): o white bin
	// completa — o filelist tem TODOS os arquivos do jogo.
	for lang, source := range sources().UnitsOf(core.UnitID(dir, base)) {
		if _, exists := files[lang]; exists {
			continue
		}
		files[lang] = core.UnitFile{
			Rel:       source.Rel,
			Container: core.ContainerOfExt(source.Rel),
			Source:    source,
		}
	}
	return core.BuildResolvedUnit(id, dir, base, files, p)
}

// collectUnitFiles coleta os arquivos da unidade que estão em data/partN.
func collectUnitFiles(dataDir, dir, base string) map[string]core.UnitFile {
	files := map[string]core.UnitFile{}
	absDir := filepath.Join(dataDir, filepath.FromSlash(dir))
	entries, err := os.ReadDir(absDir)
	if err != nil {
		return files
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		fileBase, lang := core.ParseUnitFileName(e.Name())
		if fileBase != base {
			continue
		}
		rel := path.Join(dir, e.Name())
		container, ok := core.DetectContainer(filepath.Join(absDir, e.Name()), rel)
		if !ok {
			continue
		}
		// Desempate: dois arquivos do mesmo idioma (o .ztr solto e o .bin
		// WPD) — o .ztr solto ganha.
		if prev, exists := files[lang]; exists && prev.Container == "ztr" {
			continue
		}
		files[lang] = core.UnitFile{
			Rel:       rel,
			Container: container,
			Source:    core.UnitSource{Root: dataDir, Rel: rel},
		}
	}
	return files
}
