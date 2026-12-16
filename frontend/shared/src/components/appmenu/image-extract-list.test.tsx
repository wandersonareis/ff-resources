import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type { PointedImageItem } from '../../api/GameApi';
import { ImageExtractList } from './image-extract-list';

const items: PointedImageItem[] = [
  { id: 'a', name: 'a.vtex', size: 10, destBase: '/work/a.vtex' },
  { id: 'b', name: 'b.vtex', size: 20, destBase: '/work/b.vtex' },
];

function renderList(selected: ReadonlySet<string>) {
  const onSelectAll = vi.fn();
  const onSelectNone = vi.fn();
  render(
    <ImageExtractList
      items={items}
      selected={selected}
      activeId="a"
      disabled={false}
      onToggle={() => {}}
      onActivate={() => {}}
      onSelectAll={onSelectAll}
      onSelectNone={onSelectNone}
    />,
  );
  return { onSelectAll, onSelectNone };
}

describe('ImageExtractList — cabeçalho tri-state', () => {
  it('sem botões Todas/Nenhuma; parcial fica indeterminado e clicar marca todas', () => {
    const { onSelectAll } = renderList(new Set(['a']));

    expect(screen.queryByRole('button', { name: 'Todas' })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Nenhuma' })).toBeNull();

    const header = screen.getByRole('checkbox', { name: 'Selecionar todas as imagens' });
    expect(header.getAttribute('aria-checked')).toBe('mixed');
    fireEvent.click(header);
    expect(onSelectAll).toHaveBeenCalledTimes(1);
  });

  it('todas marcadas: clicar desmarca todas', () => {
    const { onSelectNone } = renderList(new Set(['a', 'b']));

    const header = screen.getByRole('checkbox', { name: 'Selecionar todas as imagens' });
    expect(header.getAttribute('aria-checked')).toBe('true');
    fireEvent.click(header);
    expect(onSelectNone).toHaveBeenCalledTimes(1);
  });

  it('nenhuma marcada: clicar marca todas', () => {
    const { onSelectAll } = renderList(new Set());

    const header = screen.getByRole('checkbox', { name: 'Selecionar todas as imagens' });
    expect(header.getAttribute('aria-checked')).toBe('false');
    fireEvent.click(header);
    expect(onSelectAll).toHaveBeenCalledTimes(1);
  });
});
