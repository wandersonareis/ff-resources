// POPULAR data/<plataforma> — por lista congelada, só do menu nativo (Wails).
//
// A árvore pristine de cada plataforma vive em <app>/data/<plataforma>
// (steam, ps3, ps4, nsw) e pode estar vazia em app novo. Esta camada a
// materializa por COMPLEMENTO a partir dos containers DISPONÍVEIS da
// plataforma ATIVA, guiada pela lista embutida da própria plataforma
// (populate.LoadList: caminhos nativos + size + xxh64 pristine — ver
// internal/families/ffx/populate). A classificação estrita separa o que é
// idêntico nas 4 plataformas para data/common e o resto para
// data/<plataforma>. A lista vai embutida no binário compilado: em runtime
// ela não depende de disco nenhum (nem de data/steam), não é editável pelo
// usuário e não tem fallback — blob inválido aborta a operação.
//
// Contrato: plataforma ativa + todas as versões do jogo (FFX e FFX-2),
// todos os idiomas da lista; arquivo existente com tamanho esperado é
// pulado, tamanho divergente é reparado, hash da fonte ≠ lista recusa a
// escrita (fonte não-pristine). Quem chama é EXCLUSIVAMENTE o menu nativo
// do Wails (backend/menu): preview → confirmação → populate, tudo em
// message boxes nativos, sem frontend.
//
// ALERTA de fonte: a fonte precisa ser o container ORIGINAL. Um PSARC
// recriado com a tradução aplicada, ou um .vbf appendado por ferramenta
// externa, entrega binários já traduzidos — a divergência de hash contra a
// lista recusa esses arquivos (não os grava por cima da pristine), mas um
// dump inteiro de outra revisão/região será recusado arquivo a arquivo.
// O app nunca modifica o container de origem.
package appcore

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"ffresources/internal/families/ffx/populate"
	"ffresources/internal/families/ffx/profile/common"
)

// PopulateRequest é o pedido de materialização da árvore pristine.
type PopulateRequest struct {
	// Platform é a plataforma DONA do container. Vazio = a ativa. O menu
	// nativo nunca passa outra: popular é sempre a plataforma ativa.
	Platform string `json:"platform,omitempty"`
	// DestRoot é o destino explícito. Vazio = <app>/data/<plataforma>.
	DestRoot string `json:"destRoot,omitempty"`
	// Roots limita a busca de containers a estas pastas. Vazio = as raízes
	// candidatas/config da plataforma.
	Roots []string `json:"roots,omitempty"`
	// LooseRoots são raízes de arquivos soltos (PS3: USRDIR efetivo, onde
	// mora o LocKit fora do PSARC).
	LooseRoots []string `json:"looseRoots,omitempty"`
}

// PopulateResult resume o que o populate/preview por lista faria/fez.
type PopulateResult struct {
	Platform string `json:"platform"`
	Dest     string `json:"dest"`
	// Total é o tamanho da lista embutida da plataforma.
	Total int `json:"total"`
	// Files é quantos foram gravados agora (populate); no preview, ToWrite.
	Files int `json:"files"`
	// ToWrite é quantos o preview estima gravar (ausentes + tamanho divergente).
	ToWrite int `json:"toWrite,omitempty"`
	// Repaired é quantos existentes com tamanho divergente foram recopiados.
	Repaired int `json:"repaired,omitempty"`
	// Skipped é quantos já existiam pristine (tamanho+hash — complemento).
	Skipped int `json:"skipped"`
	// ExistingCorrupt é quantos existiam não-pristine (tamanho ou hash
	// divergentes): no preview seriam reparados; no populate, foram.
	ExistingCorrupt int `json:"existingCorrupt,omitempty"`
	// Missing é quantos da lista não existem em nenhum container disponível.
	Missing int `json:"missing"`
	// Divergent é quantos a fonte entregou com hash diferente do esperado
	// (fonte não-pristine) e por isso NÃO foram escritos.
	Divergent int `json:"divergent,omitempty"`
	// Bytes é a soma gravada (populate) ou estimada (preview, ToWrite).
	Bytes int64 `json:"bytes"`
	// Failed lista os caminhos que não saíram ("caminho: motivo").
	Failed []string `json:"failed,omitempty"`
	// MissingSample/CorruptSample/DivergentSample são amostras cappeadas.
	MissingSample   []string `json:"missingSample,omitempty"`
	CorruptSample   []string `json:"corruptSample,omitempty"`
	DivergentSample []string `json:"divergentSample,omitempty"`
	// SourceKind é sempre "list": a fonte da verdade é a lista embutida,
	// os bytes vêm dos containers disponíveis.
	SourceKind string `json:"sourceKind,omitempty"`
	// CommonDest/CommonTotal/CommonWritten/CommonRepaired/Overrides espelham
	// a divisão estrita plataforma × data/common (quando ativa).
	CommonDest     string `json:"commonDest,omitempty"`
	CommonTotal    int    `json:"commonTotal,omitempty"`
	CommonWritten  int    `json:"commonWritten,omitempty"`
	CommonRepaired int    `json:"commonRepaired,omitempty"`
	Overrides      int    `json:"overrides,omitempty"`
}

