// LISTA CONGELADA POR PLATAFORMA — embutida no binário, sem edição do usuário.
//
// Cada plataforma tem uma lista PRÓPRIA de arquivos esperados em
// data/<plataforma>, gerada UMA VEZ pelo script populate-list a partir dos
// caminhos da árvore data/steam de referência procurados nos containers da
// plataforma, já com o caminho NATIVO dela (twin de imagem, caixa real do
// solto) e com size+xxh64 dos bytes pristine DAQUELA plataforma. Só entram
// FORMATOS COMPATÍVEIS COM O APP (service.IsServableRel: texto servível +
// imagens .dds.phyre) — arquivos internos do runtime do jogo (texlist.txt,
// cache .ftc) nunca são populados. EXCEÇÃO: flash/*.swf entra — são as
// fontes de letras do menu especial adicionado ao remaster, editáveis
// externamente com o JPEXS Decompiler
// (https://github.com/jindrapetrik/jpexs-decompiler). Limite do formato: a
// fonte embutida só admite substituição/redesenho de glifos já existentes —
// não permite criar glifo novo nem adicionar caractere inexistente (texto
// do menu só com caracteres já presentes na fonte).
//
// O codec do formato (EncodeList/DecodeList) e o motor do populate por
// lista vivem no pacote compartilhado internal/shared/populate; aqui fica
// só o embutimento das quatro listas do FFX e os helpers de caminho desta
// família. Em runtime o populate depende SÓ da lista embutida e dos
// containers disponíveis: app novo e vazio popula qualquer plataforma
// (inclusive o próprio steam) sem árvore prévia em disco. Arquivos que
// existam só no container de uma plataforma (fora dos caminhos da
// referência steam) NÃO entram na lista e NÃO são populados — decisão
// registrada também em docs/ffx-nsw.md §4.6.
package populate

import (
	"embed"
	"fmt"
	"strings"

	"ffresources/internal/families/ffx/profile/common"
	sharedpop "ffresources/internal/shared/populate"
)

//go:embed lists/steam.bin.gz lists/ps3.bin.gz lists/ps4.bin.gz lists/nsw.bin.gz
var listFS embed.FS

// ErrListInvalid marca blob embutido corrompido/adulterado/truncado. O
// populate falha fechado: nunca monta lista de disco como fallback.
var ErrListInvalid = sharedpop.ErrListInvalid

// ListEntry é uma linha da lista congelada (ver sharedpop.Entry).
type ListEntry = sharedpop.Entry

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
// Falha fechada: qualquer divergência devolve ErrListInvalid embrulhado.
func LoadList(platform common.Platform) ([]ListEntry, error) {
	p, err := listPath(platform)
	if err != nil {
		return nil, err
	}
	blob, err := listFS.ReadFile(p)
	if err != nil {
		return nil, fmt.Errorf("%w: lendo %s: %v", ErrListInvalid, p, err)
	}
	return sharedpop.DecodeList(blob)
}

// EncodeList empacota entradas no formato da lista congelada. Usado só
// pelo gerador (scripts/populate-list) e por testes.
func EncodeList(entries []ListEntry) ([]byte, error) {
	return sharedpop.EncodeList(entries)
}

// DecodeList descomprime e valida um blob no formato de EncodeList.
func DecodeList(blob []byte) ([]ListEntry, error) {
	return sharedpop.DecodeList(blob)
}

// normalizeRelKey é a chave de casamento entre lista, containers e disco:
// "/" separador, sem barra inicial, minúsculas.
func normalizeRelKey(rel string) string {
	return sharedpop.KeyLower(rel)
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
