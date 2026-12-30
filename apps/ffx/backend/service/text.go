package service

import (
	"ffresources/apps/ffx/backend/dialog"
	"fmt"

	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/service"
	"ffresources/internal/platform/dialogfilters"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/progress"
)

// TextService reúne tudo que mexe em texto: índice de entradas, coleções,
// busca, import/export JSON e .strings, catálogo de tags e idiomas.
type TextService struct {
	meta *services.MetadataService
}

// GetMetadata expõe a metadata nova (key, row_count, id, is_dir) ao frontend.
// Aceita metadata.key (ffx/...), id de collection (azit0000, command,
// chunk_00) ou caminho em disco. Gera models.Metadata no wailsjs.
func (s *TextService) GetMetadata(query string) (dto.Metadata, error) {
	if s.meta == nil {
		return dto.Metadata{}, fmt.Errorf("metadata service not initialized")
	}
	return s.meta.GetMetadata(query)
}

// ExportEntry monta o DTO da entrada e escreve os artefatos JSON e .strings
// em mods/exports. Devolve os caminhos escritos. langs nil/vazio = todos.
func (s *TextService) ExportEntry(kind, id string, version common.GameVersion, langs []string) ([]string, error) {
	if s.meta == nil {
		return nil, fmt.Errorf("metadata service not initialized")
	}
	return s.meta.ExportEntry(kind, version, id, langs)
}

// ExportMultiText exporta a seleção multi de versões×plataformas do FFX: as
// plataformas selecionadas sempre saem fundidas no mesmo artefato, com dedupe
// de plataforma (linhas portáveis viram common); merge=false grava um artefato
// por versão e merge=true une tudo num só. Devolve o resumo com os arquivos
// gravados em mods/exports e as contagens por escopo.
func (s *TextService) ExportMultiText(req services.MultiExportRequest) (services.MultiExportResult, error) {
	if s.meta == nil {
		return services.MultiExportResult{}, fmt.Errorf("metadata service not initialized")
	}
	return s.meta.ExportMultiText(req)
}

// MultiExportPlatformAvailability informa quais plataformas têm jogo/dados
// válidos para o export multi (a janela desabilita as indisponíveis).
func (s *TextService) MultiExportPlatformAvailability() []services.MultiExportPlatformStatus {
	if s.meta == nil {
		return []services.MultiExportPlatformStatus{}
	}
	return s.meta.MultiExportPlatformAvailability()
}

// ImportEntry lê o artefato JSON padrão da entrada em mods/exports e aplica o
// DTO de volta no binário. Devolve o caminho lido.
func (s *TextService) ImportEntry(kind, id string, version common.GameVersion) ([]string, error) {
	if s.meta == nil {
		return nil, fmt.Errorf("metadata service not initialized")
	}
	return s.meta.ImportEntry(kind, version, id)
}

// ApplyTextCollection aplica um lote de entradas editadas (DTO) de volta no
// binário e persiste: é o "Salvar" do editor (todas as edições, não só a
// entrada aberta).
func (s *TextService) ApplyTextCollection(kind string, version common.GameVersion, c dto.Collection) error {
	if s.meta == nil {
		return fmt.Errorf("metadata service not initialized")
	}
	return s.meta.ApplyTextCollection(kind, version, c)
}

// PreviewSavePrune devolve as linhas que o save do kind excluiria por não
// existirem no original (o aviso destrutivo do frontend antes de salvar).
func (s *TextService) PreviewSavePrune(kind string, version common.GameVersion) ([]services.PrunedRowView, error) {
	if s.meta == nil {
		return nil, fmt.Errorf("metadata service not initialized")
	}
	return s.meta.PreviewSavePrune(kind, version)
}

// ApplyVbfTextCollection aplica (no escopo da sessão do container) os edits
// vindos das tabelas abertas no navegador de .vbf: mesmo motor do "Salvar"
// de data/, com a propagação limitada às cópias abertas no clique. Grava em
// mods/ os binários tocados.
func (s *TextService) ApplyVbfTextCollection(vbfPath, kind string, version common.GameVersion, c dto.Collection) error {
	if s.meta == nil {
		return fmt.Errorf("metadata service not initialized")
	}
	return s.meta.ApplyVbfTextCollection(vbfPath, kind, version, c)
}

