import { useEffect, useState } from 'react';
import { useWailsEvent } from '@/lib/ffx/use-wails-event';
import {
  invalidateLocalConfig,
  type LocalConfigSnapshot,
  loadLocalConfig,
} from '@/lib/parts/local-config';

/**
 * Plataforma ativa do config local (ff13.config.json), com reação ao eco do
 * backend.
 *
 * O chip do header principal mora em outra árvore React que a janela de
 * config: quando a plataforma é trocada lá, o backend emite `AppConfigChanged`
 * e este hook relê a config para o chip (e quem mais depender) acompanhar.
 */
export function usePlatform(): string {
  const [platform, setPlatform] = useState('win32');

  useEffect(() => {
    let alive = true;
    void loadLocalConfig()
      .then((cfg: LocalConfigSnapshot) => {
        if (alive) setPlatform(cfg.platform ?? 'win32');
      })
      .catch(() => {
        /* config ausente: fica no default */
      });
    return () => {
      alive = false;
    };
  }, []);

  useWailsEvent('AppConfigChanged', () => {
    invalidateLocalConfig();
    void loadLocalConfig()
      .then((cfg) => setPlatform(cfg.platform ?? 'win32'))
      .catch(() => {
        /* mantém a plataforma atual */
      });
  });

  return platform;
}

/** Rótulo curto da plataforma para o chip do header. */
export function platformChipLabel(platform: string): string {
  switch (platform) {
    case 'ps3':
      return 'PS3';
    case 'x360':
      return 'Xbox 360';
    default:
      return 'Steam';
  }
}

/** Título completo (tooltip/acessibilidade) do chip. */
export function platformChipTitle(platform: string): string {
  switch (platform) {
    case 'ps3':
      return 'Plataforma ativa: PlayStation 3';
    case 'x360':
      return 'Plataforma ativa: Xbox 360';
    default:
      return 'Plataforma ativa: Steam (PC)';
  }
}
