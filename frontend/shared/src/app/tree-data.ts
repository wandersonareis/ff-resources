import type { EntrySummary } from '../api/GameApi';
import { getCurrentApi } from '../api/registry';
import type * as dto from '../dto';
import { type EntryKind, resolveEntryLabel } from './display-names';
import type { ExportFormat } from './export-selection';

// A UI é agnóstica de jogo: a versão é um id (string) e o acesso ao backend
// passa pelo GameApi registrado no boot (registry).
type GameVersionId = string;
const api = () => getCurrentApi();
export interface EntryRow {
  kind: EntryKind;
  id: string;
  key: string;
  label: string;
  /** Categoria de conteúdo vinda do backend (system, mission, event, ...). */
  type?: string;
  /** Caminho original/rótulo auxiliar do backend (FF13: caminho em data/). */
  title?: string;
  /**
   * false = arquivo que o app NÃO decodifica (imagem, script, índice…): a
   * árvore mostra a folha como "fora do escopo" e ela não é selecionável.
   * Ausente = texto (comportamento padrão).
   */
  text?: boolean;
  /**
   * Identidade do nó quando o mesmo kind/id existe em mais de uma fonte
   * (ex.: FFX: data/ + container). Apps de fonte única deixam vazio.
   */
  sourceKey?: string;
  /** Idiomas presentes na entrada (FF13: a unidade de texto). */
  langs?: string[];
  /**
   * Idioma que a FOLHA representa (FF13: o idioma do arquivo clicado no
   * filelist, "us"/"jp"/…). Ausente = a entrada é o idioma default (editável).
   */
  lang?: string;
  /** Arquivo editável da entrada (FF13: o "_us" da unidade). */
  primary?: string;
  /** Idioma -> arquivo (FF13: os idiomas da unidade). */
  files?: Record<string, string>;
  /** Tipo do arquivo editável (FF13: "ztr" | "wpd") ou container de imagem. */
  container?: string;
  /** FF13: imagem/container de imagem. */
  image?: boolean;
  imageRef?: string;
  imageContainer?: boolean;
  pair?: string;
  /** Origem da folha (FF13): data/ editável ou filelist somente leitura. */
  source?: 'data' | 'filelist';
  /**
   * Origem FILELIST da folha de texto: o índice (`root`) e o caminho da
   * entrada dentro dele. É o que faz o editor ler o conteúdo do filelist (e
   * não o snapshot de data/) quando as fontes precisam ficar separadas.
   */
  filelist?: { root: string; path: string };
  /**
   * true = arquivo já listado (descoberto) mas conteúdo ainda em carga no
   * backend. A folha mostra spinner; abrir espera em vez de falhar.
   */
  loading?: boolean;
  /**
   * FF13: a unidade já tem tradução em `mods/partN`. A árvore usa para
   * preferir a cópia traduzida quando o mesmo caminho visual aparece no
   * `data/` global e no de zona (as duas são idênticas no original).
   */
  modded?: boolean;
  /**
   * FF13: sigla de áudio da imagem (u/c no part1/2, a/v no part3). Um mesmo
   * arquivo pode gerar um nó por áudio; a folha indica Inglês/Japonês a partir
   * daqui (camada de apresentação). Ausente = nó neutro (legado).
   */
  variant?: string;
  /**
   * FF13 /data: arquivos de texto (ztr solto ou registro dentro de WPD) da
   * unidade, com as siglas de áudio que os indexam. A árvore usa para montar
   * os atalhos Inglês/Japonês e os ztrs da pasta.
   */
  ztrs?: EntryZtr[];
}

/** Arquivo de texto de uma unidade de /data do FF13. */
export interface EntryZtr {
  /** Idioma do arquivo ("us", "jp", …); vazio quando o nome não diz. */
  lang?: string;
  /** Caminho relativo em data/partN (.ztr solto ou .bin WPD). */
  rel?: string;
  /** "ztr" (texto solto) ou "wpd" (registro .ztr no .bin). */
  container?: string;
  /** Siglas de áudio que indexam este ztr (u/c ou a/v), em ordem canônica. */
  variants?: string[];
}

