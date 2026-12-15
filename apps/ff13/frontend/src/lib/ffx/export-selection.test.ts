import { describe, expect, it } from 'vitest';
import { exportSelection } from '@/lib/ffx/export-selection';

describe('export selection snapshot', () => {
  it('trocar o formato preserva a identidade de byKind', () => {
    const before = exportSelection.getSnapshot();
    const other = before.format === 'json' ? 'strings' : 'json';

    exportSelection.setFormat(other);
    const after = exportSelection.getSnapshot();

    expect(after.format).toBe(other);
    expect(after.byKind).toBe(before.byKind);
    expect(after.revision).toBeGreaterThan(before.revision);

    // Volta ao estado anterior para não vazar para os demais testes.
    exportSelection.setFormat(before.format);
    expect(exportSelection.getSnapshot().format).toBe(before.format);
  });

  it('marcar entradas reconstrói byKind (identidade nova)', () => {
    const before = exportSelection.getSnapshot();
    exportSelection.setMany('us', 'data', 'events', ['k'], true);
    const after = exportSelection.getSnapshot();
    expect(after.byKind).not.toBe(before.byKind);
    expect(after.byKind.get('us|data|events')).toEqual(['k']);

    exportSelection.setMany('us', 'data', 'events', ['k'], false);
    expect(exportSelection.getSnapshot().byKind.has('us|data|events')).toBe(false);
  });

  it('marca kinds diferentes numa ÚNICA notificação (grupo do filelist)', () => {
    const before = exportSelection.getSnapshot();
    const entries = [
      { kind: 'events' as const, id: 'a' },
      { kind: 'images' as const, id: 'b' },
    ];

    exportSelection.setManyByKind('us', 'filelist', entries, true);
    const after = exportSelection.getSnapshot();
    expect(after.revision).toBe(before.revision + 1);
    expect(after.byKind.get('us|filelist|events')).toEqual(['a']);
    expect(after.byKind.get('us|filelist|images')).toEqual(['b']);

    exportSelection.setManyByKind('us', 'filelist', entries, false);
    expect(exportSelection.getSnapshot().byKind.has('us|filelist|events')).toBe(false);
    expect(exportSelection.getSnapshot().byKind.has('us|filelist|images')).toBe(false);
  });

  it('fontes não se misturam: marcar numa árvore não vaza para a outra', () => {
    exportSelection.setMany('us', 'data', 'events', ['shared-id'], true, true);
    exportSelection.setMany('us', 'filelist', 'events', ['shared-id'], true);

    expect(exportSelection.idsOf('us', 'data', 'events')).toEqual(['shared-id']);
    expect(exportSelection.idsOf('us', 'filelist', 'events')).toEqual(['shared-id']);
    expect(exportSelection.completeOf('us', 'data', 'events')).toBe(true);
    expect(exportSelection.completeOf('us', 'filelist', 'events')).toBe(false);

    // Desmarcar na fonte apaga só o bucket dela (e o complete dela).
    exportSelection.setMany('us', 'data', 'events', ['shared-id'], false);
    expect(exportSelection.idsOf('us', 'data', 'events')).toEqual([]);
    expect(exportSelection.completeOf('us', 'data', 'events')).toBe(false);
    expect(exportSelection.idsOf('us', 'filelist', 'events')).toEqual(['shared-id']);

    exportSelection.setMany('us', 'filelist', 'events', ['shared-id'], false);
  });

  it('clear limpa a versão (ou só uma fonte) sem tocar nas outras', () => {
    exportSelection.setMany('us', 'data', 'events', ['d1'], true);
    exportSelection.setMany('us', 'filelist', 'events', ['f1'], true);
    exportSelection.setMany('eu', 'data', 'events', ['e1'], true);

    exportSelection.clear('us', 'data');
    expect(exportSelection.idsOf('us', 'data', 'events')).toEqual([]);
    expect(exportSelection.idsOf('us', 'filelist', 'events')).toEqual(['f1']);
    expect(exportSelection.idsOf('eu', 'data', 'events')).toEqual(['e1']);

    exportSelection.clear('us');
    expect(exportSelection.idsOf('us', 'filelist', 'events')).toEqual([]);
    expect(exportSelection.idsOf('eu', 'data', 'events')).toEqual(['e1']);

    exportSelection.setMany('eu', 'data', 'events', ['e1'], false);
  });
});
