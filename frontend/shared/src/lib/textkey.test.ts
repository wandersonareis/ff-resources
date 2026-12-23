import { describe, expect, it } from 'vitest';
import {
  canonicalLocale,
  formatTextKey,
  isTextKey,
  parseTextKey,
  promoteTextKey,
  TEXTKEY_MAX_ORDER,
  TextKeyError,
  textKeyShortLabel,
  textKeySide,
  tryParseTextKey,
  validateTextKey,
} from './textkey';

const BASE =
  'gtk1|ffx|ffx|steam||us|ffx/event/obj_ps3/ev001/ev001.bin||000000000007|0123456789abcdef|ev001_name';
const PAIR =
  'gtk1|ff13|hd|ps3|part1|us|txtres/ev001||000000000042|fedcba9876543210|42|src=us|dst=br';

describe('parseTextKey / formatTextKey', () => {
  it('faz round-trip da forma base (campos vazios preservados)', () => {
    const key = parseTextKey(BASE);
    expect(key).toMatchObject({
      title: 'ffx',
      version: 'ffx',
      platform: 'steam',
      part: '',
      locale: 'us',
      path: 'ffx/event/obj_ps3/ev001/ev001.bin',
      variant: '',
      order: 7,
      xxh64: '0123456789abcdef',
      raw: 'ev001_name',
    });
    expect(key.src).toBeUndefined();
    expect(key.dst).toBeUndefined();
    expect(formatTextKey(key)).toBe(BASE);
  });

  it('faz round-trip do par src/dst', () => {
    const key = parseTextKey(PAIR);
    expect(key.src).toBe('us');
    expect(key.dst).toBe('br');
    expect(formatTextKey(key)).toBe(PAIR);
  });

  it('preserva raw vazio e a terminação "|"', () => {
    const raw = 'gtk1|FFX|ffx|ps4||us|path/a.bin||000000000000|0123456789abcdef|';
    expect(formatTextKey(parseTextKey(raw))).toBe(raw);
  });

  it('canoniza o locale (caixa, "_" e aliases) na leitura', () => {
    const key = parseTextKey(
      'gtk1|FFX|HD|ps3||PT-BR|path/x.bin||000000000001|0123456789abcdef|texto|src=US|dst=pt_br',
    );
    expect(key.locale).toBe('br');
    expect(key.src).toBe('us');
    expect(key.dst).toBe('br');
    expect(formatTextKey(key)).toBe(
      'gtk1|FFX|HD|ps3||br|path/x.bin||000000000001|0123456789abcdef|texto|src=us|dst=br',
    );
  });

  it('canonicalLocale é idempotente e preserva locale desconhecido', () => {
    for (const locale of ['en', 'ja', 'fra', 'de', 'ita', 'es', 'zh', 'ko', 'pt-BR', 'xx_YY']) {
      expect(canonicalLocale(canonicalLocale(locale))).toBe(canonicalLocale(locale));
    }
    expect(canonicalLocale('xx_YY')).toBe('xx-yy');
  });
});

describe('percent-encoding', () => {
  it('lê escapes em qualquer caixa e reescreve na forma canônica', () => {
    const key = parseTextKey('gtk1|t|v|p||us|a%7cb%25c%0ad||000000000001|0123456789abcdef|x');
    expect(key.path).toBe('a|b%c\nd');
    expect(formatTextKey(key)).toBe(
      'gtk1|t|v|p||us|a%7Cb%25c%0Ad||000000000001|0123456789abcdef|x',
    );
  });

  it('aceita controle cru na leitura e reescapa na escrita', () => {
    const key = parseTextKey('gtk1|t|v|p||us|pa\nth||000000000001|0123456789abcdef|ra\tw');
    expect(key.path).toBe('pa\nth');
    expect(key.raw).toBe('ra\tw');
    expect(formatTextKey(key)).toBe('gtk1|t|v|p||us|pa%0Ath||000000000001|0123456789abcdef|ra%09w');
  });

  it('mantém espaço, unicode imprimível e "/" legíveis', () => {
    const key = parseTextKey('gtk1|t|v|p||us|a b/ç/日本||000000000001|0123456789abcdef|x');
    expect(formatTextKey(key)).toBe('gtk1|t|v|p||us|a b/ç/日本||000000000001|0123456789abcdef|x');
  });
});

