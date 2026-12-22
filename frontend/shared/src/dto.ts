// Tipos canônicos do DTO de texto (espelham internal/shared/dto no Go).
//
// São estruturais: os bindings gerados de cada app (classes) e estes
// interfaces são compatíveis, então a UI compartilhada não depende do modelo
// gerado pelo Wails de nenhum app.

export interface TextRow {
  index: number;
  /**
   * Identidade estável da row: chave `gtk1` nos artefatos v4
   * (ver `lib/textkey`), legado nos demais (hash do `us` pristine +
   * ocorrência, ID do ZTR, …). Vazia em rows sem contraparte no original.
   */
  key?: string;
  character?: string;
  kind?: string;
  name?: string;
  hash?: Record<string, string>;
  text: Record<string, string>;
  original?: Record<string, string>;
  source?: string;
  target?: string;
  missingInOriginal?: boolean;
  missingInTranslated?: boolean;
  divergent?: boolean;
}

export interface RefLink {
  text: string;
  original?: string;
  originals?: Record<string, string>;
  sourceId?: string;
  sourceIndex?: number;
  sourceName?: string;
}

export interface Metadata {
  key: string;
  row_count?: number;
  id?: string;
  is_dir?: boolean;
  /** Layout do recurso (FF13: standard | mission | system). */
  layout?: string;
  /** idioma -> caminho físico (FF13: txt_XX.ztr). */
  files?: Record<string, string | undefined>;
}

export interface FileEntry {
  metadata: Metadata;
  rows: TextRow[];
  refs?: Record<string, RefLink>;
}

export type Collection = Record<string, FileEntry>;

// Fábricas (equivalentes ao `createFrom` dos bindings do Wails): preenchem os
// campos obrigatórios para o objeto poder virar um DTO sem cast.

export function textRow(source: Partial<TextRow> = {}): TextRow {
  return { index: 0, text: {}, ...source } as TextRow;
}

export function fileEntry(source: Partial<FileEntry> = {}): FileEntry {
  return { metadata: metadata(), rows: [], ...source } as FileEntry;
}

export function metadata(source: Partial<Metadata> = {}): Metadata {
  return { key: '', ...source } as Metadata;
}

/* ---- imagens (FFX .dds.phyre; a UI compartilhada só transporta) ---- */

export interface ImageDuplicate {
  id: string;
  key: string;
  modded: boolean;
  identical: boolean;
}

export interface ImageDuplicates {
  duplicates: ImageDuplicate[];
  dupPayload: number;
}

export interface ImageEntry {
  metadata: Metadata;
  source: string;
  format: string;
  width: number;
  height: number;
  mipmapCount: number;
  maxMipmapLevel: number;
  preview?: string;
  assetPath?: string;
  pngData: string;
  ddsData?: string;
  flipped?: boolean;
  ddsPath?: string;
  pngPath?: string;
  modded: boolean;
  duplicates: ImageDuplicate[];
  dupPayload: number;
  /** Plataforma permite reempacotar/exportar (Xbox 360 não nesta versão). */
  writable?: boolean;
}

export interface ImageImportPreviewCopy {
  id: string;
  display_path: string;
  in_mods: boolean;
  identical: boolean;
  selected: boolean;
}

export interface ImageImportPreviewEntry {
  id: string;
  display_path: string;
  differs: boolean;
  copy_count: number;
  copy_missing_count: number;
  copies?: ImageImportPreviewCopy[];
  validation_error?: string;
  selected: boolean;
  conflict?: FilelistConflict;
}

export interface ImageImportPreview {
  root: string;
  /** Variante de áudio da fonte varrida (""/ausente = neutro). */
  variant?: string;
  entries: ImageImportPreviewEntry[];
  max: number;
  new_count: number;
  identical_count: number;
  errors: string[];
  conflict?: FilelistConflict;
}

/**
 * Destinos do import. Os dois são independentes:
 * `write_mods` grava o binário convertido em mods/ ("Comprimir") e
 * `insert_filelist` insere na cadeia filelist/white bin ("Inserir").
 */
