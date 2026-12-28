package filelist

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	fl "ffresources/internal/families/white/codecs/filelist"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	logging "ffresources/internal/shared/logging"
)

// PartDiscovery é o resultado da descoberta dos índices de uma part: as
// raízes (com o desempate já aplicado) e a cadeia de índices (disco +
// embutidos).
type PartDiscovery struct {
	Roots   []common.FilelistRoot
	Indexes []*core.FilelistIndex
}

// DiscoverPart descobre os índices da part: os que estão em DISCO (a pasta do
// jogo e a cópia extraída em data/partN/filelist) e os EMBUTIDOS dentro dos
// white bins (a cadeia do FF13: índice global → índice de zona → ...).
//
// Quando o mesmo índice existe em mais de um lugar, fica UM só (D4): vence a
// cópia da pasta de dados da part, depois a que tem white bin par, depois o
// caminho mais curto (empate: ordem alfabética).
func DiscoverPart(env *common.Env, p parts.Part) PartDiscovery {
	return DiscoverPartWith(env, p, liveFilelistLoader{part: p.ID()})
}

// DiscoverPartWith é DiscoverPart com a origem das coleções injetada. A
// descoberta de backup usa este ponto para montar a cadeia a partir dos .bak,
// sem contaminar os caches do filelist vivo.
func DiscoverPartWith(env *common.Env, p parts.Part, loader filelistLoader) PartDiscovery {
	return discoverPart(env, p, loader, "")
}

// DiscoverPartAt é DiscoverPart sobre uma instalação EXPLÍCITA (raiz do jogo
// informada, sem depender da plataforma ativa nem da config): índices só do
// disco daquela instalação, sem a cópia em data/. É o ponto do gerador da
// lista congelada do populate, que indexa instalações de outras
// plataformas sem trocar a plataforma ativa do app.
func DiscoverPartAt(env *common.Env, p parts.Part, gameRoot string) PartDiscovery {
	return discoverPart(env, p, liveFilelistLoader{part: p.ID()}, gameRoot)
}

// DiscoverPartForPlatform é DiscoverPart sobre a instalação configurada de
// uma plataforma EXPLÍCITA (sem trocar a plataforma ativa do processo): o
// marcador de disco e a resolução de discos usam aquela plataforma.
func DiscoverPartForPlatform(env *common.Env, p parts.Part, platform common.Platform) PartDiscovery {
	return discoverPartFor(env, p, liveFilelistLoader{part: p.ID()}, "", platform)
}

func discoverPart(env *common.Env, p parts.Part, loader filelistLoader, gameRoot string) PartDiscovery {
	return discoverPartFor(env, p, loader, gameRoot, env.Platform())
}

