import type { GameApi } from '@ff-resources/ui/api/GameApi';
import { setCurrentApi } from '@ff-resources/ui/api/registry';
import { installFrontendObservability } from '@ff-resources/ui/app/observability';
import { expect, it, vi } from 'vitest';

it('encaminha erros do frontend do FF13 sem conteúdo sensível', async () => {
  const writeLog = vi.fn(async () => undefined);
  setCurrentApi({ writeLog } as unknown as GameApi);
  const cleanup = installFrontendObservability();
  const error = new Error('texto sensível');
  error.stack = 'Error: texto sensível\n    at tela (F:\\jogo\\editor.ts:21:4)';
  window.dispatchEvent(new ErrorEvent('error', { error }));
  await Promise.resolve();
  expect(writeLog).toHaveBeenCalledTimes(1);
  const payload = JSON.stringify(writeLog.mock.calls);
  expect(payload).not.toContain('texto sensível');
  expect(payload).not.toContain('F:\\jogo');
  expect(payload).toContain('editor.ts:21:4');
  cleanup();
});
