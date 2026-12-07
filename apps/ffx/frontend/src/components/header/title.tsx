'use client';

import { useAppConfig } from '@/lib/ffx/config-store';

const TITLE = 'FINAL FANTASY X and X-2 HD Remaster Resources Editor';

/** Título do header (fica à esquerda; o wrap do header cuida do mobile). */
export function AppHeaderTitle() {
  const config = useAppConfig();
  const isPS3 = config.platform === 'ps3';
  return (
    <span className="flex min-w-0 items-center gap-2">
      <span className="truncate text-xl font-malva-medium text-gradient">{TITLE}</span>
      <span
        className="shrink-0 rounded-md border border-border px-1.5 py-0.5 text-[10px] font-medium uppercase tracking-wide text-muted-foreground"
        title={isPS3 ? 'Plataforma PS3 (GCM/PSARC)' : 'Plataforma Steam/PC (DX11/.vbf)'}
      >
        {isPS3 ? 'PS3' : 'Steam'}
      </span>
    </span>
  );
}