func discoverPartFor(env *common.Env, p parts.Part, loader filelistLoader, gameRoot string, platform common.Platform) PartDiscovery {
	root := strings.TrimSpace(gameRoot)
	explicit := root != ""
	if root == "" {
		root = env.GameRootFor(p.ID(), platform.String())
	}
	disk := listDiskRootsFor(env, p, root, !explicit, platform)
	var indexes []*core.FilelistIndex
	if root != "" {
		_, bins := scanPartFilesFor(p, root, platform)
		indexes = DiscoverFilelistsWith(env, p, disk, bins, loader)
	}

	byName := map[string]common.FilelistRoot{}
	put := func(r common.FilelistRoot) {
		key := strings.ToLower(r.Name)
		if old, ok := byName[key]; ok {
			if BetterRoot(r, old, p) {
				byName[key] = r
			}
			return
		}
		byName[key] = r
	}
	for _, r := range disk {
		put(r)
	}
	for _, idx := range indexes {
		if idx.Level == 0 {
			continue
		}
		name := filepath.Base(filepath.ToSlash(idx.Virtual))
		put(common.FilelistRoot{
			Name:      name,
			Path:      idx.Path,
			Part:      p.ID(),
			SourceDir: p.DataDirName(),
			Source:    common.SourceOf(name),
			Entries:   idx.Coll.FileCount(),
			WhiteBin:  idx.Container,
			Group:     common.GroupZone,
			Zone:      common.ZoneIDOf(name),
			Language:  p.LanguageOf(name, env.Platform()),
			Variant:   p.SiglaOf(name, env.Platform()),
			Kind:      common.KindEmbedded,
		})
	}

	out := make([]common.FilelistRoot, 0, len(byName))
	for _, r := range byName {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Group != out[j].Group {
			return out[i].Group < out[j].Group
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return PartDiscovery{Roots: out, Indexes: indexes}
}

// BetterRoot decide qual das DUAS cópias do mesmo índice vence (D4):
//
//  1. a pasta de dados da part (white_data/alba_data/weiss_data) vence a
//     cópia extraída pelo app (data/partN);
//  2. o índice com white bin par vence o sem par;
//  3. caminho mais curto; no empate, caminho em ordem alfabética.
func BetterRoot(candidate, current common.FilelistRoot, p parts.Part) bool {
	if candidate.Common != current.Common {
		return !candidate.Common
	}
	inDataDir := func(r common.FilelistRoot) bool { return r.SourceDir == p.DataDirName() }
	if inDataDir(candidate) != inDataDir(current) {
		return inDataDir(candidate)
	}
	if (candidate.WhiteBin != "") != (current.WhiteBin != "") {
		return candidate.WhiteBin != ""
	}
	if len(candidate.Path) != len(current.Path) {
		return len(candidate.Path) < len(current.Path)
	}
	return strings.ToLower(candidate.Path) < strings.ToLower(current.Path)
}

func discosDaRaizFor(part, root string, platform common.Platform) []string {
	if d := config.ResolveDiscosFor(part, root, platform); len(d) > 0 {
		return d
	}
	if strings.TrimSpace(root) == "" {
		return nil
	}
	return []string{root}
}

func ListDiskRoots(env *common.Env, p parts.Part) []common.FilelistRoot {
	return ListDiskRootsAt(env, p, env.GameRoot(p.ID()), true)
}

// ListDiskRootsAt é ListDiskRoots sobre uma raiz de instalação explícita.
// includeDataCopy liga a cópia extraída em data/<plataforma>/partN (só tem
// sentido na plataforma ativa; o gerador de listas passa false para a
// descoberta refletir apenas a instalação informada).
func ListDiskRootsAt(env *common.Env, p parts.Part, gameRoot string, includeDataCopy bool) []common.FilelistRoot {
	return listDiskRootsFor(env, p, gameRoot, includeDataCopy, env.Platform())
}

// ListDiskRootsForPlatform é ListDiskRootsAt resolvendo os discos pelo
// marcador de uma plataforma EXPLÍCITA.
func ListDiskRootsForPlatform(env *common.Env, p parts.Part, gameRoot string, platform common.Platform, includeDataCopy bool) []common.FilelistRoot {
	return listDiskRootsFor(env, p, gameRoot, includeDataCopy, platform)
}

func listDiskRootsFor(env *common.Env, p parts.Part, gameRoot string, includeDataCopy bool, platform common.Platform) []common.FilelistRoot {
	dirs := make([]string, 0, 8)
	commonDirs := map[string]bool{}
	// A raiz pode ser um disco nico ou a pasta que CONTM os discos: nos dois
	// casos todos os diretrios de jogo entram, para a varredura no perder
	// zonas que s existem em um dos discos.
	if root := strings.TrimSpace(gameRoot); root != "" {
		for _, disc := range discosDaRaizFor(p.ID(), root, platform) {
			base := p.DataDir(disc)
			for _, sub := range p.FilelistDirs() {
				dirs = append(dirs, filepath.Join(base, filepath.FromSlash(sub)))
			}
		}
	}
	if includeDataCopy {
		// data/<plataforma>/partN primeiro; data/common/partN como complemento.
		if data := env.PlatformPartRoot(platform.String(), "data", p.ID()); data != "" {
			dirs = append(dirs, data)
		}
		if commonDir := env.PlatformCommonPartRoot(platform, p.ID()); commonDir != "" {
			dirs = append(dirs, commonDir)
			commonDirs[strings.ToLower(filepath.Clean(commonDir))] = true
		}
	}

	seen := map[string]bool{}
	out := make([]common.FilelistRoot, 0)
	for _, dir := range dirs {
		_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d == nil || d.IsDir() {
				return nil
			}
			name := strings.ToLower(d.Name())
			if !IsFilelistName(name) {
				return nil
			}
			// Índice conhecido que só carrega a key do DLC: descarta antes
			// de abrir/parsear (a lista está em keyOnlyFilelists).
			if IsKnownKeyOnlyFilelist(d.Name()) {
				return nil
			}
			clean := filepath.Clean(path)
			if seen[clean] {
				return nil
			}
			seen[clean] = true
			coll, cerr := LoadFilelist(env, clean, p.ID())
			if cerr != nil {
				return nil
			}
			group := FilelistGroup(clean)
			root := common.FilelistRoot{
				Name:      d.Name(),
				Path:      clean,
				Part:      p.ID(),
				SourceDir: SourceDirOf(env, p, clean),
				Source:    common.SourceOf(d.Name()),
				Entries:   coll.FileCount(),
				WhiteBin:  PairOnDisk(p, clean),
				Group:     group,
				Language:  p.LanguageOf(d.Name(), env.Platform()),
				Variant:   p.SiglaOf(d.Name(), env.Platform()),
				Kind:      common.KindDisk,
				Common:    commonDirs[strings.ToLower(filepath.Clean(dir))],
			}
			if group == common.GroupZone {
				root.Zone = common.ZoneIDOf(d.Name())
			}
			out = append(out, root)
			return nil
		})
	}
	return out
}

