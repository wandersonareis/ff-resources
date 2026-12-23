import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

vi.mock('@wailsio/runtime', () => ({
  Window: {
    IsMaximised: () => Promise.resolve(false),
    Close: () => Promise.resolve(),
    Minimise: () => Promise.resolve(),
    Maximise: () => Promise.resolve(),
    Restore: () => Promise.resolve(),
  },
}));

// As janelas que o host importa de imediato ficam fora do teste: só a
// entrada multi-export importa aqui.
vi.mock('@/components/window/config-window', () => ({ ConfigWindowContent: () => null }));
vi.mock('@/components/window/log-window', () => ({ LogWindowContent: () => null }));
vi.mock('@/components/appmenu/multi-export-window', () => ({
  MultiExportWindowContent: () => <div>conteúdo multi-export</div>,
}));

import { WindowHost } from './window-host';

afterEach(cleanup);

/**
 * O item do appmenu nativo abre a janela filha `/w/#multi-export`; o host é
 * quem mapeia o hash para o conteúdo. Aqui garantimos que a entrada existe e
 * monta o diálogo certo.
 */
describe('WindowHost · exportar multi-escopo', () => {
  it('abre o diálogo multi-export pelo hash do appmenu', async () => {
    window.location.hash = '#multi-export';
    render(<WindowHost />);

    expect(await screen.findByText('conteúdo multi-export')).toBeInTheDocument();
    expect(screen.getByText('Exportar multi-escopo')).toBeInTheDocument();
  });
});
