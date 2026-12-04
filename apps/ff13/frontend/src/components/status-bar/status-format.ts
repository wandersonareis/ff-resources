import { SHORTCUTS } from '@/lib/ffx/shortcuts';

/**
 * Intervalo da rotação de avisos do backend (ms) — mais de um aviso ativo
 * alterna a cada 3 segundos.
 */
export const WARNING_ROTATION_MS = 3000;

/**
 * Ordem exibida na faixa: cima, baixo, direita, esquerda. A tecla vem do
 * catálogo (SHORTCUTS.navigation) — a MESMA fonte do registro das
 * hotkeys na árvore e na tabela.
 */
export const NAV_HINTS = [
  SHORTCUTS.navigation.up,
  SHORTCUTS.navigation.down,
  SHORTCUTS.navigation.right,
  SHORTCUTS.navigation.left,
] as const;

export interface DiagRow {
  index: number;
  name?: string;
  snippet?: string;
}

/** Lista compacta das rows divergentes: "index/snippet", no máximo 6. */
export function formatDiagRows(rows: DiagRow[]): string {
  return (rows ?? [])
    .slice(0, 6)
    .map((row) => `${row.index}${row.name ? `:${row.name}` : ''} “${row.snippet ?? ''}”`)
    .join(', ');
}
