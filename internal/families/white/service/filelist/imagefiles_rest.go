package filelist

import (
	"ffresources/internal/families/white/profile/common"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	fl "ffresources/internal/families/white/codecs/filelist"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
)

// ResolveRelFile procura um caminho relativo a data/partN no disco e, por
// fim, no white bin. A preferência MODS/DATA segue a flag enableMods (ligada =
// tradução primeiro): é ela que faz uma imagem importada em mods/ ser servida.
func ResolveRelFile(env *common.Env, part, rel string) (core.ImageFile, bool) {
	return ResolveRelFileVariant(env, part, rel, "")
}

// ResolveRelFileVariant é o ResolveRelFile com a variante de áudio da ref: a
// raiz da variante vence e o neutro entra só como LEITURA de legado.
func ResolveRelFileVariant(env *common.Env, part, rel, variant string) (core.ImageFile, bool) {
	part = common.NormalizePartID(part)
	rel = core.NormalizeImageRel(rel)
	if rel == "" {
		return core.ImageFile{}, false
	}
	modsFirst := env.EnableModsEnabled()
	resolveMods := func() (core.ImageFile, bool) {
		return ResolveModsRel(env, part, rel, variant)
	}
	if modsFirst {
		if f, ok := resolveMods(); ok {
			return f, true
		}
	}
	if f, ok := ResolveDiskRel(env, part, "data", rel); ok {
		return f, true
	}
	if !modsFirst {
		if f, ok := resolveMods(); ok {
			return f, true
		}
	}
	if f, ok := ImageFileIndexFor(env, parts.Get(part))[rel]; ok && f.Exists() {
		return f, true
	}
	return core.ImageFile{}, false
}

// ResolveRelFilePristine resolve SÓ data/ (e o white bin): é o lado
// "original" usado para decidir se uma cópia em mods/ realmente difere.
func ResolveRelFilePristine(env *common.Env, part, rel string) (core.ImageFile, bool) {
	part = common.NormalizePartID(part)
	rel = core.NormalizeImageRel(rel)
	if rel == "" {
		return core.ImageFile{}, false
	}
	if f, ok := ResolveDiskRel(env, part, "data", rel); ok {
		return f, true
	}
	if f, ok := ImageFileIndexFor(env, parts.Get(part))[rel]; ok && f.Exists() {
		return f, true
	}
	return core.ImageFile{}, false
}

// ResolveModsRel resolve um caminho interno em mods/ pela precedência da ref
// (modsReadCandidates): a variante dela; para uma ref neutra, todas as siglas
// de áudio REAIS da part (descobertas) e o neutro como leitura de legado. Não
// cria diretório.
func ResolveModsRel(env *common.Env, part, rel, variant string) (core.ImageFile, bool) {
	part = common.NormalizePartID(part)
	rel = core.NormalizeImageRel(rel)
	if rel == "" {
		return core.ImageFile{}, false
	}
	for _, v := range modsReadCandidates(env, part, variant) {
		if f, ok := core.ResolveDiskRelVariant(env, part, "mods", rel, v); ok {
			return f, true
		}
	}
	return core.ImageFile{}, false
}

// modsReadCandidates são as raízes de mods a consultar para uma ref, em ordem
// de precedência:
//
//   - variante explícita: ela e o neutro (LEITURA de legado);
//   - ref NEUTRA: todas as siglas de áudio reais da part (AudioVariants —
//     descoberta, não só a convenção) e o neutro por último.
//
// A árvore /data não é separada por áudio (a ref dela nasce sem variante), mas
// o import grava em mods/<part>_<sigla>. Consultar as siglas reais (u antes de
// c, a antes de v; consoles regionais podem ter um áudio só ou siglas e/j) faz
// o nó de /data servir a imagem importada em vez do pristine de data/.
func modsReadCandidates(env *common.Env, part, variant string) []string {
	out := []string{}
	seen := map[string]bool{}
	add := func(v string) {
		if seen[v] {
			return
		}
		seen[v] = true
		out = append(out, v)
	}
	switch v, err := core.NormalizeImageVariant(env, part, variant); {
	case err != nil:
		// Variante inválida: mesmo fallback de antes, só o neutro.
		add("")
	case v != "":
		add(v)
		add("")
	default:
		for _, sigla := range AudioVariants(env, part) {
			add(sigla)
		}
		add("")
	}
	return out
}

// ResolveDiskRel resolve um caminho interno dentro de um escopo (data/mods).
// Em data/ a plataforma ativa vem primeiro e data/common é o complemento;
// mods/ continua só a raiz da plataforma. Não cria diretório: é caminho de
// leitura.
func ResolveDiskRel(env *common.Env, part, scope, rel string) (core.ImageFile, bool) {
	var dirs []string
	if scope == "data" {
		dirs = env.DataReadRoots(part)
	} else if dir := env.PlatformPartRoot(env.Platform().String(), scope, part); dir != "" {
		dirs = []string{dir}
	}
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		disk := filepath.Join(dir, filepath.FromSlash(rel))
		if st, serr := os.Stat(disk); serr == nil && !st.IsDir() {
			return core.ImageFile{Part: part, Rel: rel, Disk: disk}, true
		}
	}
	return core.ImageFile{}, false
}

