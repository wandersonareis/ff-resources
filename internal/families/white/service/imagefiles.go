package service

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	fl "ffresources/internal/families/white/codecs/filelist"
	"ffresources/internal/families/white/codecs/whitebin"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
)

// ImageRef é a identidade estável de uma imagem/container. É serializada em
// base64url para o frontend devolver ao backend sem conhecer o layout.
type ImageRef struct {
	Source   string `json:"s"`           // data | filelist
	Root     string `json:"r,omitempty"` // raiz do filelist
	Path     string `json:"p"`           // tabela/arquivo (caminho interno ou relativo a data/partN)
	Entry    string `json:"e,omitempty"` // registro no container ("" = container/arquivo direto)
	Payload  string `json:"b,omitempty"` // .imgb pareado, quando conhecido
	Platform string `json:"f,omitempty"` // win32 | ps3 | x360
	// Variant é a sigla real do filelist de áudio (u/c/a/v). Vazio = neutro
	// (caminho legado <part>). A variante acompanha a ref para que export e
	// import gravem no diretório certo sem o frontend reinterpretar a ref.
	Variant string `json:"v,omitempty"`
}

func EncodeImageRef(r ImageRef) string {
	b, _ := json.Marshal(r)
	return base64.RawURLEncoding.EncodeToString(b)
}

func DecodeImageRef(s string) (ImageRef, error) {
	var r ImageRef
	b, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil {
		return r, fmt.Errorf("imagem: referência inválida")
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return r, fmt.Errorf("imagem: referência inválida")
	}
	if r.Path == "" {
		return r, fmt.Errorf("imagem: referência sem caminho")
	}
	if r.Source == "" {
		r.Source = "data"
	}
	return r, nil
}

// normalizeImageVariant valida a sigla de áudio de uma imagem. Vazio/neutro é
// o caminho legado; u/c (part1/2) e a/v (part3) são as siglas reais.
func normalizeImageVariant(part, variant string) (string, error) {
	part = config.NormalizePart(part)
	v := strings.ToLower(strings.TrimSpace(variant))
	if v == "" || v == sourceNeutral {
		return "", nil
	}
	for _, sigla := range parts.Get(part).Siglas() {
		if v == sigla {
			return v, nil
		}
	}
	return "", fmt.Errorf("variante de áudio inválida para %s: %q", part, variant)
}

// imageVariantOfRef devolve a variante válida da ref ("" = neutro). Refs
// antigas, sem o campo, continuam neutras.
func imageVariantOfRef(part string, r ImageRef) string {
	v, err := normalizeImageVariant(part, r.Variant)
	if err != nil {
		return ""
	}
	return v
}

// ImageExportRootVariant devolve a raiz do export de imagens (DDS/PNG):
//
//	neutro -> <mods>/edits/images/<part>
//	sigla  -> <mods>/edits/images/<part>_<sigla>
func ImageExportRootVariant(part, variant string) (string, error) {
	part = config.NormalizePart(part)
	v, err := normalizeImageVariant(part, variant)
	if err != nil {
		return "", err
	}
	base, err := config.DataRoot("mods")
	if err != nil {
		return "", err
	}
	name := part
	if v != "" {
		name += parts.Get(part).VariantSuffix(v)
	}
	return filepath.Join(base, "edits", "images", name), nil
}

// resolveDiskRelVariant resolve um caminho interno dentro da raiz da variante.
// Para data/ a variante é ignorada (os originais não são separados por áudio).
func resolveDiskRelVariant(part, scope, rel, variant string) (ImageFile, bool) {
	part = config.NormalizePart(part)
	v := ""
	if scope != "data" {
		var err error
		v, err = normalizeImageVariant(part, variant)
		if err != nil {
			return ImageFile{}, false
		}
	}
	dir, err := partRootVariantPath(scope, part, v)
	if err != nil {
		return ImageFile{}, false
	}
	disk := filepath.Join(dir, filepath.FromSlash(rel))
	if st, serr := os.Stat(disk); serr == nil && !st.IsDir() {
		return ImageFile{Part: part, Rel: rel, Disk: disk}, true
	}
	return ImageFile{}, false
}

