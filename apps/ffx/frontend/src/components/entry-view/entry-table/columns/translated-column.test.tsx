import * as dto from '@ff-resources/ui/dto';
import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import type { ReactElement, ReactNode } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { EntryRow } from '@/lib/ffx/tree-data';
import type { EntryView } from '../../entry-view-store';
import { buildTranslatedColumn, type TranslatedColumnDeps } from './translated-column';

afterEach(cleanup);

const GTK1 = 'gtk1|ffx|ffx|steam||us|ffx/event/azit0000.bin||000000000003|0123456789abcdef|npc_01';

/** Renderiza a célula da coluna Traduzido para uma row, com deps mínimas. */
function renderCell(row: dto.TextRow, overrides: Partial<TranslatedColumnDeps> = {}): void {
  const column = buildTranslatedColumn({
    selectedEntry: null,
    version: 'ffx',
    drafts: {
      editOf: () => undefined,
      isDivergent: () => false,
    } as unknown as TranslatedColumnDeps['drafts'],
    actions: {} as EntryView['actions'],
    refLinks: {},
    textLoc: 'us',
    linkedValueOf: () => undefined,
    matchesByRow: new Map(),
    ...overrides,
  });
  const cell = column.cell as unknown as (info: unknown) => ReactNode;
  render(cell({ row: { original: row }, getValue: () => row.text?.us ?? '' }) as ReactElement);
}

describe('coluna Traduzido: identidade gtk1', () => {
  it('row v4 mostra o badge e guarda a chave completa no title', () => {
    renderCell(dto.textRow({ index: 3, name: 'npc_01', key: GTK1, text: { us: 'Olá' } }));
    expect(screen.getByTitle(GTK1)).toBeInTheDocument();
  });

  it('row legada não ganha badge', () => {
    renderCell(
      dto.textRow({
        index: 3,
        name: 'npc_01',
        key: '188ddca878c0c739#0|npc_01',
        text: { us: 'Olá' },
      }),
    );
    expect(screen.queryByTitle('188ddca878c0c739#0|npc_01')).toBeNull();
    expect(screen.getByText('Olá')).toBeInTheDocument();
  });

  it('row v4 resolve o link por Index:Name e pinta o texto da def', () => {
    renderCell(
      dto.textRow({ index: 3, name: 'npc_01', key: GTK1, text: { us: '$0123456789abcdef' } }),
      {
        refLinks: { '3:npc_01': { text: 'Texto da def' } },
        linkedValueOf: () => 'Texto da def',
      },
    );
    expect(screen.getByText('Texto da def')).toBeInTheDocument();
  });
});

describe('coluna Traduzido: container somente leitura, entrada editável', () => {
  const vbfEntry = (kind: EntryRow['kind']): EntryRow =>
    ({
      kind,
      id: 'azit0000',
      key: 'azit0000',
      label: 'azit0000',
      vbf: {
        root: 'C:/jogo/FFX_Data.vbf',
        path: 'ffx_ps2/ffx/master/new_uspc/event/azit0000.bin',
      },
    }) as EntryRow;

  it('entrada de texto do .vbf/PSARC abre o editor no clique da célula', () => {
    const openDialog = vi.fn();
    renderCell(dto.textRow({ index: 3, name: 'npc_01', key: 'azit0000', text: { us: 'Olá' } }), {
      selectedEntry: vbfEntry('events'),
      actions: { openDialog } as unknown as EntryView['actions'],
    });

    fireEvent.click(screen.getByText('Olá'));
    expect(openDialog).toHaveBeenCalledTimes(1);
  });

  it('kind não editável do container não recebe clique/editor', () => {
    const openDialog = vi.fn();
    renderCell(dto.textRow({ index: 3, name: 'npc_01', key: 'azit0000', text: { us: 'Olá' } }), {
      selectedEntry: vbfEntry('images'),
      actions: { openDialog } as unknown as EntryView['actions'],
    });

    fireEvent.click(screen.getByText('Olá'));
    expect(openDialog).not.toHaveBeenCalled();
  });
});
