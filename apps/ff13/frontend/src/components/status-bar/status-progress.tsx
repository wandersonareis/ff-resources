import { Info } from 'lucide-react';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import type { ActiveFileState } from '@/lib/ffx/active-file-store';
import { KIND_LABELS } from '@/lib/ffx/display-names';

export function StatusProgress({
  activeFile,
  panelOpen,
  onToggle,
}: {
  activeFile: ActiveFileState;
  panelOpen: boolean;
  onToggle: () => void;
}) {
  return (
    <>
      {/* Progresso (meio): fixo na abertura do arquivo. */}
      <div className="flex min-w-0 flex-1 items-center justify-start sm:justify-center">
        {activeFile.progress && activeFile.kind ? (
          <Alert
            variant={panelOpen ? 'info' : 'default'}
            role="button"
            tabIndex={0}
            aria-expanded={panelOpen}
            onClick={onToggle}
            onKeyDown={(event) => {
              if (event.key === 'Enter' || event.key === ' ') {
                event.preventDefault();
                onToggle();
              }
            }}
            className="h-6 w-fit max-w-full cursor-pointer items-center border-0 bg-transparent px-2 py-0 grid-cols-[auto_auto] shadow-none"
          >
            <Info className="shrink-0 opacity-70" />
            <span className="truncate">
              {activeFile.entryLabel}:{' '}
              <span className="font-medium">
                {activeFile.progress.translated}/{activeFile.progress.total}
              </span>{' '}
              linhas traduzidas ({activeFile.progress.pct}%)
            </span>
          </Alert>
        ) : null}
      </div>

      {/* Alert detalhado — próximo à barra, ancorado à esquerda. */}
      {panelOpen && activeFile.progress ? (
        <Alert
          variant="info"
          className="absolute bottom-9 left-3 z-30 w-fit max-w-[calc(100vw-1.5rem)] shadow-md sm:max-w-[80ch]"
        >
          <Info />
          <AlertTitle>
            {KIND_LABELS[activeFile.kind ?? 'events']}
            {activeFile.entryLabel ? ` · ${activeFile.entryLabel}` : ''}
          </AlertTitle>
          <AlertDescription>
            <p>
              {activeFile.progress.translated} de {activeFile.progress.total} linhas comparáveis
              traduzidas ({activeFile.progress.pct}%).
            </p>
            <p className="text-xs opacity-70">
              Contagem fixa na abertura do arquivo; linhas sem original de data/ ficam fora da
              contagem. As repetições linkadas (dedup) aparecem na tabela, mas o texto vive na def —
              não contam aqui.
            </p>
          </AlertDescription>
        </Alert>
      ) : null}
    </>
  );
}
