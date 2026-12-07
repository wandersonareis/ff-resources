// Package gcm lê containers PhyreEngine de PS3 (platformId "GCM").
//
// O container é o mesmo esquema _tPhyreHeader do DX11, com diferenças:
//
//   - header de 88 bytes (0x58), campos big-endian;
//   - platformId 0x47434D00 ("GCM\0");
//   - a textura é descrita por CellGcmTexture (formato, nº de níveis,
//     largura/altura) dentro do bloco PTexture2D;
//   - o payload é dado nativo do RSX, não um DDS: DXT é linear; formatos
//     não comprimidos vêm em ordem Morton (swizzle) salvo o bit 0x20
//     ("linear") do byte de formato.
//
// A leitura aqui é read-only e serve de base para a compatibilização PS3
// (extração de DDS e repack ficam para a etapa do codec no app).
//
// Referências: tex_PhyreEngine_phyre.py (Noesis) e o comportamento medido
// na árvore do FFX HD de PS3 (43.525 .dds.phyre, todos GCM).
package gcm

import (
	"encoding/binary"
	"fmt"
	"os"
	"strings"
)

const (
	// Magic é o magic no disco ("PHYR"; no DX11 vem invertido "RYHP").
	Magic = "PHYR"
	// HeaderSize é o _tPhyreHeader do GCM (22 campos; 0x58).
	HeaderSize = 88
	// PlatformID é 0x47434D00 = "GCM\0" (big-endian).
	PlatformID = 0x47434D00
	// Suffix é a extensão dos arquivos de textura.
	Suffix = ".dds.phyre"
	// linearFlag no byte de formato do CellGcmTexture: textura linear
	// (não swizzled). Vale só para formatos não comprimidos.
	linearFlag = 0x20
	// formatMask isola o índice de formato no byte do CellGcmTexture.
	formatMask = 0x0F
)

// format descreve um formato do CellGcmTexture. bpp é em bytes por pixel
// (frações para os blocos DXT: 8/16 bytes por bloco 4x4).
type format struct {
	name       string
	bpp        float64
	compressed bool
}

var formats = map[byte]format{
	1:  {"L8", 1, false},
	2:  {"ARGB1555", 2, false},
	3:  {"ARGB4444", 2, false},
	5:  {"ARGB8", 4, false},
	6:  {"DXT1", 0.5, true},
	7:  {"DXT3", 1, true},
	8:  {"DXT5", 1, true},
	11: {"LA88", 2, false},
}

// Texture é o resultado da leitura de um container GCM.
type Texture struct {
	// Format é o rótulo canônico ("DXT5", "DXT1", "ARGB8", ...).
	Format string
	// FormatByte é o byte cru do CellGcmTexture (inclui flags 0x20 etc.).
	FormatByte byte
	// Width/Height em texels; MipLevels é o nº de níveis (1 = sem mip).
	Width, Height uint32
	MipLevels     uint32
	// Linear indica que o payload NÃO está em ordem Morton (bit 0x20 ou
	// formato comprimido, que no RSX é sempre linear).
	Linear bool
	// Cube indica um cubemap (6 faces no payload, cada uma com a cadeia
	// de mips). O DDS gerado leva DDSCAPS2_CUBEMAP para ferramentas que
	// entendem faces; o preview do app mostra a primeira.
	Cube bool
	// DataOffset é onde o container termina e o payload começa.
	DataOffset uint64
	// Payload é o dado bruto a partir de DataOffset (todos os mips).
	Payload []byte
	// AssetPath é o caminho .dds embutido no container (info de exibição e
	// chave neutra entre plataformas; vazio se não encontrado).
	AssetPath string
	// Raw é o arquivo inteiro.
	Raw []byte
}

func be16(b []byte) uint32 { return uint32(binary.BigEndian.Uint16(b)) }
func be32(b []byte) uint32 { return binary.BigEndian.Uint32(b) }

// IsGCM é a checagem rápida de header (magic, size, platformId e tamanho).
func IsGCM(data []byte) bool {
	if len(data) < HeaderSize {
		return false
	}
	return string(data[0:4]) == Magic &&
		be32(data[4:8]) == HeaderSize &&
		be32(data[12:16]) == PlatformID
}

// ParseFile lê um .dds.phyre GCM do disco.
func ParseFile(path string) (*Texture, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("gcm: lendo %s: %w", path, err)
	}
	t, err := Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return t, nil
}

