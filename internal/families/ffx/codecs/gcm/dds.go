package gcm

import (
	"encoding/binary"
	"fmt"
)

// DDS (DirectDraw Surface): extração e reempacotamento do payload GCM.
//
// O payload do GCM NÃO é DDS: é dado nativo do RSX (DXT linear; não
// comprimido em ordem Morton salvo o bit 0x20). Para editar no app/Ferramentas
// externas, ExtractToDDS desembaralha e monta um DDS padrão; PackDDS faz o
// caminho inverso (swap de 1555/4444, re-swizzle por mip e troca do payload
// dentro do container original).
//
// Restrição desta primeira versão (espelha o PackDDS do DX11): o DDS precisa
// ter o MESMO formato, dimensões e número de níveis do container. Mudar
// dimensões/mips exigiria re-layout do container (metadados e tamanho), que
// fica para a etapa seguinte.

const (
	ddsHeaderLen = 128

	ddsFlagCaps        = 0x1
	ddsFlagHeight      = 0x2
	ddsFlagWidth       = 0x4
	ddsFlagPitch       = 0x8
	ddsFlagPixelFormat = 0x1000
	ddsFlagMipMapCount = 0x20000
	ddsFlagLinearSize  = 0x80000

	ddpfAlphaPixels = 0x1
	ddpfAlpha       = 0x2
	ddpfFourCC      = 0x4
	ddpfRGB         = 0x40
	ddpfLuminance   = 0x20000

	ddsCapsComplex = 0x8
	ddsCapsTexture = 0x1000
	ddsCapsMipmap  = 0x400000
)

// ExtractToDDS devolve o arquivo DDS (header de 128 bytes + payload linear).
func (t *Texture) ExtractToDDS() ([]byte, error) {
	header, err := ddsHeader(t.Format, t.Width, t.Height, t.MipLevels, t.Cube)
	if err != nil {
		return nil, err
	}
	payload := t.Unswizzled()
	if needsEndianSwap(t.Format) {
		swap16(payload)
	}
	out := make([]byte, 0, len(header)+len(payload))
	out = append(out, header...)
	out = append(out, payload...)
	return out, nil
}

// PackDDS reempacota um DDS editado sobre o container GCM original e devolve
// o container completo. Mesmo formato/dimensões/mips (ver doc do arquivo).
func PackDDS(original, dds []byte) ([]byte, error) {
	t, err := Parse(original)
	if err != nil {
		return nil, err
	}
	format, w, h, levels, err := parseDDS(dds)
	if err != nil {
		return nil, err
	}
	if format != t.Format {
		return nil, fmt.Errorf("gcm: mudança de formato não suportada (container %q, DDS %q)", t.Format, format)
	}
	if w != t.Width || h != t.Height {
		return nil, fmt.Errorf("gcm: dimensões diferentes (container %dx%d, DDS %dx%d)", t.Width, t.Height, w, h)
	}
	if levels != t.MipLevels {
		return nil, fmt.Errorf("gcm: mips diferentes (container %d, DDS %d)", t.MipLevels, levels)
	}
	payload := dds[ddsHeaderLen:]
	if len(payload) != len(t.Payload) {
		return nil, fmt.Errorf("gcm: payload de %d bytes (esperado %d para este container)", len(payload), len(t.Payload))
	}
	store := append([]byte(nil), payload...)
	if needsEndianSwap(t.Format) {
		swap16(store)
	}
	if !t.Linear && !isCompressed(t.Format) {
		store = t.swizzlePerMip(store)
	}
	out := append([]byte(nil), original...)
	copy(out[int(t.DataOffset):], store)
	return out, nil
}

