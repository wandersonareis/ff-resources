import type { GameApi } from '@ff-resources/ui/api/GameApi';
import { setCurrentApi } from '@ff-resources/ui/api/registry';
import { loggedToast } from '@ff-resources/ui/app/toast-logged';
import { beforeEach, describe, expect, it, vi } from 'vitest';

const mocks = vi.hoisted(() => ({
  toast: Object.assign(vi.fn(), {
    error: vi.fn(),
    info: vi.fn(),
    success: vi.fn(),
    warning: vi.fn(),
    loading: vi.fn(),
    message: vi.fn(),
  }),
}));

vi.mock('sonner', () => ({ toast: mocks.toast }));

const writeLog = vi.fn(async () => undefined);

beforeEach(() => {
  writeLog.mockClear();
  setCurrentApi({ writeLog } as unknown as GameApi);
});

describe('política de logs de toast', () => {
  it('não registra toasts informativos, sucesso ou loading', () => {
    loggedToast.info('info sensível');
    loggedToast.success('sucesso sensível');
    loggedToast.loading('carregando sensível');
    loggedToast('mensagem sensível');
    expect(writeLog).not.toHaveBeenCalled();
  });

  it('registra warn/error sem texto ou caminho da mensagem', async () => {
    loggedToast.error('falha sensível C:\\jogo\\texto.ztr');
    loggedToast.warning('aviso sensível D:\\jogo\\imagem.png');
    await Promise.resolve();
    expect(writeLog).toHaveBeenCalledTimes(2);
    const payload = JSON.stringify(writeLog.mock.calls);
    expect(payload).not.toContain('sensível');
    expect(payload).not.toContain('C:\\jogo');
    expect(payload).not.toContain('D:\\jogo');
    expect(payload).toContain('ui.toast');
    expect(payload).toContain('toast.error');
    expect(payload).toContain('toast.warning');
  });
});
