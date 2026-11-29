import type { GameApi } from '@ff-resources/ui/api/GameApi';
import { setCurrentApi } from '@ff-resources/ui/api/registry';
import {
  installFrontendObservability,
  reportFrontendError,
} from '@ff-resources/ui/app/observability';
import { afterEach, describe, expect, it, vi } from 'vitest';

const writeLog = vi.fn(async () => undefined);

function errorWithStack(message: string, line = 12): Error {
  const error = new Error(message);
  error.name = 'TypeError';
  error.stack = `TypeError: ${message}\n    at editor (C:\\app\\src\\editor.ts:${line}:3)`;
  return error;
}

afterEach(() => {
  writeLog.mockClear();
});

describe('observabilidade do frontend', () => {
  it('captura erro e rejeição sem mensagem ou caminho bruto', async () => {
    setCurrentApi({ writeLog } as unknown as GameApi);
    const cleanup = installFrontendObservability();
    const error = errorWithStack('segredo absoluto');
    window.dispatchEvent(new ErrorEvent('error', { error, message: error.message }));
    const rejection = new Event('unhandledrejection');
    Object.defineProperty(rejection, 'reason', { value: 'conteúdo sensível' });
    window.dispatchEvent(rejection);
    await Promise.resolve();
    await Promise.resolve();

    expect(writeLog).toHaveBeenCalledTimes(2);
    const payload = JSON.stringify(writeLog.mock.calls);
    expect(payload).not.toContain('segredo absoluto');
    expect(payload).not.toContain('conteúdo sensível');
    expect(payload).not.toContain('C:\\app');
    expect(payload).toContain('frontend.error');
    expect(payload).toContain('editor.ts:12:3');
    cleanup();
  });

  it('deduplica o mesmo erro e remove os listeners no cleanup', async () => {
    setCurrentApi({ writeLog } as unknown as GameApi);
    const cleanup = installFrontendObservability();
    const error = errorWithStack('mesmo erro', 13);
    window.dispatchEvent(new ErrorEvent('error', { error }));
    window.dispatchEvent(new ErrorEvent('error', { error }));
    await Promise.resolve();
    expect(writeLog).toHaveBeenCalledTimes(1);
    cleanup();
    window.dispatchEvent(new Event('error'));
    await Promise.resolve();
    expect(writeLog).toHaveBeenCalledTimes(1);
  });

  it('não propaga falhas da escrita de log', () => {
    setCurrentApi({
      writeLog: () => {
        throw new Error('falha de log');
      },
    } as unknown as GameApi);
    expect(() => reportFrontendError(new Error('qualquer'), 'throwing')).not.toThrow();
  });

  it('reportFrontendError ignora valores não tipados', async () => {
    setCurrentApi({ writeLog } as unknown as GameApi);
    reportFrontendError('mensagem que não deve ser logada');
    await Promise.resolve();
    expect(writeLog).toHaveBeenCalledTimes(1);
    const payload = JSON.stringify(writeLog.mock.calls);
    expect(payload).not.toContain('mensagem que não deve ser logada');
    expect(payload).toContain('UnknownError');
  });
});
