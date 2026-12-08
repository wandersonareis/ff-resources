import type { PsarcBuildPart } from '@/bindings/ffresources/internal/families/ffx/profile/common/models';
import { formatBytes } from '@/lib/ffx/bytes';

/**
 * Textos do diálogo "Empacotar PSARC…". Ficam fora do componente porque são
 * regra de apresentação pura: o componente só escolhe QUANDO chamar.
 */

/** Rótulo da ação de uma parte no preview (switch, sem ternário encadeado). */
export function partActionLabel(action: string): string {
  switch (action) {
    case 'build':
      return 'reescreve';
    case 'copy':
      return 'copia';
    default:
      return 'pula';
  }
}

/**
 * Nome curto de uma parte para a tabela: a pasta do conjunto é longa (dump do
 * PS4) e o basename já identifica o arquivo.
 */
export function partName(path: string): string {
  const chunks = path.split(/[\\/]/);
  return chunks[chunks.length - 1] ?? path;
}

/** Resumo de uma parte: tamanho estimado na saída e o que acontece com ela. */
export function partSummary(part: PsarcBuildPart): string {
  const size = formatBytes(part.output_bytes);
  if (part.replaced === 0) {
    return `${size} — ${partActionLabel(part.action)}`;
  }
  const files = part.replaced === 1 ? '1 arquivo' : `${part.replaced} arquivos`;
  return `${size} — ${files} substituído(s), ${partActionLabel(part.action)}`;
}

/** "1 parte", "13 partes" — contagem com plural simples. */
export function countLabel(count: number, singular: string, plural: string): string {
  return `${count} ${count === 1 ? singular : plural}`;
}

/** O repack só existe onde o jogo lê PSARC (PS3/PS4). */
export function isPsarcPlatform(platform: string): boolean {
  return platform === 'ps3' || platform === 'ps4';
}
