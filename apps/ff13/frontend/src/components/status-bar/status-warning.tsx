import { cn } from 'cn';
import { AlertTriangle, X } from 'lucide-react';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { KIND_LABELS } from '@/lib/ffx/display-names';
import type { StatusBarWarning } from '@/lib/ffx/statusbar-store';
import { type DiagRow, formatDiagRows } from './status-format';

export function StatusWarning({
  warning,
  panelOpen,
  onToggle,
  onDismiss,
}: {
  warning: StatusBarWarning | null;
  panelOpen: boolean;
  onToggle: () => void;
  onDismiss: (id: string) => void;
}) {
  return (
    <>
      {/* Aviso do backend (direita): rotação temporizada. */}
      <div className="flex min-w-0 flex-1 items-center justify-end pr-3">
        {warning ? (
          <Alert
            variant={warning.severity === 'error' ? 'destructive' : 'warning'}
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
            className={cn(
              'h-6 w-fit max-w-full cursor-pointer items-center border-0 bg-transparent px-2 py-0 grid-cols-[auto_auto] shadow-none',
              panelOpen && 'font-medium',
            )}
          >
            <AlertTriangle className="shrink-0" />
            <span className="truncate" title={warning.message}>
              {warning.message}
            </span>
          </Alert>
        ) : null}
      </div>

      {/* Alert detalhado — próximo à barra, ancorado à direita. Fechar
          DESCARTA o aviso. */}
      {panelOpen && warning ? (
        <Alert
          variant={warning.severity === 'error' ? 'destructive' : 'warning'}
          className="absolute bottom-9 right-3 z-30 w-fit max-w-[calc(100vw-1.5rem)] shadow-md sm:max-w-[90ch]"
        >
          <AlertTriangle />
          <AlertTitle className="pr-6">{warning.message}</AlertTitle>
          <button
            type="button"
            aria-label="Fechar e descartar aviso"
            className="absolute right-2 top-2 rounded p-0.5 opacity-70 transition-opacity hover:opacity-100"
            onClick={(event) => {
              event.stopPropagation();
              onDismiss(warning.id);
            }}
          >
            <X size={14} />
          </button>
          <AlertDescription>
            <p className="text-xs opacity-80">
              {warning.kind in KIND_LABELS
                ? KIND_LABELS[warning.kind as keyof typeof KIND_LABELS]
                : warning.kind}
              {' · '}
              {warning.entryId} ({warning.version})
            </p>
            {warning.details ? (
              <div className="mt-1 flex flex-col gap-0.5 text-xs">
                <span>
                  {Number(warning.details.mods_rows ?? 0)} linhas no binário atual ·{' '}
                  {Number(warning.details.data_rows ?? 0)} no original de data/
                </span>
                {Array.isArray(warning.details.rows_somente_mods) &&
                  warning.details.rows_somente_mods.length > 0 && (
                    <span>
                      Só na tradução:{' '}
                      {formatDiagRows(warning.details.rows_somente_mods as DiagRow[])}
                    </span>
                  )}
                {Array.isArray(warning.details.rows_somente_data) &&
                  warning.details.rows_somente_data.length > 0 && (
                    <span>
                      Só no original:{' '}
                      {formatDiagRows(warning.details.rows_somente_data as DiagRow[])}
                    </span>
                  )}
              </div>
            ) : null}
            <p className="text-xs opacity-60">Fechar este alerta descarta o aviso da sessão.</p>
          </AlertDescription>
        </Alert>
      ) : null}
    </>
  );
}