// Kinds servidos por versão na sidebar. As expansões não têm dicionário
// próprio: eternalcalm (sob o ffx) mostra só events (scene*.bin); lastmiss
// (sob o ffx2) mostra events + objects (kernel lm_*). O lockit (kit de
// localização do menu/launcher) existe em FFX e FFX-2. Os painéis de ajuda
// (.sps2 em help/) são FFX-only: a árvore do ffx2 não tem a pasta help/.
export function entryKindsFor(version: GameVersionId): EntryKind[] {
  // battletext (battle/btl) e cloud (cloudsave) existem em FFX e FFX-2;
  // tutorial (menu/tutorial.msb) é só FFX-2. As expansões dividem a árvore
  // do jogo-pai mas não têm essas folhas próprias.
  if (version === 'eternalcalm') return ['events'];
  if (version === 'lastmiss') return ['events', 'objects'];
  if (version === 'ffx')
    return ['events', 'objects', 'macro', 'lockit', 'help', 'battletext', 'cloud', 'menumain'];
  return ['events', 'objects', 'macro', 'lockit', 'battletext', 'cloud', 'tutorial'];
}

/**
 * Kinds de IMAGEM (.dds.phyre). Só ffx e ffx2: as expansões (eternalcalm
 * sob o ffx, lastmiss sob o ffx2) dividem a árvore do jogo-pai mas não
 * têm texturas próprias.
 *
 * Fica separado de entryKindsFor de propósito — esse é o conjunto de kinds
 * de TEXTO (escopo do Exportar/JSON, save-all e preload), e imagem não
 * participa de nada disso.
 */
export function imageKindsFor(version: GameVersionId): EntryKind[] {
  if (version === 'lastmiss' || version === 'eternalcalm') return [];
  return ['images'];
}

/** Todos os kinds da árvore da versão (texto + imagem), em ordem canônica. */
export function allKindsFor(version: GameVersionId): EntryKind[] {
  return [...entryKindsFor(version), ...imageKindsFor(version)];
}

/**
 * Fluxo novo (DTO): o backend envia o sumário canônico (id + key) e o DTO
 * estruturado sob demanda. Os artefatos de export/import são JSON + .strings
 * em mods/exports; não há mais árvore de diretórios nem .txt.
 */
export async function loadKindEntries(
  kind: EntryKind,
  version: GameVersionId,
): Promise<EntryRow[]> {
  const summaries: EntrySummary[] = await api().listEntries(kind, version);
  return (summaries ?? [])
    .map((s) => ({
      kind,
      id: s.id,
      key: s.key ?? s.id,
      type: s.type,
      title: s.title,
      text: s.text,
      // O backend pode mandar o rótulo (FF13: a unidade de texto, sem o
      // sufixo de idioma). Sem ele, a árvore resolve pelo id (FFX).
      label: s.label ?? resolveEntryLabel(kind, s.id),
      // Conteúdo ainda em carga (events): a folha nasce com spinner.
      loading: s.status === 'loading',
      langs: s.langs,
      primary: s.primary,
      files: s.files,
      container: s.container,
      image: s.image,
      imageRef: s.imageRef,
      imageContainer: s.imageContainer,
      pair: s.pair,
      modded: s.modded,
      variant: s.variant,
      ztrs: s.ztrs,
    }))
    .sort((a, b) => a.label.localeCompare(b.label));
}

/** Busca no texto decodificado de data/ e mods/ (idioma us), sem trazer DTOs. */
export function searchTextEntries(version: GameVersionId, query: string): Promise<any> {
  return api().searchTextEntries(version, query);
}

/**
 * Pré-aquece o índice de busca da versão em background (chamado depois que a
 * árvore carrega): a primeira consulta do modal não paga a construção.
 */
export function warmTextSearch(version: GameVersionId): void {
  api().warmTextSearch(version);
}

export async function loadEntry(
  kind: EntryKind,
  id: string,
  version: GameVersionId,
  lang?: string,
  origin?: { root?: string; path?: string },
): Promise<dto.FileEntry> {
  // O contrato GameApi é deliberadamente mínimo (kind/id/metadata); o backend
  // devolve o DTO completo com `rows`, que é o que os consumidores usam.
  const entry = await api().getEntry(kind, id, version, lang, origin);
  return entry as unknown as dto.FileEntry;
}

// ---- Imagens (.dds.phyre) ----
// kind=images não é texto: não tem rows, não participa de export/import de
// texto. Cada chamada abaixo espelha um binding do App.

/** Carrega a textura e devolve a pré-visualização (data URL) + metadados. */
export async function loadImage(id: string, version: GameVersionId): Promise<dto.ImageEntry> {
  return api().getImageEntry('images', id, version);
}

