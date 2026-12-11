import { act, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

/**
 * Botão "Empacotar PSARC…" da linha Exportar/Importar: só nas plataformas de
 * console e o cartão explicativo só abre depois do delay de hover (o padrão de
 * 450 ms evita abrir só de o ponteiro encostar).
 */

const state = vi.hoisted(() => ({
  config: {
    platform: 'ps3',
    psarcActive: true,
    psarcPath: 'D:\\dump\\FFX_Data_P1.psarc',
    psarcParts: 13,
    psarcEntries: 100,
  },
}));

vi.mock('@/lib/ffx/config-store', () => ({
  useAppConfig: () => state.config,
}));

vi.mock('@/components/dialogs/psarc-build-dialog', () => ({
  PsarcBuildDialog: ({ open }: { open: boolean }) =>
    open ? <div data-testid="psarc-dialog" /> : null,
}));

import { PsarcBuildButton } from './psarc-build-button';

// Radix Popper (HoverCardContent) observa o tamanho do conteúdo no browser;
// no jsdom o ResizeObserver não existe.
class ResizeObserverStub {
  observe(): void {}
  unobserve(): void {}
  disconnect(): void {}
}
globalThis.ResizeObserver ??= ResizeObserverStub as never;

const hint = /entradas intocadas são copiadas/i;

beforeEach(() => {
  state.config = {
    platform: 'ps3',
    psarcActive: true,
    psarcPath: 'D:\\dump\\FFX_Data_P1.psarc',
    psarcParts: 13,
    psarcEntries: 100,
  };
  vi.useFakeTimers();
});

afterEach(() => {
  vi.useRealTimers();
});

describe('PsarcBuildButton', () => {
  it('some no Steam', () => {
    state.config = { ...state.config, platform: 'steam' };
    render(<PsarcBuildButton />);
    expect(screen.queryByRole('button', { name: /Empacotar PSARC/i })).toBeNull();
  });

  it('aparece no PS3 e no PS4', () => {
    render(<PsarcBuildButton />);
    expect(screen.getByRole('button', { name: /Empacotar PSARC/i })).toBeTruthy();
    state.config = { ...state.config, platform: 'ps4' };
    render(<PsarcBuildButton />);
    expect(screen.getAllByRole('button', { name: /Empacotar PSARC/i }).length).toBe(2);
  });

  it('não abre o cartão antes do delay de hover', () => {
    render(<PsarcBuildButton hoverDelayMs={450} />);
    const button = screen.getByRole('button', { name: /Empacotar PSARC/i });

    fireEvent.pointerEnter(button);
    act(() => {
      vi.advanceTimersByTime(200);
    });
    expect(screen.queryByText(hint)).toBeNull();

    act(() => {
      vi.advanceTimersByTime(300);
    });
    expect(screen.getByText(hint)).toBeTruthy();
  });

  it('abre o diálogo ao clicar sem reabrir o cartão por cima', () => {
    render(<PsarcBuildButton />);
    const button = screen.getByRole('button', { name: /Empacotar PSARC/i });

    fireEvent.pointerEnter(button);
    fireEvent.click(button);
    act(() => {
      vi.advanceTimersByTime(1000);
    });

    expect(screen.getByTestId('psarc-dialog')).toBeTruthy();
    expect(screen.queryByText(hint)).toBeNull();
  });
});
