import * as dto from '@ff-resources/ui/dto';
import { afterEach, describe, expect, it } from 'vitest';
import { editDraft } from '@/lib/ffx/edit-draft';
import type { EntryRow } from '@/lib/ffx/tree-data';
import {
  displayedTranslatedText,
  linkedValueOf,
  type TranslatedTextDeps,
  translatedEditTarget,
} from './translated-text';

const GTK1 = 'gtk1|ff13|hd|ps3|part1|us|txtres/ev001||000000000003|0123456789abcdef|npc_01';

const entry: EntryRow = {
  kind: 'events',
  id: 'ev001',
  key: 'ev001',
  label: 'ev001',
};

const deps = (overrides: Partial<TranslatedTextDeps> = {}): TranslatedTextDeps => ({
  version: 'ff13',
  entry,
  refLinks: {},
  textLoc: 'us',
  ...overrides,
});

afterEach(() => editDraft.clearAll());

describe('traduzido: row v4 (gtk1) com referências legadas', () => {
  it('acha o RefLink pelo alias index:name da row gtk1', () => {
    const row = dto.textRow({ index: 3, name: 'npc_01', key: GTK1 });
    const depsWithRef = deps({ refLinks: { '3:npc_01': { text: 'Texto da def' } } });
    expect(linkedValueOf(row, depsWithRef)).toBe('Texto da def');
  });

  it('exibe o rascunho da row gtk1 aberta', () => {
    const row = dto.textRow({ index: 3, name: 'npc_01', key: GTK1, text: { us: 'Original' } });
    editDraft.setBase(
      'ff13',
      'events',
      'ev001',
      dto.fileEntry({ metadata: dto.metadata({ key: 'part1/ev001', id: 'ev001' }), rows: [row] }),
    );
    editDraft.setCell('ff13', 'events', 'ev001', row, 'us', 'Traduzido');
    expect(displayedTranslatedText(row, deps())).toBe('Traduzido');
  });

  it('roteia a edição da ref legada para a def, mesmo com a row gtk1', () => {
    const row = dto.textRow({ index: 3, name: 'npc_01', key: GTK1 });
    const target = translatedEditTarget(
      row,
      deps({
        refLinks: {
          '3:npc_01': { text: 'Def', sourceId: 'ev002', sourceIndex: 8, sourceName: 'npc_02' },
        },
      }),
    );
    expect(target).not.toBeNull();
    expect(target?.id).toBe('ev002');
    expect(target?.row.index).toBe(8);
    expect(target?.row.name).toBe('npc_02');
    expect(target?.lang).toBe('us');
  });
});
