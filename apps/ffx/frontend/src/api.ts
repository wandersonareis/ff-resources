// Adapter do app FFX: implementa o contrato GameApi do pacote compartilhado
// sobre os bindings Wails gerados para este app.

import type { GameApi } from '@ff-resources/ui/api/GameApi';
import type { MultiImportApi } from '@ff-resources/ui/api/multiImport';
import type { TextImportApi } from '@ff-resources/ui/api/textImport';
import * as app from '@/bindings/ffresources/apps/ffx/backend/service/app';
import * as config from '@/bindings/ffresources/apps/ffx/backend/service/configservice';
import * as content from '@/bindings/ffresources/apps/ffx/backend/service/gamecontentservice';
import * as image from '@/bindings/ffresources/apps/ffx/backend/service/imageservice';
import * as log from '@/bindings/ffresources/apps/ffx/backend/service/logservice';
import * as populateSvc from '@/bindings/ffresources/apps/ffx/backend/service/populateservice';
import * as textExport from '@/bindings/ffresources/apps/ffx/backend/service/textexportservice';
import * as textImport from '@/bindings/ffresources/apps/ffx/backend/service/textimportservice';
import * as text from '@/bindings/ffresources/apps/ffx/backend/service/textservice';
import * as win from '@/bindings/ffresources/apps/ffx/backend/service/windowservice';
import * as convert from '@/bindings/ffresources/internal/platform/artifactconvert/service';

type V = Parameters<typeof text.ListTextEntries>[1];

/** DTO cru do binding (appcore.PopulateResult) antes da normalização. */
interface RawPopulateResult {
  platform: string;
  dest: string;
  total: number;
  files: number;
  toWrite?: number;
  repaired?: number;
  skipped: number;
  existingCorrupt?: number;
  missing: number;
  divergent: number;
  bytes: number;
  failed?: string[];
  missingSample?: string[];
  corruptSample?: string[];
  divergentSample?: string[];
}

const v = (version: string) => version as V;

