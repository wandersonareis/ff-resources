import { useEffect, useState } from 'react';
import { ValidateGameRoot } from '@/adapters/ffxresources/configservice';
import type { GameVersionId } from './game-version';

/**
 * "Inserir" grava no filelist do jogo: sem uma instalação configurada e
 * válida não há onde inserir. O backend falharia só no fim; este hook antecipa
 * o problema para o modal avisar/desabilitar a confirmação.
 *
 * Só consulta quando `enabled` (Inserir marcado). Instalação vazia ou falha de
 * binding não bloqueiam o fluxo: o erro real continua aparecendo ao aplicar.
 */
export interface InsertAvailability {
  available: boolean;
  reason: string;
}

export function useInsertAvailability(
  version: GameVersionId,
  enabled: boolean,
): InsertAvailability {
  const [state, setState] = useState<InsertAvailability>({ available: true, reason: '' });

  useEffect(() => {
    if (!enabled) {
      setState({ available: true, reason: '' });
      return;
    }
    let alive = true;
    void ValidateGameRoot(version)
      .then((result) => {
        if (!alive) return;
        const available = !result.configured || result.ok;
        setState({
          available,
          reason: available ? '' : (result.errors?.[0] ?? 'instalação do jogo inválida.'),
        });
      })
      .catch(() => {
        if (alive) setState({ available: true, reason: '' });
      });
    return () => {
      alive = false;
    };
  }, [version, enabled]);

  return state;
}