// SourceDirOf diz onde a cópia do índice mora: a pasta de dados da part
// (white_data/alba_data/weiss_data) ou a cópia extraída pelo app
// (data/partN). É o "sourceDir" do DTO.
// SourceDirOf diz onde a cópia do índice mora: a pasta de dados da part
// (white_data/alba_data/weiss_data) ou a cópia extraída pelo app (data/...).
// É o "sourceDir" do DTO.
//
// Em instalação multi-disco o rótulo carrega o disco ("white_data [Disc 2]")
// quando a pasta raiz tem mais de um filho-jogo — é o que permite o usuário
// saber de qual disco veio cada zona.
func SourceDirOf(env *common.Env, p parts.Part, path string) string {
	if root := env.GameRoot(p.ID()); root != "" {
		discos := config.ResolveDiscosFor(p.ID(), root, env.Platform())
		prefix := ""
		if len(discos) > 1 {
			prefix = " [" + discBase(root, path, discos) + "]"
		}
		for _, disc := range discos {
			base := p.DataDir(disc)
			if base == "" {
				continue
			}
			if rel, err := filepath.Rel(base, path); err == nil && !strings.HasPrefix(rel, "..") {
				return p.DataDirName() + prefix
			}
		}
	}
	return common.AppDataDir(env.Platform(), p.ID())
}

// discBase devolve o nome da pasta do disco que contém o caminho.
func discBase(root, path string, discos []string) string {
	for _, disc := range discos {
		if isUnder(path, disc) {
			return filepath.Base(disc)
		}
	}
	return filepath.Base(root)
}

// isUnder diz se path está dentro de dir.
func isUnder(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && !strings.HasPrefix(rel, "..")
}

// FilelistGroup classifica o índice pela pasta onde mora: "zone" para os de
// zona (filelist/zone/...), vazio para os globais.
func FilelistGroup(path string) string {
	if strings.EqualFold(filepath.Base(filepath.Dir(path)), "zone") {
		return common.GroupZone
	}
	return ""
}

