import { createStore, useSelector } from '@tanstack/react-store';
import {
  GetConfigSnapshot,
  SetEnableMods,
  SetExportsLocation,
  SetGameExeLocation,
  SetGameLocation,
  SetModsLocation,
  SetPlatform,
  SetTranslateLocation,
} from '@/bindings/ffresources/apps/ffx/backend/service/configservice';
import { loggedToast as toast } from '@/lib/ffx/toast-logged';
import { invalidateVbfCache } from './vbf';

/**
 * Store reativo do config do app (TanStack Store, mesmo padrão do
 * statusbar-store): o backend persiste no config.json e re-emite o
 * snapshot completo no evento "AppConfigChanged" — este store espelha a
 * VERDADE do backend (caminho normalizado pelo Abs, executável recusado
 * em silêncio, translated derivado do gamefiles) e distribui para
 * qualquer consumidor: o diálogo de configuração hoje; árvore/status
 * amanhã, sem prop drilling e sem re-fetch ao reabrir o modal.
 */

export interface AppConfig {
  gameFilesLocation: string;
  /** Último caminho apontado em cada plataforma (o input troca com a aba). */
  steamGameFilesLocation: string;
  ps3GameFilesLocation: string;
  ps4GameFilesLocation: string;
  /** Raiz dos artefatos/binários de tradução (translated/ e <plataforma>/). */
  modsLocation: string;
  translateLocation: string;
  /** Raiz GLOBAL dos artefatos de exportação (pasta única <exports>). */
  exportsLocation: string;
  gameExeLocation: string;
  enableMods: boolean;
  gameVersion: string;
  /** Estado do overlay PSARC (PS3/PS4). */
  psarcActive: boolean;
  psarcPath: string;
  psarcParts: number;
  psarcEntries: number;
  /** Plataforma ativa: 'steam' | 'ps3' | 'ps4' | 'nsw'. */
  platform: string;
}

/** Payload cru do evento/consulta - chaves snake_case do DTO Go. */
interface AppConfigWire {
  game_files_location?: string;
  steam_game_files_location?: string;
  ps3_game_files_location?: string;
  ps4_game_files_location?: string;
  mods_location?: string;
  translate_location?: string;
  exports_location?: string;
  game_exe_location?: string;
  enable_mods?: boolean;
  game_version?: string;
  platform?: string;
  psarc_active?: boolean;
  psarc_path?: string;
  psarc_parts?: number;
  psarc_entries?: number;
}

type EnableModsListener = () => void;
type SourceListener = () => void;

/**
 * Último enableMods CONFIRMADO pelo backend (eco AppConfigChanged ou carga
 * inicial) — NÃO pelo set otimista do commit. O eco compara contra ELE:
 * o checkbox commita otimista (o store muda na hora, antes do eco), então
 * comparar com o estado atual esconderia a mudança real quando o eco
 * chega (prevMods já seria o valor novo e o coldReload nunca dispararia).
 * null = ainda sem confirmação (a primeira carga inicializa).
 */
let lastConfirmedMods: boolean | null = null;

/**
 * Última FONTE confirmada pelo backend (eco/carga inicial). O commit de
 * plataforma é otimista: o store muda antes do eco, então comparar contra o
 * store esconderia a mudança real. É o mesmo motivo do lastConfirmedMods.
 */
type SourceSnapshot = {
  platform: string;
  gameFilesLocation: string;
  psarcActive: boolean;
  psarcPath: string;
};
let lastConfirmedSource: SourceSnapshot | null = null;

/**
 * Assinantes de "a preferência de mods mudou de verdade no backend" —
 * as abas (GameVersionTab) recarregam o conteúdo (coldReload) quando o
 * toggle liga/desliga a tradução. Só dispara no ECO (AppConfigChanged),
 * nunca no set otimista nem na carga inicial: o eco chega depois de o
 * backend ter invalidado os caches de view, então o reload pega dados
 * frescos, sem corrida.
 */
const enableModsListeners = new Set<EnableModsListener>();

/** Assina mudanças reais de enableMods (eco do backend). Devolve unsubscribe. */
export function onEnableModsChanged(listener: EnableModsListener): () => void {
  enableModsListeners.add(listener);
  return () => enableModsListeners.delete(listener);
}

