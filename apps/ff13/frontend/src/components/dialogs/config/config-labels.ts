import { GAME_VERSIONS } from '@/lib/ffx/game-version';
import { loggedToast as toast } from '@/lib/ffx/toast-logged';

/**
 * Erros do seletor nativo: toast com cópia para o log (loggedToast.error
 * já escreve no log do backend via WriteLog — não emitir "Notify", que
 * circularia de volta ao ProgressNotifier).
 */
export function notify(error: unknown): void {
  const message = error instanceof Error ? error.message : String(error ?? 'Erro');
  toast.error(message, { duration: 4000 });
}

/** Nome de exibição da part nas mensagens de validação. */
export function partLabel(part: string): string {
  return GAME_VERSIONS.find((version) => version.id === part)?.label ?? part;
}
