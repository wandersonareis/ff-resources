// Adaptador FF13 para os imports da UI copiada do FFX.
//
// A UI do FFX chama TextService(kind, version, ...); o app FF13 expõe
// FF13Service(part, ...). Este módulo traduz os dois mundos e mantém a UI
// independente dos bindings gerados pelo Wails.

import type {
  MultiImportPreview,
  MultiImportResult,
  MultiImportSelection,
} from '@ff-resources/ui/api/multiImport';
import type {
  MultiExportPlatformStatus,
  MultiExportRequest,
  MultiExportResult,
} from '@/adapters/ffxresources/backend/services/models';
import * as ff13 from '@/bindings/ffresources/apps/ff13/backend/service/ff13service';
import { languageLabel } from '@/lib/ffx/language-labels';

function partOf(version: unknown): string {
  const v = String(version ?? 'part1');
  return v === 'part2' || v === 'part3' ? v : 'part1';
}

/**
 * Inventário da coleção de data/partN (unidades de texto + arquivos fora do
 * escopo). É a carga da aba: o backend cacheia por part.
 */
export async function ListDataEntries(version: unknown): Promise<any> {
  return ff13.ListDataEntries(partOf(version));
}

/**
 * Limpa o cache da part (mods/ mudou por fora, save ou cold-reload): a próxima
 * leitura refaz a varredura.
 */
export async function InvalidateDataCollection(version: unknown): Promise<void> {
  await ff13.InvalidateDataCollection(partOf(version));
}

export async function GetTextEntry(
  _kind: string,
  id: string,
  version: unknown,
  lang?: string,
  origin?: { root?: string; path?: string } | null,
  ..._args: any[]
): Promise<any> {
  return ff13.GetTextEntry(
    partOf(version),
    id,
    String(lang ?? ''),
    String(origin?.root ?? ''),
    String(origin?.path ?? ''),
  );
}

export async function ApplyTextCollection(
  _kind: string,
  version: unknown,
  collection: any,
  ..._args: any[]
): Promise<void> {
  await ff13.ApplyTextCollection(partOf(version), collection);
}

/**
 * Catálogo COMPLETO (referências/export), já com o rótulo do frontend. O
 * backend devolve só os códigos; o nome é resolvido aqui (i18n).
 */
export async function ListLanguages(..._args: any[]): Promise<any> {
  const codes = (await ff13.ListLanguages()) ?? [];
  return codes.map((code: string) => ({ code, name: languageLabel(code) }));
}

/**
 * Catálogo de tags da part (CLR/ICON/BTN/VAR/CTR/KEY/PAGE/NL/SPACE) para o
 * autocomplete do editor — binding real do FF13Service.
 */
export async function GetTagCatalog(
  version: unknown,
  lang?: string,
  ..._args: any[]
): Promise<any> {
  return ff13.GetTagCatalog(partOf(version), String(lang ?? 'us'));
}

export async function SearchTextEntries(
  version: unknown,
  query: string,
  ..._args: any[]
): Promise<any> {
  return ff13.SearchTextEntries(partOf(version), query);
}

export async function WarmTextSearch(version: unknown, ..._args: any[]): Promise<void> {
  await ff13.WarmTextSearch(partOf(version));
}

export async function ExportEntry(
  _kind: string,
  id: string,
  version: unknown,
  langs?: string[],
  ..._args: any[]
): Promise<string[]> {
  return (await ff13.ExportEntry(partOf(version), id, langs ?? [])) ?? [];
}

const defaultExportOptions = { decode: true, extract: false };

export async function ExportArtifactBatch(
  items: any,
  version: unknown,
  langs?: string[],
  format?: string,
  options?: any,
  ..._args: any[]
): Promise<string[]> {
  return (
    (await ff13.ExportArtifactBatch(
      items ?? null,
      partOf(version),
      langs ?? [],
      String(format ?? ''),
      options ?? defaultExportOptions,
    )) ?? []
  );
}

/**
 * Export multi-escopo: as MESMAS árvores de texto em várias parts,
 * plataformas e variantes de áudio, num artefato por escopo ou um só
 * (merge). O método é promovido do ExportService do núcleo para o binding.
 * A checagem da função mantém o app legível quando os bindings ainda não
 * foram regenerados: o diálogo mostra o erro no próprio fluxo.
 */