export interface ImportDestination {
  write_mods: boolean;
  insert_filelist: boolean;
  /**
   * Fontes marcadas no modal: "neutral" e/ou siglas reais do áudio
   * (u/c/a/v). Omitido = compatibilidade (neutro); [] = nenhuma fonte.
   */
  sources?: string[];
  /** Alvo de uma execução interna por áudio (u/c/a/v). */
  variant?: string;
  /**
   * Só import de TEXTO: pula linhas cujo value é igual ao texto atual do ZTR
   * ou ao original/pristine. O import de binário pronto ignora.
   */
  skip_identical?: boolean;
  /** Resposta ao conflito de alvo alterado fora do app: "rebase". */
  filelist_conflict_resolution?: string;
}

/** Fonte detectada para o modal de import (texto ou binários). */
export interface ImportSource {
  variant: string;
  root: string;
  files?: string[];
  formats?: string[];
  count: number;
  /** Quantos .dds de imagem essa variante tem (0 = só texto/binário). */
  images?: number;
  targets?: string[];
}

/** Alvo do import cuja entrada no filelist mudou fora do app. */
export interface FilelistConflictTarget {
  rel_path: string;
  variant?: string;
  bin?: string;
  backup?: string;
  reason?: string;
}

/** Conflito por caminho: rebase adota o estado atual; abort não escreve. */
export interface FilelistConflict {
  changed: boolean;
  targets?: FilelistConflictTarget[];
  message?: string;
}

/** Alias histórico do import de imagem. */
export type ImageImportOptions = ImportDestination;
/** Destinos do import de texto. */
export type TextImportOptions = ImportDestination;

/**
 * Opções do import em lote. `include_exports` inclui a pasta exports
 * (exportações avulsas do app) nas fontes; desligado por padrão, o lote lê
 * apenas translated/.
 */
export interface BulkImportOptions extends ImportDestination {
  include_exports?: boolean;
}

/**
 * Saídas do Exportar:
 * `decode` = Converter (artefato de texto / DDS+PNG);
 * `extract` = Extrair (binário real do filelist para data/).
 * `overwrite` = a extração sobrescreve o que já existe em data/.
 */
export interface ExportOptions {
  decode: boolean;
  extract: boolean;
  overwrite?: boolean;
  /** Variante de áudio (FF13) carimbada nos artefatos gerados; ausente =
   * a da fonte. */
  variant?: string;
}

export interface ImageImportResult {
  updated: string[];
  failed: string[];
  /** Avisos do import (não indexado no filelist etc.). Opcional para os apps
   *  que ainda não devolvem o campo. */
  warnings?: string[];
  total: number;
}

export interface ImageImportSelectionEntry {
  id: string;
  image: boolean;
  copies?: string[];
}

/**
 * Seleção do lote. Os destinos são opcionais no tipo compartilhado para os
 * apps que não usam inserção; o FF13 sempre envia os dois.
 */
export interface ImageImportSelection {
  entries: ImageImportSelectionEntry[];
  write_mods?: boolean;
  insert_filelist?: boolean;
  /** Alvo de áudio da gravação (""/ausente = neutro). */
  variant?: string;
  /** Baseline do alvo: "data" no bulk, "filelist" no nó. */
  source?: string;
  /** Pasta de onde os DDS são lidos (bulk: exports/images ou translated/images). */
  root?: string;
  /** Resposta ao conflito de alvo alterado fora do app: "rebase". */
  filelist_conflict_resolution?: string;
}

/** Resumo do import de UM DDS na imagem vista (sem nome de arquivo). */
export interface ImageImportFileSummary {
  path: string;
  ref: string;
  format_expected: string;
  format_actual: string;
  format_ok: boolean;
  width_expected: number;
  height_expected: number;
  width_actual: number;
  height_actual: number;
  dims_ok: boolean;
  mips_expected: number;
  mips_actual: number;
  mips_ok: boolean;
  compatible: boolean;
  saves_binary: boolean;
  errors: string[];
  warnings: string[];
  conflict?: FilelistConflict;
}

/** Retrato de "reverter inserções do filelist". */
export interface FilelistRestoreResult {
  applied: number;
  bins: number;
  filelists: number;
  bytes: number;
  warnings: string[];
}

/* ---- import de texto (espelha internal/shared/dto/import.go) ---- */

/** Conferência de UMA entrada do artefato contra a unidade atual. */
export interface ImportEntryInfo {
  id: string;
  key: string;
  index_count: number;
  store_index_count: number;
  changed_texts: number;
  skipped_rows: number;
  error?: string;
}

