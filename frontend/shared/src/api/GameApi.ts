// Contrato único de UI (Wails-agnostic). Cada app ffx/ff13 injeta um adapter
// que implementa esta interface. Este pacote NUNCA importa bindings/* gerados
// pelo Wails.
//
// Os tipos são estruturais: o adapter converte o DTO do backend no formato
// declarado aqui, de modo que os componentes compartilhados não dependam do
// modelo gerado por cada app.
//
// Os DTOs de imagem ainda são `any`: a camada de imagens do FFX é a próxima a
// ser tipada/movida; os métodos existem para a árvore e o painel compilarem e
// o FF13 respondê-los com stubs.

import type { LogEntry } from '../app/log-filters';

/** Linha do buffer de logs de UI (espelha internal/platform/uilog). */
export type UILogEntry = LogEntry;

export interface TagSuggestion {
  tag: string;
  label: string;
  key: string;
  /** Swatch representativo (só CLR); nunca vira byte. */
  hex?: string;
  /** Grupo de exibição (ex.: "ex" para as semitransparentes). */
  group?: string;
  /** Cor semitransparente no jogo (Ex*). */
  semiTransparent?: boolean;
  /** White: reset para a cor natural do texto. */
  reset?: boolean;
}

export interface TagCatalogEntry {
  tag: string;
  prefix: string;
  hint: string;
  values: TagSuggestion[];
}

export interface TagCatalog {
  version: string;
  /** Idioma da paleta/tabela servida (default "us"). */
  lang?: string;
  tags: TagCatalogEntry[];
}

export interface EntrySummary {
  kind: string;
  id: string;
  /** Chave canônica do backend (ex.: ffx/event/...), quando houver. */
  key?: string;
  /** Categoria de CONTEÚDO (system, mission, event, ...) — não traduzida. */
  type?: string;
  title?: string;
  count?: number;
  /**
   * false = o arquivo existe mas o app NÃO sabe decodificar (imagem, script,
   * índice…). A árvore mostra a folha como "fora do escopo" e ela não entra
   * em seleção/exportação. Ausente = texto (comportamento padrão).
   */
  text?: boolean;
  /**
   * Rótulo de EXIBIÇÃO da entrada, quando o backend manda um (FF13: a
   * unidade de texto, sem o sufixo de idioma). Ausente = a árvore resolve o
   * rótulo pelo id.
   */
  label?: string;
  /**
   * "loading" = o arquivo existe na árvore (descoberta concluída) mas o
   * conteúdo ainda está sendo lido no backend. A folha aparece com spinner;
   * abrir espera a carga em vez de dar "não encontrado".
   */
  status?: 'loading' | 'ready';
  /** Idiomas presentes na entrada (FF13: a unidade de texto). */
  langs?: string[];
  /** Arquivo editável da entrada (FF13: o "_us" da unidade). */
  primary?: string;
  /** Idioma -> arquivo (FF13: os idiomas da unidade). */
  files?: Record<string, string>;
  /** Tipo do arquivo editável (FF13: "ztr" | "wpd") ou container de imagem. */
  container?: string;
  /** FF13: a entrada é imagem/container de imagem. */
  image?: boolean;
  /** FF13: referência opaca da imagem/container. */
  imageRef?: string;
  /** FF13: nó expansível de container de imagem. */
  imageContainer?: boolean;
  /** FF13: binário .imgb pareado. */
  pair?: string;
  /**
   * FF13: a unidade já tem tradução em `mods/partN`. A árvore prefere essa
   * cópia quando o mesmo caminho visual aparece no `data/` global e no de
   * zona.
   */
  modded?: boolean;
  /**
   * FF13: sigla de áudio da imagem (u/c no part1/2, a/v no part3). A árvore
   * /data emite um nó por áudio de arquivo; a folha indica Inglês/Japonês a
   * partir daqui. Ausente = nó neutro (legado).
   */
  variant?: string;
  /**
   * FF13 /data: ztrs (texto solto ou registro dentro de WPD) da unidade, com
   * idioma, caminho e siglas de áudio que os indexam.
   */
  ztrs?: Array<{
    lang?: string;
    rel?: string;
    container?: string;
    variants?: string[];
  }>;
}

