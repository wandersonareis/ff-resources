// LISTA CONGELADA POR PLATAFORMA — embutida no binário, sem edição do usuário.
//
// Cada plataforma tem uma lista PRÓPRIA de arquivos esperados em
// data/<plataforma>, gerada UMA VEZ pelo script populate-list a partir dos
// caminhos da árvore data/steam de referência (a pristine da tradução em
// andamento) procurados nos containers da plataforma, já com o caminho
// NATIVO dela (twin de imagem, caixa real do solto) e com size+xxh64 dos
// bytes pristine DAQUELA plataforma. Só entram FORMATOS COMPATÍVEIS COM O
// APP (service.IsServableRel: texto servível + imagens .dds.phyre) —
// arquivos internos do runtime do jogo (texlist.txt, cache .ftc) nunca são
// populados. EXCEÇÃO: flash/*.swf entra — são as fontes de letras do menu
// especial adicionado ao remaster, editáveis externamente com o JPEXS
// Decompiler (https://github.com/jindrapetrik/jpexs-decompiler). Limite do
// formato: a fonte embutida só admite substituição/redesenho de glifos já
// existentes — não permite criar glifo novo nem adicionar caractere
// inexistente (texto do menu só com caracteres já presentes na fonte).
// Os idiomas da lista são os que o dump fonte
// realmente tem (dumps ocidentais de console não trazem CJK); trocar a
// fonte (outro dump/região) e regenerar pelo script é o caminho suportado
// para atualizar a lista — nenhum build do app regenera nada. A lista é um artefato binário opaco
// (magic + versão + count + checksum xxh64 do payload, gzip por cima)
// embutido via go:embed: o app distribuído carrega a lista compilada dentro
// do executável — nenhum arquivo de lista vai para o disco, não há config
// que aponte outra, e qualquer adulteração falha no checksum (EX list.go).
//
// Em runtime o populate depende SÓ desta lista e dos containers disponíveis:
// app novo e vazio popula qualquer plataforma (inclusive o próprio steam)
// sem árvore prévia em disco. Arquivos que existam só no container de uma
// plataforma (fora dos caminhos da referência steam) NÃO entram na lista e
// NÃO são populados — decisão registrada também em docs/ffx-nsw.md §4.6.
//
// Formato (payload antes do gzip):
//
//	magic "FFPL" | u16 versão | u32 count | u64 xxh64(payload)
//	entradas ordenadas por Rel:
//	  uvarint len(Rel) | Rel | uvarint Size | u64 xxh64 do conteúdo (LE)
package populate

import (
	"bytes"
	"compress/gzip"
	"embed"
	"encoding/binary"
	"fmt"
	"io"
	"sort"
	"strings"

	"ffresources/internal/families/ffx/profile/common"

	xxhash "github.com/bouine-cache/xxhash/v3"
)

//go:embed lists/steam.bin.gz lists/ps3.bin.gz lists/ps4.bin.gz lists/nsw.bin.gz
var listFS embed.FS

// ErrListInvalid marca blob embutido corrompido/adulterado/truncado. O
// populate falha fechado: nunca monta lista de disco como fallback.
var ErrListInvalid = fmt.Errorf("lista embutida inválida")

const (
	listMagic   = "FFPL"
	listVersion = 1
	// listMaxDecompressed caps o payload descomprimido (defesa contra blob
	// adulterado; as listas reais têm ~2 MB descomprimidas).
	listMaxDecompressed = 64 << 20
)

// ListEntry é uma linha da lista congelada: caminho nativo da plataforma
// (com "/" e a caixa real dela), tamanho descomprimido e xxh64 (seed 0) do
// conteúdo pristine.
type ListEntry struct {
	Rel  string
	Size uint64
	Hash uint64
}

// listPath devolve o arquivo embutido da plataforma.
func listPath(platform common.Platform) (string, error) {
	switch platform {
	case common.PlatformSteam, common.PlatformPS3, common.PlatformPS4, common.PlatformNSW:
		return "lists/" + platform.String() + ".bin.gz", nil
	default:
		return "", fmt.Errorf("sem lista embutida para a plataforma %q", platform.String())
	}
}