/** Carrega a definição de tela de um .ykd (blocos + sprites + texturas). */
export async function loadYkd(id: string, version: GameVersionId): Promise<dto.YkdScreen> {
  const api = getCurrentApi();
  if (!api.getYkdScreen) {
    throw new Error('Este jogo não oferece preview de telas .ykd.');
  }
  return api.getYkdScreen('ykd', id, version);
}

/** Edita a caixa de um texto .ykd e devolve a tela recarregada. */
export async function applyYkdText(
  id: string,
  version: GameVersionId,
  patch: dto.YkdTextPatch,
): Promise<dto.YkdScreen> {
  const api = getCurrentApi();
  if (!api.applyYkdText) {
    throw new Error('Este jogo não oferece edição de telas .ykd.');
  }
  return api.applyYkdText('ykd', id, version, patch);
}

/** Edita o retângulo de corte de um sprite .ykd e devolve a tela recarregada. */
export async function applyYkdResourceSource(
  id: string,
  version: GameVersionId,
  patch: dto.YkdResourcePatch,
): Promise<dto.YkdScreen> {
  const api = getCurrentApi();
  if (!api.applyYkdResourceSource) {
    throw new Error('Este jogo não oferece edição de retângulos .ykd.');
  }
  return api.applyYkdResourceSource('ykd', id, version, patch);
}

/** Reordena a ref de uma ocorrência para outro recurso já existente do YKD. */
export async function applyYkdResourceRef(
  id: string,
  version: GameVersionId,
  patch: dto.YkdResourceRefPatch,
): Promise<dto.YkdScreen> {
  const api = getCurrentApi();
  if (!api.applyYkdResourceRef) {
    throw new Error('Este jogo não oferece reordenação de refs .ykd.');
  }
  return api.applyYkdResourceRef('ykd', id, version, patch);
}

/** Traduz o gr_now_loading conhecido (part1/part2) de forma direta. */
export async function applyYkdNowLoading(
  id: string,
  version: GameVersionId,
  patch: dto.YkdNowLoadingPatch,
): Promise<dto.YkdScreen> {
  const api = getCurrentApi();
  if (!api.applyYkdNowLoading) {
    throw new Error('Este jogo não oferece a edição direta do gr_now_loading.');
  }
  return api.applyYkdNowLoading('ykd', id, version, patch);
}

/**
 * Reempacota um .dds sobre o container pristine e entrega nos destinos
 * escolhidos (mods/ e/ou filelist).
 */
export function importImage(
  id: string,
  ddsPath: string,
  version: GameVersionId,
  options?: dto.ImageImportOptions,
): Promise<void> {
  return api().importImage('images', id, ddsPath, version, options);
}

/**
 * A textura ainda existe (data/ OU mods/)? Usada na revalidação da seleção
 * após reload: id apagado pelo delete NÃO deve ser re-carregado — o erro
 * "não encontrada em data/ nem em mods/" só faria confusão. Falha de
 * binding = não existe (não serve para exibição).
 */
export async function imageExists(id: string, version: GameVersionId): Promise<boolean> {
  try {
    return await api().imageExists('images', id, version);
  } catch {
    return false;
  }
}

/**
 * Reempacota o MESMO .dds na textura e nas cópias idênticas dela (payload
 * original igual — as réplicas da otimização do DVD). O backend valida o
 * lote antes de gravar: alvo fora do grupo é recusado inteiro.
 */
export function importImageGroup(
  id: string,
  ddsPath: string,
  targets: string[],
  version: GameVersionId,
  options?: dto.ImageImportOptions,
): Promise<dto.ImageImportResult> {
  return api().importImageGroup('images', id, ddsPath, targets, version, options);
}

/**
 * Varre <TranslateLocation>/images e devolve o resumo do import: uma entrada
 * por .dds.phyre encontrado (novas, iguais ao binário e inválidas), com as
 * cópias ausentes do grupo anexadas à primeira entrada exibida de cada grupo.
 */
export function previewImportImages(
  version: GameVersionId,
  variant = '',
): Promise<dto.ImageImportPreview> {
  return api().previewImportImages(version, variant);
}

/**
 * Aplica a SELEÇÃO do modal: grava em mods/ apenas as imagens marcadas e as
 * cópias marcadas de cada uma (inclusive a regravação de uma idêntica ao
 * binário).
 */
export function importImages(
  version: GameVersionId,
  selection: dto.ImageImportSelection,
): Promise<dto.ImageImportResult> {
  return api().importImages(version, selection);
}

