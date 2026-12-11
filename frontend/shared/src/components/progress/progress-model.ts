import type { ProgressStep } from '../../app/progress-store';
import { formatBytes } from '../../editor/bytes';

export const fmt = (n: number): string => n.toLocaleString('pt-BR');

/** Unidade de contagem declarada pelo backend: volume gravado em bytes. */
export const UNIT_BYTES = 'bytes';

/** Um lado da contagem, formatado pela unidade do step. */
function stepValue(step: ProgressStep, n: number): string {
  return step.unit === UNIT_BYTES ? formatBytes(n) : fmt(n);
}

/**
 * Contagem da ação: "301/301" quando o total é conhecido. Ação medida por
 * volume (unit "bytes") vira "2.1 GB/5.1 GB" — o backend conta bytes, não
 * itens.
 */
export function stepCount(step: ProgressStep): string {
  if (step.total > 0) return `${stepValue(step, step.processed)}/${stepValue(step, step.total)}`;
  return stepValue(step, step.processed);
}

/**
 * Maior texto que a contagem desta ação PODE assumir — é a largura
 * reservada ("301/301" = os "000/000" de 3 dígitos). Com o total já
 * declarado (ProgressStart leva o total), o espaço fica reservado desde o
 * primeiro frame; como nada passa do total, a coluna nunca cresce. Ação
 * sem total (indeterminada) reserva só o processado atual.
 */
export function stepCountReserve(step: ProgressStep): string {
  const max = Math.max(step.total, step.processed);
  if (max <= 0) return '';
  const n = stepValue(step, max);
  return step.total > 0 ? `${n}/${n}` : n;
}
