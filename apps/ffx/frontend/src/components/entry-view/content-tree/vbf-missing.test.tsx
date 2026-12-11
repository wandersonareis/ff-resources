import { render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

/**
 * Aviso do grupo de containers quando nenhuma raiz chegou. O texto segue a
 * plataforma: o Switch NÃO TEM executável — o campo guarda a pasta romfs do
 * dump, e é dela (ou do data/ dentro) que saem os .vbf. A copy do Steam
 * continua falando em FFX.exe/FFX-2.exe.
 */

const state = vi.hoisted(() => ({
  config: { platform: 'steam', gameExeLocation: '' },
}));

vi.mock('@tanstack/react-store', () => ({
  useSelector: (_store: unknown, selector: (s: unknown) => unknown) => selector(state.config),
}));
vi.mock('@/lib/ffx/config-store', () => ({ configStore: {} }));
vi.mock('@/lib/ffx/config-dialog-store', () => ({ openConfigDialog: vi.fn() }));

import { VbfMissing } from './vbf-missing';

describe('VbfMissing', () => {
  it('pede FFX.exe no Steam', () => {
    state.config = { platform: 'steam', gameExeLocation: '' };
    render(<VbfMissing />);
    expect(screen.getByRole('alert')).toBeTruthy();
    expect(screen.getByText(/FFX\.exe/)).toBeTruthy();
    expect(screen.queryByText(/romfs/i)).toBeNull();
  });

  it('pede a pasta romfs no Switch (não existe executável lá)', () => {
    state.config = { platform: 'nsw', gameExeLocation: '' };
    render(<VbfMissing />);
    expect(screen.getByRole('alert')).toBeTruthy();
    expect(screen.getByText(/romfs/i)).toBeTruthy();
    expect(screen.queryByText(/FFX\.exe/)).toBeNull();
  });

  it('com caminho preenchido, o Steam procura ao lado do executável', () => {
    state.config = { platform: 'steam', gameExeLocation: 'D:/jogo/FFX.exe' };
    render(<VbfMissing />);
    expect(screen.getByText(/ao lado do execut/i)).toBeTruthy();
  });

  it('com caminho preenchido, o Switch procura no romfs/data', () => {
    state.config = { platform: 'nsw', gameExeLocation: 'D:/dump/0100FE500D0CA000/romfs' };
    render(<VbfMissing />);
    expect(screen.getByText(/romfs/i)).toBeTruthy();
    expect(screen.queryByText(/execut/i)).toBeNull();
  });
});