export interface FileEntry {
  kind: string;
  id: string;
  metadata?: Record<string, unknown>;
}

export interface Collection {
  metadata?: Record<string, unknown>;
  rows?: Array<Record<string, unknown>>;
}

export interface ImportSummary {
  applied?: number;
  changed?: number;
  missing?: Array<Record<string, unknown>>;
  errors?: string[];
}

/**
 * Sumário (preview) da conversão de um artefato avulso — espelho de
 * formatters.ConvertPlan (internal/shared/artifact/convert.go). Não há
 * "rows modificadas/puladas": a conversão é troca de formato sobre o
 * mesmo DTO; `warnings` são perdas de fidelidade, não itens ignorados.
 */
export interface ConvertPlan {
  input: string;
  output: string;
  from_format: string;
  /** 0 = não declarada (legado/v1). */
  from_version: number;
  to_format: string;
  to_version: number;
  source_lang: string;
  target_lang: string;
  platform?: string;
  entries: number;
  rows: number;
  languages: string[];
  warnings: string[];
  overwritten: boolean;
}

export interface ConvertResult {
  plan: ConvertPlan;
}

/** Item do lote: espelho de formatters.ConvertBatchItem (mesmo vocabulário no probe e no resultado). */
export interface ConvertBatchItem {
  input: string;
  output: string;
  from_format: string;
  from_version: number;
  to_format: string;
  /** Plataforma efetiva usada no nome canônico. */
  platform?: string;
  status: string;
  entries: number;
  rows: number;
  languages: string[];
  warnings: string[];
  overwritten: boolean;
  error?: string;
  detail?: string;
}

export interface ConvertBatchPlan {
  target_format: string;
  items: ConvertBatchItem[];
}

export interface ConvertBatchResult {
  target_format: string;
  items: ConvertBatchItem[];
}

/**
 * Separar/Unir (janelas /w/#separate e /w/#join; serviço compartilhado
 * artifactconvert com a guarda de app ligada). Espelhos de
 * formatters.SplitItem/JoinPlan (internal/shared/artifact/splitjoin.go).
 */
export interface SplitOutputItem {
  entry_id: string;
  path: string;
  rows: number;
  status: string;
  overwritten?: boolean;
  error?: string;
}

export interface SplitItem {
  input: string;
  output_dir: string;
  from_format: string;
  from_version: number;
  to_version: number;
  platform?: string;
  status: string;
  entries: number;
  rows: number;
  outputs?: SplitOutputItem[];
  warnings: string[];
  error?: string;
  detail?: string;
}

export interface SplitPlan {
  items: SplitItem[];
}

export interface JoinInputItem {
  input: string;
  from_format: string;
  from_version: number;
  status: string;
  entries: number;
  rows: number;
  error?: string;
  detail?: string;
}

export interface JoinPlan {
  output: string;
  format: string;
  from_versions?: number[];
  to_version: number;
  status: string;
  entries: number;
  rows: number;
  inputs: JoinInputItem[];
  warnings: string[];
  overwritten?: boolean;
  detail?: string;
}

/** Estado inicial do select de plataforma do conversor. */
export interface PlatformChoices {
  /** Plataforma que o perfil do app usaria (aba/config ativa). */
  current: string;
  options: string[];
}

export interface ExportItem {
  kind: string;
  ids: string[];
  complete: boolean;
  /** "filelist" (validado) | "data" | vazio = data (compatibilidade). */
  source?: string;
}

export interface Language {
  code: string;
  name: string;
}

/**
 * Resumo normalizado do "popular dados" (janela /w/#populate), no preview
 * (análise antecipada) e no desfecho. Os adaptadores convertem o DTO de
 * cada app (FFX appcore.PopulateResult, FF13 filelist.PopulateResult)
 * para esta forma única.
 */
