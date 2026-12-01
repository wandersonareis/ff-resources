import type { BulkTextFormat } from '../dto';

/** Rótulos com a extensão visível no seletor de formatos. */
export const IMPORT_FORMAT_LABELS: Record<string, string> = {
  json: 'JSON (.json)',
  strings: 'Strings (.strings)',
  csv: 'CSV (.csv)',
  xlsx: 'XLSX (.xlsx)',
  po: 'PO (.po)',
};

/** Rótulo de um formato; fallback com a extensão. */
export function importFormatLabel(format: string): string {
  return IMPORT_FORMAT_LABELS[format] ?? `${format.toUpperCase()} (.${format})`;
}

/** Formata o mtime mais recente de um formato para exibição. */
export function importFormatUpdated(format: BulkTextFormat): string {
  if (!format.newest_unix) return '';
  return new Date(format.newest_unix * 1000).toLocaleString();
}
