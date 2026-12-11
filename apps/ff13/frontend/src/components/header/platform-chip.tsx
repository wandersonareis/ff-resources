'use client';

import { platformChipLabel, platformChipTitle, usePlatform } from '@/lib/parts/platform-store';

const CHIP_CLASS =
  'hidden shrink-0 items-center rounded-full border border-white/15 bg-white/5 ' +
  'px-2.5 py-0.5 text-xs font-medium text-white/70 sm:inline-flex';

/**
 * Chip da plataforma ativa, ao lado do logo.
 *
 * Mostra de onde vêm os dados que a interface está lendo (Steam/PS3/Xbox 360)
 * — a mesma escolha do diálogo de configurações, que grava no
 * ff13.config.json e reorganiza os caminhos por plataforma. O valor vem do
 * store (platform-store): trocar a plataforma no diálogo atualiza o chip sem
 * precisar de refetch.
 */
export function PlatformChip() {
  const platform = usePlatform();
  return (
    <span className={CHIP_CLASS} title={platformChipTitle(platform)}>
      {platformChipLabel(platform)}
    </span>
  );
}
