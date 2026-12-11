import type { PsarcBuildPart } from '@/bindings/ffresources/internal/families/ffx/profile/common/models';

/**
 * Textos do diálogo "Empacotar PSARC…". Ficam fora do componente porque são
 * regra de apresentação pura: o componente só escolhe QUANDO chamar.
 */

/**
 * Resumo do conjunto em uma linha: quantas partes são reescritas e quantas
 * são copiadas intactas. O repack do app é sempre completo, então não existe
 * parte pulada.
 */
export function partsSummary(parts: PsarcBuildPart[]): string {
  if (parts.length === 0) return 'Nenhuma parte aberta.';
  const rebuilt = parts.filter((part) => part.replaced > 0).length;
  const copied = parts.length - rebuilt;
  const total = countLabel(parts.length, 'parte', 'partes');
  if (rebuilt === 0) {
    return `${total} copiadas`;
  }
  const rebuiltLabel = countLabel(rebuilt, 'reescrita', 'reescritas');
  if (copied === 0) {
    return `${total}: ${rebuiltLabel}`;
  }
  return `${total}: ${rebuiltLabel}, ${countLabel(copied, 'copiada', 'copiadas')}`;
}

/** "1 parte", "13 partes" — contagem com plural simples. */
export function countLabel(count: number, singular: string, plural: string): string {
  return `${count} ${count === 1 ? singular : plural}`;
}

/** O repack só existe onde o jogo lê PSARC (PS3/PS4). */
export function isPsarcPlatform(platform: string): boolean {
  return platform === 'ps3' || platform === 'ps4';
}
