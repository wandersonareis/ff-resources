package dto

// Este arquivo define o resumo da importação devolvido ao modal de
// confirmação. Erros de arquivo (ilegível, kind/versão divergentes etc.)
// voltam como error (toast no frontend); problemas por entrada ficam em
// Warnings (a entrada é ignorada e o resto do arquivo importa) e
// bloqueadores globais em Errors (não vazio desabilita o botão Importar).
// Skipped é o detalhe por ROW (hash não casado / tag divergente): não
// bloqueia nada, mas diz ao revisor o que ficou de fora. Todos os slices
// são inicializados não-nil no backend (nil → JSON null).

// ImportEntryInfo compara uma entrada do arquivo importado com a store.
type ImportEntryInfo struct {
	ID              string `json:"id"`
	Key             string `json:"key"`
	IndexCount      int    `json:"index_count"`
	StoreIndexCount int    `json:"store_index_count"`
	ChangedTexts    int    `json:"changed_texts"`
	// SkippedRows conta as rows do artefato que ficaram FORA do import
	// (hash sem par na store ou tag de controle divergente) — o detalhe
	// de cada uma está em ImportSummary.Skipped.
	SkippedRows int `json:"skipped_rows"`
	// Contadores de compatibilidade por CHAVE (import por unidade).
	KeysPresent int    `json:"keys_present,omitempty"`
	KeysMissing int    `json:"keys_missing,omitempty"`
	KeysExtra   int    `json:"keys_extra,omitempty"`
	Error       string `json:"error,omitempty"`
}

// ImportRowIssue é uma row do artefato que ficou fora do import: o hash
// não casa com nada na store (o binário mudou desde o export — tradução
// velha no lugar do inglês esperado) ou a tradução divergiu das tags de
// controle do original. Era log-only; agora espelha no resumo do modal.
type ImportRowIssue struct {
	ID     string `json:"id"` // entrada (ex.: menumain_btl)
	Key    string `json:"key,omitempty"`
	Index  int    `json:"index"` // índice da row no artefato
	Line   int    `json:"line,omitempty"`
	File   string `json:"file,omitempty"`
	Hash   string `json:"hash"`   // hash 'us' da row ($hash do arquivo)
	Text   string `json:"text"`   // truncado para o modal (inteiro no log)
	Reason string `json:"reason"` // "hash não encontrado" | "tag de controle divergente"
	// Blocking marca fechamento obrigatório de tag (cor sem reset, itálico
	// sem par, tag sem "}"): a row é inválida para o jogo e o modal mostra
	// como ERRO. As demais rows da unidade seguem normalmente.
	Blocking bool `json:"blocking,omitempty"`
}

// ImportUsage reporta o uso pós-rebuild do limite uint16 de um binário
// (Used em bytes; Over exclui a entrada da importação — vira aviso).
type ImportUsage struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Used  int    `json:"used"`
	Limit int    `json:"limit"`
	Over  bool   `json:"over"`
}

// ImportPlatformCoverage é a cobertura de UM artefato multi por plataforma:
// linhas do artefato, aplicadas, conflitos (common com hash diferente do
// pristine ativo) e puladas. Common marca a plataforma reservada "common".
type ImportPlatformCoverage struct {
	Platform  string `json:"platform"`
	Common    bool   `json:"common,omitempty"`
	Rows      int    `json:"rows"`
	Applied   int    `json:"applied"`
	Conflicts int    `json:"conflicts,omitempty"`
	Skipped   int    `json:"skipped,omitempty"`
}

