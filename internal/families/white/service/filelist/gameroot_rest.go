package filelist

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	fl "ffresources/internal/families/white/codecs/filelist"
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
)

// GameRootValidation é o retrato da checagem: Configured=false quando a part
// não tem raiz (vazio = ok, não é erro); OK=false quando a raiz existe mas a
// instalação não serve.
type GameRootValidation struct {
	Part       string   `json:"part"`
	Root       string   `json:"root"`
	Platform   string   `json:"platform"`
	Discs      []string `json:"discs,omitempty"` // discos resolvidos, relativos à raiz
	Configured bool     `json:"configured"`
	OK         bool     `json:"ok"`
	Errors     []string `json:"errors"`
}

// ValidateGameRoot valida a instalação configurada da part. Nunca retorna
// erro de binding: caminho ausente/inválido vira um resultado com OK=false e
// a lista de problemas (o frontend pinta o campo de vermelho e notifica).
func (s FilelistService) ValidateGameRoot(part string) GameRootValidation {
	env := s.env()
	p := parts.Get(part)
	return s.ValidateGameRootAt(p.ID(), strings.TrimSpace(env.GameRoot(p.ID())))
}

// ValidateGameRootAt valida uma raiz EXPLÍCITA (sem ler a config). É a régua
// usada pelo serviço de detecção para aprovar candidatos antes de gravá-los.
func (s FilelistService) ValidateGameRootAt(part, root string) GameRootValidation {
	env := s.env()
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

	// A raiz escolhida pode ser de OUTRA plataforma: os nomes dos pares de
	// texto mudam e o resto do app continuaria lendo a plataforma ativa.
	// Detectar aqui evita uma cascata de "arquivo não encontrado".
	platform := env.Platform()
	res.Platform = platform.String()
	if detected := common.DetectPlatform(root); detected != platform {
		fail("a pasta parece ser da plataforma %s, mas a plataforma ativa é %s; troque a plataforma em Configurações",
			platformName(detected), platformName(platform))
		return res
	}

	// A raiz pode ser o próprio disco ou a pasta que CONTÉM os discos
	// (multi-disco, ex.: Xbox 360 com Disc 1/2/3). Validar só a raiz crua
	// acusava "filelist não encontrado" num dump multi-disco válido.
	discos := config.ResolveDiscosFor(p.ID(), root, platform)
	if len(discos) == 0 {
		// Sem marcador reconhecido: mantém a validação da raiz crua para a
		// mensagem de erro apontar o caminho que o usuário configurou.
		discos = []string{root}
	}
	if len(discos) > 1 {
		res.Discs = make([]string, 0, len(discos))
		for _, d := range discos {
			rel := filepath.Base(d)
			if r, rerr := filepath.Rel(root, d); rerr == nil && r != "." {
				rel = filepath.ToSlash(r)
			}
			res.Discs = append(res.Discs, rel)
		}
	}
	for _, disco := range discos {
		validateInstallAt(p, disco, platform, len(discos) > 1, fail)
	}
	return res
}

// validateInstallAt valida UMA instalação (disco ou raiz única): o par
// filelist/white bin principal e a consistência dos endereços das entradas.
// multi liga o rótulo do disco nas mensagens.
func validateInstallAt(p parts.Part, root string, platform common.Platform, multi bool, fail func(string, ...any)) {
	label := ""
	if multi {
		label = " (" + filepath.Base(root) + ")"
	}
	asset := parts.TextAssetFor(p.ID(), platform)
	sysDir := filepath.Join(p.DataDir(root), "sys")
	listPath := filepath.Join(sysDir, asset.Filelist)
	binPath := filepath.Join(sysDir, asset.WhiteBin)
	// Instalações antigas guardam o índice em sys2/sys; o mesmo fallback do
	// resolvedor de discos vale aqui.
	if _, err := os.Stat(listPath); err != nil {
		alt := filepath.Join(p.DataDir(root), "sys2", "sys")
		if _, aerr := os.Stat(filepath.Join(alt, asset.Filelist)); aerr == nil {
			sysDir = alt
			listPath = filepath.Join(sysDir, asset.Filelist)
			binPath = filepath.Join(sysDir, asset.WhiteBin)
		}
	}

	listSize := statValidFile(listPath, "filelist principal"+label, fail)
	binSize := statValidFile(binPath, "white bin principal"+label, fail)
	if listSize <= 0 || binSize <= 0 {
		return
	}

	raw, err := os.ReadFile(listPath)
	if err != nil {
		fail("não foi possível ler o filelist principal%s (%s): %v", label, asset.Filelist, err)
		return
	}
	coll, err := fl.Parse(raw, p.GameCode())
	if err != nil {
		fail("filelist principal inválido%s (%s): %v", label, asset.Filelist, err)
		return
	}
	if coll.FileCount() == 0 {
		fail("filelist principal sem entradas%s: %s", label, listPath)
		return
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
		fail("%d entrada(s) do filelist%s não cabem no white bin principal (%s); primeira: %s",
			bad, label, asset.WhiteBin, first)
	}
}

// platformName devolve o rótulo humano da plataforma para as mensagens.
func platformName(p common.Platform) string {
	switch p {
	case common.PlatformPS3:
		return "PlayStation 3"
	case common.PlatformX360:
		return "Xbox 360"
	default:
		return "Steam (PC)"
	}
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
