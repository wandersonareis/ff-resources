'use client';

import { PsarcBuildCleanupNotice } from '@/components/dialogs/psarc-build-cleanup';
import { PsarcBuildIgnoredNotice } from '@/components/dialogs/psarc-build-ignored-notice';

/**
 * Estado vazio do "Empacotar PSARC": sem arquivo do mods que case com o
 * conjunto aberto não há o que empacotar — o resto do archive é copiado, não
 * reescrito. Sobras redundantes/fantasmas podem ser limpas daqui.
 */
export function PsarcBuildEmptyState({
  platform,
  ignored,
  onCleaned,
}: {
  platform: string;
  ignored: number;
  onCleaned: () => void;
}) {
  return (
    <div className="rounded-md border border-muted bg-muted/40 p-3 text-sm" role="status">
      <p className="font-medium">Nada para empacotar</p>
      <div className="mt-1 space-y-1 text-xs text-muted-foreground">
        {ignored > 0 ? (
          <PsarcBuildIgnoredNotice count={ignored} />
        ) : (
          <p>Nenhum arquivo do mods para este PSARC.</p>
        )}
        <p>
          Edite ou importe algo em <code>mods/{platform}/</code> e abra o diálogo de novo.
        </p>
        <PsarcBuildCleanupNotice onCleaned={onCleaned} />
      </div>
    </div>
  );
}
