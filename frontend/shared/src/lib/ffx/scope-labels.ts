import type { PointedTextGtkInfo } from '../../api/textImport';

/** Rótulos de plataforma (tokens do artefato/GTK → exibição). */
export const PLATFORM_LABELS: Record<string, string> = {
  steam: 'Steam',
  ps3: 'PS3',
  ps4: 'PS4',
  nsw: 'NSW',
  x360: 'Xbox 360',
  common: 'Comum',
};

/** Rótulos de versão (parts do FF13 / versões do FFX). */
export const VERSION_LABELS: Record<string, string> = {
  part1: 'FFXIII',
  part2: 'FFXIII-2',
  part3: 'LRFFXIII',
  ffx: 'FFX',
  eternalcalm: 'FFX Eternal Calm',
  ffx2: 'FFX-2',
  lastmiss: 'FFX-2 Last Mission',
};

export function platformLabel(id: string): string {
  return PLATFORM_LABELS[id] ?? id;
}

export function versionLabel(id: string): string {
  return VERSION_LABELS[id] ?? id;
}

/**
 * Forma curta e amigável de um escopo GTK casado para badges informativas:
 * título/versão/plataforma/part/variante/par. Os idiomas ficam como detalhe
 * (tooltip) para não esticar o chip.
 */
export function gtkScopeLabel(scope: PointedTextGtkInfo): string {
  const parts: string[] = [];
  const title = (scope.title ?? '').trim();
  const version = (scope.version ?? '').trim();
  if (title) parts.push(title);
  if (version && version.toLowerCase() !== title.toLowerCase()) parts.push(versionLabel(version));
  if (scope.platform) parts.push(platformLabel(scope.platform));
  if (scope.part) parts.push(versionLabel(scope.part));
  if (scope.variant) parts.push(scope.variant.toUpperCase());
  if (scope.src || scope.dst) parts.push(`${scope.src ?? ''}→${scope.dst ?? ''}`);
  return parts.join(' · ') || scope.label || '';
}
