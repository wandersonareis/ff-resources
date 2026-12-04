'use client';

import { FilelistConflictDialog } from '@/components/dialogs/filelist-conflict-dialog';
import { IssueListDialog } from '@/components/dialogs/issue-list-dialog';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import type { GameVersionId } from '@/lib/ffx/game-version';
import type { ImportNodeTarget } from './filelist-import-model';
import { FilelistImportOptions } from './filelist-import-options';
import { FilelistImportPreview } from './filelist-import-preview';
import { useFilelistImport } from './use-filelist-import';

export type { ImportNodeTarget } from './filelist-import-model';

export function FilelistImportDialog({
  open,
  target,
  version,
  onOpenChange,
  onDone,
}: {
  open: boolean;
  target: ImportNodeTarget | null;
  version: GameVersionId;
  onOpenChange: (open: boolean) => void;
  onDone: () => void;
}) {
  if (!target) return null;
  return (
    <FilelistImportDialogContent
      open={open}
      target={target}
      version={version}
      onOpenChange={onOpenChange}
      onDone={onDone}
    />
  );
}

function FilelistImportDialogContent({
  open,
  target,
  version,
  onOpenChange,
  onDone,
}: {
  open: boolean;
  target: ImportNodeTarget;
  version: GameVersionId;
  onOpenChange: (open: boolean) => void;
  onDone: () => void;
}) {
  const dialog = useFilelistImport({ open, target, version, onOpenChange, onDone });

  return (
    <>
      <Dialog
        open={open}
        onOpenChange={(next) => {
          if (!next || !dialog.busy) onOpenChange(next);
        }}
      >
        <DialogContent className="flex max-h-[85vh] flex-col overflow-hidden sm:max-w-xl">
          <DialogHeader>
            <DialogTitle>Importar em {target.label}</DialogTitle>
            <DialogDescription className="sr-only">
              Importar um arquivo para {target.label}.
            </DialogDescription>
          </DialogHeader>

          <div className="min-h-0 flex-1 space-y-3 overflow-y-auto pr-1">
            <FilelistImportOptions
              target={target}
              isImage={dialog.isImage}
              imageMode={dialog.imageMode}
              onImageModeChange={dialog.changeImageMode}
              options={dialog.options}
              onOptionsChange={dialog.changeOptions}
              nodeVariant={dialog.nodeVariant}
              nodeVariants={dialog.nodeVariants}
              onVariantChange={dialog.changeVariant}
              insertBlocked={dialog.insertBlocked}
              insertReason={dialog.insert.reason}
              hasDestination={dialog.hasDestination}
              busy={dialog.busy}
              path={dialog.path}
              onPick={() => void dialog.pick()}
            />

            <FilelistImportPreview
              summary={dialog.summary}
              warnings={dialog.warnings}
              errors={dialog.errors}
              hasIssues={dialog.hasIssues}
              incompatible={dialog.incompatible}
              onOpenIssues={dialog.setIssuesOpen}
            />
          </div>

          {dialog.conflictBlocked ? (
            <div className="rounded-md border border-warning/50 bg-warning/10 p-2 text-sm text-warning">
              <p className="font-semibold">Filelist alterado fora do app</p>
              <p className="mt-0.5">
                {dialog.conflict?.targets?.length ?? 0} alvo(s) deste import têm entrada diferente
                do backup. Ao Importar, escolha rebasear ou abortar; reverter não é oferecido.
              </p>
            </div>
          ) : null}

          <DialogFooter>
            <Button variant="outline" disabled={dialog.busy} onClick={() => onOpenChange(false)}>
              Cancelar
            </Button>
            <Button
              disabled={
                dialog.busy ||
                !dialog.path ||
                !dialog.hasDestination ||
                dialog.incompatible ||
                dialog.insertBlocked
              }
              onClick={() => {
                if (dialog.conflictBlocked) {
                  dialog.setConflictOpen(true);
                  return;
                }
                void dialog.apply();
              }}
            >
              {dialog.incompatible
                ? 'Incompatível'
                : dialog.hasIssues
                  ? 'Importar mesmo assim'
                  : 'Importar'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <FilelistConflictDialog
        open={dialog.conflictOpen}
        conflict={dialog.conflict}
        onOpenChange={dialog.setConflictOpen}
        onAbort={() => dialog.setConflictOpen(false)}
        onRebase={() => {
          dialog.setConflictOpen(false);
          void dialog.apply(dialog.path, 'rebase');
        }}
      />

      <IssueListDialog
        open={dialog.issuesOpen !== null}
        onOpenChange={(next) => {
          if (!next) dialog.setIssuesOpen(null);
        }}
        title={
          dialog.issuesOpen === 'errors'
            ? `Erros do import (${dialog.errors.length})`
            : `Avisos do import (${dialog.warnings.length})`
        }
        description={
          dialog.issuesOpen === 'errors'
            ? `Problemas que impedem a aplicação em ${target.label}.`
            : `Itens que ficaram de fora do import em ${target.label}.`
        }
        items={dialog.issuesOpen === 'errors' ? dialog.errors : dialog.warnings}
        tone={dialog.issuesOpen === 'errors' ? 'destructive' : 'warning'}
      />
    </>
  );
}
