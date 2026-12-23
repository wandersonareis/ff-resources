import * as dto from '@ff-resources/ui/dto';
import { describe, expect, it } from 'vitest';
import { legacyRowKey, refLinkOf, rowMatchesIdentity } from './row-identity';

const GTK1 = 'gtk1|ff13|hd|ps3|part1|us|txtres/ev001||000000000003|0123456789abcdef|npc_01';

describe('identidade da row (gtk1 × legado posicional)', () => {
  it('legacyRowKey é o par index:name dos RefLink', () => {
    expect(legacyRowKey({ index: 3, name: 'npc_01' })).toBe('3:npc_01');
    expect(legacyRowKey({ index: 4 })).toBe('4:');
  });

  it('rowMatchesIdentity compara index/name mesmo com gtk1 na row', () => {
    const row = dto.textRow({ index: 3, name: 'npc_01', key: GTK1 });
    expect(rowMatchesIdentity(row, 3, 'npc_01')).toBe(true);
    expect(rowMatchesIdentity(row, 3, 'outra')).toBe(false);
    expect(rowMatchesIdentity(row, 9, 'npc_01')).toBe(false);
    expect(rowMatchesIdentity(dto.textRow({ index: 2 }), 2)).toBe(true);
  });

  it('refLinkOf acha a ref pela identidade nova e pelo alias legado', () => {
    const row = dto.textRow({ index: 3, name: 'npc_01', key: GTK1 });
    const link = { text: 'Def' };
    expect(refLinkOf({ [GTK1]: link }, row)).toBe(link);
    expect(refLinkOf({ '3:npc_01': link }, row)).toBe(link);
    expect(refLinkOf({ '9:outra': link }, row)).toBeUndefined();
    expect(refLinkOf({}, row)).toBeUndefined();
  });
});