// ImportSummary é o resumo exibido no modal antes de aplicar a importação.
type ImportSummary struct {
	Path    string `json:"path"`
	Format  string `json:"format"` // "json" | "strings" | "ztr" | "bin"
	Kind    string `json:"kind"`
	Version string `json:"version"`
	// FormatVersion é a versão do FORMATO do artefato detectada na leitura
	// (1–4; 0/ausente = v1 legado). A UI usa >=4 para a identidade gtk1 e
	// <4 para o caminho de compatibilidade da SourceKey. Em lote com versões
	// misturadas é a MAIOR detectada, para nunca rotular um v4 como legado.
	FormatVersion int      `json:"format_version,omitempty"`
	SourceLang    string   `json:"source_lang,omitempty"`
	TargetLang    string   `json:"target_lang,omitempty"`
	Sources       []string `json:"sources,omitempty"`
	Variant       string   `json:"variant,omitempty"`
	Languages     []string `json:"languages"`
	EntryCount    int      `json:"entry_count"`
	TotalIndices  int      `json:"total_indices"`
	ChangedTexts  int      `json:"changed_texts"`
	// ---- artefato multi (gtk1 v4) ----
	// Platform é a plataforma ATIVA usada no import (config/UI). Pode ser
	// multi/vazia no metadata do artefato; a decisão é sempre desta.
	Platform string `json:"platform,omitempty"`
	// Platforms é a cobertura por plataforma (linhas, common, aplicadas,
	// conflitos, puladas) quando o artefato traz linhas gtk1.
	Platforms []ImportPlatformCoverage `json:"platforms,omitempty"`

	// ---- import por UNIDADE (texto/binário) ----
	// Unit é o id da unidade alvo ("<dir>/<base>").
	Unit string `json:"unit,omitempty"`
	// Compatible=false bloqueia o Importar (nenhuma chave casou ou o
	// arquivo não tem a unidade). Warnings podem ser confirmados.
	Compatible bool `json:"compatible"`
	// Rows é o número de linhas do artefato; UnitKeys é o número de chaves
	// atuais da unidade.
	Rows     int `json:"rows,omitempty"`
	UnitKeys int `json:"unit_keys,omitempty"`
	// KeysPresent/Missing/Extra comparam as chaves do artefato com a unidade.
	KeysPresent int      `json:"keys_present,omitempty"`
	KeysMissing int      `json:"keys_missing,omitempty"`
	KeysExtra   int      `json:"keys_extra,omitempty"`
	MissingKeys []string `json:"missing_keys,omitempty"`
	// ---- import BINÁRIO/container ----
	// Tamanhos para o alerta de 30% (fora de 70%–130% do original).
	SizeOriginal int64   `json:"size_original,omitempty"`
	SizeImported int64   `json:"size_imported,omitempty"`
	SizeDelta    int64   `json:"size_delta,omitempty"`
	SizePercent  float64 `json:"size_percent,omitempty"`
	SizeWarning  bool    `json:"size_warning,omitempty"`
	// Binary marca o caminho binário (sem validação de chaves).
	Binary bool `json:"binary,omitempty"`
	// SavesBinary avisa no modal que a confirmação reconstrói e grava os
	// binários em mods/ — e que a carga seguinte passa a ler deles.
	SavesBinary bool              `json:"saves_binary"`
	Entries     []ImportEntryInfo `json:"entries"`
	Usages      []ImportUsage     `json:"usages"`
	// Warnings lista as entradas que têm problema e serão IGNORADAS se o
	// usuário confirmar (entrada inexistente nesta versão, erro de medição,
	// estouro do limite uint16). A granularidade é o ARQUIVO: um erro em
	// qualquer row exclui a entrada inteira — o restante importa normalmente.
	Warnings []string `json:"warnings"`
	// Skipped lista as ROWS do artefato que ficaram fora do import sem
	// bloquear nada: hash sem par na store ou tag de controle divergente.
	// Silenciosas por design até aqui (só LogWarning) — o modal as mostra
	// no detalhe para o revisor saber o que NÃO entrou.
	Skipped []ImportRowIssue `json:"skipped"`
	// Errors lista os bloqueadores GLOBAIS — não atribuíveis a uma entrada,
	// como o estouro do dicionário macro (binário único compartilhado).
	// Não vazio desabilita o botão Importar.
	Errors []string `json:"errors"`
	// Conflict informa alvos alterados fora do app. Presente só quando o
	// import insere no filelist e o alvo conflita.
	Conflict *FilelistConflict `json:"conflict,omitempty"`
}

// BulkTextFormat é um formato de texto detectado nas fontes do bulk. A
// detecção NÃO parseia os artefatos: conta os arquivos suportados, filtra pela
// part ativa (sufixo _partN / pasta partN) e guarda o mtime mais recente para
// o usuário distinguir um formato atualizado de um antigo.
type BulkTextFormat struct {
	Format string `json:"format"` // json | strings | csv | xlsx | po
	Files  int    `json:"files"`
	// Newest é o mtime mais recente (Unix) entre os arquivos do formato.
	Newest int64 `json:"newest_unix,omitempty"`
}

// ImportBatch descreve uma importação em LOTE a partir de um diretório
// (mods/translated/text): o que foi encontrado, o que mudaria e o que falhou.
// Diferente de ImportSummary, que descreve UM arquivo, este agrega N arquivos
// de kinds diferentes — por isso os kinds vêm como lista e não como escalar.
type ImportBatch struct {
	// Root é a varredura (a raiz de textos traduzidos).
	Root string `json:"root"`
	// Format é o formato ESCOLHIDO pelo usuário; vazio = nenhum selecionado.
	// A detecção de formatos não parseia nem valida texto.
	Format  string   `json:"format"`
	Sources []string `json:"sources,omitempty"`
	Variant string   `json:"variant,omitempty"`
	// AvailableFormats são os formatos de texto encontrados na raiz.
	AvailableFormats []BulkTextFormat `json:"available_formats"`
	// Kinds são os kinds pedidos que de fato tiveram arquivo encontrado.
	Kinds []string `json:"kinds"`
	// Files são os arquivos varridos, relativos a Root (mantém o resumo legível).
	Files                []string `json:"files"`
	SourceLang           string   `json:"source_lang,omitempty"`
	TargetLang           string   `json:"target_lang,omitempty"`
	IgnoredLanguageFiles int      `json:"ignored_language_files"`
	EntryCount           int      `json:"entry_count"`
	ChangedTexts         int      `json:"changed_texts"`
	// Errors agrega os bloqueadores GLOBAIS por arquivo (estouro do
	// dicionário macro): o arquivo inteiro é pulado e o lote segue.
	Errors []string `json:"errors"`
	// Warnings agrega as entradas ignoradas por arquivo (entrada
	// inexistente, erro de medição, estouro do limite): só aquela entrada
	// fica de fora — as demais entradas do arquivo são importadas.
	Warnings []string `json:"warnings"`
	// Conflict informa alvos alterados fora do app no lote com Inserir.
	Conflict *FilelistConflict `json:"conflict,omitempty"`
}