/** Row do artefato que ficou fora do import (chave inexistente etc.). */
export interface ImportRowIssue {
  id: string;
  key?: string;
  index: number;
  line?: number;
  file?: string;
  hash: string;
  text: string;
  reason: string;
}

/** Uso de limite binário (FFX; no FF13 fica vazio). */
export interface ImportUsage {
  id: string;
  kind: string;
  used: number;
  limit: number;
  over: boolean;
}

/** Resumo de UM arquivo (modal "Importar de…"). */
export interface ImportSummary {
  path: string;
  format: string;
  kind: string;
  /** Versão do jogo/parte de origem (ex.: "ffx", "part1") — não é a versão do formato do artefato. */
  version: string;
  /**
   * Versão do FORMATO do artefato detectada no import (1–4; ausente/0 = v1
   * legado). `>= 4` = identidade `gtk1`; `< 4` = caminho de compatibilidade da
   * `SourceKey`. Em lote com versões misturadas o backend manda a maior.
   */
  format_version?: number;
  source_lang?: string;
  target_lang?: string;
  sources?: string[];
  variant?: string;
  languages: string[];
  entry_count: number;
  total_indices: number;
  changed_texts: number;
  saves_binary: boolean;
  unit?: string;
  compatible?: boolean;
  rows?: number;
  unit_keys?: number;
  keys_present?: number;
  keys_missing?: number;
  keys_extra?: number;
  missing_keys?: string[];
  size_original?: number;
  size_imported?: number;
  size_delta?: number;
  size_percent?: number;
  size_warning?: boolean;
  binary?: boolean;
  entries: ImportEntryInfo[];
  usages: ImportUsage[];
  warnings: string[];
  skipped: ImportRowIssue[];
  errors: string[];
  conflict?: FilelistConflict;
}

/** Problema de UM arquivo no bulk (relatório por tipo). */
export interface BulkImportIssue {
  kind: 'text' | 'image' | 'binary' | string;
  path: string;
  reason: string;
}

/** Formato de texto detectado nas fontes do bulk. */
export interface BulkTextFormat {
  format: 'json' | 'strings' | 'csv' | 'xlsx' | 'po' | string;
  files: number;
  /** mtime mais recente (Unix) entre os arquivos do formato. */
  newest_unix?: number;
}

/** Resumo de UM artefato de texto encontrado no bulk. */
export interface BulkPreviewArtifact {
  path: string;
  variant?: string;
  units: number;
  rows: number;
  /** Linhas que este artefato mudaria (respeita SkipIdentical). */
  changed: number;
  /** applied | ignored_binary | unchanged | partial | error | duplicate | empty */
  state: string;
}

/** Sumário do bulk (mods/<part> + translated/text + translated/images). */
export interface BulkImportPreview {
  mode: 'default' | 'binary' | 'text_image' | string;
  /** Formato escolhido pelo usuário; vazio = nenhum selecionado. */
  format: string;
  /** Formatos detectados nas fontes ativas (sem seleção padrão). */
  available_formats: BulkTextFormat[];
  root: string;
  sources?: string[];
  detected_sources?: ImportSource[];
  source_lang?: string;
  target_lang?: string;
  binaries: number;
  texts: number;
  images: number;
  selected_binaries: number;
  selected_texts: number;
  selected_images: number;
  ignored_texts: number;
  ignored_images: number;
  /** Textos idênticos ao original: nada a aplicar (não perdem para binário). */
  unchanged_texts?: number;
  ignored_language_artifacts: number;
  /** Total de linhas que serão alteradas (unidades efetivamente aplicadas). */
  changed_texts: number;
  /** Resumo por artefato encontrado (_all = 1; por arquivo = N). */
  artifacts: BulkPreviewArtifact[];
  issues: BulkImportIssue[];
  warnings: string[];
  errors: string[];
  conflict?: FilelistConflict;
}

/** Resultado pós-aplicação do bulk. */
export interface BulkImportResult {
  mode: string;
  applied: number;
  binaries_applied: number;
  /** Unidades de texto aplicadas. */
  texts_applied: number;
  /** Linhas alteradas no texto aplicado. */
  changed_texts: number;
  images_applied: number;
  text_errors: number;
  image_errors: number;
  binary_errors: number;
  issues: BulkImportIssue[];
  warnings: string[];
}

