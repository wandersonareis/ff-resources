/**
 * Rótulos humanos dos idiomas do FF13.
 *
 * O backend só conhece os CÓDIGOS (`us`, `jp`, ...): este mapa é a camada de
 * apresentação. Quando o app ganhar i18n, este arquivo é o único ponto a
 * trocar (ou a alimentar por `Intl.DisplayNames`/catálogo de traduções).
 */
const LANGUAGE_LABELS: Record<string, string> = {
  us: 'Inglês',
  jp: 'Japonês',
  fr: 'Francês',
  gr: 'Alemão',
  it: 'Italiano',
  sp: 'Espanhol',
  ch: 'Chinês',
  kr: 'Coreano',
  ck: 'Tcheco',
  uk: 'Ucraniano',
  ru: 'Russo',
};

/**
 * Códigos oferecidos no seletor de SOURCE. Lista do frontend de propósito: o
 * backend só valida a sigla; a UI não depende de um binding para montar o menu.
 * ck/uk/ru continuam no catálogo completo (referências/export) mas ficam fora
 * daqui.
 */
export const SOURCE_LANGUAGE_CODES = ['us', 'jp', 'fr', 'gr', 'it', 'sp', 'ch', 'kr'] as const;

/** Nome em português a partir do código vindo do backend. */
export function languageLabel(code: string): string {
  const key = (code ?? '').trim().toLowerCase();
  return LANGUAGE_LABELS[key] ?? key.toUpperCase();
}

/** Rótulo do seletor: nome + sigla ("Inglês us"). */
export function languageOptionLabel(code: string): string {
  const key = (code ?? '').trim().toLowerCase();
  return `${languageLabel(key)} ${key}`;
}

/**
 * Sigla de ÁUDIO do filelist → código de idioma para o rótulo humano. Os
 * filelists de áudio do FF13 usam u/c (part1/2) e a/v (part3); u/a é o áudio
 * inglês e c/v o japonês. Siglas fora disso (e/j de versões regionais) caem no
 * fallback (sigla em caixa alta) — a indicação continua distinta por nó.
 */
const AUDIO_SIGLA_LANGUAGE: Record<string, string> = {
  u: 'us',
  a: 'us',
  c: 'jp',
  v: 'jp',
};

/** Nome em português da sigla de áudio ("Inglês"/"Japonês"); "" quando ausente. */
export function audioSiglaLabel(sigla: string): string {
  const key = (sigla ?? '').trim().toLowerCase();
  if (!key) return '';
  const code = AUDIO_SIGLA_LANGUAGE[key];
  return code ? languageLabel(code) : key.toUpperCase();
}