// LoadList lê, descomprime e valida a lista embutida da plataforma.
// Falha fechada: qualquer divergência de magic/versão/count/checksum devolve
// ErrListInvalid embrulhado.
func LoadList(platform common.Platform) ([]ListEntry, error) {
	p, err := listPath(platform)
	if err != nil {
		return nil, err
	}
	blob, err := listFS.ReadFile(p)
	if err != nil {
		return nil, fmt.Errorf("%w: lendo %s: %v", ErrListInvalid, p, err)
	}
	entries, err := DecodeList(blob)
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrListInvalid, p, err)
	}
	return entries, nil
}

// EncodeList empacota entradas (ordenadas por Rel) no formato sorted
// binário+gzip. Usado só pelo gerador (scripts/populate-list) e por testes.
func EncodeList(entries []ListEntry) ([]byte, error) {
	sorted := append([]ListEntry(nil), entries...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Rel < sorted[j].Rel })
	for i := 1; i < len(sorted); i++ {
		if sorted[i].Rel == sorted[i-1].Rel {
			return nil, fmt.Errorf("entrada duplicada na lista: %s", sorted[i].Rel)
		}
	}

	var payload bytes.Buffer
	var tmp [binary.MaxVarintLen64]byte
	putUvarint := func(v uint64) {
		n := binary.PutUvarint(tmp[:], v)
		payload.Write(tmp[:n])
	}
	for _, e := range sorted {
		putUvarint(uint64(len(e.Rel)))
		payload.WriteString(e.Rel)
		putUvarint(e.Size)
		var h [8]byte
		binary.LittleEndian.PutUint64(h[:], e.Hash)
		payload.Write(h[:])
	}

	var plain bytes.Buffer
	plain.WriteString(listMagic)
	var hdr [14]byte
	binary.LittleEndian.PutUint16(hdr[0:2], listVersion)
	binary.LittleEndian.PutUint32(hdr[2:6], uint32(len(sorted)))
	binary.LittleEndian.PutUint64(hdr[6:14], xxhash.Sum64(payload.Bytes()))
	plain.Write(hdr[:])
	plain.Write(payload.Bytes())

	var gz bytes.Buffer
	w := gzip.NewWriter(&gz) // header sem nome/mtime: saída determinística
	if _, err := w.Write(plain.Bytes()); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return gz.Bytes(), nil
}

// DecodeList descomprime e valida um blob no formato de EncodeList.
func DecodeList(blob []byte) ([]ListEntry, error) {
	r, err := gzip.NewReader(bytes.NewReader(blob))
	if err != nil {
		return nil, fmt.Errorf("gzip: %w", err)
	}
	plain, err := io.ReadAll(io.LimitReader(r, listMaxDecompressed+1))
	_ = r.Close()
	if err != nil {
		return nil, fmt.Errorf("descomprimindo: %w", err)
	}
	if len(plain) > listMaxDecompressed {
		return nil, fmt.Errorf("payload grande demais (%d bytes)", len(plain))
	}
	const headerLen = 4 + 2 + 4 + 8
	if len(plain) < headerLen {
		return nil, fmt.Errorf("curto demais (%d bytes)", len(plain))
	}
	if string(plain[:4]) != listMagic {
		return nil, fmt.Errorf("magic %q, esperado %q", plain[:4], listMagic)
	}
	if v := binary.LittleEndian.Uint16(plain[4:6]); v != listVersion {
		return nil, fmt.Errorf("versão %d, esperado %d", v, listVersion)
	}
	count := binary.LittleEndian.Uint32(plain[6:10])
	wantHash := binary.LittleEndian.Uint64(plain[10:18])
	payload := plain[headerLen:]
	if got := xxhash.Sum64(payload); got != wantHash {
		return nil, fmt.Errorf("checksum do payload %016x, esperado %016x", got, wantHash)
	}

	entries := make([]ListEntry, 0, count)
	rest := payload
	readUvarint := func() (uint64, error) {
		v, n := binary.Uvarint(rest)
		if n <= 0 {
			return 0, fmt.Errorf("uvarint truncado")
		}
		rest = rest[n:]
		return v, nil
	}
	for i := uint32(0); i < count; i++ {
		pathLen, err := readUvarint()
		if err != nil {
			return nil, fmt.Errorf("entrada %d: %w", i, err)
		}
		if pathLen == 0 || pathLen > uint64(len(rest)) {
			return nil, fmt.Errorf("entrada %d: pathLen %d inválido", i, pathLen)
		}
		rel := string(rest[:pathLen])
		rest = rest[pathLen:]
		size, err := readUvarint()
		if err != nil {
			return nil, fmt.Errorf("entrada %d (%s): %w", i, rel, err)
		}
		if len(rest) < 8 {
			return nil, fmt.Errorf("entrada %d (%s): truncada no hash", i, rel)
		}
		hash := binary.LittleEndian.Uint64(rest[:8])
		rest = rest[8:]
		entries = append(entries, ListEntry{Rel: rel, Size: size, Hash: hash})
	}
	if len(rest) != 0 {
		return nil, fmt.Errorf("%d bytes sobrando após %d entradas", len(rest), count)
	}
	return entries, nil
}

