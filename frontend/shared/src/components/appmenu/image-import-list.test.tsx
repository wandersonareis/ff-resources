import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type { PointedImageItem } from '../../api/GameApi';
import { ImageImportList } from './image-import-list';

const items: PointedImageItem[] = [
  {
    id: 'a',
    name: 'a.dds',
    size: 10,
    destBase: '/work/a',
    format: 'DXT5',
    width: 256,
    height: 256,
  },
  {
    id: 'b',
    name: 'b.dds',
    size: 20,
    destBase: '/work/b',
    format: 'DXT1',
    width: 128,
    height: 128,
  },
];

function renderList(matched: ReadonlySet<string>, activeId: string | null = null) {
  const onActivate = vi.fn();
  render(
    <ImageImportList
      items={items}
      activeId={activeId}
      matchedItemIds={matched}
      pairedNameOf={(id) => (matched.has(id) ? `${id}-par.dds` : null)}
      disabled={false}
      onActivate={onActivate}
    />,
  );
  return { onActivate };
}

describe('ImageImportList — destaque azul do par', () => {
  it('item com par válido fica azul selecionado (com o nome do DDS no título)', () => {
    renderList(new Set(['a']));

    const row = screen.getByText('a.dds').closest('li');
    expect(row?.className).toContain('bg-primary/20');
    const button = screen.getByRole('button', { name: 'Selecionar a.dds' });
    expect(button.getAttribute('title')).toContain('a-par.dds');
  });

  it('item sem par não fica azul', () => {
    renderList(new Set(['a']));

    const row = screen.getByText('b.dds').closest('li');
    expect(row?.className).not.toContain('bg-primary/20');
  });

  it('ativo sem par fica com o destaque neutro (bg-muted)', () => {
    renderList(new Set(), 'a');

    const row = screen.getByText('a.dds').closest('li');
    expect(row?.className).toContain('bg-muted');
    expect(row?.className).not.toContain('bg-primary/20');
  });

  it('rodapé conta os pares; busca filtra por nome', () => {
    renderList(new Set(['a']));
    expect(screen.getByText('1 de 2 com par')).toBeTruthy();

    fireEvent.change(screen.getByLabelText('Buscar imagem na lista'), {
      target: { value: 'b' },
    });
    expect(screen.queryByText('a.dds')).toBeNull();
    expect(screen.getByText('b.dds')).toBeTruthy();
  });

  it('clicar na linha ativa a imagem', () => {
    const { onActivate } = renderList(new Set());
    fireEvent.click(screen.getByRole('button', { name: 'Selecionar b.dds' }));
    expect(onActivate).toHaveBeenCalledWith('b');
  });

  it('a lista não tem botão de importar — só a seleção', () => {
    renderList(new Set(), 'a');
    expect(screen.queryByRole('button', { name: /Importar DDS/ })).toBeNull();
  });

  it('com ação em voo (diálogo aberto) a seleção desabilita', () => {
    render(
      <ImageImportList
        items={items}
        activeId="a"
        matchedItemIds={new Set()}
        pairedNameOf={() => null}
        disabled
        onActivate={vi.fn()}
      />,
    );
    expect(screen.getByRole('button', { name: 'Selecionar b.dds' })).toHaveProperty(
      'disabled',
      true,
    );
  });
});
