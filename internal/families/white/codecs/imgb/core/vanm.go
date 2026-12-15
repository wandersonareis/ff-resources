package imgbcore

// Leitura e escrita dos quads de texto de um registro .vanm (SEDB vmdl)
// dentro de um .xfv (WPD). Cada quad é 4 vértices de 28 bytes:
//
//	+0  pos.xy  float16 LE
//	+4  cor RGBA (constante)
//	+8  cor RGBA (constante)
//	+12 uv.xy   float16 LE
//	+16 cor RGBA (constante)
//	+20 pos.xy  (cópia de +0)
//	+24 uv.xy   (cópia de +12)
//
// Os quatro cantos UV formam um retângulo na textura vtex 512x256. As cópias
// em +20/+24 precisam ser escritas junto: é o que o jogo consome quando o
// modelo é desenhado com o shader VFX_SIMPLE_VANM_SHADER.
import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
)

const (
	// VanmVertexStride é o tamanho de um vértice do quad.
	VanmVertexStride = 28
	// VanmQuadVerts é o nº de vértices de um quad de texto (retângulo).
	VanmQuadVerts = 4
	// VanmQuadSize é o tamanho dos 4 vértices de um quad.
	VanmQuadSize = VanmQuadVerts * VanmVertexStride
)

// VanmVertex é um canto do quad, já com os offsets absolutos no arquivo.
type VanmVertex struct {
	PosX, PosY float64
	U, V       float64
	PosOff     int // offset do pos.xy (float16 x2)
	UVOff      int // offset do uv.xy  (float16 x2)
	DupPosOff  int // offset da cópia do pos.xy
	DupUVOff   int // offset da cópia do uv.xy
}

// VanmQuad é um retângulo de texto mapeado numa textura vtex.
type VanmQuad struct {
	VanmName    string
	TextureName string // hash do vtex alvo, lido do registro vanm (offset 0xFC)
	RecordOff   int    // início do registro vanm no arquivo
	QuadOff     int    // início dos 4 vértices no arquivo
	Verts       [4]VanmVertex
	U0, V0      float64 // canto superior esquerdo
	U1, V1      float64 // canto inferior direito
	X0, Y0      float64 // caixa pos (tamanho na cena)
	X1, Y1      float64
	Outside     bool // UV fora de [0,1] — registrado degenerado (ex.: title_logo)
}

// UVBoxPixels devolve o retângulo em pixels da textura.
func (q VanmQuad) UVBoxPixels(w, h int) (x0, y0, x1, y1 int) {
	return int(math.Round(q.U0 * float64(w))), int(math.Round(q.V0 * float64(h))),
		int(math.Round(q.U1 * float64(w))), int(math.Round(q.V1 * float64(h)))
}

// HalfToFloat decodifica um float16 IEEE little-endian.
func HalfToFloat(h uint16) float64 {
	sign := 1.0
	if h&0x8000 != 0 {
		sign = -1
	}
	e := int((h >> 10) & 0x1f)
	m := int(h & 0x3ff)
	switch {
	case e == 0:
		return sign * float64(m) / 1024 * math.Pow(2, -14)
	case e == 31:
		if m == 0 {
			return sign * math.Inf(1)
		}
		return math.NaN()
	default:
		return sign * (1 + float64(m)/1024) * math.Pow(2, float64(e)-15)
	}
}

// FloatToHalf codifica um float64 em float16 IEEE (com arredondamento de ínfimos).
func FloatToHalf(v float64) uint16 {
	if math.IsNaN(v) {
		return 0x7e00
	}
	if math.IsInf(v, 1) {
		return 0x7c00
	}
	if math.IsInf(v, -1) {
		return 0xfc00
	}
	if v == 0 {
		return 0
	}
	sign := uint16(0)
	if v < 0 {
		sign, v = 0x8000, -v
	}
	if v < 6.103515625e-5 { // subnormal
		n := min(uint16(math.Round(v/6.103515625e-5)), 0x3ff)
		return sign | n
	}
	e := int(math.Floor(math.Log2(v)))
	if e > 15 {
		return sign | 0x7c00
	}
	m := uint16(math.Round((v/math.Pow(2, float64(e)) - 1) * 1024))
	if m == 1024 {
		m = 0
		e++
		if e > 15 {
			return sign | 0x7c00
		}
	}
	return sign | uint16(e+15)<<10 | m
}

func validHalfPair(a, b float64, lim float64) bool {
	return !math.IsNaN(a) && !math.IsNaN(b) && !math.IsInf(a, 0) && !math.IsInf(b, 0) &&
		math.Abs(a) < lim && math.Abs(b) < lim
}

func readPair(data []byte, off int) (float64, float64) {
	if off < 0 || off+4 > len(data) {
		return math.NaN(), math.NaN()
	}
	return HalfToFloat(binary.LittleEndian.Uint16(data[off:])),
		HalfToFloat(binary.LittleEndian.Uint16(data[off+2:]))
}

func writePair(data []byte, off int, a, b float64) {
	binary.LittleEndian.PutUint16(data[off:], FloatToHalf(a))
	binary.LittleEndian.PutUint16(data[off+2:], FloatToHalf(b))
}

// VanmTextureRef devolve o hash do vtex alvo de um registro vanm. O campo fica
// em 0xFC (16 bytes terminados em zero) e é seguido da extensão "vtex" em
// 0x10C. É isso que permite separar quads de containers com mais de uma
// textura — um único .xfv pode ter vtex 512x256 e vtex 512x512 simultaneamente.
func VanmTextureRef(data []byte, base, size int) string {
	if base < 0 || size < 0x110 || base+size > len(data) {
		return ""
	}
	name := string(bytes.TrimRight(data[base+0xFC:base+0x10C], "\x00"))
	if len(name) < 3 || name[0] != 'v' {
		return ""
	}
	for _, c := range name[1:] {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return ""
		}
	}
	return name
}