describe('validação estrita', () => {
  const invalid = (raw: string, code: TextKeyError['code']): void => {
    try {
      parseTextKey(raw);
      expect.fail(`deveria rejeitar: ${JSON.stringify(raw)}`);
    } catch (error) {
      expect(error).toBeInstanceOf(TextKeyError);
      expect((error as TextKeyError).code).toBe(code);
    }
  };

  it('rejeita prefixo e contagem errados', () => {
    invalid('gtk2|t|v|p||us|path||000000000001|0123456789abcdef|x', 'prefix');
    invalid('t|v|p||us|path||000000000001|0123456789abcdef|x', 'prefix');
    // 12 segmentos: nem base (11) nem par (13).
    invalid('gtk1|t|v|p||us|path||000000000001|0123456789abcdef|x|src=us', 'field-count');
  });

  it('rejeita order fora da forma canônica', () => {
    invalid('gtk1|t|v|p||us|path||00000000001|0123456789abcdef|x', 'order');
    invalid('gtk1|t|v|p||us|path||00000000000a|0123456789abcdef|x', 'order');
    expect(() =>
      parseTextKey('gtk1|t|v|p||us|path||999999999999|0123456789abcdef|x'),
    ).not.toThrow();
    expect(TEXTKEY_MAX_ORDER).toBe(999_999_999_999);
  });

  it('rejeita xxh64 fora da forma canônica', () => {
    invalid('gtk1|t|v|p||us|path||000000000001|0123456789abcde|x', 'hash');
    invalid('gtk1|t|v|p||us|path||000000000001|0123456789abcdeF|x', 'hash');
    invalid('gtk1|t|v|p||us|path||000000000001|0123456789abcdeg|x', 'hash');
  });

  it('rejeita par incompleto, invertido ou inconsistente', () => {
    // Meio par = 12 segmentos: a contagem já barra (como no Go).
    invalid('gtk1|t|v|p||us|path||000000000001|0123456789abcdef|x|src=us', 'field-count');
    invalid('gtk1|t|v|p||us|path||000000000001|0123456789abcdef|x|dst=br', 'field-count');
    invalid('gtk1|t|v|p||us|path||000000000001|0123456789abcdef|x|dst=br|src=us', 'pair');
    invalid('gtk1|t|v|p||us|path||000000000001|0123456789abcdef|x|src=us|dst=us', 'pair');
    invalid('gtk1|t|v|p||br|path||000000000001|0123456789abcdef|x|src=us|dst=jp', 'pair');
  });

  it('rejeita escapes incompletos/inválidos e UTF-8 inválido', () => {
    invalid('gtk1|t|v|p||us|path%||000000000001|0123456789abcdef|x', 'field');
    invalid('gtk1|t|v|p||us|path%ZZ||000000000001|0123456789abcdef|x', 'field');
    invalid('gtk1|t|v|p||us|path%FF||000000000001|0123456789abcdef|x', 'field');
    invalid('gtk1|t|v|p||us|pa\ud800th||000000000001|0123456789abcdef|x', 'field');
  });

  it('rejeita locale não canônico na chave montada à mão', () => {
    const key = parseTextKey(PAIR);
    // Parse canoniza o locale (US -> us), como no Go; Validate exige canônico.
    expect(parseTextKey(formatTextKey({ ...key, locale: 'US' })).locale).toBe('us');
    try {
      validateTextKey({ ...key, locale: 'US' });
      expect.fail('locale não canônico deveria falhar');
    } catch (error) {
      expect((error as TextKeyError).code).toBe('locale');
    }
  });
});

describe('side e forma curta', () => {
  it('deriva o lado do par', () => {
    expect(textKeySide(parseTextKey(BASE))).toBe('none');
    expect(textKeySide(parseTextKey(PAIR))).toBe('source');
    expect(
      textKeySide(
        parseTextKey(
          'gtk1|ff13|hd|ps3|part1|br|txtres/ev001||000000000042|fedcba9876543210|42|src=us|dst=br',
        ),
      ),
    ).toBe('target');
    // Chave inválida (locale fora do par): o side não inventa lado.
    expect(textKeySide({ locale: 'jp', src: 'us', dst: 'br' })).toBe('none');
  });

  it('monta a forma curta com título, plataforma, part, locale e lado', () => {
    expect(textKeyShortLabel(parseTextKey(BASE))).toBe('ffx · steam · us');
    expect(textKeyShortLabel(parseTextKey(PAIR))).toBe('ff13 · ps3 · part1 · us · src');
    expect(
      textKeyShortLabel(
        parseTextKey(
          'gtk1|ff13|hd|ps3|part1|br|txtres/ev001||000000000042|fedcba9876543210|42|src=us|dst=br',
        ),
      ),
    ).toBe('ff13 · ps3 · part1 · br · dst');
  });
});

describe('isTextKey / tryParseTextKey', () => {
  it('reconhece só chaves gtk1 válidas', () => {
    expect(isTextKey(BASE)).toBe(true);
    expect(isTextKey(PAIR)).toBe(true);
    expect(isTextKey('0a75a91375b27d44#1|ev001')).toBe(false);
    expect(isTextKey('gtk1|t')).toBe(false);
    expect(isTextKey('')).toBe(false);
    expect(isTextKey(null)).toBe(false);
    expect(tryParseTextKey(undefined)).toBeNull();
    expect(tryParseTextKey('  ')).toBeNull();
  });
});

describe('promoteTextKey', () => {
  it('promove a tradução: locale volta ao source, par some e o hash é preservado', () => {
    const target = parseTextKey(
      'gtk1|ff13|hd|ps3|part1|br|txtres/ev001||000000000042|fedcba9876543210|42|src=us|dst=br',
    );
    const promoted = promoteTextKey(target);
    expect(promoted).not.toBeNull();
    if (!promoted) throw new Error('promoteTextKey devolveu null para o target');
    const key = promoted;
    expect(key.locale).toBe('us');
    expect(key.src).toBeUndefined();
    expect(key.dst).toBeUndefined();
    // Hash de conteúdo preservado: o target referencia o mesmo conteúdo.
    expect(key.xxh64).toBe(target.xxh64);
    // Escopo/ordem/raw intactos e a forma textual volta aos 11 segmentos base.
    expect(key).toMatchObject({
      title: 'ff13',
      version: 'hd',
      platform: 'ps3',
      part: 'part1',
      path: 'txtres/ev001',
      order: 42,
      raw: '42',
    });
    const text = formatTextKey(key);
    expect(text.split('|')).toHaveLength(11);
    expect(parseTextKey(text)).toEqual(key);
  });

  it('não promove chave base nem o lado source (nada a promover)', () => {
    expect(promoteTextKey(parseTextKey(BASE))).toBeNull();
    expect(promoteTextKey(parseTextKey(PAIR))).toBeNull();
  });
});
