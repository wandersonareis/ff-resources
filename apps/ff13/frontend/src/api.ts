// Adapter do app FF13: implementa o contrato GameApi do pacote compartilhado
// sobre o adaptor local (adapters/ffxresources/textservice), que por sua vez
// fala com o FF13Service do Go.

import type { GameApi } from '@ff-resources/ui/api/GameApi';
import type { MultiImportApi } from '@ff-resources/ui/api/multiImport';
import type { TextImportApi } from '@ff-resources/ui/api/textImport';
import * as config from '@/adapters/ffxresources/configservice';
import * as convert from '@/adapters/ffxresources/convertservice';
import * as image from '@/adapters/ffxresources/imageservice';
import * as log from '@/adapters/ffxresources/logservice';
import * as populate from '@/adapters/ffxresources/populate';
import * as text from '@/adapters/ffxresources/textservice';
import * as win from '@/adapters/ffxresources/windowservice';

const emptyBatchResult = { ok: 0, failed: 0 };

export const ff13Api: GameApi & MultiImportApi & TextImportApi = {
  /* ---- texto ---- */
  // O adaptador de bindings já converte a version para a part (partOf):
  // passar o valor cru — repetir a conversão aqui chamaria um helper que
  // não existe neste módulo (ReferenceError na montagem do editor).
  getTagCatalog: (version, lang) => text.GetTagCatalog(version, lang) as Promise<any>,
  listEntries: async (kind, version) => {
    // A COLEÇÃO de data/partN: o inventário inteiro do que foi extraído. Só
    // as unidades de TEXTO viram folha — os arquivos fora do escopo ficam no
    // inventário do backend (o filelist é o lugar de buscar arquivo).
    const entries = ((await text.ListDataEntries(version)) ?? []) as Array<{
      id: string;
      label?: string;
      type?: string;
      kind?: string;
      text?: boolean;
      langs?: string[] | null;
      primary?: string;
      files?: Record<string, string> | null;
      container?: string;
      ztrs?: Array<{
        lang?: string;
        rel?: string;
        container?: string;
        variants?: string[] | null;
      }> | null;
      image?: boolean;
      imageRef?: string;
      imageContainer?: boolean;
      pair?: string;
      modded?: boolean;
      variant?: string;
    }>;
    if (kind === 'images') {
      return entries
        .filter((e) => e.image === true)
        .map((e) => ({
          kind: 'images' as const,
          id: e.imageRef ?? e.id,
          key: e.imageRef ?? e.id,
          type: e.type,
          text: false,
          title: e.id,
          // `label` fica LIMPO (o placeholder de XGR casa contra ele); a
          // indicação de áudio (Inglês/Japonês) é composta na árvore a partir
          // de `variant`.
          label: e.label ?? e.id,
          image: true,
          imageRef: e.imageRef,
          imageContainer: e.imageContainer === true,
          container: e.container,
          pair: e.pair,
          variant: e.variant,
          source: 'data' as const,
        }));
    }
    return (
      entries
        .filter((e) => e.text === true)
        // O kind pedido filtra pela FAMÍLIA (a pasta): `ztr`/vazio = todos.
        // O backend manda o kind de cada unidade; o `ac` do part1 (que só
        // existe nas zonas) e o `scenario` do part3 caem no filtro da part.
        .filter((e) => kind === 'ztr' || !kind || e.kind === kind)
        .map((e) => ({
          kind: (e.kind ?? kind) as typeof kind,
          id: e.id,
          key: e.id,
          type: e.type,
          text: true,
          title: e.id,
          // Rótulo da UNIDADE (nome-base, sem o sufixo de idioma) e os idiomas
          // que ela tem: a árvore usa o rótulo e o diálogo de tradução usa os
          // idiomas como REFERÊNCIAS somente-leitura.
          label: e.label,
          langs: e.langs ?? undefined,
          primary: e.primary,
          files: e.files ?? undefined,
          container: e.container,
          // Ztrs da unidade com a membership de áudio (u/c ou a/v): a árvore
          // monta os atalhos Inglês/Japonês e a lista de ztrs da pasta.
          ztrs: e.ztrs?.map((z) => ({
            lang: z.lang,
            rel: z.rel,
            container: z.container,
            variants: z.variants ?? undefined,
          })),
          // A cópia que já tem tradução em mods/ — a árvore a prefere no dedupe.
          modded: e.modded === true,
        }))
    );
  },
  getEntry: (kind, id, version, lang, origin) =>
    text.GetTextEntry(kind, id, version, lang, origin) as Promise<any>,
  getCollection: async () => ({}),
  applyCollection: (kind, c, version) =>
    text.ApplyTextCollection(kind, version, c as never) as Promise<void>,
  exportEntry: (kind, id, version, langs) =>
    text.ExportEntry(kind, id, version, langs) as Promise<string[]>,
  exportArtifact: (items, version, langs, format, options) =>
    text.ExportArtifactBatch(items as never, version, langs, format, options) as Promise<string[]>,
  selectPointedTextFiles: () => text.SelectPointedTextFiles() as never,
  selectPointedTextFolder: () => text.SelectPointedTextFolder() as never,
  searchPointedTextFolder: (dir) => text.SearchPointedTextFolder(dir) as never,
  exportPointedText: (paths, format, overwrite, dedupe) =>
    text.ExportPointedText(paths, format, overwrite, dedupe ?? true) as never,
  /* ---- importação apontada de texto do appmenu (/w/#text-import) ---- */
  selectImportTextBinary: () => text.SelectImportTextBinary() as never,
  selectImportTextArtifact: () => text.SelectImportTextArtifact() as never,
  selectImportTextBinaryFolder: () => text.SelectImportTextBinaryFolder() as never,
  selectImportTextTextFolder: () => text.SelectImportTextTextFolder() as never,
  previewPointedTextImport: (req) => text.PreviewPointedTextImport(req as never) as never,
  scanPointedTextImportFolder: (req) => text.ScanPointedTextImportFolder(req as never) as never,
  importPointedText: (req) => text.ImportPointedText(req as never) as never,
  importEntry: async () => [],
  importFile: (path, version, options) => text.ImportFile(path, version, options),
  importTranslated: (version, kinds, optionsOrFormat) => {
    const options = typeof optionsOrFormat === 'string' ? undefined : optionsOrFormat;
    return text.ImportTranslated(version, kinds, options) as Promise<any>;
  },
  previewImport: (path, version, options) =>
    text.PreviewImport(path, version, options) as Promise<any>,
  previewImportTranslated: (version, kinds, _format) =>
    text.PreviewImportTranslated(version, kinds) as Promise<any>,
  previewImportMulti: (sel) => text.PreviewImportMulti(sel),
  importMulti: (sel) => text.ImportMultiTranslated(sel),
  listImportSources: (version, mode, format, includeExports) =>
    text.ListImportSources(version, mode, format, includeExports),
  previewSavePrune: async () => [],
  countChangedTexts: async () => 0,
  searchTextEntries: (version, query) => text.SearchTextEntries(version, query) as Promise<any>,
  warmTextSearch: (version) => text.WarmTextSearch(version),
  revealEntryFile: async () => {},
  revealPath: (path) => win.RevealPath(path),
  getMetadata: async (query) => ({ key: query }),
  selectImportFile: (version) => text.SelectImportFile(version),
  selectArtifactFile: () => convert.SelectArtifactFile(),
  platformChoices: () => convert.PlatformChoices(),
  previewConvert: (path, targetFormat, disableDedup, platform) =>
    convert.PreviewConvert(path, targetFormat, disableDedup, platform),
  convertFile: (path, targetFormat, disableDedup, platform, overwrite) =>
    convert.ConvertFile(path, targetFormat, disableDedup, platform, overwrite),
  selectArtifactFiles: () => convert.SelectArtifactFiles(),
  selectConvertFolder: () => convert.SelectConvertFolder(),
  scanConvertFolder: (root) => convert.ScanConvertFolder(root),
  previewConvertBatch: (paths, targetFormat, disableDedup, platform) =>
    convert.PreviewConvertBatch(paths, targetFormat, disableDedup, platform),
  convertBatch: (paths, targetFormat, disableDedup, platform, overwrite) =>
    convert.ConvertBatch(paths, targetFormat, disableDedup, platform, overwrite),
  previewSplitArtifacts: (paths, upgrade, disableDedup, platform) =>
    convert.PreviewSplitArtifacts(paths, upgrade, disableDedup, platform),
  splitArtifacts: (paths, upgrade, disableDedup, platform, overwrite) =>
    convert.SplitArtifacts(paths, upgrade, disableDedup, platform, overwrite),
  previewJoinArtifacts: (paths, upgrade, disableDedup, platform, outputName) =>
    convert.PreviewJoinArtifacts(paths, upgrade, disableDedup, platform, outputName),
  joinArtifacts: (paths, upgrade, disableDedup, platform, outputName, overwrite) =>
    convert.JoinArtifacts(paths, upgrade, disableDedup, platform, outputName, overwrite),
  previewPopulateData: (part, platform) =>
    populate.PreviewPopulateData(part ?? 'part1', platform ?? ''),
  populateData: (part, platform) => populate.PopulateData(part ?? 'part1', platform ?? ''),
  populateChoices: () => populate.GetPopulateChoices(),
  /* ---- extração apontada do appmenu (/w/#image-extract) ---- */
  selectPointedImages: async () => {
    const path = await image.SelectPointedImageFile();
    return path ? [path] : [];
  },
  listPointedImages: (paths) => image.ListPointedImages(paths),
  previewPointedImage: (id) => image.PreviewPointedImage(id),
  pointedTargetsExist: (paths) => image.PointedTargetsExist(paths),
  extractPointedImages: (ids, format, overwrite) =>
    image.ExtractPointedImages(ids, format, overwrite),
  /* ---- importação apontada do appmenu (/w/#image-import) ---- */
  selectImportBinaries: async () => {
    const path = await image.SelectImportImageFile();
    return path ? [path] : [];
  },
  selectImportDDS: () => image.SelectImportDDS(),
  selectImportDDSFiles: () => image.SelectImportDDSFiles(),
  previewImageFile: (path) => image.PreviewPointedDDS(path),
  pointedImageIdentical: (itemId, ddsPath) => image.PointedImageIdentical(itemId, ddsPath),
  importPointedImages: (pairs) => image.ImportPointedImages(pairs),
  selectImportNodeFile: (version) => text.SelectImportNodeFile(version),
  previewImportNode: (version, unitId, path, options) =>
    text.PreviewImportNode(version, unitId, path, options),
  importNode: (version, unitId, path, options) => text.ImportNode(version, unitId, path, options),
  previewImportImageFile: (version, ref, path, options) =>
    image.PreviewImportImageFile(version, ref, path, options),
  importImageFile: (version, ref, path, options) =>
    image.ImportImageFile(version, ref, path, options),
  previewImportImageNodeBinary: (version, ref, path, options) =>
    (image as any).PreviewImportImageNodeBinary(version, ref, path, options),
  importImageNodeBinary: (version, ref, path, options) =>
    (image as any).ImportImageNodeBinary(version, ref, path, options),
  previewBulkImport: (version, mode, format, options) => {
    const withOptions = (text as any).PreviewBulkImportWithOptions;
    if (withOptions) return withOptions(version, mode, format, options);
    return text.PreviewBulkImport(version, mode, format);
  },
  importBulk: (version, mode, format, options) => text.ImportBulk(version, mode, format, options),
  ensureTranslatedDirs: (version, variant?) =>
    text.EnsureTranslatedDirs(version, variant) as Promise<void>,
  listLanguages: () => text.ListLanguages() as Promise<any>,

  /* ---- imagens ---- */
  getImageEntry: (_kind, id, version) => image.GetImageEntry(version, id) as Promise<any>,
  getYkdScreen: (_kind, id, version) => image.GetYkdScreen(version, id) as Promise<any>,
  applyYkdText: (_kind, id, version, patch) =>
    image.ApplyYkdText(version, id, patch) as Promise<any>,
  applyYkdResourceSource: (_kind, id, version, patch) =>
    image.ApplyYkdResourceSource(version, id, patch) as Promise<any>,
  applyYkdResourceRef: (_kind, id, version, patch) =>
    image.ApplyYkdResourceRef(version, id, patch) as Promise<any>,
  applyYkdNowLoading: (_kind, id, version, patch) =>
    image.ApplyYkdNowLoading(version, id, patch) as Promise<any>,
  imageExists: (_kind, id, version) => image.ImageExists(version, id),
  imageDuplicates: async () => ({ duplicates: [], dupPayload: 0 }),
  imageSelectionCopies: async () => [],
  imageExportPath: (_kind, id, format, version) =>
    image.ImageExportPath(version, id, format) as Promise<string>,
  extractImage: (_kind, id, version) =>
    image.ExtractImageSelection(version, [id], '') as Promise<any>,
  extractImageGroup: (_kind, id, targets, version) =>
    image.ExtractImageSelection(version, [id, ...(targets ?? [])], '') as Promise<any>,
  extractImageSelection: (_kind, ids, version) =>
    image.ExtractImageSelection(version, ids, '') as Promise<any>,
  importImage: (_kind, id, ddsPath, version, options) =>
    image.ImportImage(version, id, ddsPath, options),
  importImageGroup: (_kind, id, ddsPath, targets, version, options) =>
    image.ImportImageGroup(version, id, ddsPath, targets, options),
  importImages: (version, selection) => image.ImportImages(version, selection),
  previewImportImages: (version, variant) =>
    image.PreviewImportImagesVariant(version, variant ?? ''),
  extractImageFiles: (version, refs, destRoot, force) =>
    image.ExtractImageFiles(version, refs, destRoot, force),
  restoreFilelistInserts: (version) => image.RestoreFilelistInserts(version),
  refreshImageDuplicates: async () => {},
  replicateImage: async () => emptyBatchResult,
  deleteImages: (_kind, id, targets, scope, version) =>
    image.DeleteImages(version, [id, ...(targets ?? [])], scope) as Promise<any>,
  deleteImageSelection: (_kind, ids, _withCopies, scope, version) =>
    image.DeleteImageSelection(version, ids, scope) as Promise<any>,
  saveImage: (_kind, id, format, destPath, version) =>
    image.SaveImage(version, id, format, destPath),
  saveImageTo: async (_kind, id, format, destRoot, version) => {
    const path = await image.ImageExportPath(version, id, format);
    if (!destRoot) {
      await image.SaveImage(version, id, format, path);
      return path;
    }
    // O export já inclui <part>[_<sigla>] quando a imagem tem variante; o
    // destino escolhido é a raiz DA PART. Removemos "…/exports/images/<part>[_<sigla>]/"
    // e recompomos sob destRoot; a sigla vira uma subpasta para não colidir
    // com o neutro. Export legado (sem <part>) mantém o caminho interno.
    const after = path.split(/[\\/]exports[\\/]images[\\/]/)[1] ?? path;
    const segs = after.split(/[\\/]/);
    const partDir = /^part\d+(_[a-z])?$/i.test(segs[0] ?? '') ? segs[0] : '';
    const inside = (partDir ? segs.slice(1) : segs).join('/');
    const variant = /_([a-z])$/.exec(partDir)?.[1] ?? '';
    const sep = destRoot.includes('\\') ? '\\' : '/';
    const rel = variant ? `${variant}${sep}${inside}` : inside;
    const target = `${destRoot.replace(/[\\/]+$/, '')}${sep}${rel.replace(/[\\/]/g, sep)}`;
    await image.SaveImage(version, id, format, target);
    return target;
  },
  selectImageExportDir: (version) => image.SelectImageExportDir(version ?? 'part1'),
  selectImageFile: (_id, version) => image.SelectImageFile(version, _id),
  selectImageNodeFile: (_id, version) => (image as any).SelectImageNodeFile(version, _id),
  selectImageSavePath: (format, suggestedName, id, version) =>
    image.SelectImageSavePath(version, format, suggestedName, id),

  /* ---- log ---- */
  writeLog: (level, message, fields) => log.WriteLog(level, message, fields),

  /* ---- plataforma ---- */
  openWindow: (name) => win.OpenWindow(name),
  closeWindow: (name) => win.CloseWindow(name),
  setTheme: (theme) => config.SetTheme(theme),
  getUILog: () => log.History(),
  clearUILog: () => log.ClearLog(),
};
