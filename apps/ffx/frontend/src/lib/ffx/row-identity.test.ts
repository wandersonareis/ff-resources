import * as dto from '@ff-resources/ui/dto';
import { describe, expect, it } from 'vitest';
import { rowKey } from '@/lib/ffx/edit-draft';
import {
  findRowByLegacyKey,
  legacyRowKey,
  promoteLocalesOf,
  refLinkOf,
  rowMatchesLegacyKey,
} from './row-identity';

// Chave gtk1 do export v4 do FFX: title/version ffx, plataforma steam, sem
// part, locale us, order de 12 dígitos e Name da row no campo raw.
const GTK1 = 'gtk1|ffx|ffx|steam||us|ffx/event/azit0000.bin||000000000003|0123456789abcdef|npc_01';

const v4Row = dto.textRow({ index: 3, name: 'npc_01', key: GTK1, text: { us: 'Olá' } });
// Chave legada (SourceKey do pristine): continua posicional.
const legacyRow = dto.textRow({ index: 7, name: 'name', key: '188ddca878c0c739#0|name' });

describe('rowKey', () => {
  it('prefere a identidade gtk1 da row v4 e cai no par posicional no legado', () => {
    expect(rowKey(v4Row)).toBe(GTK1);
    expect(rowKey(legacyRow)).toBe('7:name');
    expect(rowKey({ index: 1, name: 'x' })).toBe('1:x');
  });
});

describe('legacyRowKey', () => {
  it('é a coordenada Index:Name mesmo quando a row já é v4', () => {
    expect(legacyRowKey(v4Row)).toBe('3:npc_01');
    expect(legacyRowKey(legacyRow)).toBe('7:name');
    expect(legacyRowKey({ index: 2 })).toBe('2:');
  });
});

describe('refLinkOf', () => {
  const legacyLink = { text: 'def' };

  it('acha o RefLink pela chave posicional quando a row é v4 (mapa do backend)', () => {
    expect(refLinkOf({ '3:npc_01': legacyLink }, v4Row)).toBe(legacyLink);
  });

  it('prefere a chave gtk1 quando o mapa já vem por ela', () => {
    const gtkLink = { text: 'gtk' };
    expect(refLinkOf({ [GTK1]: gtkLink, '3:npc_01': legacyLink }, v4Row)).toBe(gtkLink);
  });

  it('row legada e row sem link continuam funcionando', () => {
    expect(refLinkOf({ '7:name': legacyLink }, legacyRow)).toBe(legacyLink);
    expect(refLinkOf({}, legacyRow)).toBeUndefined();
  });
});

describe('locator posicional da busca', () => {
  it('rowMatchesLegacyKey casa a row v4 pelo par Index + Name', () => {
    expect(rowMatchesLegacyKey(v4Row, '3:npc_01')).toBe(true);
    expect(rowMatchesLegacyKey(v4Row, '3:outro')).toBe(false);
    expect(rowMatchesLegacyKey(legacyRow, '7:name')).toBe(true);
  });

  it('findRowByLegacyKey devolve a row v4 para o foco da tabela', () => {
    expect(findRowByLegacyKey([legacyRow, v4Row], 3, 'npc_01')).toBe(v4Row);
    expect(findRowByLegacyKey([legacyRow], 3, 'npc_01')).toBeUndefined();
  });
});

describe('promoteLocalesOf', () => {
  it('usa o par src/dst declarado na chave gtk1', () => {
    const pairRow = dto.textRow({ index: 3, name: 'npc_01', key: `${GTK1}|src=us|dst=br` });
    expect(promoteLocalesOf(pairRow, 'us')).toEqual({ sourceLang: 'us', targetLang: 'br' });
  });

  it('sem par, os dois lados caem no slot único (promoção recusada)', () => {
    expect(promoteLocalesOf(v4Row, 'us')).toEqual({ sourceLang: 'us', targetLang: 'us' });
    expect(promoteLocalesOf(legacyRow, 'us')).toEqual({ sourceLang: 'us', targetLang: 'us' });
  });
});
