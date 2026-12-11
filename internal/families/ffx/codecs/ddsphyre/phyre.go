// Package ddsphyre lê, extrai e (re)empacota texturas PhyreEngine do
// FDX HD no formato DX11 (*.dds.phyre).
//
// O container é auto-descritivo: o bloco *namespace* declara classes,
// membros e a tabela de strings, de onde saem os offsets de
// width/height/mips — nada é hardcoded. O payload a partir de dataOffset
// JÁ É um arquivo DDS, então extrair é header DDS + cópia bruta e
// reempacotar é reescrever o payload e os campos que ele altera.
//
// Port fiel de dds-phyre-tool (PhyrePlatform.cpp / PhyrePlatformDX11.cpp):
//   - magic little-endian 0x50485952 (no disco os bytes são "RYHP";
//     arquivo big-endian "PHYR" é rejeitado);
//   - platformId 0x44583131 ("DX11" no disco);
//   - size == 84 (21 campos uint32) e namespaceSize cabendo no arquivo.
package ddsphyre

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/ffx/codecs/gcm"
)

// Constantes do container DX11 (todas little-endian).
const (
	// PhyreMagic é o magic lido little-endian: 0x50485952 = "PHYR" em BE.
	PhyreMagic = 0x50485952
	// phyreMagicBE é o mesmo magic gravado big-endian (não suportado).
	phyreMagicBE = 0x52594850
	// PlatformIDDX11 é o platformId do DX11: 0x44583131 = "DX11" em BE.
	PlatformIDDX11 = 0x44583131
	// PlatformIDGNM é o platformId do PS4 gravado LE: bytes 02 4D 4E 47
	// no disco ("GNM" + versão 0x02 no byte alto).
	PlatformIDGNM = 0x474E4D02
	// PlatformIDNVN é o platformId do Nintendo Switch: bytes 00 4E 56 4E
	// no disco ("NVN"). Mesmo header LE de 88 B do GNM, payload no layout
	// block-linear do Tegra (ver nvn.go).
	PlatformIDNVN = 0x4E564E00

	// Suffix é a extensão dos arquivos de textura.
	Suffix = ".dds.phyre"

	dx11HeaderSize = 84
	gnmHeaderSize  = 88
	nvnHeaderSize  = 88
	// gnmPlatformMask/gnmPlatformBase aceitam qualquer versão do GNM.
	gnmPlatformMask = 0xFFFFFF00
	gnmPlatformBase = 0x474E4D00
	// nvnPlatformMask/nvnPlatformBase aceitam qualquer versão do NVN.
	nvnPlatformMask  = 0xFFFFFF00
	nvnPlatformBase  = 0x4E564E00
	nsHeaderSize     = 32
	classDescLen     = 36
	memberDescLen    = 24
	instanceDescLen  = 36
	userFixupLen     = 12
	ddsHeaderLen     = 128
	ddsHeaderBodyLen = 124
)

// Offsets dos campos do _tDX11Header (21 × uint32).
const (
	offMagic               = 0
	offSize                = 4
	offNamespaceSize       = 8
	offPlatformID          = 12
	offInstanceListCount   = 16
	offArrayFixupSize      = 20
	offPointerFixupSize    = 28
	offPointerArrayFixupSz = 36
	offUserFixupCount      = 48
	offUserFixupDataSize   = 52
	offTotalDataSize       = 56
	offMaxTextureBufSize   = 80
)

// Offsets dos campos do _tNamespaceHeader (8 × uint32).
const (
	nsOffSize               = 4
	nsOffTypeCount          = 8
	nsOffClassCount         = 12
	nsOffClassDataMemberCnt = 16
	nsOffStringTableSize    = 20
	nsOffDefaultBufferCount = 24
	nsOffDefaultBufferSize  = 28
)

// Offsets dentro de um _tNamespaceClassDescriptor e de um
// _tNamespaceDataMember.
const (
	classOffNameOffset      = 8
	classOffDataMemberCount = 12
	memberOffNameOffset     = 0
	memberOffValueOffset    = 8
	instanceOffClassID      = 0
	instanceOffSize         = 8
	userFixupOffTypeID      = 0
	userFixupOffSize        = 4
	userFixupOffOffset      = 8
)

