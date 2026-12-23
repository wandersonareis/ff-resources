import * as dto from '@ff-resources/ui/dto';
import { describe, expect, it } from 'vitest';
import type { GameVersionId } from './game-version';
import { displayedTranslatedText, linkedValueOf, type TranslatedTextDeps } from './translated-text';

const GTK1 = 'gtk1|ffx|ffx|steam||us|ffx/event/azit0000.bin||000000000003|0123456789abcdef|npc_01';

const v4Row = dto.textRow({
  index: 3,
  name: 'npc_01',
  key: GTK1,
  text: { us: '$0123456789abcdef' },
});

const deps: TranslatedTextDeps = {
  version: 'ffx' as GameVersionId,
  entry: null,
  // O backend endereça as refs por Index:Name (dto.RowKey), não por gtk1.
  refLinks: { '3:npc_01': { text: 'Texto da def' } },
  textLoc: 'us',
};

describe('régua da coluna Traduzido com row v4', () => {
  it('resolve o RefLink da row gtk1 pelo alias posicional', () => {
    expect(linkedValueOf(v4Row, deps)).toBe('Texto da def');
    expect(displayedTranslatedText(v4Row, deps)).toBe('Texto da def');
  });

  it('row v4 sem link segue o texto do binário', () => {
    const row = dto.textRow({
      index: 9,
      name: 'outra',
      key: GTK1.replace('000000000003', '000000000009'),
      text: { us: 'Próprio' },
    });
    expect(linkedValueOf(row, deps)).toBeUndefined();
    expect(displayedTranslatedText(row, deps)).toBe('Próprio');
  });
});