// BaseName devolve o último segmento de um caminho indexado (aceita "/" e
// "\" como separadores, sem mexer no casing).
func BaseName(path string) string {
	if i := strings.LastIndexAny(path, "/\\"); i >= 0 {
		return path[i+1:]
	}
	return path
}

// PairOnDisk devolve o white bin irmão (mesma chave de par) numa pasta já
// conhecida, ou "" quando ele não existe no disco.
func PairOnDisk(p parts.Part, filelistPath string) string {
	key, ok := p.PairKey(filepath.Base(filelistPath))
	if !ok {
		return ""
	}
	entries, err := os.ReadDir(filepath.Dir(filelistPath))
	if err != nil {
		return ""
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		k, ok := p.PairKey(e.Name())
		if ok && k == key && IsWhiteBinName(e.Name()) {
			return filepath.Join(filepath.Dir(filelistPath), e.Name())
		}
	}
	return ""
}

// IsFilelistName aceita so os indices de verdade: `filelist...bin` (nao
// `.bin2`, nao `.json` e nao `filelist.info.bin`).
func IsFilelistName(name string) bool {
	n := strings.ToLower(name)
	return strings.HasPrefix(n, "filelist") &&
		strings.HasSuffix(n, ".bin") &&
		!strings.HasSuffix(n, ".bin2") &&
		!strings.Contains(n, ".info.")
}

// IsWhiteBinName diz se o nome é de um white bin (o container de arquivos).
// PS3 usa .sdat para o script bin (white_scru.ps3.sdat).
func IsWhiteBinName(name string) bool {
	n := strings.ToLower(name)
	if !strings.HasPrefix(n, "white") {
		return false
	}
	if strings.HasSuffix(n, ".bin2") {
		return false
	}
	return strings.HasSuffix(n, ".bin") || strings.HasSuffix(n, ".sdat")
}

// ScanPartFiles varre a pasta de dados da part e devolve os arquivos em disco
// indexados pela CHAVE do par: filelists (filelist*.bin) e white bins.
// ScanPartFiles varre os arquivos da part indexados pela CHAVE do par.
//
// A raiz pode ser um disco único ou a pasta que CONTÉM os discos: nos dois
// casos TODOS os diretórios de jogo entram. Sem isso, um bin que só existe no
// disco 3 nunca apareceria — e o par dele ficaria "sem par".
func ScanPartFiles(env *common.Env, p parts.Part) (filelists map[string]string, bins map[string]string) {
	return ScanPartFilesAt(env, p, env.GameRoot(p.ID()))
}

// ScanPartFilesAt é ScanPartFiles sobre uma raiz de instalação explícita
// (ver DiscoverPartAt).
func ScanPartFilesAt(env *common.Env, p parts.Part, gameRoot string) (filelists map[string]string, bins map[string]string) {
	return scanPartFilesFor(p, gameRoot, env.Platform())
}

// ScanPartFilesForPlatform é ScanPartFilesAt resolvendo os discos pelo
// marcador de uma plataforma EXPLÍCITA.
func ScanPartFilesForPlatform(p parts.Part, gameRoot string, platform common.Platform) (filelists map[string]string, bins map[string]string) {
	return scanPartFilesFor(p, gameRoot, platform)
}

func scanPartFilesFor(p parts.Part, gameRoot string, platform common.Platform) (filelists map[string]string, bins map[string]string) {
	filelists = map[string]string{}
	bins = map[string]string{}
	root := strings.TrimSpace(gameRoot)
	if root == "" {
		return filelists, bins
	}
	for _, disc := range discosDaRaizFor(p.ID(), root, platform) {
		scanPartFilesIn(p, p.DataDir(disc), filelists, bins)
	}
	return filelists, bins
}