// Texture é o resultado do parse de um .dds.phyre.
type Texture struct {
	// Platform é o container de origem: "DX11" (Steam/PC), "GCM" (PS3),
	// "GNM" (PS4) ou "NVN" (Nintendo Switch).
	Platform string
	// gcm é o container GCM parseado (nil fora do PS3).
	gcm *gcm.Texture

	// Format é a string do Phyre ("DXT1", "DXT3", "DXT5", "BC5",
	// "ARGB8", "A8", "L8"), vinda do fixup[1] → PTextureFormatBase.
	Format           string
	Width            uint32
	Height           uint32
	MipmapCount      uint32
	MaxMipmapLevel   uint32
	TextureFlags     uint32
	MaxTextureBuffer uint32

	// Offsets absolutos (byte 0 do arquivo).
	InfoOffset      uint64
	DataOffset      uint64
	FixupOffset     uint64
	FixupDataOffset uint64

	// Offsets dos membros dentro do objeto, relativos a InfoOffset.
	widthOffset        uint64
	heightOffset       uint64
	mipmapCountOffset  uint64
	maxMipmapLevelOffs uint64

	// Raw é o arquivo completo; Payload é Raw[DataOffset:] — o DDS puro.
	Raw     []byte
	Payload []byte

	// AssetPath é o caminho interno do asset embutido na string table
	// (ex.: "PS3Data/help_es/helpgra/help10.dds"). Só INFO de exibição:
	// o prefixo "PS3Data/" é o caminho que o jogo lê dentro da árvore e
	// nunca participa do encode (Import/Save trabalham pelo id da árvore).
	// "" quando o container não declara nenhum.
	AssetPath string
}

// le32 lê um uint32 little-endian com checagem de faixa.
func le32(b []byte, off uint64) (uint32, error) {
	if off > uint64(len(b)) || uint64(len(b))-off < 4 {
		return 0, fmt.Errorf("offset %d fora do buffer (%d bytes)", off, len(b))
	}
	return binary.LittleEndian.Uint32(b[int(off):]), nil
}

func mustLE32(b []byte, off uint64) uint32 {
	v, _ := le32(b, off)
	return v
}

// put32 grava um uint32 little-endian sem checagem (só em buffers que o
// próprio pacote montou com tamanho conhecido).
func put32(b []byte, off uint64, v uint32) {
	binary.LittleEndian.PutUint32(b[int(off):], v)
}

// cstr extrai uma string terminada em NUL a partir de off. ok=false
// significa "fora do buffer" (offset inválido no namespace).
func cstr(b []byte, off uint64) (string, bool) {
	if off >= uint64(len(b)) {
		return "", false
	}
	rest := b[int(off):]
	for i := range rest {
		if rest[i] == 0 {
			return string(rest[:i]), true
		}
	}
	return string(rest), true
}

// assetPathOf devolve o caminho interno do asset gravado no container
// (ex.: "PS3Data/help_es/helpgra/help10.dds") — é o caminho que o próprio
// jogo usa na leitura, independente de onde o arquivo está agora: serve
// inclusive para um .dds.phyre avulso, aberto sem árvore de diretórios.
//
// A string mora DEPOIS da string table, no bloco de instância/dados, então
// a varredura é pelo container inteiro até o payload — nunca pelos pixels,
// que vêm depois de DataOffset. Um container declara UMA string ".dds"
// (verificado em toda a árvore das duas versões); havendo mais de uma,
// prefere a que tem pasta (caminho completo) e cai no basename. Só
// ASCII imprimível conta: lixo binário que termine em ".dds" por acaso é
// descartado. Container que traz apenas o basename (caso raro, ex.:
// "AutoSaving.dds") volta igual — sem pasta não há idioma a tirar dali e
// o chamador recorre ao id da árvore. "" = sem candidato.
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

// isPrintASCII diz se a região é toda ASCII imprimível (0x20–0x7E) — o que
// separa as strings de verdade do lixo binário que ocupa os mesmos bytes.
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

