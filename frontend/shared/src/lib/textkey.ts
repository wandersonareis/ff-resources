/**
 * Chave genérica de texto `gtk1` — espelho de `internal/shared/textkey`
 * (documentado em `docs/textkey.md`).
 *
 * ```
 * gtk1|<title>|<version>|<platform>|<part>|<locale>|<path>|<variant>|<order>|<xxh64>|<raw>
 * gtk1|…|<raw>|src=<src>|dst=<dst>
 * ```
 *
 * O percent-encoding dos campos dinâmicos é mínimo e canônico: `%` → `%25`,
 * `|` → `%7C` e todo caractere de controle (C0, DEL e C1) → `%XX` maiúsculo
 * sobre os bytes UTF-8; espaço, unicode imprimível e `/` ficam legíveis. A
 * leitura aceita escapes hex em qualquer caixa e reescreve na forma canônica.
 *
 * `order` é decimal não negativo com exatamente 12 dígitos, `xxh64` é hex
 * minúsculo com exatamente 16 e o par `src`/`dst` vem junto ou não vem. O
 * locale é canonizado na leitura (`canonicalLocale`), como no backend.
 */

export const TEXTKEY_PREFIX = 'gtk1';
export const TEXTKEY_SEPARATOR = '|';
/** Prefixo + 10 campos (sem par de idiomas). */
export const TEXTKEY_BASE_SEGMENTS = 11;
/** Forma base + `src=` + `dst=`. */
export const TEXTKEY_PAIR_SEGMENTS = 13;
export const TEXTKEY_ORDER_WIDTH = 12;
export const TEXTKEY_HASH_WIDTH = 16;
/** Maior order representável: 12 dígitos decimais. */
export const TEXTKEY_MAX_ORDER = 999_999_999_999;

/** Códigos dos erros de parse/validate (espelham os sentinelas do Go). */
export type TextKeyErrorCode =
  | 'prefix'
  | 'field-count'
  | 'field'
  | 'order'
  | 'hash'
  | 'locale'
  | 'pair';

/** Erro de chave `gtk1` inválida; `code` diz qual invariante falhou. */
export class TextKeyError extends Error {
  readonly code: TextKeyErrorCode;

  constructor(code: TextKeyErrorCode, detail: string) {
    super(`textkey: ${detail}`);
    this.name = 'TextKeyError';
    this.code = code;
  }
}

/** Lado do par de idiomas ocupado pelo locale da chave. */
export type TextKeySide = 'none' | 'source' | 'target';

/** Campos de uma chave `gtk1` já decodificados. */
export interface TextKey {
  title: string;
  version: string;
  platform: string;
  /** Vazio quando o jogo não tem parts (FFX). */
  part: string;
  /** Sempre canônico (ver `canonicalLocale`). */
  locale: string;
  path: string;
  /** Vazio quando não há variante (ex.: áudio no FF13). */
  variant: string;
  /** Ordem intrínseca da linha no escopo (0..999_999_999_999). */
  order: number;
  /** XXH64 do texto-fonte, 16 hex minúsculos. */
  xxh64: string;
  /** Chave crua intrínseca do arquivo (ID do ZTR, Name do FFX); pode vazio. */
  raw: string;
  /** Par de idiomas: os dois juntos ou nenhum. */
  src?: string;
  dst?: string;
}

// Aliases documentados com evidência no repositório (o mesmo mapa do Go em
// internal/shared/textkey/locale.go). Valores nunca são chaves do mapa.
const LOCALE_ALIASES: Readonly<Record<string, string>> = {
  en: 'us', // SourceAliases["us"] = {us, en}
  ja: 'jp', // SourceAliases["jp"] = {jp, ja}
  fra: 'fr', // SourceAliases["fr"] = {fr, fra}
  de: 'gr', // SourceAliases["gr"] = {gr, de}
  ita: 'it', // SourceAliases["it"] = {it, ita}
  es: 'sp', // SourceAliases["sp"] = {sp, es}
  zh: 'ch', // SourceAliases["ch"] = {ch, zh}
  ko: 'kr', // SourceAliases["kr"] = {kr, ko}
  'pt-br': 'br', // TargetAliases["br"] = {br, pt-BR}
};

