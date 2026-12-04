import type { ProgressStep } from '../../app/progress-store';

export const fmt = (n: number): string => n.toLocaleString('pt-BR');

/** Contagem da ação: "301/301" quando o total é conhecido. */
export function stepCount(step: ProgressStep): string {
  return step.total > 0 ? `${fmt(step.processed)}/${fmt(step.total)}` : fmt(step.processed);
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
  const n = fmt(max);
  return step.total > 0 ? `${n}/${n}` : n;
}
