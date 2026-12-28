package images

// Quads de texto (vanm/vmdl) de um container .xfv. O frontend precisa dos
// retângulos UV e das caixas pos para arrastar/redimensionar; a escrita vai
// SEMPRE para mods/<part>/… (overlay), nunca para data/ nem para o white bin.
import (
	"ffresources/internal/families/white/profile/common"
	"fmt"
	"os"
	"path/filepath"

	imgbcore "ffresources/internal/families/white/codecs/imgb/core"
	"ffresources/internal/families/white/codecs/wpd"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
)

// XfvQuadDTO é um retângulo editável.
type XfvQuadDTO struct {
	Index    int     `json:"index"`
	Vanm     string  `json:"vanm"`
	Texture  string  `json:"texture"`
	QuadOff  int     `json:"quadOff"`
	U0       float64 `json:"u0"`
	V0       float64 `json:"v0"`
	U1       float64 `json:"u1"`
	V1       float64 `json:"v1"`
	X0       float64 `json:"x0"`
	Y0       float64 `json:"y0"`
	X1       float64 `json:"x1"`
	Y1       float64 `json:"y1"`
	Width    int     `json:"width"`
	Height   int     `json:"height"`
	Outside  bool    `json:"outside"`
	QuadOffX int     `json:"-"`
}

// XfvRecordDTO é uma entrada da tabela WPD.
type XfvRecordDTO struct {
	Index  int    `json:"index"`
	Name   string `json:"name"`
	Ext    string `json:"ext"`
	Offset int    `json:"offset"`
	Size   int    `json:"size"`
}

// XfvTextureGroup agrupa os quads que usam a MESMA textura vtex. Um .xfv pode
// ter várias vtex (ex.: ac_eark_011 tem 512x256 e 512x512) e cada vanm aponta
// para uma delas pelo hash — misturá-las numa única imagem gera UV errado e
// colisões falsas entre texturas diferentes.
type XfvTextureGroup struct {
	Name    string       `json:"name"`
	Width   int          `json:"width"`
	Height  int          `json:"height"`
	PNGData string       `json:"pngData"`
	Quads   []XfvQuadDTO `json:"quads"`
	Indices []int        `json:"indices"` // índices na lista global de quads
}

// XfvDocument é o resultado de ImageQuads.
type XfvDocument struct {
	Ref      string            `json:"ref"`
	Records  []XfvRecordDTO    `json:"records"`
	Quads    []XfvQuadDTO      `json:"quads"`
	Textures []XfvTextureGroup `json:"textures"`
	Width    int               `json:"width"`  // primeira textura (compat)
	Height   int               `json:"height"` // primeira textura (compat)
	Modded   bool              `json:"modded"`
}

// XfvQuadEditDTO é a edição de um quad. Índices são os de XfvDocument.Quads.
type XfvQuadEditDTO struct {
	Index int     `json:"index"`
	U0    float64 `json:"u0"`
	V0    float64 `json:"v0"`
	U1    float64 `json:"u1"`
	V1    float64 `json:"v1"`
	X0    float64 `json:"x0"`
	Y0    float64 `json:"y0"`
	X1    float64 `json:"x1"`
	Y1    float64 `json:"y1"`
}

func xfvRecords(data []byte) []XfvRecordDTO {
	h, err := wpd.ReadTable(data)
	if err != nil {
		return nil
	}
	out := make([]XfvRecordDTO, 0, len(h.Records))
	for _, r := range h.Records {
		out = append(out, XfvRecordDTO{
			Index:  len(out),
			Name:   r.Name,
			Ext:    r.Extension,
			Offset: int(r.Offset),
			Size:   int(r.Size),
		})
	}
	return out
}

func parseAllQuads(data []byte) []imgbcore.VanmQuad {
	h, err := wpd.ReadTable(data)
	if err != nil {
		return nil
	}
	var out []imgbcore.VanmQuad
	for _, r := range h.Records {
		if r.Extension != "vanm" {
			continue
		}
		out = append(out, imgbcore.ParseVanmQuads(data, int(r.Offset), int(r.Size), r.Name)...)
	}
	return out
}