/**
 * Assinantes de "a FONTE mudou no backend" (plataforma, raiz de dados ou
 * PSARC ativo). A troca de plataforma/caminho limpa os stores no backend;
 * as abas precisam recarregar (coldReload) para exibir o conteúdo da nova
 * fonte e esconder o da anterior.
 *
 * TODO(store-por-formato): hoje o coldReload é a forma de trocar de fonte.
 * O próximo passo é manter um store por formato (e por plataforma/versão/
 * root) no frontend, para alternar sem recarregar a árvore/tabela inteira.
 */
const sourceListeners = new Set<SourceListener>();

export function onSourceChanged(listener: SourceListener): () => void {
  sourceListeners.add(listener);
  return () => sourceListeners.delete(listener);
}

export const configStore = createStore<AppConfig>({
  gameFilesLocation: '',
  steamGameFilesLocation: '',
  ps3GameFilesLocation: '',
  ps4GameFilesLocation: '',
  modsLocation: '',
  translateLocation: '',
  exportsLocation: '',
  gameExeLocation: '',
  enableMods: true, // mods-first é o comportamento padrão do backend
  gameVersion: '',
  platform: 'steam',
  psarcActive: false,
  psarcPath: '',
  psarcParts: 0,
  psarcEntries: 0,
});

/**
 * Aplica um snapshot cru (evento AppConfigChanged ou GetConfigSnapshot)
 * ao store. Payload inválido é ignorado: o store nunca fica pior do que
 * a última verdade conhecida.
 *
 * `fromEvent` distingue o ECO do backend (setters persistiram e, no caso
 * de enableMods, invalidaram os caches de view) da carga inicial e do set
 * otimista: só o eco dispara os listeners de mudança de enableMods — é a
 * única fase em que "o backend mudou de verdade" e recarregar pega dados
 * com a preferência nova.
 */
export function applyConfigSnapshot(raw: unknown, fromEvent = false): void {
  if (!raw || typeof raw !== 'object') return;
  const s = raw as AppConfigWire;
  const prev = configStore.state;
  const nextExe = s.game_exe_location ?? '';
  const nextMods = Boolean(s.enable_mods);
  const nextGameFiles = s.game_files_location ?? '';
  const nextPlatform = s.platform ?? 'steam';
  const nextPsarcActive = Boolean(s.psarc_active);
  const nextPsarcPath = s.psarc_path ?? '';
  configStore.setState(() => ({
    gameFilesLocation: nextGameFiles,
    steamGameFilesLocation: s.steam_game_files_location ?? '',
    ps3GameFilesLocation: s.ps3_game_files_location ?? '',
    ps4GameFilesLocation: s.ps4_game_files_location ?? '',
    modsLocation: s.mods_location ?? '',
    translateLocation: s.translate_location ?? '',
    exportsLocation: s.exports_location ?? '',
    gameExeLocation: nextExe,
    enableMods: nextMods,
    gameVersion: s.game_version ?? '',
    platform: nextPlatform,
    psarcActive: nextPsarcActive,
    psarcPath: nextPsarcPath,
    psarcParts: Number(s.psarc_parts ?? 0),
    psarcEntries: Number(s.psarc_entries ?? 0),
  }));
  // Fonte ativa mudou (plataforma/raiz/PSARC): o backend já invalidou os
  // stores; as abas precisam reler para mostrar o que é da plataforma nova e
  // esconder o que era da anterior. Compara contra a última fonte CONFIRMADA
  // (não contra o store, que o commit de plataforma já atualizou de forma
  // otimista antes do eco).
  const nextSource: SourceSnapshot = {
    platform: nextPlatform,
    gameFilesLocation: nextGameFiles,
    psarcActive: nextPsarcActive,
    psarcPath: nextPsarcPath,
  };
  const sourceChanged =
    lastConfirmedSource !== null &&
    (lastConfirmedSource.platform !== nextSource.platform ||
      lastConfirmedSource.gameFilesLocation !== nextSource.gameFilesLocation ||
      lastConfirmedSource.psarcActive !== nextSource.psarcActive ||
      lastConfirmedSource.psarcPath !== nextSource.psarcPath);
  lastConfirmedSource = nextSource;
  if (fromEvent && sourceChanged) {
    for (const listener of sourceListeners) listener();
  }
  // Troca de executável muda as raízes .vbf. Este store é POR JANELA (cada
  // WebviewWindow tem sua instância), então quem recebe o eco invalida o
  // PRÓPRIO cache — é assim que a janela principal descobre a troca feita na
  // janela de config (e vice-versa), sem acoplamento entre janelas.
  if (nextExe !== prev.gameExeLocation) invalidateVbfCache();
  // Preferência de mods mudou NO BACKEND: o diff é contra o último valor
  // CONFIRMADO (o otimista do checkbox já reescreveu o estado do store, e
  // sem esse contraste o eco não veria a mudança). O backend invalidou os
  // caches de view dentro de SetEnableMods antes deste eco — recarregar
  // agora pega o conteúdo com a preferência nova.
  const modsChanged = nextMods !== (lastConfirmedMods ?? nextMods);
  lastConfirmedMods = nextMods;
  if (fromEvent && modsChanged) {
    for (const listener of enableModsListeners) listener();
  }
}