// swizzlePerMip aplica Morton em cada nível (dimensões pela metade).
func (t *Texture) swizzlePerMip(payload []byte) []byte {
	out := make([]byte, len(payload))
	copy(out, payload)
	bpp := int(bppOfLabel(t.Format))
	if bpp <= 0 {
		return out
	}
	off := 0
	w, h := int(t.Width), int(t.Height)
	for k := 0; k < int(t.MipLevels); k++ {
		size := w * h * bpp
		if off+size > len(out) {
			break
		}
		level := MortonSwizzle(out[off:off+size], w, h, bpp)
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

// isCompressed informa se o formato é DXT (sempre linear no RSX).
func isCompressed(format string) bool {
	for _, f := range formats {
		if f.name == format {
			return f.compressed
		}
	}
	return false
}

func bppOfLabel(format string) float64 {
	for _, f := range formats {
		if f.name == format {
			return f.bpp
		}
	}
	return 0
}

// needsEndianSwap marca os formatos de 16 bits por componente que o RSX
// guarda em big-endian e o DDS espera em little-endian (o mesmo swap do
// plugin do Noesis).
func needsEndianSwap(format string) bool {
	return format == "ARGB1555" || format == "ARGB4444"
}

func swap16(data []byte) {
	for i := 0; i+1 < len(data); i += 2 {
		data[i], data[i+1] = data[i+1], data[i]
	}
}

// ddsHeader monta o header DDS para o formato/dimensões/níveis.
func ddsHeader(format string, w, h, levels uint32, cube bool) ([]byte, error) {
	b := make([]byte, ddsHeaderLen)
	be := binary.LittleEndian
	copy(b[0:4], "DDS ")
	be.PutUint32(b[4:8], 124)
	be.PutUint32(b[8:12], ddsFlagCaps|ddsFlagHeight|ddsFlagWidth|ddsFlagPixelFormat)
	be.PutUint32(b[12:16], h)
	be.PutUint32(b[16:20], w)
	be.PutUint32(b[24:28], 1) // depth
	be.PutUint32(b[28:32], levels)
	if levels > 1 {
		be.PutUint32(b[8:12], be.Uint32(b[8:12])|ddsFlagMipMapCount)
	}
	be.PutUint32(b[76:80], 32) // pf size
	be.PutUint32(b[88:92], 32) // bits (default)
	caps := uint32(ddsCapsTexture)
	if levels > 1 {
		caps |= ddsCapsComplex | ddsCapsMipmap
	}

	switch format {
	case "DXT1", "DXT3", "DXT5":
		be.PutUint32(b[8:12], be.Uint32(b[8:12])|ddsFlagLinearSize)
		be.PutUint32(b[80:84], ddpfFourCC)
		copy(b[84:88], format)
		be.PutUint32(b[92:96], 0)
		be.PutUint32(b[96:100], 0)
		be.PutUint32(b[100:104], 0)
		be.PutUint32(b[104:108], 0)
		if format == "DXT1" {
			be.PutUint32(b[20:24], w*h/2)
		} else {
			be.PutUint32(b[20:24], w*h)
		}
	case "ARGB8":
		be.PutUint32(b[8:12], be.Uint32(b[8:12])|ddsFlagPitch)
		be.PutUint32(b[80:84], ddpfAlphaPixels|ddpfRGB)
		be.PutUint32(b[88:92], 32)
		be.PutUint32(b[92:96], 0x00FF0000)
		be.PutUint32(b[96:100], 0x0000FF00)
		be.PutUint32(b[100:104], 0x000000FF)
		be.PutUint32(b[104:108], 0xFF000000)
		be.PutUint32(b[20:24], 4*w)
	case "ARGB1555", "ARGB4444":
		be.PutUint32(b[8:12], be.Uint32(b[8:12])|ddsFlagPitch)
		be.PutUint32(b[80:84], ddpfAlphaPixels|ddpfRGB)
		be.PutUint32(b[88:92], 16)
		if format == "ARGB1555" {
			be.PutUint32(b[92:96], 0x7C00)
			be.PutUint32(b[96:100], 0x03E0)
			be.PutUint32(b[100:104], 0x001F)
			be.PutUint32(b[104:108], 0x8000)
		} else {
			be.PutUint32(b[92:96], 0x0F00)
			be.PutUint32(b[96:100], 0x00F0)
			be.PutUint32(b[100:104], 0x000F)
			be.PutUint32(b[104:108], 0xF000)
		}
		be.PutUint32(b[20:24], 2*w)
	case "L8":
		be.PutUint32(b[8:12], be.Uint32(b[8:12])|ddsFlagPitch)
		be.PutUint32(b[80:84], ddpfLuminance)
		be.PutUint32(b[88:92], 8)
		be.PutUint32(b[92:96], 0xFF)
		be.PutUint32(b[20:24], w)
	case "A8":
		be.PutUint32(b[8:12], be.Uint32(b[8:12])|ddsFlagPitch)
		be.PutUint32(b[80:84], ddpfAlpha)
		be.PutUint32(b[88:92], 8)
		be.PutUint32(b[104:108], 0xFF)
		be.PutUint32(b[20:24], w)
	case "LA88":
		be.PutUint32(b[8:12], be.Uint32(b[8:12])|ddsFlagPitch)
		be.PutUint32(b[80:84], ddpfLuminance|ddpfAlphaPixels)
		be.PutUint32(b[88:92], 16)
		be.PutUint32(b[92:96], 0x00FF)
		be.PutUint32(b[104:108], 0xFF00)
		be.PutUint32(b[20:24], 2*w)
	default:
		return nil, fmt.Errorf("gcm: formato %q sem header DDS", format)
	}
	be.PutUint32(b[108:112], caps)
	if cube {
		// DDSCAPS_COMPLEX + DDSCAPS2_CUBEMAP e as 6 faces.
		be.PutUint32(b[108:112], be.Uint32(b[108:112])|ddsCapsComplex)
		be.PutUint32(b[112:116], 0xFE00)
	}
	return b, nil
}

// parseDDS devolve formato canônico, dimensões e nº de níveis do header.
func parseDDS(data []byte) (format string, w, h, levels uint32, err error) {
	if len(data) < ddsHeaderLen {
		return "", 0, 0, 0, fmt.Errorf("dds: %d bytes, esperado ao menos %d", len(data), ddsHeaderLen)
	}
	if string(data[0:4]) != "DDS " {
		return "", 0, 0, 0, fmt.Errorf("dds: magic %q inválido", string(data[0:4]))
	}
	le := binary.LittleEndian
	if size := le.Uint32(data[4:8]); size != 124 {
		return "", 0, 0, 0, fmt.Errorf("dds: dwSize=%d (esperado 124)", size)
	}
	h = le.Uint32(data[12:16])
	w = le.Uint32(data[16:20])
	levels = le.Uint32(data[28:32])
	if levels == 0 {
		levels = 1
	}
	if w == 0 || h == 0 {
		return "", 0, 0, 0, fmt.Errorf("dds: dimensões %dx%d inválidas", w, h)
	}
	pfFlags := le.Uint32(data[80:84])
	bits := le.Uint32(data[88:92])
	r := le.Uint32(data[92:96])
	g := le.Uint32(data[96:100])
	bl := le.Uint32(data[100:104])
	a := le.Uint32(data[104:108])

	if pfFlags&ddpfFourCC != 0 {
		switch string(data[84:88]) {
		case "DXT1":
			format = "DXT1"
		case "DXT3":
			format = "DXT3"
		case "DXT5":
			format = "DXT5"
		default:
			return "", 0, 0, 0, fmt.Errorf("dds: FourCC %q não suportado", string(data[84:88]))
		}
		return format, w, h, levels, nil
	}
	switch {
	case bits == 32 && r == 0x00FF0000 && g == 0x0000FF00 && bl == 0x000000FF && a == 0xFF000000:
		format = "ARGB8"
	case bits == 16 && r == 0x7C00 && g == 0x03E0 && bl == 0x001F && a == 0x8000:
		format = "ARGB1555"
	case bits == 16 && r == 0x0F00 && g == 0x00F0 && bl == 0x000F && a == 0xF000:
		format = "ARGB4444"
	case bits == 16 && r == 0x00FF && a == 0xFF00 && pfFlags&ddpfLuminance != 0:
		format = "LA88"
	case bits == 8 && r == 0xFF && pfFlags&ddpfLuminance != 0:
		format = "L8"
	case bits == 8 && a == 0xFF && pfFlags&ddpfAlpha != 0:
		format = "A8"
	default:
		return "", 0, 0, 0, fmt.Errorf("dds: pixel format não reconhecido (bits=%d masks=%08X/%08X/%08X/%08X)", bits, r, g, bl, a)
	}
	return format, w, h, levels, nil
}
