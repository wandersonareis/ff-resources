import { createStore, useSelector } from '@tanstack/react-store';
import { type LocalConfigSnapshot, loadLocalConfig } from '@/lib/parts/local-config';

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

/**
 * Plataforma ATIVA do backend. `win32` é o identificador interno do
 * filesystem/filelist do Steam; a identidade do artefato (gtk1/metadata) e a
 * UI usam `steam` (ver `artifactPlatformLabel`).
 */
export type Platform = 'win32' | 'ps3' | 'x360';

interface PlatformState {
  platform: Platform;
}

export const platformStore = createStore<PlatformState>({
  platform: 'win32',
});

/**
 * Leitura em voo compartilhada: AppShell e o modal de config da MESMA janela
 * pedem a plataforma ao mesmo tempo e só UMA consulta ao backend acontece.
 * (A janela filha é outro contexto JS: lá o primeiro pedido é dela.)
 */
let pendingLoad: Promise<Platform> | null = null;

/**
 * Geração do valor: um apply explícito (escolha do usuário) invalida uma
 * leitura em voo, que não pode sobrescrever a escolha com o valor antigo
 * do disco.
 */
let generation = 0;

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
  generation += 1;
  platformStore.setState(() => ({ platform: next }));
  return next;
}

/**
 * Garante a plataforma PERSISTIDA no store (idempotente).
 *
 * O store nasce no default `win32`: renderizar o select/chip antes da
 * leitura mostraria Steam mesmo com x360 no ff13.config.json. O AppShell
 * chama no boot da janela principal e o diálogo de configurações chama no
 * mount (modal E janela filha `/w/#config`, que não passa pelo AppShell).
 * Chamadas concorrentes compartilham a mesma promise e o cache do config,
 * então a leitura não é duplicada.
 *
 * Falha de leitura (config ausente/backend fora): mantém o valor atual do
 * store como fallback seguro em vez de rejeitar.
 */
export function ensurePlatformLoaded(): Promise<Platform> {
  if (pendingLoad) return pendingLoad;
  const startedAt = generation;
  pendingLoad = loadLocalConfig()
    .then((cfg) => {
      // Uma escolha explícita durante a leitura vence o disco.
      if (startedAt !== generation) return platformStore.state.platform;
      return applyPlatform(cfg.platform ?? 'win32');
    })
    .catch(() => platformStore.state.platform)
    .finally(() => {
      pendingLoad = null;
    });
  return pendingLoad;
}

/** Normaliza qualquer vindo do backend/UI para o domínio. */
function normalizePlatform(raw: string): Platform {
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

/**
 * Rótulo de uma plataforma de ARTEFATO (steam/win32/pc/windows → Steam).
 * Nunca exibe o token cru do backend.
 */
export function artifactPlatformLabel(value: string): string {
  switch (value.trim().toLowerCase()) {
    case 'ps3':
      return 'PS3';
    case 'x360':
      return 'Xbox 360';
    case 'common':
      return 'Comum';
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

export type { LocalConfigSnapshot };
