import * as dto from '@ff-resources/ui/dto';
import { describe, expect, it } from 'vitest';
import { editDraft, rowKey } from './edit-draft';

/** Entrada do dicionário (chunk_07) com uma linha casada e uma órfã. */
function macroEntry(): dto.FileEntry {
  return dto.fileEntry({
    metadata: dto.metadata({
      key: 'ffx2/menu/macrodic.dcp',
      id: 'chunk_07',
      row_count: 2,
    }),
    rows: [
      dto.textRow({ index: 109, name: 'name', text: { us: 'Zanarkand Abes' } }),
      dto.textRow({
        index: 109,
        name: 'name_simplified',
        text: { us: 'anarkand Abes' },
        missingInOriginal: true,
      }),
    ] as unknown as dto.TextRow[],
  });
}

const len = (entry: dto.FileEntry) => entry.rows.filter((r) => r.name === 'name_simplified').length;

describe('editDraft.deleteRow (linha órfã)', () => {
  it('marca a órfã no rascunho, some do payload e mantém a linha do original', () => {
    editDraft.clearAll();
    editDraft.setBase('ffx2', 'macro', 'chunk_07', macroEntry());

    const row = macroEntry().rows[1];
    expect(editDraft.deleteRow('ffx2', 'macro', 'chunk_07', row, '')).toBe(true);

    const payload = editDraft.buildCollection('ffx2', 'macro');
    expect(payload.chunk_07, 'entrada entra no lote mesmo sem edição de texto').toBeTruthy();
    expect(len(payload.chunk_07), 'a órfã não vai para o save').toBe(0);
    expect(payload.chunk_07.rows.length).toBe(1);
    expect(editDraft.isRowDeleted('ffx2', 'macro', 'chunk_07', row, '')).toBe(true);
    editDraft.clearAll();
  });

  it('recusa excluir linha que existe no original (guarda)', () => {
    editDraft.clearAll();
    editDraft.setBase('ffx2', 'macro', 'chunk_07', macroEntry());
    const matched = macroEntry().rows[0];
    expect(editDraft.deleteRow('ffx2', 'macro', 'chunk_07', matched, '')).toBe(false);
    expect(editDraft.isRowDeleted('ffx2', 'macro', 'chunk_07', matched, '')).toBe(false);
    editDraft.clearAll();
  });

  it('orphanRows lista as órfãs com arquivo, bloco e texto', () => {
    editDraft.clearAll();
    editDraft.setBase('ffx2', 'macro', 'chunk_07', macroEntry());
    // Sem rascunho sujo, a prévia fica vazia.
    expect(editDraft.orphanRows('ffx2', 'macro')).toHaveLength(0);
    // Qualquer edição torna a entrada "suja" e a órfã entra na prévia.
    const matched = macroEntry().rows[0];
    editDraft.setCell('ffx2', 'macro', 'chunk_07', matched, 'us', 'Zanarkand Abes!');
    const rows = editDraft.orphanRows('ffx2', 'macro');
    expect(rows).toHaveLength(1);
    expect(rows[0].file).toContain('macrodic');
    expect(rows[0].block).toBe(7);
    expect(rows[0].index).toBe(109);
    expect(rows[0].text).toBe('anarkand Abes');
    editDraft.clearAll();
  });

  it('mantém a exclusão suja ao editar e reverter outra linha', () => {
    editDraft.clearAll();
    editDraft.setBase('ffx2', 'macro', 'chunk_07', macroEntry());
    const entry = macroEntry();
    expect(editDraft.deleteRow('ffx2', 'macro', 'chunk_07', entry.rows[1], '')).toBe(true);
    expect(editDraft.getSnapshot().hasDirty).toBe(true);

    editDraft.setCell('ffx2', 'macro', 'chunk_07', entry.rows[0], 'us', 'Texto temporário');
    editDraft.setCell('ffx2', 'macro', 'chunk_07', entry.rows[0], 'us', 'Zanarkand Abes');

    expect(editDraft.getSnapshot().hasDirty).toBe(true);
    expect(editDraft.isDirty('ffx2', 'macro', 'chunk_07', '')).toBe(true);
    expect(editDraft.buildCollection('ffx2', 'macro').chunk_07.rows).toHaveLength(1);
    editDraft.clearAll();
  });
});

// Mantém o rowKey exportado em uso (contrato compartilhado com o backend).
// No legado (sem gtk1) a identidade interna do rascunho continua posicional
// (mesma dos mapas de refs); a chave estável viaja no payload (teste abaixo).
it('rowKey é índice:nome no legado', () => {
  expect(rowKey({ index: 7, name: 'name' })).toBe('7:name');
  // Chave legada (SourceKey/ZTR ID) não é gtk1: não vira identidade.
  expect(rowKey({ index: 7, name: 'name', key: '188ddca878c0c739#0|name' })).toBe('7:name');
  expect(rowKey({ index: 7, name: 'name', key: '' })).toBe('7:name');
});

const GTK1 = 'gtk1|ff13|hd|ps3|part1|us|txtres/ev001||000000000003|0123456789abcdef|npc_01';

it('rowKey usa a chave gtk1 quando a row é v4', () => {
  expect(rowKey({ index: 3, name: 'npc_01', key: GTK1 })).toBe(GTK1);
});

it('rascunho endereça a row v4 pela gtk1 e resolve o alias legado do RefLink', () => {
  editDraft.clearAll();
  const entry = dto.fileEntry({
    metadata: dto.metadata({ key: 'part1/txtres/ev001', id: 'ev001' }),
    rows: [
      dto.textRow({
        index: 3,
        name: 'npc_01',
        key: GTK1,
        text: { us: 'Original' },
      }),
    ] as unknown as dto.TextRow[],
  });
  editDraft.setBase('ff13', 'events', 'ev001', entry);

  editDraft.setCell('ff13', 'events', 'ev001', entry.rows[0], 'us', 'Traduzido');
  expect(editDraft.editOf('ff13', 'events', 'ev001', entry.rows[0], 'us', '')).toBe('Traduzido');
  // RefLink ainda aponta a def por "index:name": o alias acha a edição gtk1.
  expect(editDraft.editTextOf('ff13', 'events', 'ev001', '3:npc_01', 'us', '')).toBe('Traduzido');
  expect(editDraft.editTextOf('ff13', 'events', 'ev001', '9:outra', 'us', '')).toBeUndefined();
  editDraft.clearAll();
});

it('o payload do save carrega a chave estável da row editada', () => {
  editDraft.clearAll();
  const entry = dto.fileEntry({
    metadata: dto.metadata({ key: 'ffx2/event/obj_ps3/ze/zev001/zev001.bin', id: 'zev001' }),
    rows: [
      dto.textRow({
        index: 3,
        key: '188ddca878c0c739#0',
        text: { us: 'Frase compartilhada entre eventos' },
      }),
    ] as unknown as dto.TextRow[],
  });
  editDraft.setBase('ffx2', 'events', 'zev001', entry);
  editDraft.setCell(
    'ffx2',
    'events',
    'zev001',
    entry.rows[0],
    'us',
    'Tradução da frase compartilhada',
  );

  const payload = editDraft.buildCollection('ffx2', 'events');
  expect(payload.zev001.rows).toHaveLength(1);
  expect(payload.zev001.rows[0].key).toBe('188ddca878c0c739#0');
  editDraft.clearAll();
});