/**
 * Normaliza um código de idioma para a forma canônica da chave: trim, caixa
 * baixa, `_` → `-` e os aliases documentados acima. Locale desconhecido é
 * preservado (só a normalização se aplica). Idempotente.
 */
export function canonicalLocale(locale: string): string {
  const normalized = locale.trim().toLowerCase().replaceAll('_', '-');
  return LOCALE_ALIASES[normalized] ?? normalized;
}

const HEX_DIGITS = '0123456789ABCDEF';
const UTF8_ENCODER = new TextEncoder();
const UTF8_DECODER = new TextDecoder('utf-8', { fatal: true });

/** Caractere de controle: C0 (U+0000–U+001F), DEL ou C1 (U+0080–U+009F). */
function isControlCodePoint(codePoint: number): boolean {
  return codePoint < 0x20 || codePoint === 0x7f || (codePoint >= 0x80 && codePoint <= 0x9f);
}

/** String JS sem surrogate solto (equivale a UTF-8 válido no contrato do Go). */
function isWellFormedUnicode(value: string): boolean {
  for (let i = 0; i < value.length; i++) {
    const code = value.charCodeAt(i);
    if (code >= 0xd800 && code <= 0xdbff) {
      const next = value.charCodeAt(i + 1);
      if (!(next >= 0xdc00 && next <= 0xdfff)) return false;
      i++;
    } else if (code >= 0xdc00 && code <= 0xdfff) {
      return false;
    }
  }
  return true;
}

function unhex(code: number): number | null {
  if (code >= 0x30 && code <= 0x39) return code - 0x30; // 0-9
  if (code >= 0x61 && code <= 0x66) return code - 0x61 + 10; // a-f
  if (code >= 0x41 && code <= 0x46) return code - 0x41 + 10; // A-F
  return null;
}

/** Codifica um campo na forma canônica (%25, %7C e %XX de controle). */
export function escapeTextKeyField(value: string): string {
  let out = '';
  for (const char of value) {
    const codePoint = char.codePointAt(0) ?? 0;
    if (char !== '%' && char !== '|' && !isControlCodePoint(codePoint)) {
      out += char;
      continue;
    }
    for (const byte of UTF8_ENCODER.encode(char)) {
      out += `%${HEX_DIGITS[byte >> 4]}${HEX_DIGITS[byte & 0x0f]}`;
    }
  }
  return out;
}

/**
 * Decodifica um campo: qualquer `%XX` vira o byte correspondente (aceito em
 * qualquer caixa); o resultado precisa ser UTF-8 válido. Controles crus são
 * aceitos na leitura e reescapados por `formatTextKey`.
 */
export function decodeTextKeyField(name: string, encoded: string): string {
  if (!isWellFormedUnicode(encoded)) {
    throw new TextKeyError('field', `${name} não é UTF-8 válido`);
  }
  const bytes: number[] = [];
  for (let i = 0; i < encoded.length; i++) {
    const char = encoded[i];
    if (char !== '%') {
      const codePoint = encoded.codePointAt(i) ?? 0;
      bytes.push(...UTF8_ENCODER.encode(String.fromCodePoint(codePoint)));
      if (codePoint > 0xffff) i++; // par surrogate já consumido
      continue;
    }
    if (i + 2 >= encoded.length) {
      throw new TextKeyError('field', `${name}: escape % incompleto em ${JSON.stringify(encoded)}`);
    }
    const hi = unhex(encoded.charCodeAt(i + 1));
    const lo = unhex(encoded.charCodeAt(i + 2));
    if (hi === null || lo === null) {
      throw new TextKeyError(
        'field',
        `${name}: escape inválido ${JSON.stringify(encoded.slice(i, i + 3))} em ${JSON.stringify(encoded)}`,
      );
    }
    bytes.push((hi << 4) | lo);
    i += 2;
  }
  try {
    return UTF8_DECODER.decode(Uint8Array.from(bytes));
  } catch {
    throw new TextKeyError('field', `${name} não é UTF-8 válido`);
  }
}

function validateField(name: string, value: string): void {
  if (!isWellFormedUnicode(value)) {
    throw new TextKeyError('field', `${name} não é UTF-8 válido`);
  }
}