/** Extrai o binário REAL de imagens do filelist para data/ (ou destRoot). */
export function extractImageFiles(
  version: GameVersionId,
  refs: string[],
  destRoot = '',
  force = false,
): Promise<dto.BatchResult> {
  const call = api().extractImageFiles;
  if (!call) {
    return Promise.reject(new Error('Este jogo não oferece extração do filelist.'));
  }
  return call(version, refs, destRoot, force);
}

/** Desfaz as inserções no filelist da part (razão: truncar bins + restaurar). */
export async function restoreFilelistInserts(
  version: GameVersionId,
): Promise<dto.FilelistRestoreResult> {
  const api = getCurrentApi();
  if (!api.restoreFilelistInserts) {
    throw new Error('Este jogo não oferece inserção no filelist.');
  }
  const result = await api.restoreFilelistInserts(version);
  return { ...result, warnings: result?.warnings ?? [] };
}

/**
 * Descarta o índice de duplicatas em cache (rebuild na próxima abertura da
 * textura) — existe para edição EXTERNA em hex editor, que o cache não vê.
 */
export function refreshImageDuplicates(version: GameVersionId): Promise<void> {
  return api().refreshImageDuplicates('images', version);
}

/**
 * Cópias da textura SEM carregar a imagem (só o índice memoizado): é o que
 * o menu de contexto e os diálogos de extrair/replicar/deletar pedem para
 * agir sobre o NÓ CLICADO, que pode não ser a entry selecionada.
 */
export function imageDuplicates(id: string, version: GameVersionId): Promise<dto.ImageDuplicates> {
  return api().imageDuplicates('images', id, version);
}

/** União de cópias adicionais dos ids selecionados, sem carregar imagens. */
export function imageSelectionCopies(ids: string[], version: GameVersionId): Promise<string[]> {
  return api().imageSelectionCopies('images', ids, version);
}

/** Extrai .dds + .png desta textura e das cópias escolhidas (lote). */
export function extractImageGroup(
  id: string,
  targets: string[],
  version: GameVersionId,
): Promise<dto.BatchResult> {
  return api().extractImageGroup('images', id, targets, version);
}

/** Extrai somente as imagens marcadas, sem incluir cópias não selecionadas. */
export function extractImageSelection(
  ids: string[],
  version: GameVersionId,
): Promise<dto.BatchResult> {
  return api().extractImageSelection('images', ids, version);
}

/**
 * Reempacota a IMAGEM ABERTA em mods/ das cópias escolhidas (o "dupe"): a
 * fonte é o próprio conteúdo servido ao painel, sem diálogo de arquivo.
 */
export function replicateImage(
  id: string,
  targets: string[],
  version: GameVersionId,
): Promise<dto.BatchResult> {
  return api().replicateImage('images', id, targets, version);
}

/**
 * Apaga os containers escolhidos no escopo pedido e SEMPRE os artefatos
 * derivados (.dds/.png extraídos). Escopo vem explícito do diálogo.
 */
export function deleteImages(
  id: string,
  targets: string[],
  scope: 'data' | 'mods' | 'both',
  version: GameVersionId,
): Promise<dto.BatchResult> {
  return api().deleteImages('images', id, targets, scope, version);
}

/** Delete em lote das imagens marcadas; a opção de cópias vale para cada id. */
export function deleteImageSelection(
  ids: string[],
  withCopies: boolean,
  scope: 'data' | 'mods' | 'both',
  version: GameVersionId,
): Promise<dto.BatchResult> {
  return api().deleteImageSelection('images', ids, withCopies, scope, version);
}

/**
 * "Abrir até o arquivo": abre o explorador já com o arquivo da entrada
 * selecionado, resolvido mods-first (o arquivo que está valendo).
 */
export function revealEntry(kind: EntryKind, id: string, version: GameVersionId): Promise<void> {
  return api().revealEntryFile(kind, id, version);
}

/** Salva .dds ou .png no caminho escolhido pelo usuário. */
export function saveImage(
  id: string,
  format: 'dds' | 'png',
  destPath: string,
  version: GameVersionId,
): Promise<void> {
  return api().saveImage('images', id, format, destPath, version);
}

/** Seletor nativo para escolher um .dds a importar (abre em mods/images/<raiz>/<dir do id>). */
export function selectImageFile(id: string, version: GameVersionId): Promise<string> {
  return api().selectImageFile(id, version);
}

