import { Events } from '@wailsio/runtime';
import { reportFrontendError } from './observability';

export function sendErrorNotificationWithMessage(message: string): void {
  reportFrontendError(undefined, 'notification');
  Events.Emit('Notify', { severity: 'error', message });
}

export function sendErrorNotification(err: unknown): void {
  reportFrontendError(err, 'notification');
  Events.Emit('Notify', { severity: 'error', message: parseError(err) });
}

export function parseError(err: unknown): string {
  if (err instanceof Error) {
    return err.message;
  }
  return 'Erro desconhecido';
}