// IsGNM é a checagem rápida do container do PS4: magic "RYHP" LE, header de
// 88 bytes e platformId LE com os 3 bytes altos de "GNM" (o byte baixo é a
// versão, 0x02 nos arquivos medidos).
func IsGNM(data []byte) bool {
	if len(data) < gnmHeaderSize {
		return false
	}
	return mustLE32(data, offMagic) == PhyreMagic &&
		mustLE32(data, offSize) == gnmHeaderSize &&
		mustLE32(data, offPlatformID)&gnmPlatformMask == gnmPlatformBase
}

// IsNVN é a checagem rápida do container do Switch: magic "RYHP" LE, header
// de 88 bytes e platformId LE com os 3 bytes altos de "NVN" (0x4E564E00 nos
// arquivos medidos). Mesmo header do GNM; o payload é que é outro
// (block-linear do Tegra — ver nvn.go).
func IsNVN(data []byte) bool {
	if len(data) < nvnHeaderSize {
		return false
	}
	return mustLE32(data, offMagic) == PhyreMagic &&
		mustLE32(data, offSize) == nvnHeaderSize &&
		mustLE32(data, offPlatformID)&nvnPlatformMask == nvnPlatformBase
}

// IsPhyre é a checagem rápida (equivalente a isFormatSupported): aceita o
// container DX11 (Steam), o GCM do PS3, o GNM do PS4 e o NVN do Switch.
func IsPhyre(data []byte) bool {
	if gcm.IsGCM(data) || IsGNM(data) || IsNVN(data) {
		return true
	}
	if len(data) < dx11HeaderSize {
		return false
	}
	ns := uint64(mustLE32(data, offNamespaceSize))
	return mustLE32(data, offMagic) == PhyreMagic &&
		mustLE32(data, offSize) == dx11HeaderSize &&
		mustLE32(data, offPlatformID) == PlatformIDDX11 &&
		uint64(dx11HeaderSize)+ns <= uint64(len(data))
}

// ParseFile lê um .dds.phyre do disco.
func ParseFile(path string) (*Texture, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("lendo %s: %w", filepath.Base(path), err)
	}
	return Parse(raw)
}

// Parse decodifica o container e devolve os metadados da textura mais o
// payload bruto (Raw[DataOffset:]) na ordem da plataforma:
//
//   - DX11 (Steam): payload em ordem linear de DDS;
//   - GCM (PS3): payload nativo do RSX (Morton nos formatos não comprimidos);
//   - GNM (PS4): payload em tiles 8×8 + Morton (ver gnm.go);
//   - NVN (Switch): payload block-linear do Tegra (ver nvn.go).
func Parse(data []byte) (*Texture, error) {
	if gcm.IsGCM(data) {
		return parseGCM(data)
	}
	if IsGNM(data) {
		return parseLE(data, gnmHeaderSize, "GNM")
	}
	if IsNVN(data) {
		return parseLE(data, nvnHeaderSize, "NVN")
	}
	if len(data) < dx11HeaderSize {
		return nil, fmt.Errorf("dds.phyre: arquivo de %d bytes não cabe no header DX11 (%d)", len(data), dx11HeaderSize)
	}
	if magic := mustLE32(data, offMagic); magic != PhyreMagic {
		if magic == phyreMagicBE {
			return nil, fmt.Errorf("dds.phyre: magic big-endian (PHYR) não é suportado")
		}
		return nil, fmt.Errorf("dds.phyre: magic inválido 0x%08X (esperado 0x%08X)", magic, PhyreMagic)
	}
	if size := mustLE32(data, offSize); size != dx11HeaderSize {
		return nil, fmt.Errorf("dds.phyre: size=%d (esperado %d)", size, dx11HeaderSize)
	}
	if platform := mustLE32(data, offPlatformID); platform != PlatformIDDX11 {
		return nil, fmt.Errorf("dds.phyre: platformId=0x%08X (só DX11=0x%08X, GCM e GNM são suportados)", platform, PlatformIDDX11)
	}
	return parseLE(data, dx11HeaderSize, "DX11")
}

