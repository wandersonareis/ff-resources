import { getCurrentApi, hasCurrentApi } from '../api/registry';

const recentErrors = new Map<string, number>();
let activeCleanup: (() => void) | null = null;

export function reportFrontendError(error: unknown, stage = 'window'): void {
  if (!hasCurrentApi()) return;
  const name = errorName(error);
  const stack = sanitizeStack(errorStack(error));
  const key = `${stage}:${name}:${stack}`;
  const now = Date.now();
  const previous = recentErrors.get(key);
  if (previous !== undefined && now - previous < 5_000) return;
  recentErrors.set(key, now);
  if (recentErrors.size > 100) {
    const oldest = recentErrors.keys().next().value as string | undefined;
    if (oldest !== undefined) recentErrors.delete(oldest);
  }
  try {
    getCurrentApi()
      .writeLog('error', 'Erro não tratado no frontend', {
        event: 'frontend.error',
        error_name: name,
        stack,
        stage,
      })
      .catch(() => undefined);
  } catch {
    return;
  }
}

export function installFrontendObservability(): () => void {
  activeCleanup?.();
  if (typeof window === 'undefined') return () => undefined;
  const onError = (event: ErrorEvent) => reportFrontendError(event.error, 'window');
  const onRejection = (event: PromiseRejectionEvent) =>
    reportFrontendError(event.reason, 'unhandled_rejection');
  window.addEventListener('error', onError);
  window.addEventListener('unhandledrejection', onRejection);
  const cleanup = () => {
    window.removeEventListener('error', onError);
    window.removeEventListener('unhandledrejection', onRejection);
    if (activeCleanup === cleanup) activeCleanup = null;
  };
  activeCleanup = cleanup;
  return cleanup;
}

function errorName(error: unknown): string {
  if (error instanceof Error && error.name) return error.name.slice(0, 80);
  if (error && typeof error === 'object' && 'name' in error) {
    const name = (error as { name?: unknown }).name;
    if (typeof name === 'string' && name) return name.slice(0, 80);
  }
  return 'UnknownError';
}

function errorStack(error: unknown): string {
  if (!(error instanceof Error) || !error.stack) return '';
  const lines = error.stack.split('\n');
  return lines.length > 1 ? lines.slice(1).join('\n') : lines[0];
}

function sanitizeStack(stack: string): string {
  return stack
    .replace(/(?:[A-Za-z]:[\\/]|\\\\|\/)(?:[^()\s]+[\\/])*[^()\s]+/g, (value) => {
      const normalized = value.replace(/\\/g, '/');
      return normalized.split('/').pop() || '<arquivo>';
    })
    .split('\n')
    .slice(0, 20)
    .join('\n')
    .slice(0, 4000);
}