function assertCanonicalLocale(name: string, locale: string): void {
  const canonical = canonicalLocale(locale);
  if (locale !== canonical) {
    throw new TextKeyError(
      'locale',
      `${name} ${JSON.stringify(locale)} não é canônico (use ${JSON.stringify(canonical)})`,
    );
  }
}

function parseOrder(value: string): number {
  if (!/^[0-9]{12}$/.test(value)) {
    throw new TextKeyError('order', `esperado 12 dígitos decimais, veio ${JSON.stringify(value)}`);
  }
  return Number(value);
}

function validateHash(value: string): void {
  if (!/^[0-9a-f]{16}$/.test(value)) {
    throw new TextKeyError('hash', `esperado 16 hex minúsculos, veio ${JSON.stringify(value)}`);
  }
}

/**
 * Confere os invariantes da forma canônica: campos UTF-8 válidos, locale (e
 * src/dst) já canonizados, order na faixa de 12 dígitos, xxh64 em 16 hex
 * minúsculos e par consistente (os dois juntos, `src != dst` e locale em
 * `{src, dst}`).
 */
export function validateTextKey(key: TextKey): void {
  validateField('title', key.title);
  validateField('version', key.version);
  validateField('platform', key.platform);
  validateField('part', key.part);
  validateField('locale', key.locale);
  validateField('path', key.path);
  validateField('variant', key.variant);
  validateField('raw', key.raw);
  if (key.src !== undefined) validateField('src', key.src);
  if (key.dst !== undefined) validateField('dst', key.dst);

  if (!Number.isInteger(key.order) || key.order < 0 || key.order > TEXTKEY_MAX_ORDER) {
    throw new TextKeyError('order', `order ${key.order} fora de 0..${TEXTKEY_MAX_ORDER}`);
  }
  validateHash(key.xxh64);
  assertCanonicalLocale('locale', key.locale);

  const hasSrc = key.src !== undefined;
  const hasDst = key.dst !== undefined;
  if (!hasSrc && !hasDst) return;
  if (!hasSrc || !hasDst) {
    throw new TextKeyError('pair', 'src e dst devem vir juntos');
  }
  const src = key.src as string;
  const dst = key.dst as string;
  assertCanonicalLocale('src', src);
  assertCanonicalLocale('dst', dst);
  if (src === dst) {
    throw new TextKeyError('pair', `src e dst iguais (${JSON.stringify(src)})`);
  }
  if (key.locale !== src && key.locale !== dst) {
    throw new TextKeyError(
      'pair',
      `locale ${JSON.stringify(key.locale)} não é src nem dst (${JSON.stringify(src)}, ${JSON.stringify(dst)})`,
    );
  }
}

/**
 * Lê a forma textual `gtk1`. É estrito: exige prefixo e contagem exatos (11 ou
 * 13 segmentos), order/xxh64 na forma canônica e par completo e consistente;
 * o locale é canonizado e os escapes são reescritos na forma canônica por
 * `formatTextKey`.
 */
export function parseTextKey(value: string): TextKey {
  const parts = value.split(TEXTKEY_SEPARATOR);
  if (parts[0] !== TEXTKEY_PREFIX) {
    throw new TextKeyError(
      'prefix',
      `esperado ${JSON.stringify(TEXTKEY_PREFIX)}, veio ${JSON.stringify(parts[0])}`,
    );
  }
  if (parts.length !== TEXTKEY_BASE_SEGMENTS && parts.length !== TEXTKEY_PAIR_SEGMENTS) {
    throw new TextKeyError(
      'field-count',
      `esperado ${TEXTKEY_BASE_SEGMENTS} ou ${TEXTKEY_PAIR_SEGMENTS} campos, veio ${parts.length}`,
    );
  }

  const key: TextKey = {
    title: decodeTextKeyField('title', parts[1]),
    version: decodeTextKeyField('version', parts[2]),
    platform: decodeTextKeyField('platform', parts[3]),
    part: decodeTextKeyField('part', parts[4]),
    locale: canonicalLocale(decodeTextKeyField('locale', parts[5])),
    path: decodeTextKeyField('path', parts[6]),
    variant: decodeTextKeyField('variant', parts[7]),
    order: parseOrder(parts[8]),
    xxh64: parts[9],
    raw: decodeTextKeyField('raw', parts[10]),
  };
  validateHash(key.xxh64);

  if (parts.length === TEXTKEY_PAIR_SEGMENTS) {
    const srcEncoded = parts[11];
    const dstEncoded = parts[12];
    if (!srcEncoded.startsWith('src=')) {
      throw new TextKeyError(
        'pair',
        `sufixo 1 deve ser src=<locale>, veio ${JSON.stringify(srcEncoded)}`,
      );
    }
    if (!dstEncoded.startsWith('dst=')) {
      throw new TextKeyError(
        'pair',
        `sufixo 2 deve ser dst=<locale>, veio ${JSON.stringify(dstEncoded)}`,
      );
    }
    key.src = canonicalLocale(decodeTextKeyField('src', srcEncoded.slice(4)));
    key.dst = canonicalLocale(decodeTextKeyField('dst', dstEncoded.slice(4)));
  }

  validateTextKey(key);
  return key;
}

