package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	fl "ffresources/internal/families/white/codecs/filelist"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
)

// VALIDAÇÃO da instalação do jogo configurada.
//
// A pasta do jogo NÃO é obrigatória (o app funciona só com data/partN). Quando
// existe, porém, precisa ser uma instalação utilizável: a validação confere o
// PAR DE TEXTO estático da part (filelist + white bin principais dentro de
// sys) — pares só de imagem/zona ficam de fora (parts.TextAssetOf).
//
// A checagem é forte mas barata: os dois arquivos existem e não estão vazios,
// o filelist abre com o game code da part e TODAS as entradas apontam para
// dentro do white bin. Isso pega pasta errada, arquivo truncado e par trocado
// (filelist de um bin com outro) sem ler os gigabytes do container.

// GameRootValidation é o retrato da checagem: Configured=false quando a part
// não tem raiz (vazio = ok, não é erro); OK=false quando a raiz existe mas a
// instalação não serve.
type GameRootValidation struct {
	Part       string   `json:"part"`
	Root       string   `json:"root"`
	Configured bool     `json:"configured"`
	OK         bool     `json:"ok"`
	Errors     []string `json:"errors"`
}

// ValidateGameRoot valida a instalação configurada da part. Nunca retorna
// erro de binding: caminho ausente/inválido vira um resultado com OK=false e
// a lista de problemas (o frontend pinta o campo de vermelho e notifica).
func (Service) ValidateGameRoot(part string) GameRootValidation {
	p := parts.Get(part)
	return (Service{}).ValidateGameRootAt(p.ID(), strings.TrimSpace(config.GameRoot(p.ID())))
}

// ValidateGameRootAt valida uma raiz EXPLÍCITA (sem ler a config). É a régua
// usada pelo serviço de detecção para aprovar candidatos antes de gravá-los.
func (Service) ValidateGameRootAt(part, root string) GameRootValidation {
	p := parts.Get(part)
	root = strings.TrimSpace(root)
	res := GameRootValidation{
		Part:       p.ID(),
		Root:       root,
		Configured: root != "",
		OK:         true,
		Errors:     []string{},
	}
	if !res.Configured {
		// Sem caminho não há o que validar: vazio é um estado válido.
		return res
	}
	fail := func(format string, args ...any) {
		res.OK = false
		res.Errors = append(res.Errors, fmt.Sprintf(format, args...))
	}

	info, err := os.Stat(root)
	if err != nil {
		fail("a pasta do jogo não existe: %s", root)
		return res
	}
	if !info.IsDir() {
		fail("o caminho do jogo não é uma pasta: %s", root)
		return res
	}

	asset := parts.TextAssetOf(p.ID())
	sysDir := filepath.Join(p.DataDir(root), "sys")
	listPath := filepath.Join(sysDir, asset.Filelist)
	binPath := filepath.Join(sysDir, asset.WhiteBin)

	listSize := statValidFile(listPath, "filelist principal", fail)
	binSize := statValidFile(binPath, "white bin principal", fail)
	if listSize <= 0 || binSize <= 0 {
		return res
	}

	raw, err := os.ReadFile(listPath)
	if err != nil {
		fail("não foi possível ler o filelist principal (%s): %v", asset.Filelist, err)
		return res
	}
	coll, err := fl.Parse(raw, p.GameCode())
	if err != nil {
		fail("filelist principal inválido (%s): %v", asset.Filelist, err)
		return res
	}
	if coll.FileCount() == 0 {
		fail("filelist principal sem entradas: %s", listPath)
		return res
	}

	bad := 0
	first := ""
	_ = coll.EachEntry(func(_ fl.EntryRef, e *fl.Entry) error {
		loc, err := fl.ParseFileInfo(e.FileInfo)
		if err != nil {
			bad++
			if first == "" {
				first = "endereço ilegível"
			}
			return nil
		}
		pos := int64(loc.PosSectors) * 2048
		size := int64(loc.UncmpSize)
		if loc.IsCompressed() {
			size = int64(loc.CmpSize)
		}
		if size > 0 && (pos < 0 || pos+size > binSize) {
			bad++
			if first == "" {
				first = fl.EntryPath(e.FileInfo)
			}
		}
		return nil
	})
	if bad > 0 {
		fail("%d entrada(s) do filelist não cabem no white bin principal (%s); primeira: %s",
			bad, asset.WhiteBin, first)
	}
	return res
}

// statValidFile confere que o arquivo existe, é regular e não está vazio.
// Devolve o tamanho (<= 0 quando inválido) e registra o problema em fail.
func statValidFile(path, label string, fail func(string, ...any)) int64 {
	info, err := os.Stat(path)
	if err != nil {
		fail("%s não encontrado: %s", label, path)
		return 0
	}
	if !info.Mode().IsRegular() {
		fail("%s não é um arquivo: %s", label, path)
		return 0
	}
	if info.Size() <= 0 {
		fail("%s está vazio: %s", label, path)
		return 0
	}
	return info.Size()
}

// SetGameRoot persiste a pasta de instalação da part e invalida o conteúdo
// cacheado dela. O evento GameRootChanged faz a aba da part recarregar a frio
// (o seletor de executável vive na janela de config, outra árvore React).
func (Service) SetGameRoot(part, root string) error {
	part = config.NormalizePart(part)
	root = strings.TrimSpace(root)
	if err := config.SetGameRoot(part, root); err != nil {
		return err
	}
	invalidateCollection(part)
	emitEvent("GameRootChanged", map[string]any{"part": part, "root": root})
	return nil
}