/** Carga inicial (mount do AppShell); atualizações vêm pelo evento. */
export async function loadConfigSnapshot(): Promise<void> {
  try {
    applyConfigSnapshot(await GetConfigSnapshot());
  } catch (error) {
    notify(error);
  }
}

function notify(error: unknown): void {
  const message = error instanceof Error ? error.message : String(error ?? 'Erro');
  // loggedToast.error já copia para o log do backend (WriteLog) — não
  // emitir "Notify" aqui: o evento circularia de volta ao ProgressNotifier.
  toast.error(message, { duration: 4000 });
}

/**
 * Commit otimista + eco: o store assume o valor novo NA HORA (a UI
 * responde instantaneamente) e o backend confirma em seguida pelo
 * evento AppConfigChanged, que sobrescreve com a verdade (Abs,
 * derivação do translated, exe recusado). Erro → rollback consultando o
 * que realmente ficou persistido.
 */
async function commit(optimistic: Partial<AppConfig>, call: () => Promise<unknown>): Promise<void> {
  configStore.setState((prev) => ({ ...prev, ...optimistic }));
  try {
    await call();
  } catch (error) {
    notify(error);
    await loadConfigSnapshot();
  }
}

export function commitGameLocation(path: string): Promise<void> {
  return commit({ gameFilesLocation: path }, () => SetGameLocation(path));
}

/** Raiz dos artefatos/binários de tradução (ModsLocation). */
export function commitModsLocation(path: string): Promise<void> {
  return commit({ modsLocation: path }, () => SetModsLocation(path));
}

export function commitTranslateLocation(path: string): Promise<void> {
  return commit({ translateLocation: path }, () => SetTranslateLocation(path));
}

/** Raiz GLOBAL dos artefatos de exportação (ExportsLocation). */
export function commitExportsLocation(path: string): Promise<void> {
  return commit({ exportsLocation: path }, () => SetExportsLocation(path));
}

export function commitGameExeLocation(path: string): Promise<void> {
  // O cache local de diretórios/entradas do .vbf aponta para containers
  // que podem nem existir mais (o backend fecha os handles abertos).
  invalidateVbfCache();
  return commit({ gameExeLocation: path }, () => SetGameExeLocation(path));
}

export function commitEnableMods(enabled: boolean): Promise<void> {
  return commit({ enableMods: enabled }, () => SetEnableMods(enabled));
}

/** Persiste a plataforma; o input da pasta do jogo troca para o último
 * caminho apontado nela (otimista) e o backend confirma pelo snapshot. */
export function commitPlatform(platform: string): Promise<void> {
  // No NSW a árvore local é derivada (<app>/data/nsw) e o dump mora no campo
  // do romfs; não herda o caminho do Steam nem no otimista.
  if (platform === 'nsw') {
    return commit({ platform }, () => SetPlatform(platform));
  }
  const state = configStore.state;
  let nextPath = state.steamGameFilesLocation;
  if (platform === 'ps3') {
    nextPath = state.ps3GameFilesLocation;
  }
  if (platform === 'ps4') {
    nextPath = state.ps4GameFilesLocation;
  }
  return commit({ platform, gameFilesLocation: nextPath }, () => SetPlatform(platform));
}

/** Hook de leitura reativa (componentes). */
export function useAppConfig(): AppConfig {
  return useSelector(configStore, (s) => s);
}
