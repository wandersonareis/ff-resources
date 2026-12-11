// POPULAR /data ENTRE PLATAFORMAS.
//
// A árvore pristine de cada plataforma vive em <app>/data/<plataforma>
// (steam, ps3, ps4). Ela pode estar vazia — dump externo, ou plataforma que
// só lê do container — e o app então navega o .vbf/PSARC sem ter a fonte da
// verdade no disco.
//
// Esta camada MATERIALIZA essa árvore a partir do container da plataforma,
// que é o que o menu nativo (appmenu) expõe como ação manual: "Popular
// dados". A extração copia BYTES do container para <app>/data/<plataforma>,
// preservando os caminhos internos — nenhum writer de texto é envolvido e o
// container nunca é modificado.
//
// O contrato é deliberadamente estreito: um caminho de plataforma (ou o
// destino explícito) entra, um resumo do que foi gravado sai. Quem decide a
// UX — confirmação, progresso, ordenação dos passos — é o chamador.

package appcore

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/ffx/codecs/vbf"
	"ffresources/internal/families/ffx/populate"
	"ffresources/internal/families/ffx/profile/common"
)

// PopulateRequest é o pedido de materialização da árvore pristine.
type PopulateRequest struct {
	// Platform é a plataforma DONA do container (steam, ps3, ps4). Vazio =
	// a plataforma ativa.
	Platform string `json:"platform,omitempty"`
	// DestRoot é o destino explícito. Vazio = <app>/data/<plataforma>.
	DestRoot string `json:"destRoot,omitempty"`
	// Roots limita a busca de containers a estas pastas. Vazio = as raízes
	// candidatas da plataforma.
	Roots []string `json:"roots,omitempty"`
}

// PopulateResult resume o que foi gravado.
type PopulateResult struct {
	Platform string `json:"platform"`
	Dest     string `json:"dest"`
	Files    int    `json:"files"`
	Bytes    int64  `json:"bytes"`
	Skipped  int    `json:"skipped"`
	// Failed lista os caminhos que não saíram ("caminho: motivo").
	Failed []string `json:"failed,omitempty"`
	// SourceKind é o formato do container usado ("vbf" | "psarc").
	SourceKind string `json:"sourceKind,omitempty"`
}

// PopulateData materializa a árvore pristine da plataforma em
// <app>/data/<plataforma> (ou no destino explícito).
//
// É a função que o appmenu chama na ação "Popular dados"; o CLI e os testes
// usam a mesma entrada, sem passar por serviço ou por interação.
func PopulateData(req PopulateRequest) (PopulateResult, error) {
	platform, err := resolvePlatform(req.Platform)
	if err != nil {
		return PopulateResult{}, err
	}
	dest := strings.TrimSpace(req.DestRoot)
	if dest == "" {
		dest = common.DataPlatformDir(platform)
	}
	if dest == "" {
		return PopulateResult{}, fmt.Errorf("destino vazio para a plataforma %s", platform)
	}

	// A existência da fonte é conferida ANTES de criar qualquer pasta: sem
	// container, o destino não pode nascer vazio (ele passa a ser "fonte" de
	// nada para o navegador e some o sinal de que falta popular).
	if len(populate.FindSources(platform, req.Roots...)) == 0 {
		return PopulateResult{Platform: platform.String(), Dest: dest}, populate.ErrNoSource
	}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return PopulateResult{}, fmt.Errorf("criando %s: %w", dest, err)
	}

	res, err := populate.Populate(platform, dest, populate.Options{
		Roots:        req.Roots,
		SkipExisting: true,
	})
	if err != nil {
		return PopulateResult{Platform: platform.String(), Dest: dest}, err
	}

	return PopulateResult{
		Platform:   platform.String(),
		Dest:       dest,
		Files:      res.Files,
		Bytes:      res.Bytes,
		Skipped:    res.Skipped,
		Failed:     res.Failed,
		SourceKind: string(res.Source.Kind),
	}, nil
}

