import { createStore, useSelector } from '@tanstack/react-store';
import {
  invalidateLocalConfig,
  type LocalConfigSnapshot,
  loadLocalConfig,
} from '@/lib/parts/local-config';

/**
 * Store reativo da PLATAFORMA ativa (TanStack Store, mesmo padrão do
 * config-store).
 *
 * A plataforma é uma dimensão de dados, não uma preferência: trocar de
 * Steam para PS3 muda os roots, os filelists e o conteúdo que a aba
 * mostra. Um evento de window não basta (a aba não remonta), então o valor
 * mora num store e quem depende usa `usePlatform` (seletor) ou
 * `onPlatformChanged` (para efeitos, como o coldReload).
 *
 * O backend persiste no ff13.config.json e o diálogo de config chama
 * `applyPlatform` depois do `SetPlatform` — aí o store muda e todo
 * consumidor reage.
 */

export type Platform = 'win32' | 'ps3' | 'x360';

export interface PlatformState {
  platform: Platform;
}

export const platformStore = createStore<PlatformState>({
  platform: 'win32',
});

/** Plataforma ativa (seletor para componentes). */
export function usePlatform(): Platform {
  return useSelector(platformStore, (s) => s.platform);
}

/**
 * Assina mudanças de plataforma. Devolve unsubscribe.
 *
 * O subscribe do TanStack dispara a cada mutação, então o listener só age
 * quando o valor é DIFERENTE do último visto — evita coldReload na carga
 * inicial e em sets repetidos.
 *
 * Usado pela aba para recarregar o conteúdo (coldReload): os mesmos nomes de
 * arquivo apontam para outros dados em cada plataforma.
 */
export function onPlatformChanged(listener: (platform: Platform) => void): () => void {
  let ultimo = platformStore.state.platform;
  const sub = platformStore.subscribe((state) => {
    if (state.platform === ultimo) return;
    ultimo = state.platform;
    listener(state.platform);
  });
  return () => sub.unsubscribe();
}

/**
 * Aplica a plataforma: seta o store. O chamador já persistiu no backend
 * (SetPlatform) e invalidou a config local.
 */
export function applyPlatform(platform: string): Platform {
  const next = normalizePlatform(platform);
  platformStore.setState(() => ({ platform: next }));
  return next;
}

/** Carrega a plataforma do disco (mount). */
export async function initPlatform(): Promise<Platform> {
  try {
    const cfg = await loadLocalConfig();
    invalidateLocalConfig();
    return applyPlatform(cfg.platform ?? 'win32');
  } catch {
    return 'win32';
  }
}

/** Normaliza qualquer vindo do backend/UI para o domínio. */
export function normalizePlatform(raw: string): Platform {
  switch (raw) {
    case 'ps3':
      return 'ps3';
    case 'x360':
      return 'x360';
    default:
      return 'win32';
  }
}

/** Rótulo curto da plataforma para o chip do header. */
export function platformChipLabel(platform: Platform): string {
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
export function platformChipTitle(platform: Platform): string {
  switch (platform) {
    case 'ps3':
      return 'Plataforma ativa: PlayStation 3';
    case 'x360':
      return 'Plataforma ativa: Xbox 360';
    default:
      return 'Plataforma ativa: Steam (PC)';
  }
}

/** Rótulo do caminho de dados da plataforma (data/<sub>, mods/<sub>). */
export function platformDataSubdir(platform: Platform): string {
  switch (platform) {
    case 'ps3':
      return 'ps3';
    case 'x360':
      return 'x360';
    default:
      return 'steam';
  }
}

export type { LocalConfigSnapshot };
