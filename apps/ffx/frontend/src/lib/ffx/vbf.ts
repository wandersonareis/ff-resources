import type * as uiDto from '@ff-resources/ui/dto';
import {
  ExportText as ContentExportText,
  Extract as ContentExtract,
  ExtractImages as ContentExtractImages,
  ImageExportPath as ContentImageExportPath,
  ImportImage as ContentImportImage,
  ListDir as ContentListDir,
  ListMacroChunks as ContentListMacroChunks,
  ListRoots as ContentListRoots,
  OpenImage as ContentOpenImage,
  OpenText as ContentOpenText,
  PreviewExtract as ContentPreviewExtract,
  Refresh as ContentRefresh,
  ReplicateImage as ContentReplicateImage,
  SaveImage as ContentSaveImage,
} from '@/bindings/ffresources/apps/ffx/backend/service/gamecontentservice';
import { EnsureGameInstallResolved } from '@/bindings/ffresources/apps/ffx/backend/service/gameinstallservice';
import {
  SelectVbfExtractDir,
  SelectVbfImageExtractDir,
} from '@/bindings/ffresources/apps/ffx/backend/service/vbfservice';
import type * as common from '@/bindings/ffresources/internal/families/ffx/profile/common/models';
import type * as dto from '@/bindings/ffresources/internal/shared/dto/models';
import type { ExportFormat } from '@/lib/ffx/export-selection';

/**
 * Navegador de CONTAINER da plataforma ativa (SOMENTE LEITURA), atrás da
 * fachada GameContentService.
 *
 * O chamador não sabe se o container é .vbf (Steam) ou PSARC (PS3/PS4): a
 * fachada resolve o formato e delega para a implementação correspondente. Aqui
 * fica a camada de acesso + um cache LRU para reabrir o que já foi decodificado
 * sem pagar o decode de novo (trocar de nó na árvore é a interação mais
 * frequente). O container nunca é escrito; edições vão para mods/.
 */

/**
 * Raiz de container descoberta (um .vbf ou o conjunto PSARC ativo). Espelha o
 * DTO do backend em camelCase — é a forma que a árvore consome.
 */
export interface VbfRoot {
  name: string;
  path: string;
  /** Versão principal (derivada do nome do container). */
  version: string;
  /**
   * Versões que o container serve na sidebar. `Common_Data.vbf` tem conteúdo
   * das duas árvores e lista `['ffx', 'ffx2']`; os demais têm só a principal.
   */
  versions?: string[];
  size: number;
  entries: number;
  parts: number;
}

/**
 * Filho de um diretório do container — ou chunk virtual do macrodic.
 * `kind`/`id`/`version` só vêm preenchidos quando o app sabe servir o
 * arquivo; vazio = o nó aparece na árvore, mas abrir avisa.
 */
export interface VbfNode {
  name: string;
  path: string;
  isDir: boolean;
  size: number;
  kind?: string;
  id?: string;
  version?: string;
  macro: boolean;
  image: boolean;
}

/**
 * Cache LRU por chave: mantém a ordem de acesso e derruba o mais antigo.
 * Só guarda o que já foi pedido — nada aqui é pré-extraído.
 */
class Lru<T> {
  private readonly map = new Map<string, T>();

  constructor(private readonly capacity: number) {}

  get(key: string): T | undefined {
    const value = this.map.get(key);
    if (value === undefined) return undefined;
    // Toca para mover para o fim (mais recente).
    this.map.delete(key);
    this.map.set(key, value);
    return value;
  }

  set(key: string, value: T): void {
    this.map.delete(key);
    this.map.set(key, value);
    while (this.map.size > this.capacity) {
      const oldest = this.map.keys().next();
      if (oldest.done) break;
      this.map.delete(oldest.value);
    }
  }

  clear(): void {
    this.map.clear();
  }

  delete(key: string): void {
    this.map.delete(key);
  }
}

const dirCache = new Lru<VbfNode[]>(64);
const entryCache = new Lru<dto.FileEntry>(24);
const imageCache = new Lru<uiDto.ImageEntry>(12);
let rootsPromise: Promise<VbfRoot[]> | null = null;

/**
 * Reabre a FONTE da plataforma ativa no backend (PS3/PS4: o conjunto PSARC da
 * raiz/versão configuradas; Steam: no-op, as raízes .vbf são relidas). O
 * reload da árvore chama ANTES de listar: um PSARC renomeado/movido com o app
 * aberto passa a valer sem reiniciar.
 */
export function refreshContentSources(): Promise<void> {
  return ContentRefresh();
}

/**
 * Raízes .vbf (uma promessa compartilhada: todas as abas veem a mesma
 * lista e o backend só varre a pasta do executável uma vez).
 */
export function loadVbfRoots(): Promise<VbfRoot[]> {
  // A lista só sai depois da resolução do executável: evita o aviso de
  // "nenhum .vbf" aparecer e sumir quando a detecção encontra a instalação.
  let promise = rootsPromise;
  if (!promise) {
    promise = EnsureGameInstallResolved()
      .then(async () => (await ContentListRoots()) as unknown as VbfRoot[])
      .catch((error) => {
        rootsPromise = null;
        throw error;
      });
    rootsPromise = promise;
  }
  return promise;
}

/** Filhos imediatos de um diretório do container (diretórios primeiro). */
export function loadVbfDir(root: string, dir: string): Promise<VbfNode[]> {
  const key = `${root}|${dir.toLowerCase()}`;
  const cached = dirCache.get(key);
  if (cached) return Promise.resolve(cached);
  return ContentListDir(root, dir).then((nodes) => {
    const mapped = (nodes ?? []).map(contentNodeToVbf);
    dirCache.set(key, mapped);
    return mapped;
  });
}

