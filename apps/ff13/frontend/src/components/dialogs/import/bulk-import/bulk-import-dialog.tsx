'use client';

import { ImportFormatSelector } from '@ff-resources/ui';
import { FilelistConflictDialog } from '@/components/dialogs/filelist-conflict-dialog';
import { ImportDestinationOptions } from '@/components/dialogs/import-destination-options';
import { IssueListDialog } from '@/components/dialogs/issue-list-dialog';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import type { GameVersionId } from '@/lib/ffx/game-version';
import { BulkImportArtifacts } from './bulk-import-artifacts';
import { BulkCounts } from './bulk-import-counts';
import { BulkImportEmptyState } from './bulk-import-empty-state';
import { BulkImportFooter } from './bulk-import-footer';
import { BulkImportIssues } from './bulk-import-issues';
import { BulkImportLoadingDialog } from './bulk-import-loading-dialog';
import { BulkImportMode } from './bulk-import-mode';
import { BulkImportReportDialog } from './bulk-import-report-dialog';
import { BulkImportSources } from './bulk-import-sources';
import { useBulkImport } from './use-bulk-import';

// Sumário do IMPORT EM LOTE do FF13.
//
// Fontes: mods/<part> (binários já comprimidos), mods/translated/text
// (artefatos no formato global de export) e mods/translated/images.
//
// A tela SEMPRE aparece. Sem avisos/erros ela é compacta; com problemas ela
// cresce (o Dialog não tem altura fixa — só as listas internas rolam).
export function BulkImportDialog({
  open,
  version,
  onOpenChange,
  onDone,
}: {
  open: boolean;
  version: GameVersionId;
  onOpenChange: (open: boolean) => void;
  onDone: () => void;
}) {
  const bulk = useBulkImport({ open, version, onDone, onOpenChange });

  return (
    <>
      <Dialog
        open={open && bulk.report === null}
        onOpenChange={(next) => {
          if (!next && !bulk.busy) onOpenChange(false);
        }}
      >
        <DialogContent className="flex max-h-[85vh] flex-col overflow-hidden sm:max-w-2xl">
          <DialogHeader>
            <DialogTitle>Importar em lote</DialogTitle>
            <DialogDescription>
              Escolha o formato do texto, o modo e o destino antes de importar.
            </DialogDescription>
          </DialogHeader>

          <div className="min-h-0 flex-1 space-y-3 overflow-y-auto pr-1">
            <BulkCounts
              preview={bulk.preview}
              version={version}
              selectedFormat={bulk.selectedFormat}
            />

            <BulkImportMode
              mode={bulk.mode}
              onModeChange={bulk.setMode}
              includeEdits={bulk.includeEdits}
              onIncludeEditsChange={bulk.setIncludeEdits}
              skipIdentical={bulk.skipIdentical}
              onSkipIdenticalChange={bulk.setSkipIdentical}
              busy={bulk.busy}
            />

            {bulk.sourcesEmpty ? (
              <BulkImportEmptyState
                mode={bulk.mode}
                version={version}
                includeEdits={bulk.includeEdits}
              />
            ) : null}

            {bulk.sourcesBlocked ? (
              bulk.needsSourceSelection ? (
                <p className="text-sm text-muted-foreground">
                  Selecione uma fonte acima para carregar os formatos de texto.
                </p>
              ) : null
            ) : (
              <ImportFormatSelector
                formats={bulk.availableFormats}
                selected={bulk.selectedFormat}
                onSelect={bulk.setSelectedFormat}
                disabled={bulk.busy || bulk.mode === 'binary'}
              />
            )}

            <BulkImportSources
              detectedSources={bulk.detectedSources}
              sources={bulk.sources}
              onToggleSource={bulk.toggleSource}
              busy={bulk.busy}
            />

            <ImportDestinationOptions
              options={bulk.options}
              onChange={bulk.setOptions}
              disabled={bulk.busy}
              idPrefix="bulk-import-dest"
            />

            {bulk.showBinaryHint ? (
              <p className="text-xs text-warning">
                Os binários já estão em mods/. Marque <b>Inserir</b> para indexá-los no filelist.
              </p>
            ) : null}

            {!bulk.hasDestination ? (
              <p className="text-xs text-warning">Marque Converter ou Inserir.</p>
            ) : null}

            {bulk.insertBlocked ? (
              <p className="rounded-md border border-warning/50 bg-warning/10 p-2 text-xs text-warning">
                Inserir exige a instalação do jogo válida: {bulk.insert.reason}
              </p>
            ) : null}

            {bulk.needsTextFormat ? (
              <p className="text-sm text-warning">Selecione o formato do texto para continuar.</p>
            ) : null}

            {bulk.needsSourceSelection ? (
              <p className="text-sm text-warning">
                Selecione ao menos uma fonte detectada para continuar.
              </p>
            ) : null}

            {bulk.preview &&
            bulk.total === 0 &&
            !bulk.busy &&
            !bulk.needsTextFormat &&
            !bulk.sourcesEmpty ? (
              <p className="text-sm text-muted-foreground">
                Nada a importar neste modo com as fontes atuais.
              </p>
            ) : null}

            <BulkImportIssues
              errors={bulk.errors}
              warnings={bulk.warnings}
              onOpen={bulk.setIssuesOpen}
            />

            <BulkImportArtifacts
              preview={bulk.preview}
              mode={bulk.mode}
              bin={bulk.bin}
              texts={bulk.texts}
              images={bulk.images}
              version={version}
            />
          </div>

          {bulk.conflictBlocked ? (
            <div className="rounded-md border border-warning/50 bg-warning/10 p-2 text-sm text-warning">
              <p className="font-semibold">Filelist alterado fora do app</p>
              <p className="mt-0.5">
                {bulk.conflict?.targets?.length ?? 0} alvo(s) do lote têm entrada diferente do
                backup. Ao Importar, escolha rebasear ou abortar; reverter não é oferecido nesse
                estado.
              </p>
            </div>
          ) : null}

          <BulkImportFooter
            busy={bulk.busy}
            canApply={bulk.canApply}
            expanded={bulk.expanded}
            onCancel={() => onOpenChange(false)}
            onImport={() => {
              if (bulk.conflictBlocked) {
                bulk.setConflictOpen(true);
                return;
              }
              void bulk.apply();
            }}
          />
        </DialogContent>
      </Dialog>

      <FilelistConflictDialog
        open={bulk.conflictOpen}
        conflict={bulk.conflict}
        onOpenChange={bulk.setConflictOpen}
        onAbort={() => bulk.setConflictOpen(false)}
        onRebase={() => {
          bulk.setConflictOpen(false);
          void bulk.apply('rebase');
        }}
      />

      <IssueListDialog
        open={bulk.issuesOpen !== null}
        onOpenChange={(next) => {
          if (!next) bulk.setIssuesOpen(null);
        }}
        title={
          bulk.issuesOpen === 'errors'
            ? `Erros do import (${bulk.errors.length})`
            : `Avisos do import (${bulk.warnings.length})`
        }
        description={
          bulk.issuesOpen === 'errors'
            ? 'Falhas por arquivo detectadas no preview deste lote.'
            : 'Itens ignorados no preview: alvo ausente, ilegível ou sem nada a importar.'
        }
        items={bulk.issuesOpen === 'errors' ? bulk.errors : bulk.warnings}
        tone={bulk.issuesOpen === 'errors' ? 'destructive' : 'warning'}
      />

      <BulkImportReportDialog
        report={bulk.report}
        open={bulk.report !== null}
        onOpenChange={(next) => {
          if (next) return;
          bulk.setReport(null);
          onDone();
          onOpenChange(false);
        }}
      />

      <BulkImportLoadingDialog
        open={bulk.busy}
        title={bulk.busyLabel.title}
        detail={bulk.busyLabel.detail}
      />
    </>
  );
}