export const ffxApi: GameApi & MultiImportApi & TextImportApi = {
  /* ---- texto ---- */
  getTagCatalog: (version) => text.GetTagCatalog(v(version)) as never,
  listEntries: async (kind, version) => {
    const rows = ((await text.ListTextEntries(kind, v(version))) ?? []) as Array<{
      id: string;
      key: string;
      status?: string;
    }>;
    return rows.map((r) => ({
      kind,
      id: r.id,
      key: r.key,
      type: kind,
      title: r.id,
      status: r.status === 'loading' ? ('loading' as const) : undefined,
    }));
  },
  getEntry: (kind, id, version) => text.GetTextEntry(kind, id, v(version)) as never,
  getCollection: (kind, ids, version) => text.GetTextCollection(kind, v(version), ids) as never,
  applyCollection: (kind, c, version) =>
    text.ApplyTextCollection(kind, v(version), c as never) as never,
  applySourceCollection: (source, kind, version, c) =>
    content.ApplyText(source, kind, v(version), c as never) as never,
  exportEntry: (kind, id, version, langs) => text.ExportEntry(kind, id, v(version), langs) as never,
  exportArtifact: (items, version, langs, format) =>
    text.ExportArtifactBatch(items as never, v(version), langs, format) as never,
  importEntry: (kind, id, version) => text.ImportEntry(kind, id, v(version)) as never,
  importFile: (path, version) => text.ImportFile(path, v(version)) as never,
  importTranslated: (version, kinds, format) =>
    text.ImportTranslated(v(version), kinds, String(format ?? '')) as never,
  previewImport: (path, version) => text.PreviewImport(path, v(version)) as never,
  previewImportTranslated: (version, kinds, format) =>
    text.PreviewImportTranslated(v(version), kinds, String(format ?? '')) as never,
  previewImportMulti: (sel) =>
    text.PreviewImportMulti(
      String(sel.format ?? ''),
      sel.platforms ?? [],
      sel.versions ?? [],
    ) as never,
  importMulti: (sel) => text.ImportMultiTranslated(sel as never) as never,
  previewSavePrune: (kind, version) => text.PreviewSavePrune(kind, v(version)) as never,
  countChangedTexts: (imported, store) =>
    text.CountChangedTexts(imported as never, store as never) as never,
  searchTextEntries: (version, query) => text.SearchTextEntries(v(version), query) as never,
  warmTextSearch: (version) => text.WarmTextSearch(v(version)) as never,
  revealEntryFile: (kind, id, version) => text.RevealEntryFile(kind, id, v(version)) as never,
  revealPath: (path) => win.RevealPath(path) as never,
  getMetadata: (query) => text.GetMetadata(query) as never,
  selectImportFile: () => text.SelectImportFile() as never,
  selectArtifactFile: () => convert.SelectArtifactFile() as never,
  platformChoices: () => convert.PlatformChoices() as never,
  previewConvert: (path, targetFormat, disableDedup, platform) =>
    convert.PreviewConvert(path, targetFormat, disableDedup, platform) as never,
  convertFile: (path, targetFormat, disableDedup, platform, overwrite) =>
    convert.ConvertFile(path, targetFormat, disableDedup, platform, overwrite) as never,
  selectArtifactFiles: () => convert.SelectArtifactFiles() as never,
  selectConvertFolder: () => convert.SelectConvertFolder() as never,
  scanConvertFolder: (root) => convert.ScanConvertFolder(root) as never,
  previewConvertBatch: (paths, targetFormat, disableDedup, platform) =>
    convert.PreviewConvertBatch(paths, targetFormat, disableDedup, platform) as never,
  convertBatch: (paths, targetFormat, disableDedup, platform, overwrite) =>
    convert.ConvertBatch(paths, targetFormat, disableDedup, platform, overwrite) as never,
  previewSplitArtifacts: (paths, upgrade, disableDedup, platform) =>
    convert.PreviewSplitArtifacts(paths, upgrade, disableDedup, platform) as never,
  splitArtifacts: (paths, upgrade, disableDedup, platform, overwrite) =>
    convert.SplitArtifacts(paths, upgrade, disableDedup, platform, overwrite) as never,
  previewJoinArtifacts: (paths, upgrade, disableDedup, platform, outputName) =>
    convert.PreviewJoinArtifacts(paths, upgrade, disableDedup, platform, outputName) as never,
  joinArtifacts: (paths, upgrade, disableDedup, platform, outputName, overwrite) =>
    convert.JoinArtifacts(paths, upgrade, disableDedup, platform, outputName, overwrite) as never,
  previewPopulateData: async (_part, platform) => {
    const r = (await populateSvc.PreviewPopulateData(
      platform ?? '',
    )) as unknown as RawPopulateResult;
    return {
      platform: r.platform,
      dest: r.dest,
      total: r.total ?? 0,
      found: (r.total ?? 0) - (r.missing ?? 0),
      missing: r.missing ?? 0,
      skipped: r.skipped ?? 0,
      existingCorrupt: r.existingCorrupt ?? 0,
      toWrite: r.toWrite,
      divergent: r.divergent ?? 0,
      bytes: r.bytes ?? 0,
      missingSample: r.missingSample,
      corruptSample: r.corruptSample,
      divergentSample: r.divergentSample,
      failed: r.failed,
    };
  },
  populateData: async (_part, platform) => {
    const r = (await populateSvc.PopulateData(platform ?? '')) as unknown as RawPopulateResult;
    return {
      platform: r.platform,
      dest: r.dest,
      total: r.total ?? 0,
      found: (r.total ?? 0) - (r.missing ?? 0),
      missing: r.missing ?? 0,
      written: r.files,
      repaired: r.repaired,
      skipped: r.skipped ?? 0,
      existingCorrupt: r.existingCorrupt ?? 0,
      divergent: r.divergent ?? 0,
      bytes: r.bytes ?? 0,
      missingSample: r.missingSample,
      corruptSample: r.corruptSample,
      divergentSample: r.divergentSample,
      failed: r.failed,
    };
  },
  populateChoices: async () => ({
    platforms: [
      { id: 'steam', label: 'Steam' },
      { id: 'ps3', label: 'PS3' },
      { id: 'ps4', label: 'PS4' },
      { id: 'nsw', label: 'Nintendo Switch' },
    ],
    parts: [],
    initial: {
      platform: ((await populateSvc.PopulateInitialSelection()) as { platform?: string }).platform,
    },
  }),
  /* ---- extração apontada do appmenu (/w/#image-extract) ---- */
  selectPointedImages: async () => ((await (image as any).SelectPointedPhyres()) ?? []) as string[],
  listPointedImages: (paths) => (image as any).ListPointedPhyres(paths),
  previewPointedImage: (id) => (image as any).PreviewPointedPhyre(id),
  pointedTargetsExist: (paths) => (image as any).PointedTargetsExist(paths),
  extractPointedImages: (ids, format, overwrite) =>
    (image as any).ExtractPointedPhyres(ids, format, overwrite),
  /* ---- importação apontada do appmenu (/w/#image-import) ---- */
  selectImportBinaries: async () => ((await (image as any).SelectImportPhyres()) ?? []) as string[],
  selectImportDDS: async () => ((await (image as any).SelectImportDDS()) ?? '') as string,
  selectImportDDSFiles: async () =>
    ((await (image as any).SelectImportDDSFiles()) ?? []) as string[],
  previewImageFile: (path) => (image as any).PreviewPointedDDS(path),
  pointedImageIdentical: (itemId, ddsPath) => (image as any).PointedImageIdentical(itemId, ddsPath),
  importPointedImages: (pairs) => (image as any).ImportPointedImages(pairs),
  /* ---- exportação apontada de texto do appmenu (/w/#text-export) ---- */
  selectPointedTextFiles: () => textExport.SelectPointedTextFiles() as never,
  selectPointedTextFolder: () => textExport.SelectPointedTextFolder() as never,
  searchPointedTextFolder: (dir) => textExport.SearchPointedTextFolder(dir) as never,
  exportPointedText: (paths, format, overwrite, dedupe) =>
    textExport.ExportPointedText(paths, format, overwrite, dedupe ?? true) as never,
  /* ---- importação apontada de texto do appmenu (/w/#text-import) ---- */
  selectImportTextBinary: () => textImport.SelectImportTextBinary() as never,
  selectImportTextArtifact: () => textImport.SelectImportTextArtifact() as never,
  selectImportTextBinaryFolder: () => textImport.SelectImportTextBinaryFolder() as never,
  selectImportTextTextFolder: () => textImport.SelectImportTextTextFolder() as never,
  previewPointedTextImport: (req) => textImport.PreviewPointedTextImport(req as never) as never,
  scanPointedTextImportFolder: (req) =>
    textImport.ScanPointedTextImportFolder(req as never) as never,
  importPointedText: (req) => textImport.ImportPointedText(req as never) as never,
  ensureTranslatedDirs: () => text.EnsureTranslatedDirs() as never,
  listLanguages: () => text.ListLanguages() as never,

  /* ---- imagens ---- */
  getImageEntry: (kind, id, version) => image.GetImageEntry(kind, id, v(version)) as never,
  imageExists: (kind, id, version) => image.ImageExists(kind, id, v(version)) as never,
  imageDuplicates: (kind, id, version) => image.ImageDuplicates(kind, id, v(version)) as never,
  imageSelectionCopies: (kind, ids, version) =>
    image.ImageSelectionCopies(kind, ids, v(version)) as never,
  imageExportPath: (kind, id, format, version) =>
    image.ImageExportPath(kind, id, format, v(version)) as never,
  extractImage: (kind, id, version) => image.ExtractImage(kind, id, v(version)) as never,
  extractImageGroup: (kind, id, targets, version) =>
    image.ExtractImageGroup(kind, id, targets, v(version)) as never,
  extractImageSelection: (kind, ids, version) =>
    image.ExtractImageSelection(kind, ids, v(version)) as never,
  importImage: (kind, id, ddsPath, version) =>
    image.ImportImage(kind, id, ddsPath, v(version)) as never,
  importImageGroup: (kind, id, ddsPath, targets, version) =>
    image.ImportImageGroup(kind, id, ddsPath, targets, v(version)) as never,
  importImages: (version, selection) => image.ImportImages(v(version), selection) as never,
  previewImportImages: (version) => image.PreviewImportImages(v(version)) as never,
  refreshImageDuplicates: (kind, version) =>
    image.RefreshImageDuplicates(kind, v(version)) as never,
  replicateImage: (kind, id, targets, version) =>
    image.ReplicateImage(kind, id, targets, v(version)) as never,
  deleteImages: (kind, id, targets, scope, version) =>
    image.DeleteImages(kind, id, targets, scope, v(version)) as never,
  deleteImageSelection: (kind, ids, withCopies, scope, version) =>
    image.DeleteImageSelection(kind, ids, withCopies, scope, v(version)) as never,
  saveImage: (kind, id, format, destPath, version) =>
    image.SaveImage(kind, id, format, destPath, v(version)) as never,
  saveImageTo: (kind, id, format, destRoot, version) =>
    image.SaveImageTo(kind, id, format, destRoot, v(version)) as never,
  selectImageExportDir: () => image.SelectImageExportDir() as never,
  selectImageFile: (id, version) => image.SelectImageFile(id, v(version)) as never,
  selectImageSavePath: (format, suggestedName, id, version) =>
    image.SelectImageSavePath(format, suggestedName, id, v(version)) as never,

  /* ---- log ---- */
  writeLog: (level, message, fields) => app.WriteLog(level, message, fields ?? {}) as never,

  /* ---- plataforma ---- */
  openWindow: (name) => win.OpenWindow(name) as never,
  closeWindow: (name) => win.CloseWindow(name) as never,
  setTheme: (theme) => config.SetTheme(theme) as never,
  getUILog: async () => ((await log.History()) ?? []) as never,
  clearUILog: () => log.ClearLog() as never,
};