function contentNodeToVbf(n: {
  name: string;
  path: string;
  is_dir: boolean;
  size: number;
  kind: string;
  id: string;
  version: string;
  macro: boolean;
  image: boolean;
}): VbfNode {
  return {
    name: n.name,
    path: n.path,
    isDir: n.is_dir,
    size: n.size,
    kind: n.kind || undefined,
    id: n.id || undefined,
    version: n.version || undefined,
    macro: n.macro,
    image: n.image,
  } as VbfNode;
}

/**
 * Filhos virtuais de macrodic.dcp (chunk_00, chunk_01, …): o dicionário é
 * UM arquivo por localização e o app o trata como grupo.
 */
export function loadVbfMacroChunks(root: string, macroPath: string): Promise<VbfNode[]> {
  const key = `macro|${root}|${macroPath.toLowerCase()}`;
  const cached = dirCache.get(key);
  if (cached) return Promise.resolve(cached);
  return ContentListMacroChunks(root, macroPath).then((nodes) => {
    const mapped = (nodes ?? []).map(contentNodeToVbf);
    dirCache.set(key, mapped);
    return mapped;
  });
}

/** Decodifica um arquivo de TEXTO do .vbf e devolve a tabela. */
export function loadVbfEntry(root: string, path: string, id: string): Promise<dto.FileEntry> {
  const key = `${root}|${path.toLowerCase()}|${id}`;
  const cached = entryCache.get(key);
  if (cached) return Promise.resolve(cached);
  return ContentOpenText(root, path, id).then((entry) => {
    entryCache.set(key, entry);
    return entry;
  });
}

/** Decodifica uma textura (.dds.phyre) do .vbf (data URL + metadados). */
export function loadVbfImage(root: string, path: string): Promise<uiDto.ImageEntry> {
  const key = `${root}|${path.toLowerCase()}`;
  const cached = imageCache.get(key);
  if (cached) return Promise.resolve(cached);
  // A imagem recém-aberta pode ter acrescentado novas duplicatas conhecidas
  // ao índice incremental do backend. Não manter previews antigos com listas
  // de cópias obsoletas.
  imageCache.clear();
  return ContentOpenImage(root, path).then((image) => {
    // O binding gera slices/ponteiros como `| null`; o contrato de UI usa a
    // forma do espelho `dto.ts` — a conversão fica no adapter.
    const entry = image as unknown as uiDto.ImageEntry;
    imageCache.set(key, entry);
    return entry;
  });
}

export function invalidateVbfImage(root: string, path: string): void {
  imageCache.delete(`${root}|${path.toLowerCase()}`);
}

export function importVbfImage(root: string, path: string, ddsPath: string): Promise<void> {
  return ContentImportImage(root, path, ddsPath);
}

export function saveVbfImage(
  root: string,
  path: string,
  format: 'dds' | 'png',
  destPath: string,
): Promise<void> {
  return ContentSaveImage(root, path, format, destPath);
}

export function replicateVbfImage(
  root: string,
  sourcePath: string,
  targetPaths: string[],
): Promise<dto.BatchResult> {
  return ContentReplicateImage(root, sourcePath, targetPaths);
}

/**
 * Descarta tudo: o executável do jogo mudou (outra pasta de containers) ou
 * o usuário pediu reload da árvore — os caminhos antigos não valem mais.
 */
export function invalidateVbfCache(): void {
  dirCache.clear();
  entryCache.clear();
  imageCache.clear();
  rootsPromise = null;
}

// ---- extração/export da SELEÇÃO da árvore do .vbf --------------------------
//
// A seleção é uma lista de caminhos internos (arquivos e diretórios);
// diretório = toda a subárvore (expandida contra o índice no backend).

/** Resumo antes de extrair: arquivos, bytes e quantos já existem no destino. */
export function previewVbfExtraction(
  root: string,
  paths: string[],
  destRoot: string,
): Promise<common.VbfExtractPreview> {
  return ContentPreviewExtract(root, paths, destRoot);
}

/** Extrai a seleção preservando a estrutura de caminhos em destRoot. */
export function extractVbfSelection(
  root: string,
  paths: string[],
  destRoot: string,
): Promise<dto.BatchResult> {
  return ContentExtract(root, paths, destRoot);
}

/** Extrai DDS/PNG somente das imagens compatíveis nos caminhos selecionados. */
export function extractVbfImagesSelection(
  root: string,
  paths: string[],
  destRoot: string,
): Promise<dto.BatchResult> {
  return ContentExtractImages(root, paths, destRoot);
}

/** Seletor nativo de pasta do "Extrair para…" (default data/). "" = cancelou. */
export function selectVbfExtractDir(): Promise<string> {
  return SelectVbfExtractDir();
}

/** Seletor nativo do destino customizado para DDS/PNG. */
export function selectVbfImageExtractDir(): Promise<string> {
  return SelectVbfImageExtractDir();
}

/**
 * Exporta os kinds de TEXTO da seleção em JSON, .strings, CSV ou XLSX — ao lado do
 * arquivo, no nome canônico compartilhado (com a plataforma no nome).
 */
export function exportVbfSelection(
  root: string,
  format: ExportFormat,
  paths: string[],
  langs: string[] = [],
): Promise<string[]> {
  return ContentExportText(root, format, paths, langs).then((out) => out ?? []);
}

/** Caminho padrão de exportação (.dds ou .png) em mods/images para textura do .vbf — export direto sem diálogo. */
export function vbfImageExportPath(
  root: string,
  path: string,
  format: 'dds' | 'png',
): Promise<string> {
  return ContentImageExportPath(root, path, format);
}