export interface PopulateSummary {
  /** Parte (FF13); ausente no FFX, onde a lista cobre os dois jogos. */
  part?: string;
  platform: string;
  dest: string;
  /** Tamanho da lista embutida da plataforma. */
  total: number;
  /** Quantos da lista existem na fonte (preview/populate). */
  found?: number;
  /** Quantos NÃO existem na fonte. */
  missing: number;
  /** Gravados novos agora (populate). */
  written?: number;
  /** Recopiados sobre existente não-pristine (populate). */
  repaired?: number;
  /** Já existiam pristine no destino (tamanho+hash) — pulados. */
  skipped: number;
  /** Existiam não-pristine (tamanho/hash): a reparar no preview; reparados no populate somam em repaired. */
  existingCorrupt: number;
  /** A gravar segundo o preview (ausentes + não-pristine). */
  toWrite?: number;
  /** Fonte com hash divergente da lista: recusados, nunca escritos. */
  divergent: number;
  /** Bytes gravados (populate) ou estimados (preview). */
  bytes: number;
  missingSample?: string[];
  corruptSample?: string[];
  divergentSample?: string[];
  failed?: string[];
}

/** Opção de part do seletor do popular dados (FF13). */
export interface PopulatePartOption {
  id: string;
  label: string;
}

/** Opção de plataforma do seletor do popular dados. */
export interface PopulatePlatformOption {
  id: string;
  label: string;
}

/**
 * Sugestão inicial da tela de popular dados: plataforma/part ATIVAS do app.
 * É só o ponto de partida — a tela deixa trocar os dois sem mudar a ativa.
 */
export interface PopulateInitialSelection {
  platform?: string;
  part?: string;
}

/** Escolhas da tela de popular dados (plataformas, parts e seleção inicial). */
export interface PopulateChoices {
  platforms: PopulatePlatformOption[];
  parts: PopulatePartOption[];
  initial: PopulateInitialSelection;
}

/**
 * Item extraível da tela "Extrair imagens" do appmenu (janela
 * /w/#image-extract; conteúdo só do pacote compartilhado, backend por app).
 * `id` é opaco (ref codificada no FF13, caminho no FFX) — a tela só devolve.
 * `destBase` é o caminho absoluto de destino SEM extensão, ao lado do
 * binário apontado; a tela soma `.dds`/`.png` para conferir colisões.
 * Formato/dimensões/plataforma, quando presentes, vêm dos bytes do próprio
 * arquivo — versão do jogo nunca é derivada de caminho nem de estado do app.
 */
export interface PointedImageItem {
  id: string;
  name: string;
  size: number;
  destBase: string;
  format?: string;
  width?: number;
  height?: number;
  platform?: string;
}

/** Listagem de um lote apontado (container expandido ou arquivos diretos). */
export interface PointedImageListing {
  sourcePath: string;
  destDir: string;
  items: PointedImageItem[];
  /** Registros/arquivos ignorados por não serem imagem extraível. */
  ignoredRecords: number;
  totalRecords: number;
  /** Arquivos da listagem que falharam individualmente (só FFX). */
  errors?: string[];
}

/** Prévia sob demanda de um item apontado (decodificada um item por vez). */
export interface PointedImagePreview {
  pngData: string;
  width: number;
  height: number;
  format?: string;
  platform?: string;
}

/** Resultado da extração apontada (espelha o BatchResult do backend). */
export interface PointedExtractResult {
  done: string[];
  failed: string[];
  total: number;
}

/**
 * Par do import apontado da tela "Importar imagens" do appmenu: a imagem do
 * binário apontado (`itemId` é o id opaco da listagem — ref codificada no
 * FF13, caminho no FFX) recebe o conteúdo do `.dds` escolhido (`ddsPath`).
 */
export interface PointedImportPair {
  itemId: string;
  ddsPath: string;
}

/**
 * Item da lista de arquivos de TEXTO apontados da tela "Exportar texto"
 * (/w/#text-export): um binário de texto selecionado ou encontrado na busca
 * em pasta. `path` é o caminho absoluto; `kind` é informativo (detectado).
 */