// populateDest resolve o destino (explícito ou data/<plataforma>).
func populateDest(req PopulateRequest, platform common.Platform) string {
	if dest := strings.TrimSpace(req.DestRoot); dest != "" {
		return dest
	}
	return common.DataPlatformDir(platform)
}

// populateCommonDest é data/common no destino padrão do app. Quando há
// DestRoot explícito (testes/ferramentas que pedem uma pasta única), o common
// fica desligado e tudo vai para a pasta pedida.
func populateCommonDest(env *common.Env, req PopulateRequest) string {
	if strings.TrimSpace(req.DestRoot) != "" {
		return ""
	}
	return env.DataCommonDir()
}

// hasAnySource informa se há ao menos um container ou solto disponível —
// conferido ANTES de criar o destino, para sem fonte o destino não nascer
// vazio (ele passaria a ser "fonte" de nada e sumiria o sinal de que falta
// popular).
func hasAnySource(env *common.Env, platform common.Platform, req PopulateRequest) bool {
	if len(populate.FindSources(env, platform, req.Roots...)) > 0 {
		return true
	}
	return slices.ContainsFunc(req.LooseRoots, common.DirHasFiles)
}

// PopulateData materializa por complemento a árvore pristine da plataforma
// (ativa se Platform vier vazio) em <app>/data/<plataforma> a partir da
// lista embutida e dos containers disponíveis. É a função que o menu nativo
// chama na ação "Popular dados".
func PopulateData(env *common.Env, req PopulateRequest) (PopulateResult, error) {
	platform, err := resolvePlatform(env, req.Platform)
	if err != nil {
		return PopulateResult{}, err
	}
	dest := populateDest(req, platform)
	if dest == "" {
		return PopulateResult{}, fmt.Errorf("destino vazio para a plataforma %s", platform)
	}
	if !hasAnySource(env, platform, req) {
		return PopulateResult{Platform: platform.String(), Dest: dest}, populate.ErrNoSource
	}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return PopulateResult{}, fmt.Errorf("criando %s: %w", dest, err)
	}

	commonDest := populateCommonDest(env, req)
	res, err := populate.PopulateList(env, platform, dest, populate.ListOptions{
		Roots:      req.Roots,
		LooseRoots: req.LooseRoots,
		CommonDest: commonDest,
	})
	if err != nil {
		return PopulateResult{Platform: platform.String(), Dest: dest}, err
	}
	outCommonDest := ""
	if res.CommonTotal > 0 {
		outCommonDest = commonDest
	}
	return PopulateResult{
		Platform:        platform.String(),
		Dest:            dest,
		Total:           res.Total,
		Files:           res.Written,
		Repaired:        res.Repaired,
		Skipped:         res.Existing,
		ExistingCorrupt: res.ExistingCorrupt,
		Missing:         res.Missing,
		Divergent:       res.Divergent,
		Bytes:           res.BytesWritten,
		Failed:          res.Failed,
		MissingSample:   res.MissingList,
		CorruptSample:   res.CorruptList,
		DivergentSample: res.DivergentList,
		SourceKind:      "list",
		CommonDest:      outCommonDest,
		CommonTotal:     res.CommonTotal,
		CommonWritten:   res.CommonWritten,
		CommonRepaired:  res.CommonRepaired,
		Overrides:       res.Overrides,
	}, nil
}

// PreviewPopulateData devolve o que o populate faria, SEM gravar: total da
// lista, encontrados nos containers, já existentes, a gravar e faltantes.
// É o resumo do diálogo de confirmação do menu.
func PreviewPopulateData(env *common.Env, req PopulateRequest) (PopulateResult, error) {
	platform, err := resolvePlatform(env, req.Platform)
	if err != nil {
		return PopulateResult{}, err
	}
	dest := populateDest(req, platform)
	commonDest := populateCommonDest(env, req)
	res, err := populate.PreviewList(env, platform, populate.ListOptions{
		Roots:      req.Roots,
		LooseRoots: req.LooseRoots,
		Dest:       dest,
		CommonDest: commonDest,
	})
	if err != nil {
		return PopulateResult{Platform: platform.String(), Dest: dest}, err
	}
	outCommonDest := ""
	if res.CommonTotal > 0 {
		outCommonDest = commonDest
	}
	return PopulateResult{
		Platform:        platform.String(),
		Dest:            dest,
		Total:           res.Total,
		ToWrite:         res.ToWrite,
		Skipped:         res.Existing,
		ExistingCorrupt: res.ExistingCorrupt,
		Missing:         res.Missing,
		Bytes:           res.BytesToWrite,
		MissingSample:   res.MissingList,
		CorruptSample:   res.CorruptList,
		SourceKind:      "list",
		CommonDest:      outCommonDest,
		CommonTotal:     res.CommonTotal,
		Overrides:       res.Overrides,
	}, nil
}

// resolvePlatform converte o nome da plataforma; vazio = ativa.
// ParsePlatform é a fonte dos aliases ("switch" → nsw, "playstation3" → ps3).
func resolvePlatform(env *common.Env, name string) (common.Platform, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return env.Platform(), nil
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
