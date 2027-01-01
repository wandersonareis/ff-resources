import { describe, expect, it } from 'vitest';
import type { EntryRow } from '@/lib/ffx/tree-data';
import { isContainerEntryReadOnly, isEditableContainerKind } from './vbf-editability';

function entry(overrides: Partial<EntryRow> & { kind: EntryRow['kind'] }): EntryRow {
  return { id: 'azit0000', key: 'azit0000', label: 'azit0000', ...overrides };
}

describe('edição de entrada de container (.vbf/PSARC)', () => {
  it('entrada da árvore data/ nunca é somente leitura', () => {
    expect(isContainerEntryReadOnly(entry({ kind: 'events' }))).toBe(false);
    expect(isContainerEntryReadOnly(entry({ kind: 'images' }))).toBe(false);
  });

  it('entrada de texto do container é editável (o container é que é somente leitura)', () => {
    const vbf = {
      root: 'C:/jogo/FFX_Data.vbf',
      path: 'ffx_ps2/ffx/master/new_uspc/event/azit0000.bin',
    };
    for (const kind of [
      'events',
      'battletext',
      'cloud',
      'tutorial',
      'menumain',
      'help',
      'macro',
      'objects',
      'lockit',
    ] as const) {
      expect(isEditableContainerKind(kind)).toBe(true);
      expect(isContainerEntryReadOnly(entry({ kind, vbf }))).toBe(false);
    }
  });

  it('kind fora da lista continua bloqueado no container (ex.: imagens)', () => {
    const vbf = { root: 'C:/jogo/FFX_Data.vbf', path: 'ffx_data/gamedata/ps3data/x.dds.phyre' };
    expect(isEditableContainerKind('images')).toBe(false);
    expect(isContainerEntryReadOnly(entry({ kind: 'images', vbf }))).toBe(true);
  });
});