// Parse decodifica o container e devolve a textura (metadados + payload).
//
// O bloco CellGcmTexture é localizado por varredura validada no trecho do
// container (antes do payload): formato conhecido, dimensão 2D/3D, nº de
// níveis plausível e o tamanho calculado da cadeia de mips batendo com o
// campo m_vramBufferSize do header. É a mesma validação usada na avaliação
// do acervo (43.525 arquivos).
func Parse(data []byte) (*Texture, error) {
	if len(data) < HeaderSize {
		return nil, fmt.Errorf("arquivo de %d bytes não cabe no header GCM (%d)", len(data), HeaderSize)
	}
	if string(data[0:4]) != Magic {
		return nil, fmt.Errorf("magic %q inválido (esperado %q)", string(data[0:4]), Magic)
	}
	if size := be32(data[4:8]); size != HeaderSize {
		return nil, fmt.Errorf("size=%d (esperado %d)", size, HeaderSize)
	}
	if platform := be32(data[12:16]); platform != PlatformID {
		return nil, fmt.Errorf("platformId=0x%08X (esperado GCM=0x%08X)", platform, PlatformID)
	}
	vram := int(be32(data[0x48:0x4C]))
	if vram <= 0 || vram > len(data) {
		return nil, fmt.Errorf("m_vramBufferSize=%d inválido para %d bytes", vram, len(data))
	}
	dataOffset := len(data) - vram

	limit := dataOffset
	if limit > 512<<10 {
		limit = 512 << 10
	}
	for i := HeaderSize; i+16 <= limit; i++ {
		f := data[i]
		idx := f & formatMask
		fm, ok := formats[idx]
		if !ok {
			continue
		}
		mips := uint32(data[i+1])
		dim := data[i+2]
		cube := data[i+3]
		if dim == 0 || dim > 3 || cube > 1 || mips < 1 || mips > 16 {
			continue
		}
		w := be16(data[i+8 : i+10])
		h := be16(data[i+10 : i+12])
		if w == 0 || h == 0 || w > 8192 || h > 8192 {
			continue
		}
		expected := chainSize(w, h, mips, fm.bpp)
		// Cubemap: 6 faces × a cadeia de mips de cada face.
		faces := 1.0
		if cube == 1 {
			faces = 6
		}
		if int(expected*faces) > vram || int(expected*faces) < vram-4096 {
			continue
		}
		return &Texture{
			Format:     fm.name,
			FormatByte: f,
			Width:      w,
			Height:     h,
			MipLevels:  mips,
			Linear:     f&linearFlag != 0 || fm.compressed,
			Cube:       cube == 1,
			DataOffset: uint64(dataOffset),
			Payload:    data[dataOffset:],
			AssetPath:  assetPathOf(data[:dataOffset]),
			Raw:        data,
		}, nil
	}
	return nil, fmt.Errorf("bloco CellGcmTexture não localizado (container não reconhecido)")
}

// chainSize devolve o tamanho somado da cadeia de mips (sem padding).
func chainSize(w, h, levels uint32, bpp float64) float64 {
	total := 0.0
	for k := uint32(0); k < levels; k++ {
		total += float64(w*h) * bpp
		if w > 1 {
			w >>= 1
		}
		if h > 1 {
			h >>= 1
		}
	}
	return total
}

// Unswizzled devolve o payload com cada nível em ordem linear quando
// necessário. DXT é sempre linear; formatos não comprimidos só mudam se o
// bit 0x20 estiver limpo. Níveis são tratados separadamente (dimensões pela
// metade). A transformação é uma permutação (Morton), portanto reversível
// (ver MortonSwizzle).
func (t *Texture) Unswizzled() []byte {
	out := make([]byte, len(t.Payload))
	copy(out, t.Payload)
	if t.Linear || t.Format == "DXT1" || t.Format == "DXT3" || t.Format == "DXT5" {
		return out
	}
	bpp := int(formatsByLabel(t.Format))
	if bpp <= 0 {
		return out
	}
	off := 0
	w, h, levels := int(t.Width), int(t.Height), int(t.MipLevels)
	for k := 0; k < levels; k++ {
		size := w * h * bpp
		if off+size > len(out) {
			break
		}
		level := MortonUnswizzle(out[off:off+size], w, h, bpp)
		copy(out[off:off+size], level)
		off += size
		if w > 1 {
			w >>= 1
		}
		if h > 1 {
			h >>= 1
		}
	}
	return out
}

// formatsByLabel devolve o bpp pelo rótulo (auxiliar do Unswizzled).
func formatsByLabel(name string) float64 {
	for _, f := range formats {
		if f.name == name {
			return f.bpp
		}
	}
	return 0
}

// MortonIndex devolve o índice Z-order (Morton) de (x,y).
func MortonIndex(x, y int) int {
	idx, bit := 0, 0
	for (x|y)>>bit > 0 {
		idx |= ((x >> bit) & 1) << (2 * bit)
		idx |= ((y >> bit) & 1) << (2*bit + 1)
		bit++
	}
	return idx
}

// MortonUnswizzle converte uma imagem em ordem Morton para linear.
// bpp é o tamanho do elemento (1, 2 ou 4).
func MortonUnswizzle(data []byte, w, h, bpp int) []byte {
	out := make([]byte, len(data))
	if w <= 0 || h <= 0 || bpp <= 0 || w*h*bpp > len(data) {
		copy(out, data)
		return out
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			src := MortonIndex(x, y) * bpp
			dst := (y*w + x) * bpp
			copy(out[dst:dst+bpp], data[src:src+bpp])
		}
	}
	return out
}

// MortonSwizzle é a inversa de MortonUnswizzle (para o re-encode).
func MortonSwizzle(data []byte, w, h, bpp int) []byte {
	out := make([]byte, len(data))
	if w <= 0 || h <= 0 || bpp <= 0 || w*h*bpp > len(data) {
		copy(out, data)
		return out
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst := MortonIndex(x, y) * bpp
			src := (y*w + x) * bpp
			copy(out[dst:dst+bpp], data[src:src+bpp])
		}
	}
	return out
}

// assetPathOf varre as strings ASCII do container até o payload e devolve a
// que termina em ".dds" (a mesma regra do ddsphyre para o DX11). Havendo
// mais de uma, prefere a que tem pasta (caminho completo).
func assetPathOf(container []byte) string {
	only := ""
	start := 0
	for i := 0; i <= len(container); i++ {
		if i < len(container) && container[i] != 0 {
			continue
		}
		chunk := container[start:i]
		start = i + 1

		if !isPrintASCII(chunk) || len(chunk) < len(".dds") ||
			!strings.EqualFold(string(chunk[len(chunk)-len(".dds"):]), ".dds") {
			continue
		}
		s := string(chunk)
		if strings.ContainsRune(s, '/') {
			return s
		}
		if only == "" {
			only = s
		}
	}
	return only
}

func isPrintASCII(b []byte) bool {
	if len(b) == 0 {
		return false
	}
	for _, c := range b {
		if c < 0x20 || c > 0x7e {
			return false
		}
	}
	return true
}