var languageSuffix = regexp.MustCompile(`_(us|jp|uk|it|gr|fr|sp|ru|kr|ck|ch|cn|de|es)$`)

// imageLanguageCodes são os códigos que podem aparecer como sufixo de um nome
// de imagem/container (inclui aliases de outros jogos, como en/ja/zh).
var imageLanguageCodes = map[string]bool{
	"us": true, "en": true,
	"jp": true, "ja": true,
	"fr": true, "gr": true, "de": true, "it": true, "sp": true, "es": true,
	"ch": true, "zh": true, "kr": true, "ko": true, "ck": true, "uk": true, "ru": true,
	"cn": true,
}

// ImageLanguageOf devolve o idioma embutido no NOME de um arquivo de imagem:
//
//	tutorial001_us.win32.xgr  -> "us"
//	b00_us.white.win32.bin    -> "us"
//	title0.win32.xgr          -> "" (imagem neutra)
//
// O sufixo de plataforma (.win32/.ps3/.x360) e o ".white" (nome lógico do
// container) são removidos antes da busca do _xx no fim do stem.
func ImageLanguageOf(rel string) string {
	name := strings.ToLower(filepath.Base(strings.ReplaceAll(strings.TrimSpace(rel), "\\", "/")))
	if name == "" {
		return ""
	}
	stem := strings.TrimSuffix(name, filepath.Ext(name))
	for _, platform := range []string{".win32", ".ps3", ".x360"} {
		stem = strings.TrimSuffix(stem, platform)
	}
	stem = strings.TrimSuffix(stem, ".white")
	i := strings.LastIndexByte(stem, '_')
	if i < 0 || i == len(stem)-1 {
		return ""
	}
	code := stem[i+1:]
	if imageLanguageCodes[code] {
		return code
	}
	return ""
}

// ImagePairPath devolve o .imgb pareado com uma tabela. Cobre:
//
//	title0.win32.xgr        -> title0.win32.imgb
//	veffs.us.win32.xfv      -> veffs.us.win32.imgb
//	c001.win32.trb          -> c001.win32.imgb
//	b00_us.white.win32.bin  -> b00.white.win32.imgb  (o _us de idioma sai)
func ImagePairPath(p string) string {
	p = strings.ReplaceAll(strings.TrimSpace(p), "\\", "/")
	ext := filepath.Ext(p)
	if ext == "" {
		return p + ".imgb"
	}
	base := strings.TrimSuffix(p, ext)
	if i := strings.Index(strings.ToLower(base), ".white."); i >= 0 {
		before := base[:i]
		after := base[i:]
		before = languageSuffix.ReplaceAllString(before, "")
		base = before + after
	}
	return base + ".imgb"
}

// ImagePlatformOf extrai a plataforma do nome (win32/ps3/x360).
func ImagePlatformOf(p string) string {
	n := strings.ToLower(p)
	switch {
	case strings.Contains(n, ".ps3."):
		return "ps3"
	case strings.Contains(n, ".x360."):
		return "x360"
	case strings.Contains(n, ".win32."):
		return "win32"
	default:
		return "win32"
	}
}

// ImageFile é uma fonte de bytes: disco ou white bin.
type ImageFile struct {
	Part  string
	Rel   string
	Disk  string
	Bin   string
	Coll  *fl.Collection
	VPath string
}

func (f ImageFile) Exists() bool {
	if f.Disk != "" {
		if st, err := os.Stat(f.Disk); err == nil && !st.IsDir() {
			return true
		}
	}
	return f.Bin != "" && f.Coll != nil
}

func (f ImageFile) Read() ([]byte, error) {
	if f.Disk != "" {
		return os.ReadFile(f.Disk)
	}
	if f.Bin != "" && f.Coll != nil {
		return whitebin.ExtractBytes(f.Bin, f.VPath, f.Coll)
	}
	return nil, fmt.Errorf("imagem: fonte vazia (%s)", f.Rel)
}

// imageFileIndex mapeia o caminho relativo a data/partN -> fonte (white bin).
// É construído uma vez por part e reutilizado nas prévias/expansões.
var (
	imageFileIndexMu    sync.Mutex
	imageFileIndexCache = map[string]map[string]ImageFile{}
)