// parseLE decodifica os containers LE (DX11/GNM): o header tem 84 ou 88
// bytes, mas o namespace, a lista de instâncias e os fixups usam o mesmo
// layout. O platformId já foi validado pelo chamador.
func parseLE(data []byte, headerSize int, platform string) (*Texture, error) {
	if len(data) < headerSize {
		return nil, fmt.Errorf("dds.phyre: arquivo de %d bytes não cabe no header %s (%d)", len(data), platform, headerSize)
	}
	if size := mustLE32(data, offSize); size != uint32(headerSize) {
		return nil, fmt.Errorf("dds.phyre: size=%d (esperado %d para %s)", size, headerSize, platform)
	}

	nsSize := uint64(mustLE32(data, offNamespaceSize))
	if uint64(headerSize)+nsSize > uint64(len(data)) {
		return nil, fmt.Errorf("dds.phyre: namespace de %d bytes não cabe no arquivo de %d", nsSize, len(data))
	}

	ns, err := newNamespace(data[headerSize:int(uint64(headerSize)+nsSize)])
	if err != nil {
		return nil, err
	}

	instCount := uint64(mustLE32(data, offInstanceListCount))
	userFixupCount := uint64(mustLE32(data, offUserFixupCount))
	userFixupDataSize := uint64(mustLE32(data, offUserFixupDataSize))
	totalDataSize := uint64(mustLE32(data, offTotalDataSize))

	// A lista de instâncias começa logo após o namespace; a instância
	// PTexture2D é a primeira cujo nome de classe casa (1-based).
	instBase := uint64(headerSize) + nsSize
	var textureInstanceStart uint64
	found := false
	for i := uint64(0); i < instCount; i++ {
		off := instBase + i*instanceDescLen
		classID, err := le32(data, off+instanceOffClassID)
		if err != nil {
			return nil, fmt.Errorf("dds.phyre: instância %d: %w", i, err)
		}
		if classID == 0 || uint64(classID) > ns.classCount {
			return nil, fmt.Errorf("dds.phyre: instância %d tem classId %d inválido", i, classID)
		}
		name, err := ns.className(classID)
		if err != nil {
			return nil, err
		}
		if name == "PTexture2D" {
			found = true
			break
		}
		sizeField, err := le32(data, off+instanceOffSize)
		if err != nil {
			return nil, fmt.Errorf("dds.phyre: instância %d: %w", i, err)
		}
		textureInstanceStart += uint64(sizeField)
	}
	if !found {
		return nil, fmt.Errorf("dds.phyre: instância PTexture2D não encontrada (arquivo não suportado)")
	}

	infoOffset := instBase + instCount*instanceDescLen + textureInstanceStart
	members, err := ns.textureMembers()
	if err != nil {
		return nil, err
	}
	t := &Texture{
		Platform:           platform,
		InfoOffset:         infoOffset,
		widthOffset:        members.width,
		heightOffset:       members.height,
		mipmapCountOffset:  members.mipmapCount,
		maxMipmapLevelOffs: members.maxMipmapLevel,
		Raw:                data,
	}
	if t.Width, err = le32(data, infoOffset+members.width); err != nil {
		return nil, fmt.Errorf("dds.phyre: lendo width: %w", err)
	}
	if t.Height, err = le32(data, infoOffset+members.height); err != nil {
		return nil, fmt.Errorf("dds.phyre: lendo height: %w", err)
	}
	if t.MipmapCount, err = le32(data, infoOffset+members.mipmapCount); err != nil {
		return nil, fmt.Errorf("dds.phyre: lendo mipmapCount: %w", err)
	}
	if t.MaxMipmapLevel, err = le32(data, infoOffset+members.maxMipmapLevel); err != nil {
		return nil, fmt.Errorf("dds.phyre: lendo maxMipLevel: %w", err)
	}
	if t.TextureFlags, err = le32(data, infoOffset+members.textureFlags); err != nil {
		return nil, fmt.Errorf("dds.phyre: lendo textureFlags: %w", err)
	}
	t.MaxTextureBuffer = mustLE32(data, offMaxTextureBufSize)

	// User fixup: os dados vêm antes das entradas; o fixup[1] aponta para
	// a string de formato (fixup[0] é o nome da classe).
	t.FixupDataOffset = instBase + instCount*instanceDescLen + totalDataSize
	if t.FixupDataOffset+userFixupDataSize > uint64(len(data)) {
		return nil, fmt.Errorf("dds.phyre: user fixup data de %d bytes não cabe no arquivo", userFixupDataSize)
	}
	t.FixupOffset = t.FixupDataOffset + userFixupDataSize
	if userFixupCount < 2 {
		return nil, fmt.Errorf("dds.phyre: %d user fixups (esperado ao menos 2)", userFixupCount)
	}
	fixup, err := le32(data, t.FixupOffset+userFixupLen+userFixupOffTypeID)
	if err != nil {
		return nil, fmt.Errorf("dds.phyre: lendo fixup[1]: %w", err)
	}
	if uint64(fixup) >= ns.typeCount {
		return nil, fmt.Errorf("dds.phyre: fixup[1].typeId %d >= typeCount %d", fixup, ns.typeCount)
	}
	typeName, err := ns.typeName(fixup)
	if err != nil {
		return nil, err
	}
	if typeName != "PTextureFormatBase" {
		return nil, fmt.Errorf("dds.phyre: formato de textura não encontrado (typeId %d = %q)", fixup, typeName)
	}
	fixupSize, err := le32(data, t.FixupOffset+userFixupLen+userFixupOffSize)
	if err != nil {
		return nil, fmt.Errorf("dds.phyre: lendo fixup[1].size: %w", err)
	}
	fixupOff, err := le32(data, t.FixupOffset+userFixupLen+userFixupOffOffset)
	if err != nil {
		return nil, fmt.Errorf("dds.phyre: lendo fixup[1].offset: %w", err)
	}
	fixupData := data[t.FixupDataOffset:int(t.FixupDataOffset+userFixupDataSize)]
	if uint64(fixupOff) >= uint64(len(fixupData)) {
		return nil, fmt.Errorf("dds.phyre: fixup[1].offset %d fora do buffer de %d bytes", fixupOff, len(fixupData))
	}
	format, ok := cstr(fixupData, uint64(fixupOff))
	if !ok || format == "" {
		return nil, fmt.Errorf("dds.phyre: string de formato vazia")
	}
	_ = fixupSize
	t.Format = format

	// dataOffset: soma de todas as seções até o payload.
	dataOffset, err := dataOffsetLE(data, headerSize)
	if err != nil {
		return nil, fmt.Errorf("dds.phyre: %w", err)
	}
	t.DataOffset = dataOffset
	t.Payload = data[int(dataOffset):]
	// Caminho interno do asset (info de exibição): mora no bloco do
	// container, antes dos pixels — por isso a varredura é até o payload.
	t.AssetPath = assetPathOf(data[:int(dataOffset)])

	return t, nil
}

