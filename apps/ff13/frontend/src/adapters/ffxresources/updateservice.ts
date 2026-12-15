// Adaptador FF13 do serviço de ATUALIZAÇÃO: delega para os bindings gerados
// do UpdateService (mesmo contrato do FFX).

import { Application } from '@wailsio/runtime';
import {
  CheckNow,
  CurrentVersion,
  Restart,
} from '@/bindings/ffresources/apps/ff13/backend/service/updateservice';

export { CheckNow, CurrentVersion, Restart };

/** Encerra o app (usado pelo fluxo de sair). */
export function QuitApp(): Promise<void> {
  return Application.Quit();
}
