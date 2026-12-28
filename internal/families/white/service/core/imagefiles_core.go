package core

import (
	"encoding/base64"
	"encoding/json"
	fl "ffresources/internal/families/white/codecs/filelist"
	"ffresources/internal/families/white/codecs/whitebin"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/parts"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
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
	// Disk é o caminho ABSOLUTO do arquivo apontado no disco, quando a ref
	// nasceu de um "apontar e extrair" fora das raízes canônicas
	// data/<plataforma>/<part> e mods/<plataforma>/<part> (menu nativo).
	// Vazio = resolve pelas raízes canônicas, como sempre. Com Disk, a
	// tabela é lida do próprio arquivo apontado e o payload é o .imgb irmão
	// dele (fallback canônico se o irmão não existir). Path continua sendo
	// o rel interno usado para nomear o export.
	Disk string `json:"d,omitempty"`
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

// NormalizeImageVariant valida a sigla de áudio de uma imagem. Vazio/neutro é
// o caminho LEGADO (somente leitura); u/c (part1/2) e a/v (part3) são as siglas
// reais. Para gravar use RequireImageVariant.
func NormalizeImageVariant(env *common.Env, part, variant string) (string, error) {
	part = common.NormalizePartID(part)
	v := strings.ToLower(strings.TrimSpace(variant))
	if v == "" || v == SourceNeutral {
		return "", nil
	}
	if slices.Contains(parts.Get(part).Siglas(env.Platform()), v) {
		return v, nil
	}
	return "", fmt.Errorf("variante de áudio inválida para %s: %q", part, variant)
}

// RequireImageVariant é o NormalizeImageVariant de GRAVAÇÃO: o neutro é
// recusado (ErrNeutralReadOnly).
func RequireImageVariant(env *common.Env, part, variant string) (string, error) {
	v, err := NormalizeImageVariant(env, part, variant)
	if err != nil {
		return "", err
	}
	if v == "" {
		return "", ErrNeutralReadOnly
	}
	return v, nil
}

// ImageVariantOfRef devolve a variante válida da ref ("" = neutro). Refs
// antigas, sem o campo, continuam neutras.
func ImageVariantOfRef(env *common.Env, part string, r ImageRef) string {
	v, err := NormalizeImageVariant(env, part, r.Variant)
	if err != nil {
		return ""
	}
	return v
}

// ImageExportRootVariant devolve a raiz do export de imagens (DDS/PNG):
//
//	neutro -> <mods>/exports/images/<part>
//	sigla  -> <mods>/exports/images/<part>_<sigla>
//
// Sem subpasta nem sufixo de plataforma: o DDS é o artefato portátil
// (mesmos pixels nas plataformas) e o rel interno é preservado — a
// plataforma só entra no nome dos artefatos de TEXTO.
func ImageExportRootVariant(env *common.Env, part, variant string) (string, error) {
	return imageExportRootVariant(env, part, variant, false)
}

// LegacyImageExportRootVariant é a raiz do layout anterior
// (<mods>/<plat>/edits/images/…), mantida como fonte de fallback do import
// bulk enquanto houver artefato antigo sem migração.
func LegacyImageExportRootVariant(env *common.Env, part, variant string) (string, error) {
	return imageExportRootVariant(env, part, variant, true)
}

func imageExportRootVariant(env *common.Env, part, variant string, legacy bool) (string, error) {
	part = common.NormalizePartID(part)
	v, err := NormalizeImageVariant(env, part, variant)
	if err != nil {
		return "", err
	}
	name := part
	if v != "" {
		name += parts.Get(part).VariantSuffix(v, env.Platform())
	}
	if legacy {
		base, err := env.DataRoot("mods")
		if err != nil {
			return "", err
		}
		return filepath.Join(base, "edits", "images", name), nil
	}
	base, err := ImageExportBaseRoot(env)
	if err != nil {
		return "", err
	}
	return filepath.Join(base, name), nil
}

// ImageExportBaseRoot devolve <mods>/exports/images, o pai das raízes por
// variante de áudio. Não inclui a part: é o destino base quando a variante é
// desconhecida (o neutro <part> é somente leitura de legado).
func ImageExportBaseRoot(env *common.Env) (string, error) {
	base, err := env.ExportsRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "images"), nil
}

// ResolveDiskRelVariant resolve um caminho interno dentro da raiz da variante.
// Para data/ a variante é ignorada (os originais não são separados por áudio).
func ResolveDiskRelVariant(env *common.Env, part, scope, rel, variant string) (ImageFile, bool) {
	part = common.NormalizePartID(part)
	v := ""
	if scope != "data" {
		var err error
		v, err = NormalizeImageVariant(env, part, variant)
		if err != nil {
			return ImageFile{}, false
		}
	}
	if scope == "data" {
		for _, dir := range env.DataReadRoots(part) {
			if dir == "" {
				continue
			}
			disk := filepath.Join(dir, filepath.FromSlash(rel))
			if st, serr := os.Stat(disk); serr == nil && !st.IsDir() {
				return ImageFile{Part: part, Rel: rel, Disk: disk}, true
			}
		}
		return ImageFile{}, false
	}
	dir, err := PartRootVariantPath(env, scope, part, v)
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

// NormalizeImageRel padroniza um caminho interno para lookup (minúsculas,
// barras "/", sem barra inicial).
func NormalizeImageRel(rel string) string {
	rel = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(rel), "\\", "/"))
	return strings.TrimPrefix(rel, "/")
}