// parseGCM monta o Texture a partir do container GCM do PS3. MipmapCount
// segue a convenção do DX11 (mips EXTRAS; o GCM conta níveis).
func parseGCM(data []byte) (*Texture, error) {
	gt, err := gcm.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("dds.phyre GCM: %w", err)
	}
	mips := uint32(0)
	if gt.MipLevels > 1 {
		mips = gt.MipLevels - 1
	}
	return &Texture{
		Platform:       "GCM",
		Format:         gt.Format,
		Width:          gt.Width,
		Height:         gt.Height,
		MipmapCount:    mips,
		MaxMipmapLevel: mips,
		DataOffset:     gt.DataOffset,
		Payload:        gt.Payload,
		Raw:            data,
		AssetPath:      gt.AssetPath,
		gcm:            gt,
	}, nil
}

// dataOffsetOf devolve o offset do payload — o ponto onde acaba o container
// e começa a imagem — lendo SOMENTE o header, sem decodificar o namespace.
//
// É a mesma fórmula do Parse, isolada porque o índice de duplicatas varre
// milhares de arquivos e só precisa desse limite: o payload é a imagem, o
// namespace é o que carrega o nome/caminho do arquivo (que muda de cópia
// para cópia e por isso torna inútil o hash do arquivo inteiro).
func dataOffsetOf(data []byte) (uint64, error) {
	if gcm.IsGCM(data) {
		t, err := gcm.Parse(data)
		if err != nil {
			return 0, err
		}
		return t.DataOffset, nil
	}
	if IsGNM(data) {
		return dataOffsetLE(data, gnmHeaderSize)
	}
	return dataOffsetLE(data, dx11HeaderSize)
}