export interface PointedTextFile {
  path: string;
  name: string;
  size: number;
  kind?: string;
}

/** Resultado do export apontado de texto (espelha o dto.BatchResult). */
export interface PointedTextExportResult {
  done: string[];
  failed: string[];
  skipped: string[];
  total: number;
}

export interface GameApi {
  /* ---- texto ---- */
  getTagCatalog(version: string, lang?: string): Promise<TagCatalog | null>;
  listEntries(kind: string, version: string): Promise<EntrySummary[]>;
  getEntry(
    kind: string,
    id: string,
    version: string,
    lang?: string,
    origin?: { root?: string; path?: string },
  ): Promise<FileEntry>;
  getCollection(kind: string, ids: string[], version: string): Promise<Collection>;
  applyCollection(kind: string, c: Collection, version: string): Promise<void>;
  /**
   * Salva uma coleção de uma FONTE extra (ex.: container do FFX). Opcional:
   * apps de fonte única (FF13) não implementam.
   */
  applySourceCollection?(
    source: string,
    kind: string,
    version: string,
    c: Collection,
  ): Promise<void>;
  exportEntry(kind: string, id: string, version: string, langs: string[]): Promise<string[]>;
  exportArtifact(
    items: ExportItem[],
    version: string,
    langs: string[],
    format: string,
    options?: any,
  ): Promise<string[]>;
  importEntry(kind: string, id: string, version: string): Promise<string[]>;
  importFile(path: string, version: string, options?: any): Promise<number>;
  importTranslated(version: string, kinds: string[], optionsOrFormat?: any): Promise<any>;
  previewImport(path: string, version: string, options?: any): Promise<any>;
  previewImportTranslated(version: string, kinds: string[], format?: string): Promise<any>;
  previewSavePrune(kind: string, version: string): Promise<any[]>;
  countChangedTexts(imported: Collection, store: Collection): Promise<number>;
  searchTextEntries(version: string, query: string): Promise<any>;
  warmTextSearch(version: string): Promise<void>;
  revealEntryFile(kind: string, id: string, version: string): Promise<void>;
  /**
   * Abre um caminho no gerenciador de arquivos do sistema (arquivo destacado
   * na pasta pai; diretório aberto em si). Usado pelo link do caminho no
   * modal de conclusão; ausente se o app não expõe o serviço.
   */
  revealPath?(path: string): Promise<void>;
  getMetadata(query: string): Promise<any>;
  selectImportFile(version?: string): Promise<string>;
  /**
   * Conversor de artefatos avulsos (janela /w/#convert; serviço Go
   * compartilhado artifactconvert nos dois apps). O picker devolve ""
   * ao cancelar ou fora do desktop — a janela aceita caminho digitado.
   */
  selectArtifactFile?(): Promise<string>;
  /** Plataformas do select (atual = do perfil) — a escolha vira override. */
  platformChoices?(): Promise<PlatformChoices>;
  previewConvert?(
    path: string,
    targetFormat: string,
    disableDedup: boolean,
    platform: string,
  ): Promise<ConvertPlan>;
  convertFile?(
    path: string,
    targetFormat: string,
    disableDedup: boolean,
    platform: string,
    overwrite: boolean,
  ): Promise<ConvertResult>;
  /**
   * Lote: seleção múltipla, pasta e conversão agrupada por destino.
   * Formatos de entrada mistos são recusados no serviço.
   */
  selectArtifactFiles?(): Promise<string[]>;
  selectConvertFolder?(): Promise<string>;
  scanConvertFolder?(root: string): Promise<string[]>;
  previewConvertBatch?(
    paths: string[],
    targetFormat: string,
    disableDedup: boolean,
    platform: string,
  ): Promise<ConvertBatchPlan>;
  convertBatch?(
    paths: string[],
    targetFormat: string,
    disableDedup: boolean,
    platform: string,
    overwrite: boolean,
  ): Promise<ConvertBatchResult>;
  /**
   * Separar/Unir artefato avulso (mesmo serviço do conversor, com a
   * guarda de app ligada). `upgrade` = gravar tudo na versão atual;
   * desmarcado mantém a da entrada (v1 sobe com aviso no plano).
   */
  previewSplitArtifacts?(
    paths: string[],
    upgrade: boolean,
    disableDedup: boolean,
    platform: string,
  ): Promise<SplitPlan>;
  splitArtifacts?(
    paths: string[],
    upgrade: boolean,
    disableDedup: boolean,
    platform: string,
    overwrite: boolean,
  ): Promise<SplitPlan>;
  previewJoinArtifacts?(
    paths: string[],
    upgrade: boolean,
    disableDedup: boolean,
    platform: string,
    outputName: string,
  ): Promise<JoinPlan>;
  joinArtifacts?(
    paths: string[],
    upgrade: boolean,
    disableDedup: boolean,
    platform: string,
    outputName: string,
    overwrite: boolean,
  ): Promise<JoinPlan>;
  /**
   * Popular dados (janela /w/#populate): preview é a análise antecipada
   * (hash conferido na fonte e no destino, sem gravar); populate grava por
   * complemento. `platform`/`part` são a ESCOLHA da tela (vazio/ausente = a
   * ativa); `part` só existe no FF13.
   */
  previewPopulateData?(part?: string, platform?: string): Promise<PopulateSummary>;
  populateData?(part?: string, platform?: string): Promise<PopulateSummary>;
  /** Plataformas/parts do seletor + seleção inicial (ativas do app). */
  populateChoices?(): Promise<PopulateChoices>;
  /**
   * Extrair imagens do appmenu (janela /w/#image-extract): fluxo APONTADO e
   * independente do app — sem aba ativa, sem part, sem caminhos canônicos.
   * O backend de cada app implementa os quatro; sem eles a janela mostra
   * "indisponível neste app" (mesmo padrão do popular dados).
   */
  /** Abre o seletor nativo: FF13 = 1 container/imagem; FFX = N .dds.phyre. */
  selectPointedImages?(): Promise<string[]>;
  /** Lista as imagens extraíveis dos caminhos apontados (só imagens). */
  listPointedImages?(paths: string[]): Promise<PointedImageListing>;
  /** Prévia PNG de UM item (decodificação sob demanda, nunca em lote). */
  previewPointedImage?(id: string): Promise<PointedImagePreview>;
  /** Confere a existência dos destinos (alimenta o modal de colisão). */
  pointedTargetsExist?(paths: string[]): Promise<boolean[]>;
  /**
   * Extrai os ids ao lado do binário apontado. `format` é
   * "dds" | "png" | "dds+png" (mesma store do seletor de formato dos
   * painéis). `overwrite=false` recusa destino existente por item.
   */
  extractPointedImages?(
    ids: string[],
    format: string,
    overwrite: boolean,
  ): Promise<PointedExtractResult>;
  /**
   * Importar imagens do appmenu (janela /w/#image-import): fluxo APONTADO
   * espelho da extração — o binário é apontado, o .dds é escolhido e a saída
   * é a pasta `imported/` ao lado de cada binário (convenção reaproveitável
   * do backend compartilhado; reimportar sobrescreve a cópia anterior). O
   * casamento é da tela, com os metadados da listagem e da prévia do DDS:
   * avulso = formato+dimensões (dispensa nome, só na imagem visualizada);
   * lote = nome+formato+dimensões. O backend REVALIDA na gravação.
   */
  /**
   * Abre o seletor nativo do binário apontado (FF13 = 1 container/imagem
   * direta; FFX = N .dds.phyre). Vazio = cancelou.
   */
  selectImportBinaries?(): Promise<string[]>;
  /** Abre o seletor nativo de UM .dds (fluxo avulso). "" = cancelou. */
  selectImportDDS?(): Promise<string>;
  /** Abre o seletor nativo de VÁRIOS .dds (em lote). Vazio = cancelou. */
  selectImportDDSFiles?(): Promise<string[]>;
  /**
   * Prévia PNG de UM arquivo DDS escolhido (o box direito da tela) com o
   * retrato do header (formato/dimensões) — é o que o casamento compara.
   */
  previewImageFile?(path: string): Promise<PointedImagePreview>;
  /**
   * Comparador de conteúdo idêntico: o .dds escolhido produz MESMO conteúdo
   * da imagem apontada (a mesma régua do índice de cópias do app — payload
   * reempacotado byte a byte)? Conteúdo idêntico NÃO é erro: a tela avisa e
   * desliga o importar. Ausente/erro = assume não idêntico (advisory).
   */
  pointedImageIdentical?(itemId: string, ddsPath: string): Promise<boolean>;
  /** Importa os pares para a pasta `imported/` ao lado de cada binário. */
  importPointedImages?(pairs: PointedImportPair[]): Promise<PointedExtractResult>;
  /**
   * Exportar texto do appmenu (janela /w/#text-export): fluxo APONTADO avulso
   * — seleção one-shot de binários de texto OU busca recursiva em uma pasta.
   * Independente de aba ativa/part/caminhos canônicos do app. Com dedupe
   * OFF (padrão do avulso) a saída é UM artefato por binário, ao lado de cada
   * um, com o nome do próprio binário + extensão do formato. Sem seletor de
   * versão: cada app detecta do arquivo (FFX) ou ignora (FF13).
   */
  /** Seleção multi one-shot de binários de texto (vazio = cancelou). */
  selectPointedTextFiles?(): Promise<PointedTextFile[]>;
  /** Abre o seletor nativo de pasta para a busca ("" = cancelou). */
  selectPointedTextFolder?(): Promise<string>;
  /** Busca recursiva de binários de texto em pasta e subpastas (qualquer nível). */
  searchPointedTextFolder?(dir: string): Promise<PointedTextFile[]>;
  /** Exporta cada binário ao lado dele, no formato pedido (dedupe OFF). */
  exportPointedText?(
    paths: string[],
    format: string,
    overwrite: boolean,
    dedupe?: boolean,
  ): Promise<PointedTextExportResult>;
  /** FF13/FFX: cria as pastas de tradução no clique de import. */
  ensureTranslatedDirs?(version?: string, variant?: string): Promise<void>;
  /** FF13: import por nó do filelist. */
  selectImportNodeFile?(version: string): Promise<string>;
  previewImportNode?(version: string, unitId: string, path: string, options?: any): Promise<any>;
  importNode?(version: string, unitId: string, path: string, options?: any): Promise<any>;
  previewImportImageFile?(version: string, ref: string, path: string, options?: any): Promise<any>;
  importImageFile?(version: string, ref: string, path: string, options?: any): Promise<any>;
  selectImageNodeFile?(version: string, ref: string): Promise<string>;
  previewImportImageNodeBinary?(
    version: string,
    ref: string,
    path: string,
    options?: any,
  ): Promise<any>;
  importImageNodeBinary?(version: string, ref: string, path: string, options?: any): Promise<any>;
  /** FF13: import em lote (binário > texto > imagem). */
  /** FF13: fontes detectadas (neutral/u/c/a/v) para o modal de import. */
  listImportSources?(
    version: string,
    mode: string,
    format: string,
    includeExports: boolean,
  ): Promise<any[] | null>;
  previewBulkImport?(version: string, mode: string, format: string, options?: any): Promise<any>;
  importBulk?(version: string, mode: string, format: string, options?: any): Promise<any>;
  /** FF13: cria translated/text/<part> e translated/images/<part> no clique de import. */
  ensureTranslatedDirs?(version: string, variant?: string): Promise<void>;
  listLanguages(): Promise<Language[]>;

