// Adaptador FF13 para os métodos de imagem do FF13Service.
//
// O GameApi fala (kind, version, id); o backend fala (part, ref). Este módulo
// converte a version para a part e chama os bindings gerados pelo Wails.
import * as ff13 from '@/bindings/ffresources/apps/ff13/backend/service/ff13service';

const svc = ff13 as any;

function partOf(version: unknown): string {
  const v = String(version ?? 'part1');
  return v === 'part2' || v === 'part3' ? v : 'part1';
}

export function GetImageEntry(version: unknown, ref: string): Promise<any> {
  return svc.GetImageEntry(partOf(version), ref);
}

export function GetYkdScreen(version: unknown, ref: string): Promise<any> {
  return svc.GetYkdScreen(partOf(version), ref);
}

export function ApplyYkdText(version: unknown, ref: string, patch: any): Promise<any> {
  return svc.ApplyYkdText(partOf(version), ref, patch);
}

export function ApplyYkdResourceSource(version: unknown, ref: string, patch: any): Promise<any> {
  return svc.ApplyYkdResourceSource(partOf(version), ref, patch);
}

export function ApplyYkdResourceRef(version: unknown, ref: string, patch: any): Promise<any> {
  return svc.ApplyYkdResourceRef(partOf(version), ref, patch);
}

export function ApplyYkdNowLoading(version: unknown, ref: string, patch: any): Promise<any> {
  return svc.ApplyYkdNowLoading(partOf(version), ref, patch);
}

export function ImageExists(version: unknown, ref: string): Promise<boolean> {
  return svc.ImageExists(partOf(version), ref);
}

export function ListImageContainer(version: unknown, ref: string): Promise<any[]> {
  return svc.ListImageContainer(partOf(version), ref);
}

/** Filhos de UMA entrada da carga em lote (`ListImageContainers`). */
export interface ImageContainerListing {
  ref: string;
  nodes: any[] | null;
  error?: string;
}

/**
 * Carga em lote de containers (WPD/TRB): o checkbox de grupo precisa das
 * folhas de todos os containers fechados abaixo do nó numa chamada só, em vez
 * de um IPC por container.
 */
export function ListImageContainers(
  version: unknown,
  refs: string[],
): Promise<ImageContainerListing[]> {
  return svc.ListImageContainers(partOf(version), refs);
}

export function SaveImage(
  version: unknown,
  ref: string,
  format: string,
  destPath: string,
): Promise<void> {
  return svc.SaveImage(partOf(version), ref, format, destPath);
}

export function ImageExportPath(version: unknown, ref: string, format: string): Promise<string> {
  return svc.ImageExportPath(partOf(version), ref, format);
}

export function ExtractImageSelection(
  version: unknown,
  refs: string[],
  destRoot: string,
): Promise<any> {
  return svc.ExtractImageSelection(partOf(version), refs, destRoot);
}

export function ImageDeletePlans(version: unknown, refs: string[]): Promise<any[]> {
  return svc.ImageDeletePlans(partOf(version), refs);
}

export function DeleteImages(version: unknown, refs: string[], scope: string): Promise<any> {
  return svc.DeleteImages(partOf(version), refs, scope);
}

export function DeleteImageSelection(
  version: unknown,
  refs: string[],
  scope: string,
): Promise<any> {
  return svc.DeleteImageSelection(partOf(version), refs, scope);
}

export function SelectImageExportDir(version: unknown): Promise<string> {
  return Promise.resolve(svc.SelectImageExportDir(partOf(version)) ?? '');
}

export function SelectImageFile(version: unknown, id: string): Promise<string> {
  return Promise.resolve(svc.SelectImageFile(partOf(version), id, '') ?? '');
}

/** Seletor do import no contexto da árvore: DDS ou binário pronto. */
export function SelectImageNodeFile(version: unknown, id: string): Promise<string> {
  return Promise.resolve(svc.SelectImageNodeFile(partOf(version), id) ?? '');
}

export function SelectImageSavePath(
  version: unknown,
  format: string,
  suggestedName: string,
  id: string,
): Promise<string> {
  return Promise.resolve(
    svc.SelectImageSavePath(partOf(version), format, suggestedName, id, '') ?? '',
  );
}

/** Destino padrão do import: converte para mods/ (comportamento de sempre). */
const defaultImportOptions = { write_mods: true, insert_filelist: false };

export function ImportImage(
  version: unknown,
  ref: string,
  ddsPath: string,
  options?: any,
): Promise<void> {
  return svc.ImportImage(partOf(version), ref, ddsPath, options ?? defaultImportOptions);
}

export function ImportImageGroup(
  version: unknown,
  ref: string,
  ddsPath: string,
  targets: string[],
  options?: any,
): Promise<any> {
  return svc.ImportImageGroup(
    partOf(version),
    ref,
    ddsPath,
    targets ?? null,
    options ?? defaultImportOptions,
  );
}

export function PreviewImportImagesVariant(version: unknown, variant: string): Promise<any> {
  return ff13.PreviewImportImagesVariant(partOf(version), variant);
}

export function ImportImages(version: unknown, selection: any): Promise<any> {
  return svc.ImportImages(partOf(version), selection);
}