/**
 * Forma canônica da chave: campos vazios preservados (inclusive terminações
 * `|`), order com 12 dígitos e escapes canônicos. Chaves inválidas também são
 * representadas (o resultado não precisa ser parseável).
 */
export function formatTextKey(key: TextKey): string {
  const parts = [
    TEXTKEY_PREFIX,
    escapeTextKeyField(key.title),
    escapeTextKeyField(key.version),
    escapeTextKeyField(key.platform),
    escapeTextKeyField(key.part),
    escapeTextKeyField(key.locale),
    escapeTextKeyField(key.path),
    escapeTextKeyField(key.variant),
    String(key.order).padStart(TEXTKEY_ORDER_WIDTH, '0'),
    key.xxh64,
    escapeTextKeyField(key.raw),
  ];
  if (key.src !== undefined) parts.push(`src=${escapeTextKeyField(key.src)}`);
  if (key.dst !== undefined) parts.push(`dst=${escapeTextKeyField(key.dst)}`);
  return parts.join(TEXTKEY_SEPARATOR);
}

/**
 * Promove a tradução do par: a chave target vira a nova fonte. O locale volta
 * ao source, `src`/`dst` somem (forma base de 11 segmentos) e o `xxh64` é
 * preservado — source e target compartilham o mesmo hash de conteúdo, então a
 * identidade do source não muda e o target passa a referenciar o mesmo
 * conteúdo promovido. Chave sem par (já base) ou no lado source não tem
 * tradução a promover: devolve null.
 */
export function promoteTextKey(key: TextKey): TextKey | null {
  const { src, dst, ...base } = key;
  if (src === undefined || dst === undefined) return null;
  if (key.locale !== dst) return null;
  return { ...base, locale: src };
}

/** Lado do par ocupado por `locale` (`none` sem par ou fora dele). */
export function textKeySide(key: Pick<TextKey, 'locale' | 'src' | 'dst'>): TextKeySide {
  if (key.src === undefined || key.dst === undefined) return 'none';
  if (key.locale === key.src) return 'source';
  if (key.locale === key.dst) return 'target';
  return 'none';
}

/**
 * Forma curta para exibição (badge): título, plataforma, part (quando houver),
 * locale e o lado do par. Ex.: `FF13 · ps3 · part1 · us · src`.
 */
export function textKeyShortLabel(key: TextKey): string {
  const side = textKeySide(key);
  const scope = [key.title, key.platform];
  if (key.part !== '') scope.push(key.part);
  scope.push(key.locale);
  if (side !== 'none') scope.push(side === 'source' ? 'src' : 'dst');
  return scope.join(' · ');
}

/** `parseTextKey` sem lançar: null quando não é uma chave gtk1 válida. */
export function tryParseTextKey(value: string | null | undefined): TextKey | null {
  // Fast path: a maioria das rows legadas nem começa com o prefixo.
  if (!value || !value.startsWith(`${TEXTKEY_PREFIX}${TEXTKEY_SEPARATOR}`)) return null;
  try {
    return parseTextKey(value);
  } catch {
    return null;
  }
}

/** A string é uma chave gtk1 válida? (parse estrito, sem lançar) */
export function isTextKey(value: string | null | undefined): boolean {
  return tryParseTextKey(value) !== null;
}
