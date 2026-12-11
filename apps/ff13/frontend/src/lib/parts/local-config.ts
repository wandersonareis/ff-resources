import { LocalConfig } from '@/bindings/ffresources/apps/ff13/backend/service/ff13service';

/**
 * Config local do app (arquivo ff13.config.json): onde o jogo está instalado
 * e onde ficam os binários necessários. O arquivo é criado pelo backend com
 * placeholders quando não existe. A interface lê daqui; o seletor de
 * executável grava a raiz da part pelo backend (SetGameRoot).
 */
export interface LocalConfigSnapshot {
  /** Caminho do arquivo de config em uso. */
  path: string;
  /** Plataforma ativa: win32 (Steam), ps3 ou x360. */
  platform: string;
  /** Raiz de instalação por part/plataforma ("part1", "part1|ps3"). */
  roots: Record<string, string>;
  /** Binários configurados (nome -> caminho). */
  binaries: Record<string, string>;
}

let cached: LocalConfigSnapshot | null = null;

/** Lê (com cache) a config local do backend. */
export async function loadLocalConfig(): Promise<LocalConfigSnapshot> {
  if (cached) return cached;
  const raw = await LocalConfig();
  const roots: Record<string, string> = {};
  for (const [part, root] of Object.entries(raw.roots ?? {})) {
    if (root !== undefined) roots[part] = root;
  }
  const binaries: Record<string, string> = {};
  for (const [name, path] of Object.entries(raw.binaries ?? {})) {
    if (path !== undefined) binaries[name] = path;
  }
  cached = {
    path: raw.path ?? '',
    platform: raw.platform ?? 'win32',
    roots,
    binaries,
  };
  return cached;
}

/** Descarta o cache: a próxima leitura consulta o backend de novo. */
export function invalidateLocalConfig(): void {
  cached = null;
}

/** Plataforma ativa lida do backend (win32 quando não há config). */
export async function loadLocalConfigPlatform(): Promise<string> {
  try {
    const cfg = await loadLocalConfig();
    return cfg.platform ?? 'win32';
  } catch {
    return 'win32';
  }
}

/** Relê a config local ignorando o cache (ex.: depois de trocar a raiz). */
export async function reloadLocalConfig(): Promise<LocalConfigSnapshot> {
  cached = null;
  return loadLocalConfig();
}

/** Raiz configurada de uma part/plataforma ("" quando não configurada). */
export function localRoot(
  config: LocalConfigSnapshot | null,
  part: string,
  platform = 'win32',
): string {
  if (!config) return '';
  // A chave é SEMPRE "<part>|<plataforma>" — igual ao backend (rootKey). Sem
  // exceção para o Steam: ele também tem a sua subpasta.
  const key = rootKey(part, platform);
  return config.roots?.[key] ?? '';
}

/** Normaliza a chave como o appconfig.RootKey do Go. */
function rootKey(part: string, platform: string): string {
  switch (platform) {
    case '':
    case 'win32':
    case 'steam':
      return `${part}|steam`;
    default:
      return `${part}|${platform}`;
  }
}