/** Resumo do lote de mods/translated/text/<part>. */
export interface ImportBatch {
  root: string;
  /** Formato escolhido; vazio = nenhum selecionado. */
  format?: string;
  /** Formatos de texto detectados na raiz (sem seleção padrão). */
  available_formats?: BulkTextFormat[];
  kinds: string[];
  files: string[];
  source_lang?: string;
  target_lang?: string;
  ignored_language_files: number;
  entry_count: number;
  changed_texts: number;
  errors: string[];
  warnings: string[];
  conflict?: FilelistConflict;
}

export interface BatchResult {
  done: string[];
  failed: string[];
  /** Arquivos pulados (já existiam no destino). */
  skipped?: string[];
  warnings?: string[];
  total: number;
}

/* ---- YKD (telas de UI do FF13) ---- */

export interface YkdHeader {
  unknown1: number;
  u2: number;
  u3: number;
  u4: number;
  u5: number;
}

export interface YkdText {
  width: number;
  height: number;
  fontSize: number;
  flags: number;
  color1: number;
  color2: number;
  color3: number;
  mode: number;
  originalWidth: number;
  originalHeight: number;
  originalFontSize: number;
  maxWidth: number;
}

export interface YkdTextPatch {
  blockIndex: number;
  width: number;
  /** 0 = altura automática; ausente = mantém a atual. */
  height?: number;
  /** Só em blocos tipo 5 (px); ausente = mantém a atual. */
  fontSize?: number;
}

export interface YkdResourcePatch {
  resourceIndex: number;
  sourceX: number;
  sourceY: number;
  sourceWidth: number;
  sourceHeight: number;
}

export interface YkdResourceRefPatch {
  blockIndex: number;
  refIndex: number;
  resourceIndex: number;
}

export interface YkdNowLoadingPatch {
  text: string;
  hidePreRendered?: boolean;
}

export interface YkdBlock {
  type: number;
  index: number;
  parentIndex: number;
  unknown: number;
  scale: number[];
  rotation: number[];
  position: number[];
  pivot: number[];
  extra: number[];
  resourceIndexes?: number[] | null;
  text?: YkdText | null;
  entries?: string[] | null;
}

export interface YkdResource {
  index: number;
  type: number;
  typeName: string;
  name: string;
  sourceX: number;
  sourceY: number;
  sourceWidth: number;
  sourceHeight: number;
  viewWidth: number;
  viewHeight: number;
  flags: number;
  colors: number[];
  texture?: string | null;
  missing: boolean;
}

export interface YkdItem {
  kind: 'sprite' | 'text';
  blockIndex: number;
  refIndex: number;
  blockType: number;
  nodeIndex: number;
  x: number;
  y: number;
  scaleX: number;
  scaleY: number;
  rotation: number;
  pivotX: number;
  pivotY: number;
  flipX: boolean;
  flipY: boolean;
  resourceIndex: number;
  texture?: string | null;
  missing: boolean;
  sourceX: number;
  sourceY: number;
  sourceWidth: number;
  sourceHeight: number;
  viewWidth: number;
  viewHeight: number;
  flags: number;
  text?: YkdText | null;
}

export interface YkdTexture {
  pngData: string;
  width: number;
  height: number;
  source: string;
}

export interface YkdStats {
  blocks: number;
  resources: number;
  items: number;
  textures: number;
  missingTextures: number;
  textNodes: number;
  texturedItems: number;
}

export interface YkdScreenRef {
  name: string;
  ref: string;
}

export interface YkdNowLoadingLayer {
  key: string;
  label: string;
  style: 'large' | 'small' | string;
  fontTexture: string;
  slotBlocks: number[];
  resourceIndexes: number[];
}

export interface YkdNowLoadingInfo {
  layers: YkdNowLoadingLayer[];
  preRenderedResources: number[];
  preRenderedHidden: boolean;
  maxGlyphs: number;
  currentText: string;
}

export interface YkdScreen {
  canvasWidth: number;
  canvasHeight: number;
  header: YkdHeader;
  blocks?: YkdBlock[] | null;
  resources?: YkdResource[] | null;
  items?: YkdItem[] | null;
  textures: Record<string, YkdTexture>;
  missingTextures?: string[] | null;
  siblings?: YkdScreenRef[] | null;
  nowLoading?: YkdNowLoadingInfo | null;
  stats: YkdStats;
}