/** Seletor do import no CONTEXTO DA ÁRVORE: DDS ou binário pronto. */
export function selectImageNodeFile(id: string, version: GameVersionId): Promise<string> {
  const call = api().selectImageNodeFile;
  if (!call) return Promise.reject(new Error('Seletor de binário de imagem indisponível.'));
  return call(version, id);
}

/** Diálogo "Salvar como" para .dds/.png, já no diretório de trabalho da textura. */
export function selectImageSavePath(
  format: 'dds' | 'png',
  suggestedName: string,
  id: string,
  version: GameVersionId,
): Promise<string> {
  return api().selectImageSavePath(format, suggestedName, id, version);
}

/** Caminho padrão de exportação (.dds ou .png) em mods/images para export direto sem diálogo. */
export function imageExportPath(
  id: string,
  format: 'dds' | 'png',
  version: GameVersionId,
): Promise<string> {
  return api().imageExportPath('images', id, format, version);
}

/**
 * Exporta .dds/.png para a pasta escolhida preservando o caminho interno da
 * textura (raiz da versão + id) sob destRoot. Devolve o caminho escrito.
 */
export function saveImageTo(
  id: string,
  format: 'dds' | 'png',
  destRoot: string,
  version: GameVersionId,
): Promise<string> {
  return api().saveImageTo('images', id, format, destRoot, version);
}

/** Seletor nativo de pasta do "Exportar para…" (default mods/images). "" = cancelou. */
export function selectImageExportDir(version?: GameVersionId): Promise<string> {
  return api().selectImageExportDir(version);
}

/** Exporta a entrada em JSON + .strings (mods/exports). */
export async function exportEntry(
  kind: EntryKind,
  id: string,
  version: GameVersionId,
  langs: string[] = [],
): Promise<string[]> {
  return api().exportEntry(kind, id, version, langs);
}

/** Lê o artefato JSON padrão em mods/exports e aplica no binário. */
export async function importEntry(
  kind: EntryKind,
  id: string,
  version: GameVersionId,
): Promise<string[]> {
  return api().importEntry(kind, id, version);
}

/** Exporta o lote como UMA operação agrupada: um item {kind, ids} por ação
 * (ids vazio = tudo do kind), no formato pedido (json | strings | csv |
 * xlsx | po). O modal de progresso (steps por kind, barra própria por ação) é
 * dirigido pelos eventos do backend — o caller não mexe em toast.
 *
 * `complete: true` marca a seleção TOTAL do kind (checkbox da raiz na
 * árvore): o backend devolve o artefato bulk ÚNICO com prefixo `tree_`,
 * em vez de um arquivo por entrada. */
export async function exportArtifactBatch(
  items: { kind: EntryKind; ids: string[]; complete?: boolean; source?: string }[],
  version: GameVersionId,
  langs: string[] = [],
  format: ExportFormat,
  options?: dto.ExportOptions,
): Promise<string[]> {
  return api().exportArtifact(
    items.map((it) => ({
      kind: it.kind,
      ids: it.ids,
      complete: it.complete ?? false,
      source: it.source,
    })),
    version,
    langs,
    format,
    options,
  );
}

/**
 * Resumo do destino do export para o toast: os artefatos saem em mods/exports
 * (todos os kinds), então mostra a contagem + diretório (ou o caminho único).
 */
export function exportDestination(paths: string[]): string {
  const list = paths ?? [];
  if (list.length === 0) return '';
  if (list.length === 1) return list[0];
  const dir = list[0].replace(/[\\/][^\\/]*$/, '');
  return `${list.length} arquivos em ${dir}`;
}

/** Seletor nativo de arquivo (.json/.strings/.csv/.xlsx/.po). "" = cancelado. */
export function selectImportFile(version?: GameVersionId): Promise<string> {
  return api().selectImportFile(version);
}

/** Import em lote (binários em mods/<part> + textos + imagens). */
export function listImportSources(
  version: GameVersionId,
  mode: string,
  format: string,
  includeExports: boolean,
): Promise<dto.ImportSource[] | null> {
  const call = api().listImportSources;
  if (!call) return Promise.resolve(null);
  return call(version, mode, format, includeExports);
}

export function previewBulkImport(
  version: GameVersionId,
  mode: string,
  format: string,
  options?: dto.BulkImportOptions,
): Promise<dto.BulkImportPreview> {
  const call = api().previewBulkImport;
  if (!call) return Promise.reject(new Error('Import em lote indisponível.'));
  return call(version, mode, format, options);
}

