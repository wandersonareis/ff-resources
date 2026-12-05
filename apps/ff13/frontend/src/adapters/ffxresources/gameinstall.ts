// Adaptador FF13 do serviço de resolução de instalação.
//
// A detecção é silenciosa: o método de status devolve o estado por part e a
// aplicação manual só troca a raiz quando encontra um candidato válido.
import * as gi from '@/bindings/ffresources/apps/ff13/backend/service/gameinstallservice';

export interface PartRootStatus {
  part: string;
  root: string;
  configured: boolean;
  ok: boolean;
  resolved: boolean;
}

/** Espera a resolução da part (a aba ativa chama primeiro). */
export function EnsureGameRootResolved(part: string): Promise<void> {
  return gi.EnsureGameRootResolved(part) as Promise<void>;
}

/** Estado atual da part, sem disparar resolução. */
export function GameRootStatus(part: string): Promise<PartRootStatus> {
  return gi.GameRootStatus(part) as Promise<PartRootStatus>;
}

/** Detecta e aplica um caminho válido (manual, neutro). */
export function DetectAndApplyGameRoot(part: string): Promise<PartRootStatus> {
  return gi.DetectAndApplyGameRoot(part) as Promise<PartRootStatus>;
}
