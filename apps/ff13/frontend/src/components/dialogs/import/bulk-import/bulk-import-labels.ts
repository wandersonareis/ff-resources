export type BulkMode = 'default' | 'binary' | 'text_image';

export const MODE_LABELS: Record<BulkMode, { label: string; hint: string }> = {
  default: {
    label: 'Padrão',
    hint: 'Importa binário e completa com texto/imagem',
  },
  binary: {
    label: 'Binário',
    hint: 'Apenas binários de mods/<part>',
  },
  text_image: {
    label: 'Texto/Imagem',
    hint: 'Apenas textos e imagens',
  },
};

export const ARTIFACT_STATE_LABELS: Record<string, string> = {
  applied: 'Aplicar',
  ignored_binary: 'Ignorado (binário)',
  unchanged: 'Sem alteração',
  partial: 'Parcial',
  error: 'Erro',
  duplicate: 'Duplicado',
  empty: 'Vazio',
};

export function sourceLabel(variant: string): string {
  if (variant === 'neutral') return 'Neutro (legado)';
  if (variant === 'u' || variant === 'a') return `Inglês (${variant})`;
  if (variant === 'c' || variant === 'v') return `Japonês (${variant})`;
  return variant;
}

export function neutralDestination(sources: string[]): string {
  const selected = new Set(sources);
  const hasEnglish = selected.has('u') || selected.has('a');
  const hasJapanese = selected.has('c') || selected.has('v');
  if (hasEnglish && hasJapanese) return 'Não usado';
  if (hasEnglish) return 'Japonês';
  if (hasJapanese) return 'Inglês';
  return 'Inglês + Japonês';
}

export function artifactStateClass(state: string): string {
  switch (state) {
    case 'applied':
      return 'text-success';
    case 'partial':
      return 'text-warning';
    case 'error':
      return 'text-destructive';
    default:
      return 'text-muted-foreground';
  }
}