// xfvTextureDims devolve as dimensões de TODOS os vtex, indexadas pelo hash.
func xfvTextureDims(data []byte) map[string][2]int {
	h, err := wpd.ReadTable(data)
	if err != nil {
		return nil
	}
	out := map[string][2]int{}
	for _, r := range h.Records {
		if r.Extension != "vtex" || int(r.Offset+r.Size) > len(data) {
			continue
		}
		sec := data[int(r.Offset):int(r.Offset+r.Size)]
		if g, err := imgbcore.SectionGTEX(sec); err == nil && g.Width > 0 && g.Height > 0 {
			out[r.Name] = [2]int{int(g.Width), int(g.Height)}
		}
	}
	return out
}

func quadsToDTO(quads []imgbcore.VanmQuad, dims map[string][2]int) []XfvQuadDTO {
	out := make([]XfvQuadDTO, 0, len(quads))
	for i, q := range quads {
		w, h := 512, 256
		if d, ok := dims[q.TextureName]; ok {
			w, h = d[0], d[1]
		} else if len(dims) == 1 {
			for _, d := range dims {
				w, h = d[0], d[1]
			}
		}
		x0, y0, x1, y1 := q.UVBoxPixels(w, h)
		out = append(out, XfvQuadDTO{
			Index: i, Vanm: q.VanmName, Texture: q.TextureName, QuadOff: q.QuadOff,
			U0: q.U0, V0: q.V0, U1: q.U1, V1: q.V1,
			X0: q.X0, Y0: q.Y0, X1: q.X1, Y1: q.Y1,
			Width: x1 - x0, Height: y1 - y0, Outside: q.Outside,
		})
	}
	return out
}

// xfvTexturePNG reusa GetImageEntry para decodificar um vtex específico do
// container, mantendo source/root/payload da entrada original.
func xfvTexturePNG(part string, base core.ImageRef, name string) string {
	child := base
	child.Entry = fmt.Sprintf("rec:%s.vtex", name)
	entry, err := (ImageService{}).GetImageEntry(part, core.EncodeImageRef(child))
	if err != nil {
		return ""
	}
	return entry.PNGData
}

func buildXfvDocument(part, ref string, raw []byte, modded bool) XfvDocument {
	recs := xfvRecords(raw)
	dims := xfvTextureDims(raw)
	quads := parseAllQuads(raw)
	all := quadsToDTO(quads, dims)

	base, _ := core.DecodeImageRef(ref)
	used := map[string]bool{}
	for _, q := range quads {
		if q.TextureName != "" {
			used[q.TextureName] = true
		}
	}
	groups := make([]XfvTextureGroup, 0, len(dims))
	for _, rec := range recs {
		if rec.Ext != "vtex" {
			continue
		}
		// Mesmo sem vanm o diálogo permite alternar entre as vtex para
		// visualizar. Decodifica todas quando o número é pequeno; em containers
		// com dezenas de vtex limita o payload às texturas que têm quad.
		png := ""
		if used[rec.Name] || len(dims) <= 16 {
			png = xfvTexturePNG(part, base, rec.Name)
		}
		w, h := 512, 256
		if d, ok := dims[rec.Name]; ok {
			w, h = d[0], d[1]
		}
		group := XfvTextureGroup{
			Name: rec.Name, Width: w, Height: h,
			PNGData: png,
			Quads:   []XfvQuadDTO{}, Indices: []int{},
		}
		for i, q := range quads {
			if q.TextureName == rec.Name || (q.TextureName == "" && len(dims) == 1) {
				group.Quads = append(group.Quads, all[i])
				group.Indices = append(group.Indices, i)
			}
		}
		groups = append(groups, group)
	}
	fw, fh := 512, 256
	if len(groups) > 0 {
		fw, fh = groups[0].Width, groups[0].Height
	}
	return XfvDocument{
		Ref: ref, Records: recs, Quads: all, Textures: groups,
		Width: fw, Height: fh, Modded: modded,
	}
}

