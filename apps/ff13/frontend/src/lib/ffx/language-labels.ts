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

/** Nome em português a partir do código vindo do backend. */
export function languageLabel(code: string): string {
  const key = (code ?? '').trim().toLowerCase();
  return LANGUAGE_LABELS[key] ?? key.toUpperCase();
}