// normalizeRelKey é a chave de casamento entre lista, containers e disco:
// "/" separador, sem barra inicial, minúsculas.
func normalizeRelKey(rel string) string {
	rel = strings.ReplaceAll(strings.TrimSpace(rel), "\\", "/")
	rel = strings.TrimPrefix(rel, "/")
	return strings.ToLower(rel)
}

// stripContainerPrefix tira o prefixo de raiz do CONTAINER de um caminho
// interno (ex.: "common_data/" do Common_Data.vbf do NSW, "metamenu/") para
// ele casar com o caminho canônico da árvore data/. Caminhos que já começam
// numa raiz canônica passam intactos. Mesma regra de
// service.splitVbfContainerPrefix, replicada aqui porque o populate não pode
// importar o service (ciclo): se um dia ela mudar lá, mudar aqui também.
func stripContainerPrefix(inner string) string {
	rel := strings.TrimPrefix(strings.ReplaceAll(inner, "\\", "/"), "/")
	i := strings.IndexByte(rel, '/')
	if i <= 0 {
		return rel
	}
	switch strings.ToLower(rel[:i]) {
	case "ffx_ps2", "ffx_data", "ffx-2_data", "version_config":
		return rel
	}
	rest := rel[i+1:]
	lower := strings.ToLower(rest)
	for _, root := range []string{"ffx_ps2/", "ffx_data/", "ffx-2_data/", "gamedata/"} {
		if strings.HasPrefix(lower, root) {
			return rest
		}
	}
	return rel
}

// PlatformTwin é o segmento de plataforma de textura (.dds.phyre) de cada
// container: steam=d3d11, ps3=gcm, ps4=gnm, nsw=nvn.
func PlatformTwin(platform common.Platform) string {
	switch platform {
	case common.PlatformPS3:
		return "gcm"
	case common.PlatformPS4:
		return "gnm"
	case common.PlatformNSW:
		return "nvn"
	default:
		return "d3d11"
	}
}

// SteamCandidates devolve os caminhos candidatos de um arquivo da lista de
// referência (árvore steam) dentro dos containers da plataforma: o path com
// o twin trocado primeiro, o original como fallback. Usado SÓ na geração da
// lista (scripts/populate-list); em runtime a lista já traz o path nativo.
func SteamCandidates(platform common.Platform, steamRel string) []string {
	steamRel = strings.ReplaceAll(steamRel, "\\", "/")
	if platform == common.PlatformSteam {
		return []string{steamRel}
	}
	parts := strings.Split(steamRel, "/")
	for i, seg := range parts {
		switch strings.ToLower(seg) {
		case "d3d11", "gcm", "gnm", "nvn":
			swapped := append([]string(nil), parts...)
			swapped[i] = PlatformTwin(platform)
			return []string{strings.Join(swapped, "/"), steamRel}
		}
	}
	return []string{steamRel}
}