func ImageFileIndexFor(p parts.Part) map[string]ImageFile {
	key := p.ID() + "|" + config.GameRoot(p.ID())
	imageFileIndexMu.Lock()
	if m, ok := imageFileIndexCache[key]; ok {
		imageFileIndexMu.Unlock()
		return m
	}
	imageFileIndexMu.Unlock()

	m := map[string]ImageFile{}
	for _, idx := range DiscoverPart(p).Indexes {
		if idx.Container == "" {
			continue
		}
		zone := ZoneOfIndex(idx)
		for _, e := range IndexEntries(p, idx, nil) {
			rel := strings.ToLower(FilelistDataPath(zone, e.Path))
			if _, exists := m[rel]; exists {
				continue
			}
			m[rel] = ImageFile{
				Part:  p.ID(),
				Rel:   rel,
				Bin:   idx.Container,
				Coll:  idx.Coll,
				VPath: e.Path,
			}
		}
	}

	imageFileIndexMu.Lock()
	imageFileIndexCache[key] = m
	imageFileIndexMu.Unlock()
	return m
}

func InvalidateImageFileIndex(part string) {
	part = config.NormalizePart(part)
	imageFileIndexMu.Lock()
	for k := range imageFileIndexCache {
		if strings.HasPrefix(k, part+"|") {
			delete(imageFileIndexCache, k)
		}
	}
	imageFileIndexMu.Unlock()
	InvalidateYkdCaches(part)
}

// ResolveRelFile procura um caminho relativo a data/partN no disco e, por
// fim, no white bin. A preferência MODS/DATA segue a flag enableMods (ligada =
// tradução primeiro): é ela que faz uma imagem importada em mods/ ser servida.
func ResolveRelFile(part, rel string) (ImageFile, bool) {
	part = config.NormalizePart(part)
	rel = normalizeImageRel(rel)
	if rel == "" {
		return ImageFile{}, false
	}
	modsFirst := config.EnableModsEnabled()
	if modsFirst {
		if f, ok := resolveDiskRel(part, "mods", rel); ok {
			return f, true
		}
	}
	if f, ok := resolveDiskRel(part, "data", rel); ok {
		return f, true
	}
	if !modsFirst {
		if f, ok := resolveDiskRel(part, "mods", rel); ok {
			return f, true
		}
	}
	if f, ok := ImageFileIndexFor(parts.Get(part))[rel]; ok && f.Exists() {
		return f, true
	}
	return ImageFile{}, false
}

// resolveRelFilePristine resolve SÓ data/ (e o white bin): é o lado
// "original" usado para decidir se uma cópia em mods/ realmente difere.
func resolveRelFilePristine(part, rel string) (ImageFile, bool) {
	part = config.NormalizePart(part)
	rel = normalizeImageRel(rel)
	if rel == "" {
		return ImageFile{}, false
	}
	if f, ok := resolveDiskRel(part, "data", rel); ok {
		return f, true
	}
	if f, ok := ImageFileIndexFor(parts.Get(part))[rel]; ok && f.Exists() {
		return f, true
	}
	return ImageFile{}, false
}

// resolveDiskRel resolve um caminho interno dentro de um escopo (data/mods).
func resolveDiskRel(part, scope, rel string) (ImageFile, bool) {
	dir, err := config.PartRoot(scope, part)
	if err != nil {
		return ImageFile{}, false
	}
	disk := filepath.Join(dir, filepath.FromSlash(rel))
	if st, serr := os.Stat(disk); serr == nil && !st.IsDir() {
		return ImageFile{Part: part, Rel: rel, Disk: disk}, true
	}
	return ImageFile{}, false
}

// normalizeImageRel padroniza um caminho interno para lookup (minúsculas,
// barras "/", sem barra inicial).
func normalizeImageRel(rel string) string {
	rel = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(rel), "\\", "/"))
	return strings.TrimPrefix(rel, "/")
}