export async function ExportMultiText(request: MultiExportRequest): Promise<MultiExportResult> {
  // O binding é promovido do ExportService; a checagem opcional cobre o
  // ambiente com bindings antigos sem depender do símbolo gerado no tscheck.
  const svc = ff13 as typeof ff13 & {
    ExportMultiText?: (req: MultiExportRequest) => Promise<MultiExportResult>;
  };
  if (typeof svc.ExportMultiText !== 'function') {
    throw new Error(
      'ExportMultiText indisponível: regenere os bindings do FF13 (wails3 generate bindings -clean=true -ts em apps/ff13).',
    );
  }
  const res = await svc.ExportMultiText(request);
  // O binding tipa slices Go como `| null`; o contrato do adapter é a lista
  // sempre presente (mesma normalização dos demais serviços).
  return {
    ...res,
    files: res.files ?? [],
    scopes: res.scopes ?? [],
    warnings: res.warnings ?? [],
  };
}

/**
 * Disponibilidade das plataformas para o export multi (chips desativados sem
 * jogo/dados válidos). Bindings antigos sem o método devolvem [] (todas
 * disponíveis), mantendo a janela utilizável.
 */
export async function MultiExportPlatformAvailability(): Promise<MultiExportPlatformStatus[]> {
  const svc = ff13 as typeof ff13 & {
    MultiExportPlatformAvailability?: () => Promise<MultiExportPlatformStatus[]>;
  };
  if (typeof svc.MultiExportPlatformAvailability !== 'function') return [];
  const res = await svc.MultiExportPlatformAvailability();
  return (res ?? []).map((status) => ({
    platform: status.platform,
    available: Boolean(status.available),
    reason: status.reason,
  }));
}

export async function PreviewImportMulti(sel: MultiImportSelection): Promise<MultiImportPreview> {
  const svc = ff13 as unknown as {
    PreviewImportMulti?: (
      format: string,
      platforms: string[],
      versions: string[],
    ) => Promise<MultiImportPreview>;
  };
  if (typeof svc.PreviewImportMulti !== 'function') {
    throw new Error(
      'PreviewImportMulti indisponível: regenere os bindings do FF13 (wails3 generate bindings -clean=true -ts em apps/ff13).',
    );
  }
  return svc.PreviewImportMulti(String(sel.format ?? ''), sel.platforms ?? [], sel.versions ?? []);
}

export async function ImportMultiTranslated(sel: MultiImportSelection): Promise<MultiImportResult> {
  const svc = ff13 as unknown as {
    ImportMultiTranslated?: (sel: MultiImportSelection) => Promise<MultiImportResult>;
  };
  if (typeof svc.ImportMultiTranslated !== 'function') {
    throw new Error(
      'ImportMultiTranslated indisponível: regenere os bindings do FF13 (wails3 generate bindings -clean=true -ts em apps/ff13).',
    );
  }
  return svc.ImportMultiTranslated(sel);
}

/** Destino padrão do import de texto: converte para mods/. */
const defaultTextImportOptions = { write_mods: true, insert_filelist: false };

/** Seleciona UM artefato de texto (json/strings/csv/xlsx/po). */
export async function SelectImportFile(version: unknown, ..._args: any[]): Promise<string> {
  return ff13.SelectImportFile(partOf(version));
}

/**
 * Cria translated/text/<part> e translated/images/<part> no clique de import.
 * O adaptador da UI copiada do FFX recebe a version e traduz para a part.
 */
export async function EnsureTranslatedDirs(version: unknown, variant?: string): Promise<void> {
  // O neutro é somente leitura de legado: sem variante, nada é criado.
  if (!variant) return;
  await ff13.EnsureTranslatedDirs(partOf(version), variant);
}

export async function PreviewImport(
  path: string,
  version: unknown,
  options?: any,
  ..._args: any[]
): Promise<any> {
  return ff13.PreviewImport(partOf(version), path, options ?? defaultTextImportOptions);
}

export async function ImportFile(
  path: string,
  version: unknown,
  options?: any,
  ..._args: any[]
): Promise<number> {
  return ff13.ImportFile(partOf(version), path, options ?? defaultTextImportOptions);
}

export async function SelectImportNodeFile(version: unknown): Promise<string> {
  return ff13.SelectImportNodeFile(partOf(version));
}

export async function PreviewImportNode(
  version: unknown,
  unitId: string,
  path: string,
  options?: any,
): Promise<any> {
  return ff13.PreviewImportNode(partOf(version), unitId, path, options ?? defaultTextImportOptions);
}