// ListTextEntries devolve o índice leve (id + key, sem rows) para montar
// sidebar/tree. kind: events, objects ou macro.
func (s *TextService) ListTextEntries(kind string, version common.GameVersion) ([]services.EntrySummary, error) {
	if s.meta == nil {
		return []services.EntrySummary{}, fmt.Errorf("metadata service not initialized")
	}
	entries, err := s.meta.ListEntries(kind, version)
	if entries == nil {
		// Contrato do binding: vazio é [], nunca null.
		entries = []services.EntrySummary{}
	}
	return entries, err
}

// SearchTextEntries busca em data/ e mods/ no idioma us. O backend mantém o
// índice decodificado por versão; o resultado traz arquivos (com snippet
// das rows) e os totais da base para o "N rows em M arquivos" do modal.
func (s *TextService) SearchTextEntries(version common.GameVersion, query string) (services.TextSearchResponse, error) {
	if s.meta == nil {
		return services.TextSearchResponse{}, fmt.Errorf("metadata service not initialized")
	}
	return s.meta.SearchText(version, query)
}

// WarmTextSearch pré-constrói o índice de busca da versão em background
// (a aba chama depois que a árvore carrega): a primeira consulta do modal
// não paga a construção síncrona.
func (s *TextService) WarmTextSearch(version common.GameVersion) {
	if s.meta == nil {
		return
	}
	s.meta.WarmTextSearch(version)
}

// GetTextEntry devolve uma entrada completa (metadata + rows) por demanda,
// direto da memória — sem exportar para disco.
func (s *TextService) GetTextEntry(kind, id string, version common.GameVersion) (dto.FileEntry, error) {
	if s.meta == nil {
		return dto.FileEntry{}, fmt.Errorf("metadata service not initialized")
	}
	return s.meta.GetEntry(kind, id, version)
}

// GetTextCollection monta o DTO completo em memória (bulk; ids vazio = tudo).
// ids aceita ids ou keys (metadata.key/caminho resolvidos para id).
func (s *TextService) GetTextCollection(kind string, version common.GameVersion, ids []string) (dto.Collection, error) {
	if s.meta == nil {
		return nil, fmt.Errorf("metadata service not initialized")
	}
	return s.meta.GetCollection(kind, version, ids, progress.Nop())
}

// RevealEntryFile abre o explorador com o arquivo da entrada selecionado
// ("Abrir até o arquivo"), resolvido mods-first como o app lê.
func (s *TextService) RevealEntryFile(kind, id string, version common.GameVersion) error {
	if s.meta == nil {
		return fmt.Errorf("metadata service not initialized")
	}
	return s.meta.RevealEntryFile(kind, id, version)
}

// GetTagCatalog devolve o catálogo de tags nomeadas (PC/MCR/BUTTON/ICON) da
// versão para o autocomplete do editor. Os valores são ordenados pelo uso
// (mods/exports/tag_frequency_<v>.json), quando o ranking existe.
func (s *TextService) GetTagCatalog(version common.GameVersion) (services.TagCatalog, error) {
	if s.meta == nil {
		return services.TagCatalog{}, fmt.Errorf("metadata service not initialized")
	}
	return services.BuildTagCatalog(sessionEnv(), version)
}

// ListLanguages devolve os idiomas disponíveis em formato chave/valor
// (Code para arquivos, Name para exibição no picker).
func (s *TextService) ListLanguages() []common.Language {
	if s.meta == nil {
		return common.AvailableLanguages()
	}
	return s.meta.ListLanguages()
}

// ExportArtifactBatch exporta o lote como UMA operação agrupada: um step
// por kind no modal de progresso (eventos, sistema, dicionário...), cada
// um com a própria barra. items: [{kind, ids}] — ids vazio = tudo do kind;
// format: "json" | "strings" | "csv" | "xlsx" | "po". O progresso sai pelos
// eventos ProgressStart/Update/End; o resumo (arquivos + destino) fica no
// estado final do modal.
func (s *TextService) ExportArtifactBatch(items []services.ExportPlanItem, version common.GameVersion, langs []string, format string) ([]string, error) {
	if s.meta == nil {
		return nil, fmt.Errorf("metadata service not initialized")
	}
	return s.meta.ExportArtifactBatch(items, version, langs, format)
}

