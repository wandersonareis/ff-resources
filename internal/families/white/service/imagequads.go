package service

// Quads de texto (vanm/vmdl) de um container .xfv. O frontend precisa dos
// retângulos UV e das caixas pos para arrastar/redimensionar; a escrita vai
// SEMPRE para mods/<part>/… (overlay), nunca para data/ nem para o white bin.
import (
	"fmt"
	"os"
	"path/filepath"

	imgbcore "ffresources/internal/families/white/codecs/imgb/core"
	"ffresources/internal/families/white/codecs/wpd"
	"ffresources/internal/families/white/profile/config"
)

// XfvQuadDTO é um retângulo editável.
type XfvQuadDTO struct {
	Index    int     `json:"index"`
	Vanm     string  `json:"vanm"`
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

// XfvDocument é o resultado de ImageQuads.
type XfvDocument struct {
	Ref     string         `json:"ref"`
	Records []XfvRecordDTO `json:"records"`
	Quads   []XfvQuadDTO   `json:"quads"`
	Width   int            `json:"width"`
	Height  int            `json:"height"`
	Modded  bool           `json:"modded"`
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

func quadsToDTO(quads []imgbcore.VanmQuad, w, h int) []XfvQuadDTO {
	out := make([]XfvQuadDTO, 0, len(quads))
	for i, q := range quads {
		x0, y0, x1, y1 := q.UVBoxPixels(w, h)
		out = append(out, XfvQuadDTO{
			Index: i, Vanm: q.VanmName, QuadOff: q.QuadOff,
			U0: q.U0, V0: q.V0, U1: q.U1, V1: q.V1,
			X0: q.X0, Y0: q.Y0, X1: q.X1, Y1: q.Y1,
			Width: x1 - x0, Height: y1 - y0, Outside: q.Outside,
		})
	}
	return out
}

// xfvDims lê a dimensão do primeiro vtex (GTEX) ou devolve 512x256.
func xfvDims(data []byte) (int, int) {
	h, err := wpd.ReadTable(data)
	if err != nil {
		return 512, 256
	}
	for _, r := range h.Records {
		if r.Extension != "vtex" || int(r.Offset+r.Size) > len(data) {
			continue
		}
		sec := data[int(r.Offset):int(r.Offset+r.Size)]
		if g, err := imgbcore.SectionGTEX(sec); err == nil && g.Width > 0 && g.Height > 0 {
			return int(g.Width), int(g.Height)
		}
	}
	return 512, 256
}

// xfvModPath devolve o caminho do overlay em mods/<part>/<rel>.
func xfvModPath(part, rel string) (string, error) {
	root, err := config.PartRoot("mods", part)
	if err != nil {
		return "", err
	}
	clean := filepath.Clean(filepath.FromSlash(rel))
	return filepath.Join(root, clean), nil
}

// ImageQuads lê um .xfv e devolve os retângulos dos registros vanm.
func (Service) ImageQuads(part, ref string) (XfvDocument, error) {
	part = config.NormalizePart(part)
	r, err := DecodeImageRef(ref)
	if err != nil {
		return XfvDocument{}, err
	}
	f, err := ResolveImageFile(part, r)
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
	w, h := xfvDims(raw)
	doc := XfvDocument{
		Ref: ref, Records: recs, Width: w, Height: h,
		Quads: quadsToDTO(parseAllQuads(raw), w, h),
		Modded: imageFileInMods(part, f.Rel),
	}
	return doc, nil
}

// ImageQuadsApply aplica as edições e grava o .xfv em mods/<part>/.
// Não há mudança de tamanho: só os 8 pares float16 dos quads.
func (Service) ImageQuadsApply(part, ref string, edits []XfvQuadEditDTO) (XfvDocument, error) {
	part = config.NormalizePart(part)
	r, err := DecodeImageRef(ref)
	if err != nil {
		return XfvDocument{}, err
	}
	f, err := ResolveImageFile(part, r)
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
	dst, err := xfvModPath(part, f.Rel)
	if err != nil {
		return XfvDocument{}, err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return XfvDocument{}, err
	}
	if err := os.WriteFile(dst, buf, 0o644); err != nil {
		return XfvDocument{}, fmt.Errorf("gravando overlay: %w", err)
	}
	w, h := xfvDims(buf)
	return XfvDocument{
		Ref: ref, Records: xfvRecords(buf), Width: w, Height: h,
		Quads: quadsToDTO(parseAllQuads(buf), w, h), Modded: true,
	}, nil
}
