import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { GameApi } from '../api/GameApi';
import { setCurrentApi } from '../api/registry';
import { isDesktop } from './env';
import { logWindowStore, setLogWindowOpen, toggleLogWindow } from './log-window-store';

/**
 * Testes do checkbox "Logs" no HOST WEB (server mode / browser puro): com o
 * env real em modo web (sem window), o toggle NÃO pode abrir janela — o host
 * é o drawer (LogDrawer), que lê só o store. Para o caminho desktop, o MESMO
 * env real é ligado definindo um window de mentira
 * (chrome.webview.postMessage, o sinal do WebView2): o teste exercita a
 * detecção de verdade, sem mockar ./env.
 *
 * A superfície de plataforma do GameApi é substituída por um fake registrado
 * no registry (é o ponto de injeção do pacote compartilhado); o toast de erro
 * é mockado para as assertions de feedback.
 */

const { openWindow, closeWindow, toastError } = vi.hoisted(() => ({
  openWindow: vi.fn(async (_name: string) => undefined),
  closeWindow: vi.fn(async (_name: string) => undefined),
  toastError: vi.fn(),
}));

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

const fakeApi = { openWindow, closeWindow } as unknown as GameApi;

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
  setLogWindowOpen(false);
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

describe('env real (o anfitrião decide o host)', () => {
  it('no browser puro isDesktop é false — o host é o drawer', () => {
    expect(isDesktop()).toBe(false);
  });

  it('com chrome.webview.postMessage isDesktop é true — o host é a janela', () => {
    asDesktop();
    expect(isDesktop()).toBe(true);
  });
});

describe('web (drawer): o toggle só mexe no store', () => {
  it('marcar abre o drawer sem abrir janela', () => {
    toggleLogWindow(true);

    expect(logWindowStore.state.open).toBe(true);
    expect(openWindow).not.toHaveBeenCalled();
    expect(toastError).not.toHaveBeenCalled();
  });

  it('desmarcar fecha o drawer sem tocar no adapter', () => {
    setLogWindowOpen(true);

    toggleLogWindow(false);

    expect(logWindowStore.state.open).toBe(false);
    expect(closeWindow).not.toHaveBeenCalled();
  });
});

describe('espelho de estado (checkbox nunca mente)', () => {
  it('setLogWindowOpen alterna o estado lido pelo drawer', () => {
    setLogWindowOpen(true);
    expect(logWindowStore.state.open).toBe(true);
    setLogWindowOpen(false);
    expect(logWindowStore.state.open).toBe(false);
  });

  it('setLogWindowOpen repetido não notifica os assinantes de novo', () => {
    let notified = 0;
    const sub = logWindowStore.subscribe(() => {
      notified += 1;
    });

    setLogWindowOpen(true);
    setLogWindowOpen(true);

    expect(notified).toBe(1);
    sub.unsubscribe();
  });
});

describe('desktop (janela lateral)', () => {
  it('marcar abre a janela filha "logs"', () => {
    asDesktop();

    toggleLogWindow(true);

    expect(openWindow).toHaveBeenCalledWith('logs');
    expect(logWindowStore.state.open).toBe(true);
  });

  it('desmarcar fecha a janela (o caminho de desfazer do X)', () => {
    asDesktop();
    setLogWindowOpen(true);

    toggleLogWindow(false);

    expect(closeWindow).toHaveBeenCalledWith('logs');
    expect(logWindowStore.state.open).toBe(false);
  });

  it('falha ao abrir desmarca de volta e mostra o erro', async () => {
    asDesktop();
    openWindow.mockRejectedValueOnce(new Error('janela indisponível'));

    toggleLogWindow(true);

    // O checkbox não fica marcado sem exibição atrás (o catch roda no
    // microtask seguinte — a promise rejeitada já está na fila).
    expect(logWindowStore.state.open).toBe(true);

    await new Promise((resolve) => setTimeout(resolve, 0));

    expect(logWindowStore.state.open).toBe(false);
    expect(toastError).toHaveBeenCalledWith('janela indisponível', {
      duration: 4000,
    });
  });

  it('falha ao fechar é silenciosa (o X da janela já pode tê-la fechado)', async () => {
    asDesktop();
    closeWindow.mockRejectedValueOnce(new Error('janela já fechada'));

    toggleLogWindow(false);
    await new Promise((resolve) => setTimeout(resolve, 0));

    expect(logWindowStore.state.open).toBe(false);
    expect(toastError).not.toHaveBeenCalled();
  });
});
