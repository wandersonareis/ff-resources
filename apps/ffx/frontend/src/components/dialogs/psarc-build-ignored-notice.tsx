'use client';

import { ListPsarcBuildIgnored } from '@/bindings/ffresources/apps/ffx/backend/service/psarcservice';
import { PsarcBuildFileListNotice } from '@/components/dialogs/psarc-build-file-list-notice';

/**
 * Caminhos do mods que não existem no PSARC nem soltos na árvore do jogo:
 * o jogo nunca os carrega (sobras de writers antigos, ex.:
 * new_chpc/cloudsave). A limpeza do mods remove esses fantasmas.
 */
export function PsarcBuildIgnoredNotice({ count }: { count: number }) {
  return (
    <PsarcBuildFileListNotice
      count={count}
      singular="arquivo do mods fica de fora"
      plural="arquivos do mods ficam de fora"
      description="Não existe no PSARC nem solto na árvore do jogo."
      load={() => ListPsarcBuildIgnored()}
    />
  );
}
