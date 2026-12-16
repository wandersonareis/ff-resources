// Package artifactconvert é o serviço Wails COMPARTILHADO do conversor
// de artefatos (janela filha /w/#convert): os dois apps registram a MESMA
// struct e só injetam a factory do perfil de Options do seu jogo
// (idiomas fonte/alvo, identidade, prefixos reservados). Nenhuma regra
// de conversão vive aqui — o motor é formatters.ProbeConvertFile /
// ConvertFile; este pacote só traduz picks de diálogo e o perfil para
// chamadas tipadas ao frontend.
package artifactconvert

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/platform/dialogfilters"
	"ffresources/internal/platform/nativedialog"
	formatters "ffresources/internal/shared/artifact"
)

// Service é o binding do conversor. Options é avaliado a CADA chamada
// (o perfil do FF13 lê a config viva; o do FFX é fixo) — nunca cachear
// o resultado no registro.
type Service struct {
	Options func() formatters.Options
	// SingularBase/PluralBase traduzem a base do nome canônico entre o
	// escopo bulk e o de entrada (só o FFX singulariza "events" ->
	// "event"); nil = a base fica como está. Setados pela factory do
	// app após o New, como as platforms.
	SingularBase func(base string) string
	PluralBase   func(base string) string
	// platforms são as plataformas canônicas oferecidas no select da
	// janela (as do app). A escolha do usuário chega como override.
	platforms []string
}

// PlatformChoices é o estado inicial do select de plataforma.
type PlatformChoices struct {
	// Current é a plataforma que o perfil usaria (a ativa/configurada).
	Current string `json:"current"`
	// Options são as plataformas canônicas do app.
	Options []string `json:"options"`
}

// New cria o serviço com a factory de perfil e a lista de plataformas
// canônicas do app (vazio = lista padrão da convenção).
func New(options func() formatters.Options, platforms []string) *Service {
	if len(platforms) == 0 {
		platforms = []string{"steam", "ps3", "ps4", "nsw", "x360"}
	}
	return &Service{Options: options, platforms: platforms}
}

func (s *Service) options(disableDedup bool, platform string) formatters.Options {
	return s.optionsGuarded(disableDedup, platform, false)
}

// optionsGuarded é o perfil das ferramentas com guarda de app
// (separar/unir): mantém os ArtifactKeyPrefixes da factory. O
// conversor usa options() — guarda limpa de propósito: converter
// artefato avulso é agnóstico de app (o documento vence o perfil).
func (s *Service) optionsGuarded(disableDedup bool, platform string, keepGuard bool) formatters.Options {
	opts := s.Options()
	opts.DisableDedup = disableDedup
	if !keepGuard {
		opts.ArtifactKeyPrefixes = nil
	}
	if p := strings.TrimSpace(platform); p != "" {
		opts.PlatformOverride = p
	}
	return opts
}

func (s *Service) splitJoinParams(upgrade bool) formatters.SplitJoinParams {
	return formatters.SplitJoinParams{
		Upgrade:      upgrade,
		SingularBase: s.SingularBase,
		PluralBase:   s.PluralBase,
	}
}

// PlatformChoices devolve a plataforma atual do perfil e as oferecidas no
// select. O usuário pode trocar; a escolha vira override na conversão.
func (s *Service) PlatformChoices() PlatformChoices {
	return PlatformChoices{Current: s.Options().Platform, Options: s.platforms}
}

// SelectArtifactFile abre o seletor nativo de UM artefato de texto.
// Cancelar (ou estar fora do desktop) devolve "" — a janela só limpa o campo.
func (s *Service) SelectArtifactFile() string {
	path, ok := nativedialog.PickOpenSingle("Converter — selecione o artefato", dialogfilters.TextImportFilters())
	if !ok {
		return ""
	}
	return path
}

// SelectArtifactFiles abre o seletor nativo MULTI-arquivo do lote.
// Cancelar (ou estar fora do desktop) devolve lista VAZIA — nunca nil:
// nil serializa para null no binding e o frontend (.catch(() => [])) não
// trata null, então o .length estouraria TypeError.
func (s *Service) SelectArtifactFiles() []string {
	paths, ok := nativedialog.PickOpenMulti("Converter — selecione os artefatos", dialogfilters.TextImportFilters())
	if !ok || len(paths) == 0 {
		return []string{}
	}
	return paths
}

// SelectConvertFolder abre o seletor nativo de PASTA para o modo Pasta
// (ex.: translated/text). Cancelar devolve "".
func (s *Service) SelectConvertFolder() string {
	path, ok := nativedialog.PickDirectory("Converter — selecione a pasta", "")
	if !ok {
		return ""
	}
	return path
}

// ScanConvertFolder lista os artefatos de texto sob a pasta (até 2
// níveis, sem diretórios ocultos) para o usuário escolher o formato de
// entrada dentre os presentes — o lote é sempre homogêneo.
func (s *Service) ScanConvertFolder(root string) ([]string, error) {
	arts, err := formatters.ListTextArtifactsRecursive(root, 2)
	if err != nil {
		return nil, err
	}
	paths := make([]string, 0, len(arts))
	for _, a := range arts {
		paths = append(paths, a.Path)
	}
	return paths, nil
}

