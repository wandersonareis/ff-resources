import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { ExportLangsMenu } from './export-langs-menu';

const available = [
  { code: 'de', name: 'German' },
  { code: 'fr', name: 'French' },
  { code: 'us', name: 'English' },
];

function openMenu(trigger: HTMLElement): void {
  fireEvent.pointerDown(trigger, { button: 0, ctrlKey: false });
  fireEvent.click(trigger);
}

describe('ExportLangsMenu', () => {
  it('mostra "Todos" quando todos os extras estão marcados e dispara onToggle', async () => {
    const onToggle = vi.fn();
    render(
      <ExportLangsMenu
        available={available}
        checked={new Set(['de', 'fr'])}
        defaultLang="us"
        onToggle={onToggle}
      />,
    );

    openMenu(screen.getByRole('button', { name: 'Idiomas: Todos' }));

    expect(await screen.findByText('English')).toBeInTheDocument();
    fireEvent.click(screen.getByRole('menuitemcheckbox', { name: /French/ }));
    expect(onToggle).toHaveBeenCalledWith('fr');
  });

  it('resume a seleção parcial como "us + N"', () => {
    render(
      <ExportLangsMenu
        available={available}
        checked={new Set(['fr'])}
        defaultLang="us"
        onToggle={() => {}}
      />,
    );

    expect(screen.getByRole('button', { name: 'Idiomas: us + 1' })).toBeInTheDocument();
  });

  it('mostra "us" quando nenhum extra está marcado e marca os extras conforme checked', async () => {
    render(
      <ExportLangsMenu
        available={available}
        checked={new Set()}
        defaultLang="us"
        onToggle={() => {}}
      />,
    );
    openMenu(screen.getByRole('button', { name: 'Idiomas: us' }));
    expect(await screen.findByRole('menuitemcheckbox', { name: /French/ })).toHaveAttribute(
      'aria-checked',
      'false',
    );
  });
});