  /* ---- imagens (DTO tipado numa fase posterior) ---- */
  getImageEntry(kind: string, id: string, version: string): Promise<any>;
  /** FF13: preview de tela .ykd. Opcional para os outros apps. */
  getYkdScreen?(kind: string, id: string, version: string): Promise<any>;
  /** FF13: edita a caixa de um texto .ykd e grava em mods/. */
  applyYkdText?(kind: string, id: string, version: string, patch: any): Promise<any>;
  /** FF13: edita o retângulo de corte de um sprite .ykd e grava em mods/. */
  applyYkdResourceSource?(kind: string, id: string, version: string, patch: any): Promise<any>;
  /** FF13: reordena a ref de uma ocorrência para recurso existente (in-place). */
  applyYkdResourceRef?(kind: string, id: string, version: string, patch: any): Promise<any>;
  /** FF13: tradução direta do gr_now_loading conhecido (part1/part2). */
  applyYkdNowLoading?(kind: string, id: string, version: string, patch: any): Promise<any>;
  imageExists(kind: string, id: string, version: string): Promise<boolean>;
  imageDuplicates(kind: string, id: string, version: string): Promise<any>;
  imageSelectionCopies(kind: string, ids: string[], version: string): Promise<string[]>;
  imageExportPath(kind: string, id: string, format: string, version: string): Promise<string>;
  extractImage(kind: string, id: string, version: string): Promise<string[]>;
  extractImageGroup(kind: string, id: string, targets: string[], version: string): Promise<any>;
  extractImageSelection(kind: string, ids: string[], version: string): Promise<any>;
  importImage(
    kind: string,
    id: string,
    ddsPath: string,
    version: string,
    options?: any,
  ): Promise<void>;
  importImageGroup(
    kind: string,
    id: string,
    ddsPath: string,
    targets: string[],
    version: string,
    options?: any,
  ): Promise<any>;
  importImages(version: string, selection: any): Promise<any>;
  previewImportImages(version: string, variant?: string): Promise<any>;
  /** FF13: extrai o binário real de imagens do filelist para data/. */
  extractImageFiles?(
    version: string,
    refs: string[],
    destRoot: string,
    force?: boolean,
  ): Promise<any>;
  /** FF13: desfaz as inserções no filelist (bins truncados + índices restaurados). */
  restoreFilelistInserts?(version: string): Promise<any>;
  refreshImageDuplicates(kind: string, version: string): Promise<void>;
  replicateImage(kind: string, id: string, targets: string[], version: string): Promise<any>;
  deleteImages(
    kind: string,
    id: string,
    targets: string[],
    scope: string,
    version: string,
  ): Promise<any>;
  deleteImageSelection(
    kind: string,
    ids: string[],
    withCopies: boolean,
    scope: string,
    version: string,
  ): Promise<any>;
  saveImage(
    kind: string,
    id: string,
    format: string,
    destPath: string,
    version: string,
  ): Promise<void>;
  saveImageTo(
    kind: string,
    id: string,
    format: string,
    destRoot: string,
    version: string,
  ): Promise<string>;
  selectImageExportDir(version?: string): Promise<string>;
  selectImageFile(id: string, version: string): Promise<string>;
  selectImageSavePath(
    format: string,
    suggestedName: string,
    id: string,
    version: string,
  ): Promise<string>;

  /* ---- log ---- */
  writeLog(level: string, message: string, fields?: Record<string, unknown>): Promise<void>;

  /* ---- plataforma (janelas, tema e buffer de log da UI) ---- */
  /** Abre (ou foca) uma janela filha pelo nome lógico ("config" | "logs" | "convert"). */
  openWindow(name: string): Promise<void>;
  /** Fecha a janela filha pelo nome lógico ("config" | "logs" | "convert"). */
  closeWindow(name: string): Promise<void>;
  /** Persiste o tema escolhido (no-op nos apps sem tema no backend). */
  setTheme(theme: string): Promise<void>;
  /** Semente do buffer de logs de UI (LogService.History). */
  getUILog(): Promise<UILogEntry[]>;
  /** Esvazia o buffer de logs de UI (LogService.ClearLog). */
  clearUILog(): Promise<void>;
}