// PreviewConvertBatch devolve o plano do lote agrupado por destino.
// Formatos de entrada mistos são recusados aqui (política do produto);
// a engine resolveria as colisões, mas o lote é de um formato só.
func (s *Service) PreviewConvertBatch(paths []string, targetFormat string, disableDedup bool, platform string) (formatters.ConvertBatchPlan, error) {
	if err := validateHomogeneous(paths); err != nil {
		return formatters.ConvertBatchPlan{}, err
	}
	return formatters.ProbeConvertBatch(paths, targetFormat, s.options(disableDedup, platform))
}

// ConvertBatch grava o lote (vencedor por destino) e devolve o desfecho
// por arquivo. Com overwrite=false, destinos existentes viram erro
// individual nos seus itens — o resto do lote segue.
func (s *Service) ConvertBatch(paths []string, targetFormat string, disableDedup bool, platform string, overwrite bool) (formatters.ConvertBatchResult, error) {
	if err := validateHomogeneous(paths); err != nil {
		return formatters.ConvertBatchResult{}, err
	}
	return formatters.ConvertBatch(paths, targetFormat, s.options(disableDedup, platform), overwrite)
}

func validateHomogeneous(paths []string) error {
	byFormat := map[string]int{}
	for _, p := range paths {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(p)), "."); ext != "" {
			byFormat[ext]++
		}
	}
	if len(byFormat) < 2 {
		return nil
	}
	parts := make([]string, 0, len(byFormat))
	for ext, n := range byFormat {
		parts = append(parts, fmt.Sprintf("%s (%d)", ext, n))
	}
	sort.Strings(parts)
	return fmt.Errorf("formatos de entrada mistos: %s — selecione arquivos de um único formato de entrada",
		strings.Join(parts, ", "))
}

// PreviewConvert lê o artefato e devolve o plano (sumário) da conversão.
// platform vazio = detecção (documento > perfil); preenchido = escolha do
// usuário no select.
func (s *Service) PreviewConvert(path, targetFormat string, disableDedup bool, platform string) (formatters.ConvertPlan, error) {
	return formatters.ProbeConvertFile(path, targetFormat, s.options(disableDedup, platform))
}

// ConvertFile grava o artefato no formato pedido, ao lado da entrada.
// Destino existente sem overwrite devolve formatters.ErrConvertOutputExists.
func (s *Service) ConvertFile(path, targetFormat string, disableDedup bool, platform string, overwrite bool) (formatters.ConvertResult, error) {
	return formatters.ConvertFile(path, targetFormat, s.options(disableDedup, platform), overwrite)
}

// ---- Separar / Unir ---------------------------------------------------
// Mesmo serviço bound: a tela /w/#separate e /w/#join consomem estes
// métodos com a guarda de app ligada (optionsGuarded). Separar aceita
// formatos mistos (cada arquivo sai no seu); unir exige formato único.

// PreviewSplitArtifacts planeja o separar (um _all -> um por arquivo
// interno, em subpasta) sem gravar nada.
func (s *Service) PreviewSplitArtifacts(paths []string, upgrade bool, disableDedup bool, platform string) (formatters.SplitPlan, error) {
	return formatters.ProbeSplitArtifacts(paths, s.optionsGuarded(disableDedup, platform, true), s.splitJoinParams(upgrade))
}

// SplitArtifacts executa o separar planejado.
func (s *Service) SplitArtifacts(paths []string, upgrade bool, disableDedup bool, platform string, overwrite bool) (formatters.SplitPlan, error) {
	return formatters.SplitArtifacts(paths, s.optionsGuarded(disableDedup, platform, true), s.splitJoinParams(upgrade), overwrite)
}

// PreviewJoinArtifacts planeja a união (N -> um _all) sem gravar nada.
// Formatos de entrada mistos são recusados (mesma política do conversor).
func (s *Service) PreviewJoinArtifacts(paths []string, upgrade bool, disableDedup bool, platform string, outputName string) (formatters.JoinPlan, error) {
	if err := validateHomogeneous(paths); err != nil {
		return formatters.JoinPlan{}, err
	}
	return formatters.ProbeJoinArtifacts(paths, s.optionsGuarded(disableDedup, platform, true), s.splitJoinParams(upgrade), outputName)
}

// JoinArtifacts executa a união planejada.
func (s *Service) JoinArtifacts(paths []string, upgrade bool, disableDedup bool, platform string, outputName string, overwrite bool) (formatters.JoinPlan, error) {
	if err := validateHomogeneous(paths); err != nil {
		return formatters.JoinPlan{}, err
	}
	return formatters.JoinArtifacts(paths, s.optionsGuarded(disableDedup, platform, true), s.splitJoinParams(upgrade), outputName, overwrite)
}