// xfvModPath devolve o caminho do overlay em mods/<part>_<sigla>/<rel>.
// O neutro é somente leitura de legado.
func xfvModPath(env *common.Env, part, rel, variant string) (string, error) {
	root, err := core.PartRootVariant(env, "mods", part, variant)
	if err != nil {
		return "", err
	}
	clean := filepath.Clean(filepath.FromSlash(rel))
	return filepath.Join(root, clean), nil
}

// ImageQuads lê um .xfv e devolve os retângulos dos registros vanm.
func (ImageService) ImageQuads(part, ref string) (XfvDocument, error) {
	env := ImageService{}.env()
	part = common.NormalizePartID(part)
	r, err := core.DecodeImageRef(ref)
	if err != nil {
		return XfvDocument{}, err
	}
	f, err := filelist.ResolveImageFile(env, part, r)
	if err != nil {
		return XfvDocument{}, err
	}
	raw, err := f.Read()
	if err != nil {
		return XfvDocument{}, err
	}
	recs := xfvRecords(raw)
	if len(recs) == 0 {
		return XfvDocument{}, fmt.Errorf("imagem: %s não é um container WPD", r.Path)
	}
	return buildXfvDocument(part, ref, raw, imageFileInMods(env, part, f.Rel, r.Variant)), nil
}

// ImageQuadCount devolve quantos quads editáveis existem na ref. É usado pela
// UI para esconder o botão do editor em containers que só têm textura (sem
// vanm) — a prévia da imagem já existe no painel de imagem.
func (ImageService) ImageQuadCount(part, ref string) int {
	env := ImageService{}.env()
	part = common.NormalizePartID(part)
	r, err := core.DecodeImageRef(ref)
	if err != nil {
		return 0
	}
	f, err := filelist.ResolveImageFile(env, part, r)
	if err != nil {
		return 0
	}
	raw, err := f.Read()
	if err != nil {
		return 0
	}
	if len(xfvRecords(raw)) == 0 {
		return 0
	}
	return len(parseAllQuads(raw))
}

// ImageQuadsApply aplica as edições e grava o .xfv em mods/<part>/.
// Não há mudança de tamanho: só os 8 pares float16 dos quads.
func (ImageService) ImageQuadsApply(part, ref string, edits []XfvQuadEditDTO) (XfvDocument, error) {
	env := ImageService{}.env()
	part = common.NormalizePartID(part)
	r, err := core.DecodeImageRef(ref)
	if err != nil {
		return XfvDocument{}, err
	}
	f, err := filelist.ResolveImageFile(env, part, r)
	if err != nil {
		return XfvDocument{}, err
	}
	raw, err := f.Read()
	if err != nil {
		return XfvDocument{}, err
	}
	buf := append([]byte(nil), raw...)
	quads := parseAllQuads(buf)
	for _, e := range edits {
		if e.Index < 0 || e.Index >= len(quads) {
			return XfvDocument{}, fmt.Errorf("quad %d inexistente (%d no arquivo)", e.Index, len(quads))
		}
		edit := imgbcore.VanmQuadEdit{
			U0: e.U0, V0: e.V0, U1: e.U1, V1: e.V1,
			X0: e.X0, Y0: e.Y0, X1: e.X1, Y1: e.Y1,
		}
		if err := imgbcore.ApplyVanmQuad(buf, quads[e.Index], edit); err != nil {
			return XfvDocument{}, err
		}
	}
	dst, err := xfvModPath(env, part, f.Rel, r.Variant)
	if err != nil {
		return XfvDocument{}, err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return XfvDocument{}, err
	}
	if err := os.WriteFile(dst, buf, 0o644); err != nil {
		return XfvDocument{}, fmt.Errorf("gravando overlay: %w", err)
	}
	return buildXfvDocument(part, ref, buf, true), nil
}