// SelectImportFile abre o seletor nativo de arquivo para importar
// (.json / .strings / .csv / .xlsx / .po). O diretório inicial é
// <TranslateLocation>/text; no clique de import as pastas text/ e images/ são
// criadas se não existirem. Devolve "" quando o usuário cancela.
func (s *TextService) SelectImportFile() string {
	env := sessionEnv()
	_ = services.EnsureTranslatedDirs(env)
	return dialog.PickFile("Selecionar arquivo para importar", services.TranslatedTextRoot(env),
		dialogfilters.TextImportFilters()...)
}

// EnsureTranslatedDirs garante <TranslateLocation>/text e
// <TranslateLocation>/images. Chamado pelo frontend nos cliques de import.
func (s *TextService) EnsureTranslatedDirs() error {
	return services.EnsureTranslatedDirs(sessionEnv())
}

// PreviewImport parseia/valida o arquivo e devolve o resumo para o modal
// de confirmação (sem aplicar nada).
func (s *TextService) PreviewImport(path string, version common.GameVersion) (dto.ImportSummary, error) {
	if s.meta == nil {
		return dto.ImportSummary{}, fmt.Errorf("metadata service not initialized")
	}
	return s.meta.PreviewImport(path, version)
}

// ImportFile aplica o arquivo validado no binário (só o texto 'us').
// Devolve quantos textos em inglês mudaram em relação à store.
func (s *TextService) ImportFile(path string, version common.GameVersion) (int, error) {
	if s.meta == nil {
		return 0, fmt.Errorf("metadata service not initialized")
	}
	return s.meta.ImportFile(path, version)
}

// CountChangedTexts confere quantas rows têm 'us' diferente entre duas
// coleções (utilitário de conferência do frontend).
func (s *TextService) CountChangedTexts(imported, store dto.Collection) int {
	if s.meta == nil {
		return 0
	}
	return s.meta.CountChangedTexts(imported, store)
}

// PreviewImportMulti detecta formatos/versões/plataformas da pasta
// compartilhada (translated/text) e devolve o resumo da seleção SEM
// aplicar (janela /w/#multi-import do appmenu).
func (s *TextService) PreviewImportMulti(format string, platforms, versions []string) (dto.MultiImportPreview, error) {
	if s.meta == nil {
		return dto.MultiImportPreview{}, fmt.Errorf("metadata service not initialized")
	}
	return s.meta.PreviewImportMulti(format, platforms, versions)
}

// ImportMultiTranslated aplica o import multi-escopo (appmenu): as plataformas/
// versões selecionadas, cada plataforma no seu overlay de mods.
func (s *TextService) ImportMultiTranslated(sel dto.MultiImportSelection) (dto.MultiImportResult, error) {
	if s.meta == nil {
		return dto.MultiImportResult{}, fmt.Errorf("metadata service not initialized")
	}
	return s.meta.ImportMultiTranslated(sel)
}

// PreviewImportTranslated varre a raiz de textos traduzidos
// (<TranslateLocation>/text) e devolve o resumo do lote SEM aplicar — é o
// que alimenta o diálogo de confirmação do Importar em lote.
// format vazio = nenhum formato escolhido: só detecta os formatos presentes.
func (s *TextService) PreviewImportTranslated(version common.GameVersion, kinds []string, format string) (dto.ImportBatch, error) {
	if s.meta == nil {
		return dto.ImportBatch{}, fmt.Errorf("metadata service not initialized")
	}
	return s.meta.PreviewImportTranslated(version, kinds, format)
}

// ImportTranslated reexecuta o lote e aplica arquivo a arquivo, gravando os
// binários em mods/. Arquivos com erro são pulados um a um; as falhas voltam
// agregadas no resumo. format vazio + formatos detectados = erro.
func (s *TextService) ImportTranslated(version common.GameVersion, kinds []string, format string) (dto.ImportBatch, error) {
	if s.meta == nil {
		return dto.ImportBatch{}, fmt.Errorf("metadata service not initialized")
	}
	return s.meta.ImportTranslated(version, kinds, format)
}
