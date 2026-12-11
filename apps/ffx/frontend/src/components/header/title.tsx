'use client';

import { useAppConfig } from '@/lib/ffx/config-store';

const TITLE = 'FINAL FANTASY X and X-2 HD Remaster Resources Editor';

function platformLabel(platform: string): string {
  switch (platform) {
    case 'ps3':
      return 'PS3';
    case 'ps4':
      return 'PS4';
    case 'nsw':
      return 'Switch';
    default:
      return 'Steam';
  }
}

function platformTitle(platform: string): string {
  switch (platform) {
    case 'ps3':
      return 'Plataforma PS3 (GCM/PSARC)';
    case 'ps4':
      return 'Plataforma PS4 (GNM/PSARC multi-parte)';
    case 'nsw':
      return 'Plataforma Nintendo Switch (NVN/.vbf do romfs)';
    default:
      return 'Plataforma Steam/PC (DX11/.vbf)';
  }
}

/** Título do header (fica à esquerda; o wrap do header cuida do mobile). */
export function AppHeaderTitle() {
  const config = useAppConfig();
  const label = platformLabel(config.platform);
  const title = platformTitle(config.platform);
  return (
    <span className="flex min-w-0 items-center gap-2">
      <span className="truncate text-xl font-malva-medium text-gradient">{TITLE}</span>
      <span
        className="shrink-0 rounded-md border border-border px-1.5 py-0.5 text-[10px] font-medium uppercase tracking-wide text-muted-foreground"
        title={title}
      >
        {label}
      </span>
    </span>
  );
}