// ResolveImageFile resolve a tabela/arquivo da ref.
//
// Para uma ref vinda do FILELIST a base é o próprio índice/white bin: mods é
// só overlay (quando "Exibir mods" está ligado) e data/ NUNCA entra. É isso
// que faz o navegador de filelist mostrar o que está no filelist — inclusive
// o que foi inserido — enquanto /data continua mostrando o extraído.
func ResolveImageFile(env *common.Env, part string, r core.ImageRef) (core.ImageFile, error) {
	part = common.NormalizePartID(part)
	// Ref de "apontar e extrair" (menu nativo): os bytes são os do arquivo
	// apontado, onde quer que ele esteja — sem passar pelas raízes canônicas.
	if disk := strings.TrimSpace(r.Disk); disk != "" {
		if st, err := os.Stat(disk); err == nil && !st.IsDir() {
			return core.ImageFile{Part: part, Rel: r.Path, Disk: disk}, nil
		}
		return core.ImageFile{}, fmt.Errorf("imagem: arquivo apontado não encontrado: %s", disk)
	}
	if r.Source == "filelist" && r.Root != "" {
		p := parts.Get(part)
		idx, zone, err := ResolveFilelistIndex(env, p, r.Root)
		if err == nil {
			rel := core.FilelistDataPath(zone, r.Path)
			// Mods continua sendo overlay opcional (a flag da config). A
			// variante da ref vence; o neutro é fallback para arquivos legados.
			if env.EnableModsEnabled() {
				if f, ok := ResolveModsRel(env, part, rel, r.Variant); ok {
					return f, nil
				}
			}
			if idx.Container != "" && idx.Coll != nil {
				return core.ImageFile{
					Part:  part,
					Rel:   rel,
					Bin:   idx.Container,
					Coll:  idx.Coll,
					VPath: r.Path,
				}, nil
			}
			// Índice sem white bin (cópia extraída sem o jogo): cai no
			// resolver normal, que ainda pode achar mods/data.
			if f, ok := ResolveRelFile(env, part, rel); ok {
				return f, nil
			}
			return core.ImageFile{}, fmt.Errorf("imagem: arquivo não encontrado no índice (%s)", r.Path)
		}
	}
	if f, ok := ResolveRelFileVariant(env, part, r.Path, r.Variant); ok {
		return f, nil
	}
	return core.ImageFile{}, fmt.Errorf("imagem: arquivo não encontrado: %s", r.Path)
}

// ResolveImagePayload resolve o .imgb pareado com a tabela.
//
// Numa ref de FILELIST o payload é procurado no MESMO índice/container
// primeiro (é onde a inserção grava); mods continua como overlay opcional.
func ResolveImagePayload(env *common.Env, part string, r core.ImageRef, tableRel string) (core.ImageFile, error) {
	part = common.NormalizePartID(part)
	pairRel := r.Payload
	if pairRel == "" {
		pairRel = core.ImagePairPath(tableRel)
	}
	pairRel = core.NormalizeImageRel(pairRel)
	// Payload do arquivo apontado: o .imgb irmão da tabela no disco. Sem
	// irmão, cai no resolvedor canônico abaixo (mods/data).
	if disk := strings.TrimSpace(r.Disk); disk != "" {
		sibling := filepath.FromSlash(core.ImagePairPath(filepath.ToSlash(disk)))
		if st, err := os.Stat(sibling); err == nil && !st.IsDir() {
			return core.ImageFile{Part: part, Rel: pairRel, Disk: sibling}, nil
		}
	}
	if r.Source == "filelist" && r.Root != "" {
		if env.EnableModsEnabled() {
			if f, ok := ResolveModsRel(env, part, pairRel, r.Variant); ok {
				return f, nil
			}
		}
		if idx, zone, err := ResolveFilelistIndex(env, parts.Get(part), r.Root); err == nil &&
			idx.Container != "" && idx.Coll != nil {
			if vpath, ok := indexVirtualPathForRel(idx, zone, pairRel); ok {
				return core.ImageFile{
					Part:  part,
					Rel:   pairRel,
					Bin:   idx.Container,
					Coll:  idx.Coll,
					VPath: vpath,
				}, nil
			}
		}
		// Payload declarado em OUTRO índice (ex.: tabela numa zona e o .imgb
		// no índice global): procura em todos os filelists antes de cair no
		// resolver data/mods.
		if f, ok := ImageFileIndexFor(env, parts.Get(part))[pairRel]; ok && f.Exists() {
			return f, nil
		}
	}
	if f, ok := ResolveRelFileVariant(env, part, pairRel, r.Variant); ok {
		return f, nil
	}
	return core.ImageFile{}, fmt.Errorf("imagem: binário .imgb não encontrado (%s)", pairRel)
}

// indexVirtualPathForRel procura, no índice, o caminho cujo data-path
// (com o prefixo de zona) casa com rel. Devolve o caminho ORIGINAL do índice.
func indexVirtualPathForRel(idx *core.FilelistIndex, zone, rel string) (string, bool) {
	if idx == nil || idx.Coll == nil {
		return "", false
	}
	want := core.NormalizeImageRel(rel)
	if want == "" {
		return "", false
	}
	for ci := range idx.Coll.Chunks {
		for ei := range idx.Coll.Chunks[ci].Entries {
			entryPath := fl.EntryPath(idx.Coll.Chunks[ci].Entries[ei].FileInfo)
			if core.NormalizeImageRel(core.FilelistDataPath(zone, entryPath)) == want {
				return entryPath, true
			}
		}
	}
	return "", false
}