// dataOffsetLE é a fórmula comum dos containers LE (DX11/GNM), com o header
// de 84 ou 88 bytes.
func dataOffsetLE(data []byte, headerSize int) (uint64, error) {
	if len(data) < headerSize {
		return 0, fmt.Errorf("arquivo de %d bytes não cabe no header (%d)", len(data), headerSize)
	}
	if !IsPhyre(data) {
		return 0, fmt.Errorf("não é um .dds.phyre válido (magic/size/platformId)")
	}

	nsSize := uint64(mustLE32(data, offNamespaceSize))
	instCount := uint64(mustLE32(data, offInstanceListCount))
	userFixupCount := uint64(mustLE32(data, offUserFixupCount))
	userFixupDataSize := uint64(mustLE32(data, offUserFixupDataSize))
	totalDataSize := uint64(mustLE32(data, offTotalDataSize))

	off := uint64(headerSize) + nsSize +
		instCount*instanceDescLen +
		totalDataSize +
		userFixupDataSize +
		userFixupCount*userFixupLen +
		uint64(mustLE32(data, offPointerArrayFixupSz)) +
		uint64(mustLE32(data, offPointerFixupSize)) +
		uint64(mustLE32(data, offArrayFixupSize))
	if off > uint64(len(data)) {
		return 0, fmt.Errorf("dataOffset %d além do fim do arquivo (%d)", off, len(data))
	}
	return off, nil
}

// textureMembers localiza no namespace os offsets de width/height (em
// PTexture2DBase) e de mips/flags (em PTextureCommonBase).
type textureMemberOffsets struct {
	width          uint64
	height         uint64
	mipmapCount    uint64
	maxMipmapLevel uint64
	textureFlags   uint64
}

func (n *namespace) textureMembers() (textureMemberOffsets, error) {
	var out textureMemberOffsets

	base, baseCount, ok := n.findClass("PTexture2DBase")
	if !ok {
		return out, fmt.Errorf("dds.phyre: classe PTexture2DBase não encontrada (sem width/height)")
	}
	common_, commonCount, ok := n.findClass("PTextureCommonBase")
	if !ok {
		return out, fmt.Errorf("dds.phyre: classe PTextureCommonBase não encontrada (sem info de mipmap)")
	}

	for _, want := range []struct {
		name string
		dst  *uint64
	}{
		{"m_height", &out.height},
		{"m_width", &out.width},
	} {
		off, err := n.findMember(base, baseCount, want.name)
		if err != nil {
			return out, err
		}
		*want.dst = off
	}
	for _, want := range []struct {
		name string
		dst  *uint64
	}{
		{"m_mipmapCount", &out.mipmapCount},
		{"m_maxMipLevel", &out.maxMipmapLevel},
		{"m_textureFlags", &out.textureFlags},
	} {
		off, err := n.findMember(common_, commonCount, want.name)
		if err != nil {
			return out, err
		}
		*want.dst = off
	}
	if out.width == 0 && out.height == 0 {
		return out, fmt.Errorf("dds.phyre: offsets de width/height não resolvidos")
	}
	return out, nil
}

// ExtractToDDS monta o arquivo DDS: header de 128 bytes preparado a partir
// dos metadados + payload na ordem linear (o GNM é desembaralhado; o GCM
// usa o Morton do RSX).
func (t *Texture) ExtractToDDS() ([]byte, error) {
	if t.gcm != nil {
		return t.gcm.ExtractToDDS()
	}
	payload := t.Payload
	switch t.Platform {
	case "GNM":
		var err error
		payload, err = gnmUnswizzle(t.Payload, t.Width, t.Height, t.MipmapCount, t.Format)
		if err != nil {
			return nil, err
		}
	case "NVN":
		var err error
		payload, err = nvnUnswizzle(t.Payload, t.Width, t.Height, t.MipmapCount, t.Format)
		if err != nil {
			return nil, err
		}
	}
	header, err := prepareDDSHeader(t.Format, t.Width, t.Height, t.MipmapCount)
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, len(header)+len(payload))
	out = append(out, header...)
	out = append(out, payload...)
	return out, nil
}

