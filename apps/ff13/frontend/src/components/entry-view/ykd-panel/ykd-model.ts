export function ykdTypeLabel(type: number): string {
  switch (type) {
    case 0:
      return 'sprite';
    case 1:
      return 'grupo';
    case 2:
      return 'tipo 2';
    case 3:
      return 'tipo 3';
    case 4:
      return 'lista';
    case 5:
      return 'texto';
    case 6:
      return 'texto+';
    case 2000:
    case 2001:
      return 'tela';
    default:
      return `tipo ${type}`;
  }
}

/** BGRA (uint32 do jogo) → CSS rgba. */
export function bgraToCss(value: number | undefined): string | null {
  if (value === undefined) return null;
  const b = value & 0xff;
  const g = (value >>> 8) & 0xff;
  const r = (value >>> 16) & 0xff;
  const a = (value >>> 24) & 0xff;
  if (a === 0) return null;
  return `rgba(${r},${g},${b},${(a / 255).toFixed(3)})`;
}

/** Rascunho do retângulo de corte (SourceX/Y/W/H) de um sprite .ykd. */
export interface YkdSourceRectDraft {
  sourceX: number;
  sourceY: number;
  sourceWidth: number;
  sourceHeight: number;
}
