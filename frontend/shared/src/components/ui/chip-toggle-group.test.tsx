import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ChipToggleGroup } from './chip-toggle-group';

afterEach(cleanup);

const ITEMS = [
  { id: 'steam', label: 'Steam' },
  { id: 'ps3', label: 'PS3', disabled: true, title: 'fonte não configurada' },
];

describe('ChipToggleGroup', () => {
  it('alterna chips disponíveis e ignora os desativados', () => {
    const onToggle = vi.fn();
    render(
      <ChipToggleGroup
        legend="Plataformas"
        items={ITEMS}
        selected={new Set(['steam'])}
        onToggle={onToggle}
      />,
    );

    const steam = screen.getByRole('button', { name: 'Steam' });
    const ps3 = screen.getByRole('button', { name: 'PS3' });
    expect(steam).toHaveAttribute('aria-pressed', 'true');
    expect(steam).toBeEnabled();
    expect(ps3).toBeDisabled();
    expect(ps3).toHaveAttribute('title', 'fonte não configurada');

    fireEvent.click(steam);
    expect(onToggle).toHaveBeenCalledWith('steam');
    fireEvent.click(ps3);
    expect(onToggle).toHaveBeenCalledTimes(1);
  });

  it('desativa todos os chips quando o grupo está desativado', () => {
    render(
      <ChipToggleGroup
        legend="Plataformas"
        items={ITEMS}
        selected={new Set<string>()}
        disabled
        hint="Aguarde."
        onToggle={vi.fn()}
      />,
    );

    expect(screen.getByRole('button', { name: 'Steam' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'PS3' })).toBeDisabled();
    expect(screen.getByText('Aguarde.')).toBeInTheDocument();
  });
});
