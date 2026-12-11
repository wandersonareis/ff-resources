'use client';

import { ListPsarcBuildLoose } from '@/bindings/ffresources/apps/ffx/backend/service/psarcservice';
import { PsarcBuildFileListNotice } from '@/components/dialogs/psarc-build-file-list-notice';

/**
 * Arquivos do mods que vivem FORA do PSARC (ex.: LocKit do PS3 no USRDIR).
 * O repack não os coloca dentro do archive: copia para ao lado do conjunto,
 * com o caminho/caixa reais da plataforma.
 */
export function PsarcBuildLooseNotice({ count }: { count: number }) {
  return (
    <PsarcBuildFileListNotice
      count={count}
      singular="arquivo solto é copiado ao lado do PSARC"
      plural="arquivos soltos são copiados ao lado do PSARC"
      description="Ficam fora do archive, no caminho real da árvore do jogo."
      tone="muted"
      load={() => ListPsarcBuildLoose()}
    />
  );
}