export async function ImportNode(
  version: unknown,
  unitId: string,
  path: string,
  options?: any,
): Promise<any> {
  return ff13.ImportNode(partOf(version), unitId, path, options ?? defaultTextImportOptions);
}

export async function PreviewImportTranslated(
  version: unknown,
  kinds: string[],
  options?: any,
  ..._args: any[]
): Promise<any> {
  const svc = ff13 as any;
  if (options && typeof svc.PreviewImportTranslatedWithOptions === 'function') {
    return svc.PreviewImportTranslatedWithOptions(partOf(version), kinds ?? [], options);
  }
  return ff13.PreviewImportTranslated(partOf(version), kinds ?? []);
}

/**
 * Lista fontes detectadas (neutral/u/c/a/v) para o modal de import.
 * Devolve null quando o binding ainda não foi regenerado; a UI cai no fluxo
 * legado sem seletor.
 */
export async function ListImportSources(
  version: unknown,
  mode: string,
  format: string,
  includeExports: boolean,
): Promise<any[] | null> {
  const svc = ff13 as any;
  if (typeof svc.ListImportSources !== 'function') return null;
  return svc.ListImportSources(partOf(version), mode, format, includeExports);
}

/** Sumário do bulk (binários em mods/<part> + texto + imagens). */
export async function PreviewBulkImport(
  version: unknown,
  mode: string,
  format: string,
  ..._args: any[]
): Promise<any> {
  return ff13.PreviewBulkImport(partOf(version), mode, format);
}

/**
 * Preview do bulk com o destino explícito. Cai no PreviewBulkImport antigo
 * quando os bindings ainda não foram regenerados.
 */
export async function PreviewBulkImportWithOptions(
  version: unknown,
  mode: string,
  format: string,
  options?: any,
): Promise<any> {
  const svc = ff13 as any;
  if (typeof svc.PreviewBulkImportWithOptions === 'function') {
    return svc.PreviewBulkImportWithOptions(
      partOf(version),
      mode,
      format,
      options ?? defaultTextImportOptions,
    );
  }
  return ff13.PreviewBulkImport(partOf(version), mode, format);
}

/** Aplica o bulk no modo escolhido (Padrão/Binário/Texto-Imagem). */
export async function ImportBulk(
  version: unknown,
  mode: string,
  format: string,
  options?: any,
  ..._args: any[]
): Promise<any> {
  return ff13.ImportBulk(partOf(version), mode, format, options ?? defaultTextImportOptions);
}

export async function ImportTranslated(
  version: unknown,
  kinds: string[],
  options?: any,
  ..._args: any[]
): Promise<any> {
  return ff13.ImportTranslated(partOf(version), kinds ?? [], options ?? defaultTextImportOptions);
}

/* ---- exportacao apontada de texto do appmenu (/w/#text-export) ---- */
export async function SelectPointedTextFiles(): Promise<any[]> {
  return (await ff13.SelectPointedTextFiles()) ?? [];
}

export async function SelectPointedTextFolder(): Promise<string> {
  return (await ff13.SelectPointedTextFolder()) ?? '';
}

export async function SearchPointedTextFolder(dir: string): Promise<any[]> {
  return (await ff13.SearchPointedTextFolder(dir)) ?? [];
}

export async function ExportPointedText(
  paths: string[],
  format: string,
  overwrite: boolean,
  dedupe: boolean,
): Promise<any> {
  return ff13.ExportPointedText(paths, format, overwrite, dedupe);
}

/* ---- importacao apontada de texto do appmenu (/w/#text-import) ---- */
export async function SelectImportTextBinary(): Promise<string> {
  return (await ff13.SelectImportTextBinary()) ?? '';
}

export async function SelectImportTextArtifact(): Promise<string> {
  return (await ff13.SelectImportTextArtifact()) ?? '';
}

export async function SelectImportTextBinaryFolder(): Promise<string> {
  return (await ff13.SelectImportTextBinaryFolder()) ?? '';
}

export async function SelectImportTextTextFolder(): Promise<string> {
  return (await ff13.SelectImportTextTextFolder()) ?? '';
}

export async function PreviewPointedTextImport(req: any): Promise<any> {
  return (await ff13.PreviewPointedTextImport(req ?? {})) ?? {};
}

export async function ScanPointedTextImportFolder(req: any): Promise<any> {
  return (await ff13.ScanPointedTextImportFolder(req ?? {})) ?? {};
}

export async function ImportPointedText(req: any): Promise<any> {
  return ff13.ImportPointedText(req ?? {});
}