// ParseVanmQuads varre um registro .vanm e devolve todos os quads encontrados.
// base é o offset absoluto do registro no arquivo; size, o tamanho do registro.
func ParseVanmQuads(data []byte, base, size int, name string) []VanmQuad {
	if base < 0 || size <= 0 || base+size > len(data) {
		return nil
	}
	texture := VanmTextureRef(data, base, size)
	end := base + size
	var out []VanmQuad
	for rel := 0; rel+VanmQuadSize <= end-base; rel += 4 {
		start := base + rel
		var q VanmQuad
		ok := true
		for k := range VanmQuadVerts {
			o := start + k*VanmVertexStride
			px, py := readPair(data, o)
			u, v := readPair(data, o+12)
			dpx, dpy := readPair(data, o+20)
			du, dv := readPair(data, o+24)
			if !validHalfPair(px, py, 2000) || !validHalfPair(u, v, 4) {
				ok = false
				break
			}
			if px != dpx || py != dpy || u != du || v != dv {
				ok = false
				break
			}
			if math.Max(math.Abs(px), math.Abs(py)) < 0.05 {
				ok = false
				break
			}
			q.Verts[k] = VanmVertex{
				PosX: px, PosY: py, U: u, V: v,
				PosOff: o, UVOff: o + 12, DupPosOff: o + 20, DupUVOff: o + 24,
			}
		}
		if !ok {
			continue
		}
		us := []float64{q.Verts[0].U, q.Verts[1].U, q.Verts[2].U, q.Verts[3].U}
		vs := []float64{q.Verts[0].V, q.Verts[1].V, q.Verts[2].V, q.Verts[3].V}
		xs := []float64{q.Verts[0].PosX, q.Verts[1].PosX, q.Verts[2].PosX, q.Verts[3].PosX}
		ys := []float64{q.Verts[0].PosY, q.Verts[1].PosY, q.Verts[2].PosY, q.Verts[3].PosY}
		minU, maxU := minMax(us)
		minV, maxV := minMax(vs)
		minX, maxX := minMax(xs)
		minY, maxY := minMax(ys)
		if maxU-minU < 0.0005 || maxV-minV < 0.0005 {
			continue
		}
		if maxX-minX < 0.05 && maxY-minY < 0.05 {
			continue
		}
		if len(out) > 0 && start-out[len(out)-1].QuadOff < VanmVertexStride {
			continue // mesmo quad detectado num alinhamento deslocado
		}
		q.VanmName, q.TextureName, q.RecordOff, q.QuadOff = name, texture, base, start
		q.U0, q.V0, q.U1, q.V1 = minU, minV, maxU, maxV
		q.X0, q.Y0, q.X1, q.Y1 = minX, minY, maxX, maxY
		q.Outside = minU < -0.001 || maxU > 1.001 || minV < -0.001 || maxV > 1.001
		out = append(out, q)
	}
	return out
}

func minMax(v []float64) (float64, float64) {
	lo, hi := v[0], v[0]
	for _, x := range v[1:] {
		if x < lo {
			lo = x
		}
		if x > hi {
			hi = x
		}
	}
	return lo, hi
}

// VanmQuadEdit são os novos caixas do quad. Os quatro cantos são derivados
// de (u0,v0)-(u1,v1) na ordem: v0=(u0,v0), v1=(u1,v0), v2=(u0,v1), v3=(u1,v1).
type VanmQuadEdit struct {
	U0, V0, U1, V1 float64
	X0, Y0, X1, Y1 float64
}

// ApplyVanmQuad grava a edição no buffer, sincronizando as cópias em +20/+24.
func ApplyVanmQuad(data []byte, q VanmQuad, e VanmQuadEdit) error {
	uv := [4][2]float64{{e.U0, e.V0}, {e.U1, e.V0}, {e.U0, e.V1}, {e.U1, e.V1}}
	pos := [4][2]float64{{e.X0, e.Y0}, {e.X1, e.Y0}, {e.X0, e.Y1}, {e.X1, e.Y1}}
	for i, v := range q.Verts {
		for _, off := range []int{v.UVOff, v.DupUVOff} {
			if off < 0 || off+4 > len(data) {
				return fmt.Errorf("vanm: uv fora do arquivo em %d", off)
			}
			writePair(data, off, uv[i][0], uv[i][1])
		}
		for _, off := range []int{v.PosOff, v.DupPosOff} {
			if off < 0 || off+4 > len(data) {
				return fmt.Errorf("vanm: pos fora do arquivo em %d", off)
			}
			writePair(data, off, pos[i][0], pos[i][1])
		}
	}
	return nil
}

// UVOverlap diz se dois retângulos UV se sobrepõem (borda inclusa).
func UVOverlap(a, b VanmQuad) bool {
	return a.U0 < b.U1 && b.U0 < a.U1 && a.V0 < b.V1 && b.V0 < a.V1
}

// UVOverlapEdit testa um retângulo proposto contra os existentes, ignorando idx.
func UVOverlapEdit(quads []VanmQuad, idx int, u0, v0, u1, v1 float64) int {
	for i, q := range quads {
		if i == idx {
			continue
		}
		if u0 < q.U1 && q.U0 < u1 && v0 < q.V1 && q.V0 < v1 {
			return i
		}
	}
	return -1
}

// UVInBounds informa se o retângulo cabe na textura 0..1.
func UVInBounds(u0, v0, u1, v1 float64) bool {
	return u0 >= 0 && v0 >= 0 && u1 <= 1 && v1 <= 1 && u0 < u1 && v0 < v1
}