// scanPartFilesIn varre UMA pasta de dados e acumula nos mapas.
func scanPartFilesIn(p parts.Part, base string, filelists, bins map[string]string) {
	if base == "" {
		return
	}
	_ = filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d == nil || d.IsDir() {
			return nil
		}
		name := strings.ToLower(d.Name())
		if !(strings.HasSuffix(name, ".bin") || strings.HasSuffix(name, ".sdat")) ||
			strings.HasSuffix(name, ".bin2") {
			return nil
		}
		// Bins auxiliares de imagem do XIII-2 X360 não são alvo de filelist.
		if strings.Contains(name, "imgdat_") {
			return nil
		}
		key, ok := p.PairKey(name)
		if !ok {
			return nil
		}
		if IsFilelistName(name) {
			filelists[key] = path
			return nil
		}
		if IsWhiteBinName(name) {
			// `white_zXXXu_img2.win32.bin` (2º arquivo) colapsa na MESMA
			// chave do bin principal pelo PairKey; o bin que o índice
			// descreve é o `..._img.win32.bin`. Não deixar o `_img2`
			// sobrescrever o principal (senão a extração lê o bin errado).
			if _, exists := bins[key]; !exists || !strings.Contains(name, "_img2") {
				bins[key] = path
			}
		}
		return nil
	})
}

// CheckFilelistPairs varre os arquivos da part e registra como ERRO todo
// white bin que não tem filelist (nem no disco, nem embutido em outro índice)
// e todo filelist que não tem white bin par.
//
// A cadeia de índices do FF13 é: filelistu (disco) -> zone/filelist_z000u
// (embutido no white_imgu) -> ... Cada índice embutido é extraído do container
// e lido para descobrir o próximo nível.
// CheckFilelistPairs varre os arquivos da part e registra como ERRO todo
// white bin que não tem filelist (nem no disco, nem embutido em outro índice)
// e todo filelist que não tem white bin par.
//
// A cobertura considera TODOS os índices descobertos — inclusive os de nível
// 0 (disco). Não é detalhe: os filelists de ZONA do part1 ficam na cópia
// extraída em `data/<plataforma>/part1/filelist/` e só existem como
// EMBUTIDOS dentro do jogo; `ScanPartFiles` varre a instalação e não os
// alcança. Pular o nível 0 fazia exatamente esses 30 bins serem acusados
// como "sem par".
func CheckFilelistPairs(env *common.Env, p parts.Part, indexes []*core.FilelistIndex) {
	filelists, bins := ScanPartFiles(env, p)
	if len(filelists) == 0 && len(bins) == 0 {
		return
	}

	// Chaves cobertas por algum índice: em disco (jogo E cópia em data/),
	// mais os embutidos descobertos.
	keys := map[string]bool{}
	for key := range filelists {
		keys[key] = true
	}
	for _, idx := range indexes {
		if key, ok := p.PairKey(filepath.Base(idx.Virtual)); ok {
			keys[key] = true
		}
	}

	for key := range bins {
		if !keys[key] {
			logging.Error("filelist: white bin sem par (nao ha filelist no disco nem indice embutido)")
		}
	}
	for key := range filelists {
		if _, ok := bins[key]; !ok {
			logging.Error("filelist: indice sem white bin par")
		}
	}
}

// InvalidateFilelistCaches limpa o cache de coleções em disco. Usado quando a
// plataforma ativa muda (os mesmos nomes de arquivo apontam para outros dados).
func InvalidateFilelistCaches(env *common.Env) {
	if env != nil {
		env.ResetStores()
	}
}

// LoadFilelist lê (com cache por caminho) um índice em disco.
func LoadFilelist(env *common.Env, path, part string) (*fl.Collection, error) {
	clean := filepath.Clean(path)
	st := stateFor(env)
	st.filelistMu.Lock()
	defer st.filelistMu.Unlock()
	if c, ok := st.filelistCache[clean]; ok {
		return c, nil
	}
	raw, err := os.ReadFile(clean)
	if err != nil {
		return nil, err
	}
	c, err := fl.Parse(raw, parts.Get(part).GameCode())
	if err != nil {
		return nil, err
	}
	st.filelistCache[clean] = c
	return c, nil
}
