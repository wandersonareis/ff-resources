import { toast } from 'sonner';
import { getCurrentApi, hasCurrentApi } from '../api/registry';

type SonnerMessage = Parameters<typeof toast>[0];
type SonnerData = Parameters<typeof toast>[1];

function logToBackend(level: string, kind: 'toast.error' | 'toast.warning'): void {
  if (!hasCurrentApi()) return;
  try {
    getCurrentApi()
      .writeLog(
        level,
        kind === 'toast.error' ? 'Erro exibido na interface' : 'Aviso exibido na interface',
        {
          event: 'ui.toast',
          kind,
          stage: 'toast',
        },
      )
      .catch(() => undefined);
  } catch {
    return;
  }
}

function neutralToast(message: SonnerMessage, data?: SonnerData) {
  return toast(message, data);
}

export const loggedToast = Object.assign(neutralToast, {
  error: (message: SonnerMessage, data?: SonnerData) => {
    logToBackend('error', 'toast.error');
    return toast.error(message, { duration: 20_000, ...data });
  },
  info: (message: SonnerMessage, data?: SonnerData) => toast.info(message, data),
  success: (message: SonnerMessage, data?: SonnerData) => toast.success(message, data),
  warning: (message: SonnerMessage, data?: SonnerData) => {
    logToBackend('warn', 'toast.warning');
    return toast.warning(message, data);
  },
  loading: (message: SonnerMessage, data?: SonnerData) => toast.loading(message, data),
  message: (message: SonnerMessage, data?: SonnerData) => toast.message(message, data),
});
