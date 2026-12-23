import * as dto from '@ff-resources/ui/dto';
import { render, screen } from '@testing-library/react';
import type { ReactNode } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { buildTranslatedColumn } from './translated-column';

const GTK1 = 'gtk1|ff13|hd|ps3|part1|us|txtres/ev001||000000000003|0123456789abcdef|npc_01';

/** Renderiza só a célula da coluna Traduzido para a row dada. */
function renderCell(row: dto.TextRow): ReturnType<typeof render> {
  const column = buildTranslatedColumn({
    selectedEntry: null,
    version: 'ff13',
    drafts: { editOf: () => undefined, isDivergent: () => false } as never,
    actions: { openDialog: vi.fn(), openLinked: vi.fn(), revertToOriginal: vi.fn() } as never,
    refLinks: {},
    textLoc: 'us',
    linkedValueOf: () => undefined,
    matchesByRow: new Map(),
  });
  const cell = (column as { cell?: (info: unknown) => ReactNode }).cell;
  if (!cell) throw new Error('coluna sem cell');
  return render(cell({ row: { original: row }, getValue: () => row.text?.us ?? '' }) as ReactNode);
}

describe('coluna Traduzido: identidade da row', () => {
  it('mostra o badge gtk1 com a chave completa no tooltip', () => {
    renderCell(dto.textRow({ index: 3, name: 'npc_01', key: GTK1, text: { us: 'Hello' } }));
    const badge = screen.getByTitle(GTK1);
    expect(badge).toBeInTheDocument();
    // Forma curta: título, plataforma, part, locale e lado.
    expect(badge.textContent).toContain('ff13');
    expect(badge.textContent).toContain('ps3');
    expect(badge.textContent).toContain('part1');
    expect(badge.textContent).toContain('us');
  });

  it('não mostra badge em row legada (ZTR ID)', () => {
    renderCell(dto.textRow({ index: 3, name: '1234', key: '1234', text: { us: 'Hello' } }));
    expect(screen.queryByTitle('1234')).toBeNull();
    expect(screen.getByText('Hello')).toBeInTheDocument();
  });
});