// ResolveImageFile resolve a tabela/arquivo da ref.
//
// Para uma ref vinda do FILELIST a base é o próprio índice/white bin: mods é
// só overlay (quando "Exibir mods" está ligado) e data/ NUNCA entra. É isso
// que faz o navegador de filelist mostrar o que está no filelist — inclusive
// o que foi inserido — enquanto /data continua mostrando o extraído.
func ResolveImageFile(part string, r ImageRef) (ImageFile, error) {
	part = config.NormalizePart(part)
	if r.Source == "filelist" && r.Root != "" {
		p := parts.Get(part)
		idx, zone, err := ResolveFilelistIndex(p, r.Root)
		if err == nil {
			rel := FilelistDataPath(zone, r.Path)
			// Mods continua sendo overlay opcional (a flag da config). A
			// variante da ref vence; o neutro é fallback para arquivos legados.
			if config.EnableModsEnabled() {
				if f, ok := resolveDiskRelVariant(part, "mods", rel, r.Variant); ok {
					return f, nil
				}
				if f, ok := resolveDiskRel(part, "mods", rel); ok {
					return f, nil
				}
			}
			if idx.Container != "" && idx.Coll != nil {
				return ImageFile{
					Part:  part,
					Rel:   rel,
					Bin:   idx.Container,
					Coll:  idx.Coll,
					VPath: r.Path,
				}, nil
			}
			// Índice sem white bin (cópia extraída sem o jogo): cai no
			// resolver normal, que ainda pode achar mods/data.
			if f, ok := ResolveRelFile(part, rel); ok {
				return f, nil
			}
			return ImageFile{}, fmt.Errorf("imagem: arquivo não encontrado no índice (%s)", r.Path)
		}
	}
	if f, ok := ResolveRelFile(part, r.Path); ok {
		return f, nil
	}
	return ImageFile{}, fmt.Errorf("imagem: arquivo não encontrado: %s", r.Path)
}

// ResolveImagePayload resolve o .imgb pareado com a tabela.
//
// Numa ref de FILELIST o payload é procurado no MESMO índice/container
// primeiro (é onde a inserção grava); mods continua como overlay opcional.
func ResolveImagePayload(part string, r ImageRef, tableRel string) (ImageFile, error) {
	part = config.NormalizePart(part)
	pairRel := r.Payload
	if pairRel == "" {
		pairRel = ImagePairPath(tableRel)
	}
	pairRel = normalizeImageRel(pairRel)
	if r.Source == "filelist" && r.Root != "" {
		if config.EnableModsEnabled() {
			if f, ok := resolveDiskRelVariant(part, "mods", pairRel, r.Variant); ok {
				return f, nil
			}
			if f, ok := resolveDiskRel(part, "mods", pairRel); ok {
				return f, nil
			}
		}
		if idx, zone, err := ResolveFilelistIndex(parts.Get(part), r.Root); err == nil &&
			idx.Container != "" && idx.Coll != nil {
			if vpath, ok := indexVirtualPathForRel(idx, zone, pairRel); ok {
				return ImageFile{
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
		if f, ok := ImageFileIndexFor(parts.Get(part))[pairRel]; ok && f.Exists() {
			return f, nil
		}
	}
	if f, ok := ResolveRelFile(part, pairRel); ok {
		return f, nil
	}
	return ImageFile{}, fmt.Errorf("imagem: binário .imgb não encontrado (%s)", pairRel)
}

// indexVirtualPathForRel procura, no índice, o caminho cujo data-path
// (com o prefixo de zona) casa com rel. Devolve o caminho ORIGINAL do índice.
func indexVirtualPathForRel(idx *FilelistIndex, zone, rel string) (string, bool) {
	if idx == nil || idx.Coll == nil {
		return "", false
	}
	want := normalizeImageRel(rel)
	if want == "" {
		return "", false
	}
	for ci := range idx.Coll.Chunks {
		for ei := range idx.Coll.Chunks[ci].Entries {
			entryPath := fl.EntryPath(idx.Coll.Chunks[ci].Entries[ei].FileInfo)
			if normalizeImageRel(FilelistDataPath(zone, entryPath)) == want {
				return entryPath, true
			}
		}
	}
	return "", false
}
