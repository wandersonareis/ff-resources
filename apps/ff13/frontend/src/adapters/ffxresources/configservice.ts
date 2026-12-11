// Adaptador FF13 do serviço de CONFIGURAÇÃO.
//
// A configuração do FF13 é o arquivo local `ff13.config.json` (raiz de
// instalação por part) — não o config do FFX. O backend expõe a leitura
// (ConfigSnapshot/LocalConfig) e os setters que o painel usa: part ativa,
// preferência de mods, decisão da guarda de edições e o seletor do executável.
// Os setters do FFX sem equivalente no FF13 continuam stubs honestos.
import * as ff13 from '@/bindings/ffresources/apps/ff13/backend/service/ff13service';

/** Resultado da validação da instalação de uma part. */
export interface GameRootValidation {
  part: string;
  root: string;
  /** Plataforma ativa no momento da validação (win32/ps3/x360). */
  platform?: string;
  /** false = part sem caminho configurado (vazio é válido, não é erro). */
  configured: boolean;
  ok: boolean;
  /** Lista de problemas; null quando o backend não serializou nada. */
  errors: string[] | null;
}

/** Snapshot do config (mesmo formato snake_case do DTO Go). */
export function GetConfigSnapshot(): Promise<unknown> {
  return ff13.ConfigSnapshot() as Promise<unknown>;
}

/** Define a pasta dos arquivos originais do jogo (sem efeito no FF13). */
export function SetGameLocation(_path: string): Promise<void> {
  return Promise.resolve();
}

/** Define a pasta das traduções (sem efeito no FF13). */
export function SetTranslateLocation(_path: string): Promise<void> {
  return Promise.resolve();
}

/** Define o executável do jogo (sem efeito no FF13). */
export function SetGameExeLocation(_path: string): Promise<void> {
  return Promise.resolve();
}

/** Liga/desliga o modo mods (persiste no ff13.config.json + eco). */
export function SetEnableMods(enabled: boolean): Promise<void> {
  return ff13.SetEnableMods(enabled) as Promise<void>;
}

/** Persiste o idioma fonte (source) dos artefatos. */
export function SetDefaultLanguage(lang: string): Promise<void> {
  return ff13.SetDefaultLanguage(lang) as Promise<void>;
}

/** Persiste o idioma alvo (target) dos artefatos. */
export function SetTargetLanguage(lang: string): Promise<void> {
  return ff13.SetTargetLanguage(lang) as Promise<void>;
}

/** Persiste a plataforma ativa (win32/ps3/x360) e devolve o snapshot novo. */
export function SetPlatform(platform: string): Promise<unknown> {
  return ff13.SetPlatform(platform) as Promise<unknown>;
}

/**
 * Troca a versão/jogo ativo: o backend registra a PART da aba e re-emite o
 * snapshot (a janela de config mostra a instalação dessa part).
 */
export function SetGameVersion(version: string): Promise<void> {
  return ff13.SetActivePart(version) as Promise<void>;
}

/**
 * Valida a instalação configurada da part. Nunca rejeita por caminho
 * inválido: o resultado traz `configured`/`ok`/`errors` para a UI.
 */
export async function ValidateGameRoot(part: string): Promise<GameRootValidation> {
  return (await ff13.ValidateGameRoot(part)) as GameRootValidation;
}

/**
 * Abre o seletor nativo do executável e grava a PASTA escolhida como raiz da
 * part. Devolve o caminho do exe ("" = cancelado).
 */
export function SelectGameExeForPart(part: string): Promise<string> {
  return ff13.SelectGameExeForPart(part) as Promise<string>;
}

/** Persiste o tema ("dark" | "light"); o FF13 guarda no localStorage. */
export function SetTheme(_theme: string): Promise<void> {
  return Promise.resolve();
}

/**
 * Seletor nativo de diretório. O FF13 não expõe o diálogo do Wails ainda:
 * devolve string vazia (o chamador trata como cancelamento).
 */
export function SelectDirectory(_title: string): Promise<string> {
  return Promise.resolve('');
}

/** Seletor nativo de executável (mesma regra do seletor de diretório). */
export function SelectGameExeFile(): Promise<string> {
  return Promise.resolve('');
}

/** Publica a decisão da guarda (salvar/descartar) para a janela principal. */
export function ResolveEnableModsChange(enabled: boolean, decision: string): Promise<void> {
  return ff13.ResolveEnableModsChange(enabled, decision) as Promise<void>;
}