// PackDDS reempacota um DDS sobre o container original (port de
// convertDDS2Phyre), devolvendo o novo .dds.phyre completo.
//
// Restrição desta versão: o DDS precisa ter o MESMO formato do phyre — a
// realocação de fixups (_setTextureFormat) não é suportada ainda; nesse
// caso devolve erro claro em vez de corromper o arquivo.
func PackDDS(original, dds []byte) ([]byte, error) {
	if gcm.IsGCM(original) {
		return gcm.PackDDS(original, dds)
	}
	t, err := Parse(original)
	if err != nil {
		return nil, err
	}
	if len(dds) < ddsHeaderLen {
		return nil, fmt.Errorf("dds: arquivo de %d bytes pequeno demais para um DDS (%d)", len(dds), ddsHeaderLen)
	}
	hdr, err := parseDDSHeader(dds)
	if err != nil {
		return nil, err
	}
	format, err := ddsFormat(hdr)
	if err != nil {
		return nil, err
	}
	if format != t.Format {
		return nil, fmt.Errorf(
			"mudança de formato não suportada: phyre é %q e o DDS é %q (esta versão só reempacota o mesmo formato)",
			t.Format, format,
		)
	}

	payload := dds[ddsHeaderLen:]
	switch t.Platform {
	case "GNM":
		if hdr.width != t.Width || hdr.height != t.Height {
			return nil, fmt.Errorf(
				"gnm: dimensões diferentes (container %dx%d, DDS %dx%d)",
				t.Width, t.Height, hdr.width, hdr.height,
			)
		}
		fixed := hdr.mips
		if fixed > 1 {
			fixed--
		} else {
			fixed = 0
		}
		if fixed != t.MipmapCount {
			return nil, fmt.Errorf("gnm: mips diferentes (container %d, DDS %d)", t.MipmapCount, fixed)
		}
		swizzled, serr := gnmSwizzle(payload, t.Width, t.Height, t.MipmapCount, t.Format)
		if serr != nil {
			return nil, serr
		}
		payload = swizzled
	case "NVN":
		if hdr.width != t.Width || hdr.height != t.Height {
			return nil, fmt.Errorf(
				"nvn: dimensões diferentes (container %dx%d, DDS %dx%d)",
				t.Width, t.Height, hdr.width, hdr.height,
			)
		}
		fixed := hdr.mips
		if fixed > 1 {
			fixed--
		} else {
			fixed = 0
		}
		if fixed != t.MipmapCount {
			return nil, fmt.Errorf("nvn: mips diferentes (container %d, DDS %d)", t.MipmapCount, fixed)
		}
		swizzled, serr := nvnSwizzle(payload, t.Width, t.Height, t.MipmapCount, t.Format)
		if serr != nil {
			return nil, serr
		}
		payload = swizzled
	}
	out := make([]byte, 0, int(t.DataOffset)+len(payload))
	out = append(out, original[:int(t.DataOffset)]...)
	out = append(out, payload...)

	// maxTextureBufferSize do header DX11/GNM (equivalente ao do tool C++).
	put32(out, offMaxTextureBufSize, bufferSizeByFormat(format, hdr.width, hdr.height))

	// Contagem de mips: DDS conta a textura base como mipmap, phyre não.
	fixedMips := hdr.mips
	if fixedMips > 1 {
		fixedMips--
	} else {
		fixedMips = 0
	}
	put32(out, t.InfoOffset+t.widthOffset, hdr.width)
	put32(out, t.InfoOffset+t.heightOffset, hdr.height)
	put32(out, t.InfoOffset+t.mipmapCountOffset, fixedMips)
	if t.Platform != "GNM" {
		// No GNM, m_maxMipLevel é um limite de nível (9 nos assets medidos),
		// não a contagem de mips extras: preserva o valor do container.
		put32(out, t.InfoOffset+t.maxMipmapLevelOffs, fixedMips)
	}
	// textureFlags fica intacto (mesmo valor) — não é reescrito.

	return out, nil
}

// String implementa fmt.Stringer para diagnóstico/log.
func (t *Texture) String() string {
	return fmt.Sprintf("%s %dx%d mips=%d (dataOffset=%d)",
		t.Format, t.Width, t.Height, t.MipmapCount, t.DataOffset)
}

// StemOf devolve o id da textura (caminho sem sufixo) a partir de um
// caminho relativo tipo ffx_data/gamedata/.../4660640_256_8.dds.phyre.
func StemOf(rel string) string {
	s := filepath.ToSlash(rel)
	s = strings.TrimPrefix(s, "./")
	return strings.TrimSuffix(s, Suffix)
}