/** Valida um DDS contra a imagem vista (ref): DX/dimensões/mipmaps. */
export function PreviewImportImageFile(
  version: unknown,
  ref: string,
  path: string,
  options?: any,
): Promise<any> {
  return svc.PreviewImportImageFile(partOf(version), ref, path, options ?? defaultImportOptions);
}

/** Aplica o DDS na imagem vista (ref), sem comparar nome. */
export function ImportImageFile(
  version: unknown,
  ref: string,
  path: string,
  options?: any,
): Promise<any> {
  return svc.ImportImageFile(partOf(version), ref, path, options ?? defaultImportOptions);
}

/** Import do nó de imagem no contexto da árvore: DDS ou binário pronto. */
export function PreviewImportImageNodeBinary(
  version: unknown,
  ref: string,
  path: string,
  options?: any,
): Promise<any> {
  return svc.PreviewImportImageNodeBinary(
    partOf(version),
    ref,
    path,
    options ?? defaultImportOptions,
  );
}

export function ImportImageNodeBinary(
  version: unknown,
  ref: string,
  path: string,
  options?: any,
): Promise<any> {
  return svc.ImportImageNodeBinary(partOf(version), ref, path, options ?? defaultImportOptions);
}

/** Desfaz as inserções no filelist (trunca os bins e restaura os índices). */
export function RestoreFilelistInserts(version: unknown): Promise<any> {
  return svc.RestoreFilelistInserts(partOf(version));
}

/**
 * Extrai o binário REAL de imagens do filelist para data/ (ou destRoot).
 * Ignora refs de data/ (o backend recusa com "só vale para o filelist").
 */
export function ExtractImageFiles(
  version: unknown,
  refs: string[],
  destRoot: string,
  force = false,
): Promise<any> {
  return svc.ExtractImageFiles(partOf(version), refs ?? [], destRoot ?? '', force);
}

/** Quantidade de quads editáveis — zero esconde o botão do editor. */
export function ImageQuadCount(version: unknown, ref: string): Promise<number> {
  return svc.ImageQuadCount(partOf(version), ref);
}

/** Documento de quads vanm/veff de um .xfv (leitura). */
export function ImageQuads(version: unknown, ref: string): Promise<any> {
  return svc.ImageQuads(partOf(version), ref);
}

/** Aplica edições de UV/pos e grava o .xfv no overlay de mods/. */
export function ImageQuadsApply(
  version: unknown,
  ref: string,
  edits: Array<Record<string, number>>,
): Promise<any> {
  return svc.ImageQuadsApply(partOf(version), ref, edits);
}

/* ---- extração apontada do appmenu (/w/#image-extract) — sem part ---- */

/** Um container ou imagem direta apontados na tela de extração. */
export function SelectPointedImageFile(): Promise<string> {
  return Promise.resolve(svc.SelectPointedImageFile() ?? '');
}

/** Lista as imagens do arquivo apontado (o primeiro caminho; a tela aponta um). */
export function ListPointedImages(paths: string[]): Promise<any> {
  return svc.ListPointedImages(paths[0] ?? '');
}

/** Prévia sob demanda de um item: a part interna não importa (ref com Disk). */
export function PreviewPointedImage(id: string): Promise<any> {
  return svc.GetImageEntry('part1', id).then((e: any) => ({
    pngData: e.pngData,
    width: e.width,
    height: e.height,
    format: e.format,
    platform: e.platform,
  }));
}

/** Confere a existência dos destinos (alimenta o modal de colisão). */
export function PointedTargetsExist(paths: string[]): Promise<boolean[]> {
  return svc.PointedTargetsExist(paths);
}

/** Extrai as refs apontadas ao lado do binário, nos formatos pedidos. */
export function ExtractPointedImages(
  ids: string[],
  format: string,
  overwrite: boolean,
): Promise<any> {
  return svc.ExtractPointedImages(ids, format, overwrite);
}

/* ---- importação apontada do appmenu (/w/#image-import) — sem part ---- */

/** O binário apontado na tela de import (container ou imagem direta). */
export function SelectImportImageFile(): Promise<string> {
  return Promise.resolve(svc.SelectImportImageFile() ?? '');
}

/** UM .dds escolhido (fluxo avulso: casa com a imagem visualizada). */
export function SelectImportDDS(): Promise<string> {
  return Promise.resolve(svc.SelectImportDDS() ?? '');
}

/** VÁRIOS .dds escolhidos (em lote: casa por nome+formato+dimensões). */
export function SelectImportDDSFiles(): Promise<string[]> {
  return Promise.resolve(svc.SelectImportDDSFiles() ?? []);
}

/** Prévia PNG de UM .dds escolhido (box direito) + retrato do header. */
export function PreviewPointedDDS(path: string): Promise<any> {
  return svc.PreviewPointedDDS(path);
}

/** Conteúdo idêntico: o .dds produz MESMO conteúdo da imagem apontada? */
export function PointedImageIdentical(itemId: string, ddsPath: string): Promise<boolean> {
  return svc.PointedImageIdentical(itemId, ddsPath);
}

/** Importa os pares para a pasta imported/ ao lado de cada binário. */
export function ImportPointedImages(pairs: any[]): Promise<any> {
  return svc.ImportPointedImages(pairs);
}
