package images

// Import do PAR completo de imagem (tabela + payload .imgb) no contexto da
// árvore: o par tem o MESMO nome trocando só a extensão. O usuário aponta uma
// metade e o app resolve a irmã no MESMO diretório; o NOME do par define as
// entradas que vão ser substituídas dentro da pasta do nó (o nó dá o índice e
// a pasta, não a identidade do arquivo — um nó vazio/placeholder da árvore
// continua importando o par que o usuário apontou). Falta qualquer metade ou
// qualquer entrada no filelist => erro nomeando o caminho esperado; nada é
// gravado para o par recusado.

import (
	"ffresources/internal/families/white/profile/common"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
)

// containerExts são as extensões de tabela/container de imagem do FF13, na
// ordem em que procuramos a tabela irmã quando o usuário aponta o .imgb.
var containerExts = []string{
	".xgr", ".xfv", ".trb", ".bin", ".wpd", ".wdb", ".xwb", ".xwp", ".grs",
}

// resolveImportPair resolve o par (caminho da tabela, caminho do payload) a
// partir do arquivo escolhido no disco: mesma base, extensão trocada, no
// mesmo diretório.
//
//   - container (.xgr/.xfv/.trb/.bin/...): o par é o .imgb irmão
//     (core.ImagePairPath — cobre o caso ".white.", em que o idioma de
//     linguagem sai do nome da tabela);
//   - .imgb: o par é a tabela irmã de mesma base com uma extensão de
//     container (containerExts), no mesmo diretório do .imgb apontado.
//
// Os dois caminhos existem no disco; quem chama lê os bytes.
func resolveImportPair(picked string) (table, payload string, err error) {
	picked = strings.TrimSpace(picked)
	if picked == "" {
		return "", "", fmt.Errorf("arquivo não escolhido")
	}
	if core.IsContainerExt(picked) {
		payloadPath := filepath.FromSlash(core.ImagePairPath(picked))
		if st, serr := os.Stat(payloadPath); serr != nil || st.IsDir() {
			return "", "", fmt.Errorf("%s: payload do container não encontrado: %s (esperado ao lado do arquivo)",
				filepath.Base(picked), filepath.Base(payloadPath))
		}
		return picked, payloadPath, nil
	}
	if strings.EqualFold(filepath.Ext(picked), ".imgb") {
		dir := filepath.Dir(picked)
		base := strings.TrimSuffix(filepath.Base(picked), filepath.Ext(picked))
		for _, ext := range containerExts {
			tablePath := filepath.Join(dir, base+ext)
			if st, serr := os.Stat(tablePath); serr == nil && !st.IsDir() {
				return tablePath, picked, nil
			}
		}
		return "", "", fmt.Errorf(
			"par incompleto: falta a tabela %s (<extensão de container>) ao lado de %s",
			base, filepath.Base(picked))
	}
	return "", "", fmt.Errorf("extensão não suportada: %s", strings.ToLower(filepath.Ext(picked)))
}

// importPairForNode resolve o par escolhido no disco e os caminhos internos
// (relativos a data/partN) que ele substitui dentro da PASTA do nó: o nome do
// par escolhido (mesmo nome, extensão trocada) vira o nome do arquivo na
// pasta; a ref do nó define o índice/raiz e a pasta.
func importPairForNode(env *common.Env, part string, r core.ImageRef, picked string) (tableDisk, payloadDisk, tableRel, payloadRel string, err error) {
	tableDisk, payloadDisk, err = resolveImportPair(picked)
	if err != nil {
		return "", "", "", "", err
	}
	nodeRel := canonicalImageRel(env, part, r)
	dir := path.Dir(nodeRel)
	if dir == "." || dir == "/" {
		dir = ""
	}
	tableRel = path.Join(dir, strings.ToLower(filepath.Base(tableDisk)))
	payloadRel = path.Join(dir, strings.ToLower(filepath.Base(payloadDisk)))
	return tableDisk, payloadDisk, tableRel, payloadRel, nil
}

// filelistIndexHasRel diz se o índice da ref tem uma entrada cujo caminho de
// dados casa com rel. O import precisa das duas entradas no filelist (tabela e
// payload): o InsertBlobs só reaponta entradas existentes (não cria novas).
// Fontes que não são do filelist (sem índice) passam direto.
func filelistIndexHasRel(env *common.Env, part string, r core.ImageRef, rel string) bool {
	if r.Source != "filelist" || strings.TrimSpace(r.Root) == "" {
		return true
	}
	p := parts.Get(part)
	idx, zone, err := filelist.ResolveFilelistIndex(env, p, r.Root)
	if err != nil {
		return true // deixa o resolvedor reportar o erro real
	}
	want := core.NormalizeImageRel(rel)
	for _, e := range filelist.IndexEntries(p, idx, nil) {
		if core.NormalizeImageRel(core.FilelistDataPath(zone, e.Path)) == want {
			return true
		}
	}
	return false
}
