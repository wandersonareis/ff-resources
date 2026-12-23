import * as dto from '@ff-resources/ui/dto';
import { describe, expect, it } from 'vitest';
import { editDraft } from './edit-draft';

/** Chave gtk1 do par source/target: locale us, tradução br. */
const KEY =
  'gtk1|ff13|hd|ps3|part1|us|txtres/ev001||000000000042|0123456789abcdef|npc_01|src=us|dst=br';

function pairEntry(text: Record<string, string>): dto.FileEntry {
  return dto.fileEntry({
    metadata: dto.metadata({ key: 'part1/txtres/ev001', id: 'ev001' }),
    rows: [
      dto.textRow({
        index: 3,
        key: KEY,
        name: 'npc_01',
        hash: { us: '0123456789abcdef', br: 'fedcba9876543210' },
        text,
      }),
    ] as unknown as dto.TextRow[],
  });
}

describe('editDraft.promoteTranslation', () => {
  it('promove target → source no rascunho e limpa o target', () => {
    editDraft.clearAll();
    const entry = pairEntry({ us: 'Hello', br: 'Olá' });
    editDraft.setBase('ff13', 'events', 'ev001', entry);
    const row = entry.rows[0];

    expect(editDraft.promoteTranslation('ff13', 'events', 'ev001', row, 'us', 'br', '')).toBe(true);
    expect(editDraft.editOf('ff13', 'events', 'ev001', row, 'us', '')).toBe('Olá');
    expect(editDraft.editOf('ff13', 'events', 'ev001', row, 'br', '')).toBe('');

    const payload = editDraft.buildCollection('ff13', 'events').ev001;
    expect(payload.rows[0].text.us).toBe('Olá');
    expect(payload.rows[0].text.br).toBe('');
    // Identidade e hash canônicos preservados: só os textos dos slots mudam.
    expect(payload.rows[0].key).toBe(KEY);
    expect(payload.rows[0].hash).toEqual({ us: '0123456789abcdef', br: 'fedcba9876543210' });
    editDraft.clearAll();
  });

  it('promove a edição do target já feita no rascunho (não o texto salvo)', () => {
    editDraft.clearAll();
    const entry = pairEntry({ us: 'Hello', br: 'Olá' });
    editDraft.setBase('ff13', 'events', 'ev001', entry);
    const row = entry.rows[0];
    editDraft.setCell('ff13', 'events', 'ev001', row, 'br', 'Olá editado');

    expect(editDraft.promoteTranslation('ff13', 'events', 'ev001', row, 'us', 'br', '')).toBe(true);
    expect(editDraft.editOf('ff13', 'events', 'ev001', row, 'us', '')).toBe('Olá editado');
    expect(editDraft.editOf('ff13', 'events', 'ev001', row, 'br', '')).toBe('');
    editDraft.clearAll();
  });

  it('sem target não promove e não suja o rascunho', () => {
    editDraft.clearAll();
    const entry = pairEntry({ us: 'Hello' });
    editDraft.setBase('ff13', 'events', 'ev001', entry);
    const row = entry.rows[0];

    expect(editDraft.promoteTranslation('ff13', 'events', 'ev001', row, 'us', 'br', '')).toBe(
      false,
    );
    expect(editDraft.isDirty('ff13', 'events', 'ev001', '')).toBe(false);
    expect(editDraft.editOf('ff13', 'events', 'ev001', row, 'us', '')).toBeUndefined();
    editDraft.clearAll();
  });

  it('recusa source e target no mesmo slot', () => {
    editDraft.clearAll();
    const entry = pairEntry({ us: 'Hello' });
    editDraft.setBase('ff13', 'events', 'ev001', entry);
    const row = entry.rows[0];

    expect(editDraft.promoteTranslation('ff13', 'events', 'ev001', row, 'us', 'us', '')).toBe(
      false,
    );
    expect(editDraft.isDirty('ff13', 'events', 'ev001', '')).toBe(false);
    editDraft.clearAll();
  });
});
