import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { GameApi } from '../api/GameApi';
import { setCurrentApi } from '../api/registry';
import { configDialogStore, openConfigDialog, setConfigDialogOpen } from './config-dialog-store';

/**
 * Testes do botão de Configurações nos DOIS hosts: no browser/server mode o
 * clique abre o modal Radix (estado do store); no desktop o mesmo clique tem
 * de pedir a janela filha "config" ao adapter — era o caminho que ficava sem
 * efeito e deixava o botão "morto" no app empacotado.
 *
 * O env real é usado (sem mockar ./env): o modo web é o window do jsdom (sem
 * chrome.webview) e o desktop é ligado com o sinal do WebView2, como no
 * log-window-store.test.
 */

const { openWindow, closeWindow, toastError } = vi.hoisted(() => ({
  openWindow: vi.fn(async (_name: string) => undefined),
  closeWindow: vi.fn(async (_name: string) => undefined),
  toastError: vi.fn(),
}));

const fakeApi = { openWindow, closeWindow } as unknown as GameApi;

vi.mock('./toast-logged', () => ({
  loggedToast: Object.assign(vi.fn(), {
    error: toastError,
    info: vi.fn(),
    success: vi.fn(),
    warning: vi.fn(),
    loading: vi.fn(),
    message: vi.fn(),
  }),
}));

/** Devolve o ambiente ao modo web (sem window) entre os testes. */
const hadWindow = 'window' in globalThis;
const realWindow = globalThis.window;

/** Liga o env real para o modo desktop (sinal do WebView2). */
function asDesktop(): void {
  (globalThis as { window?: unknown }).window = {
    chrome: { webview: { postMessage: () => undefined } },
  };
}

beforeEach(() => {
  setCurrentApi(fakeApi);
  setConfigDialogOpen(false);
  openWindow.mockClear();
  closeWindow.mockClear();
  toastError.mockClear();
});

afterEach(() => {
  if (hadWindow) {
    globalThis.window = realWindow;
  } else {
    delete (globalThis as { window?: unknown }).window;
  }
});

describe('web (modal): o clique abre o diálogo', () => {
  it('openConfigDialog marca o store sem abrir janela', () => {
    openConfigDialog();

    expect(configDialogStore.state.open).toBe(true);
    expect(openWindow).not.toHaveBeenCalled();
    expect(toastError).not.toHaveBeenCalled();
  });

  it('fechar o modal (onOpenChange) desmarca o store', () => {
    openConfigDialog();

    setConfigDialogOpen(false);

    expect(configDialogStore.state.open).toBe(false);
  });
});

describe('desktop (janela filha)', () => {
  it('openConfigDialog pede a janela "config" (não abre o modal)', () => {
    asDesktop();

    openConfigDialog();

    expect(openWindow).toHaveBeenCalledWith('config');
    expect(configDialogStore.state.open).toBe(false);
  });

  it('falha ao abrir mostra o erro e não abre o modal', async () => {
    asDesktop();
    openWindow.mockRejectedValueOnce(new Error('janela indisponível'));

    openConfigDialog();
    await new Promise((resolve) => setTimeout(resolve, 0));

    expect(configDialogStore.state.open).toBe(false);
    expect(toastError).toHaveBeenCalledWith('janela indisponível', {
      duration: 4000,
    });
  });
});