// PreviewPopulateData devolve o que a extração faria, SEM gravar: quantos
// arquivos, quantos bytes e de qual container. É o resumo do diálogo de
// confirmação do menu.
func PreviewPopulateData(req PopulateRequest) (PopulateResult, error) {
	platform, err := resolvePlatform(req.Platform)
	if err != nil {
		return PopulateResult{}, err
	}
	dest := strings.TrimSpace(req.DestRoot)
	if dest == "" {
		dest = common.DataPlatformDir(platform)
	}

	sources := populate.FindSources(platform, req.Roots...)
	if len(sources) == 0 {
		return PopulateResult{Platform: platform.String(), Dest: dest}, populate.ErrNoSource
	}
	src := sources[0]
	files, bytes := containerTotals(src)
	return PopulateResult{
		Platform:   platform.String(),
		Dest:       dest,
		Files:      files,
		Bytes:      bytes,
		SourceKind: string(src.Kind),
	}, nil
}

// containerTotals abre o container só para contar (índice em memória; o
// payload não é lido).
func containerTotals(src populate.Source) (int, int64) {
	switch src.Kind {
	case populate.KindVBF:
		files, size := 0, int64(0)
		for _, p := range src.Paths {
			a, err := vbf.Open(p)
			if err != nil {
				continue
			}
			files += a.Len()
			size += a.Size()
			_ = a.Close()
		}
		return files, size
	case populate.KindPSARC:
		files, size := 0, int64(0)
		for _, p := range src.Paths {
			if st, err := os.Stat(p); err == nil {
				size += st.Size()
			}
			files += 1
		}
		// A contagem exata exige abrir o conjunto; o preview convive com a
		// aproximação (o app mostra "partes" nesse caso).
		return files, size
	}
	return 0, 0
}

// resolvePlatform converte o nome da plataforma; vazio = ativa.
// ParsePlatform é a fonte dos aliases ("switch" → nsw, "playstation3" → ps3).
func resolvePlatform(name string) (common.Platform, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return common.CurrentPlatform(), nil
	}
	for _, p := range common.ConfigurablePlatforms() {
		if p.String() == name {
			return p, nil
		}
	}
	if p := common.ParsePlatform(name); p != common.PlatformSteam || name == common.PlatformSteam.String() {
		return p, nil
	}
	return common.PlatformSteam, fmt.Errorf("plataforma desconhecida: %q (use steam, ps3, ps4 ou nsw)", name)
}

// PopulateDataBetweenPlatforms copia a árvore pristine já materializada de
// uma plataforma para a outra — o atalho quando o destino não tem container
// mas a origem tem a árvore no disco (ex.: extrair do Steam e servir o PS3
// com os mesmos bytes, ou vice-versa).
//
// A cópia NUNCA sobrescreve um arquivo existente no destino: ela só
// preenche o que falta.
func PopulateDataBetweenPlatforms(from, to common.Platform) (PopulateResult, error) {
	src := common.DataPlatformDir(from)
	dst := common.DataPlatformDir(to)
	if src == "" || !common.DirHasFiles(src) {
		return PopulateResult{Platform: to.String(), Dest: dst},
			fmt.Errorf("plataforma %s não tem árvore materializada em %s", from, src)
	}
	if dst == "" {
		return PopulateResult{}, fmt.Errorf("destino indefinido para a plataforma %s", to)
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return PopulateResult{}, fmt.Errorf("criando %s: %w", dst, err)
	}
	return PopulateResult{Platform: to.String(), Dest: dst}, copyTreeFilling(src, dst)
}

// copyTreeFilling copia src → dst sem sobrescrever o que já existe.
func copyTreeFilling(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil || d == nil {
			return nil
		}
		rel, rerr := filepath.Rel(src, path)
		if rerr != nil {
			return rerr
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if _, serr := os.Stat(target); serr == nil {
			return nil // já existe: não sobrescreve
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}