export function importBulk(
  version: GameVersionId,
  mode: string,
  format: string,
  options?: dto.BulkImportOptions,
): Promise<dto.BulkImportResult> {
  const call = api().importBulk;
  if (!call) return Promise.reject(new Error('Import em lote indisponível.'));
  return call(version, mode, format, options);
}

/**
 * Garante translated/text/<part> e translated/images/<part> no CLIQUE de
 * import. Fora desse clique o app não cria as pastas de tradução.
 */
export function ensureTranslatedDirs(version?: GameVersionId, variant?: string): Promise<void> {
  const call = api().ensureTranslatedDirs;
  if (!call) return Promise.resolve();
  return call(version, variant);
}

/** Import por nó do filelist (texto/binário ou imagem). */
export function selectImportNodeFile(version: GameVersionId): Promise<string> {
  const call = api().selectImportNodeFile;
  if (!call) return Promise.resolve('');
  return call(version);
}

export function previewImportNode(
  version: GameVersionId,
  unitId: string,
  path: string,
  options?: dto.TextImportOptions,
): Promise<dto.ImportSummary> {
  const call = api().previewImportNode;
  if (!call) return Promise.reject(new Error('Import por nó indisponível.'));
  return call(version, unitId, path, options);
}

export function importNode(
  version: GameVersionId,
  unitId: string,
  path: string,
  options?: dto.TextImportOptions,
): Promise<dto.ImportSummary> {
  const call = api().importNode;
  if (!call) return Promise.reject(new Error('Import por nó indisponível.'));
  return call(version, unitId, path, options);
}

export function previewImportImageFile(
  version: GameVersionId,
  ref: string,
  path: string,
  options?: dto.ImageImportOptions,
): Promise<dto.ImageImportFileSummary> {
  const call = api().previewImportImageFile;
  if (!call) return Promise.reject(new Error('Import de imagem indisponível.'));
  return call(version, ref, path, options);
}

export function importImageFile(
  version: GameVersionId,
  ref: string,
  path: string,
  options?: dto.ImageImportOptions,
): Promise<dto.ImageImportFileSummary> {
  const call = api().importImageFile;
  if (!call) return Promise.reject(new Error('Import de imagem indisponível.'));
  return call(version, ref, path, options);
}

export function previewImportImageNodeBinary(
  version: GameVersionId,
  ref: string,
  path: string,
  options?: dto.ImageImportOptions,
): Promise<dto.ImageImportFileSummary> {
  const call = api().previewImportImageNodeBinary;
  if (!call) return Promise.reject(new Error('Import de binário de imagem indisponível.'));
  return call(version, ref, path, options);
}

export function importImageNodeBinary(
  version: GameVersionId,
  ref: string,
  path: string,
  options?: dto.ImageImportOptions,
): Promise<dto.ImageImportFileSummary> {
  const call = api().importImageNodeBinary;
  if (!call) return Promise.reject(new Error('Import de binário de imagem indisponível.'));
  return call(version, ref, path, options);
}

/** Valida o arquivo e devolve o resumo do modal (sem aplicar nada). */
export async function previewImport(
  path: string,
  version: GameVersionId,
  options?: dto.TextImportOptions,
): Promise<dto.ImportSummary> {
  return api().previewImport(path, version, options);
}

/** Aplica o arquivo validado; devolve quantos textos 'us' mudaram. */
export async function importFile(
  path: string,
  version: GameVersionId,
  options?: dto.TextImportOptions,
): Promise<number> {
  return api().importFile(path, version, options);
}

/**
 * Varre <TranslateLocation>/text e resume o lote SEM aplicar — alimenta o
 * diálogo de confirmação do Importar em lote.
 */
export async function previewImportTranslated(
  version: GameVersionId,
  kinds: EntryKind[],
  format?: string,
): Promise<dto.ImportBatch> {
  return api().previewImportTranslated(version, kinds, format);
}

/**
 * Aplica o lote de <TranslateLocation>/text, arquivo a arquivo; devolve o
 * resumo agregado (arquivos, entradas, textos alterados e falhas).
 * optionsOrFormat: FFX passa o formato escolhido; FF13 usa TextImportOptions.
 */
export async function importTranslated(
  version: GameVersionId,
  kinds: EntryKind[],
  optionsOrFormat?: string | dto.TextImportOptions,
): Promise<dto.ImportBatch> {
  return api().importTranslated(version, kinds, optionsOrFormat);
}
