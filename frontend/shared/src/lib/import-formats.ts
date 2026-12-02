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

/**
 * Formata o mtime mais recente de um formato para exibição.
 *
 * Data + hora no formato de exibição do sistema e no fuso da máquina — quem
 * leu o arquivo foi ela, então nada de converter nem mostrar fuso:
 * pt-BR `02/12/2026, 23:33`; en-US `12/02/2026, 11:33 PM`.
 */
export function importFormatUpdated(format: BulkTextFormat): string {
  if (!format.newest_unix) return '';
  return new Date(format.newest_unix * 1000).toLocaleString(undefined, {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  });
}

/** ISO do mtime (atributo `dateTime` do `<time>`); vazio quando não há. */
export function importFormatUpdatedISO(format: BulkTextFormat): string {
  if (!format.newest_unix) return '';
  return new Date(format.newest_unix * 1000).toISOString();
}

/**
 * Formato a marcar sozinho — só quando há EXATAMENTE um detectado, caso em que
 * não existe ambiguidade. Com 0 ou 2+ formatos a escolha continua explícita:
 * o import lê um formato só e não pode adivinhar qual está atualizado.
 */
export function soleFormatToSelect(
  formats: readonly BulkTextFormat[],
  selected: string,
): string | null {
  if (formats.length !== 1) return null;
  return formats[0].format === selected ? null : formats[0].format;
}
