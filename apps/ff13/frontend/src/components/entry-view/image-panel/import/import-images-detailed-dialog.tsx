'use client';

import type * as dto from '@ff-resources/ui/dto';
import { Check } from 'lucide-react';
import { useState } from 'react';
import { FilelistConflictDialog } from '@/components/dialogs/filelist-conflict-dialog';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { plannedWrites } from '../import-selection';
import { ImportImagesEntryRow } from './import-images-entry-row';
import { ImportImagesFilters } from './import-images-filters';
import { ImportImagesIssues } from './import-images-issues';

interface ImportImagesDetailedDialogProps {
  open: boolean;
  preview: dto.ImageImportPreview | null;
  sources: dto.ImportSource[];
  variant: string;
  onVariantChange: (next: string) => void;
  busy: boolean;
  options: dto.ImageImportOptions;
  onOptionsChange: (next: dto.ImageImportOptions) => void;
  onOpenChange: (open: boolean) => void;
  onConfirm: (resolution?: string) => void;
  onToggleAll: () => void;
  onToggleEntry: (entryId: string) => void;
  onToggleCopy: (entryId: string, copyId: string) => void;
}

/**
 * Sumário do import de imagens: varredura de mods/translated/images/<part>
 * com uma linha por .dds encontrado (pasta = caminho do container, arquivo =
 * nome do registro). Só a SELEÇÃO é importada; as iguais ao que já está em
 * mods/ nascem desmarcadas e em cor distinta — marcá-las regrava o payload.
 */
export function ImportImagesDetailedDialog({
  open,
  preview,
  sources,
  variant,
  onVariantChange,
  busy,
  options,
  onOptionsChange,
  onOpenChange,
  onConfirm,
  onToggleAll,
  onToggleEntry,
  onToggleCopy,
}: ImportImagesDetailedDialogProps) {
  const [conflictOpen, setConflictOpen] = useState(false);

  if (!preview) {
    return (
      <Dialog
        open={open}
        onOpenChange={(next) => {
          if (!next || !busy) onOpenChange(next);
        }}
      >
        <DialogContent className="sm:max-w-3xl">
          <DialogHeader>
            <DialogTitle>Importar imagens traduzidas</DialogTitle>
            <DialogDescription>Varrendo mods/translated/images…</DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button variant="outline" disabled={busy} onClick={() => onOpenChange(false)}>
              Cancelar
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    );
  }

  const planned = plannedWrites(preview);
  const hasDestination = options.write_mods || options.insert_filelist;
  const conflict = preview.conflict;
  const conflictBlocked = options.insert_filelist && Boolean(conflict?.changed);
  const entries = preview.entries;
  const errors = preview.errors ?? [];

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (!next || !busy) onOpenChange(next);
      }}
    >
      <DialogContent className="flex max-h-[85vh] flex-col overflow-hidden sm:max-w-3xl">
        <DialogHeader>
          <DialogTitle>Importar imagens traduzidas</DialogTitle>
          <DialogDescription>
            Confira o que será importado: só as imagens marcadas são convertidas. Escolha abaixo se
            o binário vai para mods/ (Converter) e/ou para o filelist (Inserir). Os caminhos são
            relativos a mods/translated/images/&lt;part&gt;[_&lt;sigla&gt;] (pasta = caminho do
            container, arquivo = nome do registro).
          </DialogDescription>
        </DialogHeader>

        <div className="min-h-0 flex-1 space-y-3 overflow-y-auto pr-1">
          <ImportImagesFilters
            preview={preview}
            sources={sources}
            variant={variant}
            onVariantChange={onVariantChange}
            busy={busy}
            options={options}
            onOptionsChange={onOptionsChange}
            onToggleAll={onToggleAll}
          />

          {/* Lista PLANA: uma linha por imagem encontrada, sem agrupamento. */}
          {entries.length === 0 ? (
            <div className="rounded-md border border-muted bg-muted/40 p-2 text-sm">
              Nenhum .dds encontrado nessa raiz.
            </div>
          ) : (
            <div className="max-h-[46vh] overflow-y-auto rounded-md border p-2">
              <div className="space-y-1">
                {entries.map((entry) => (
                  <ImportImagesEntryRow
                    key={entry.id}
                    entry={entry}
                    busy={busy}
                    onToggleEntry={onToggleEntry}
                    onToggleCopy={onToggleCopy}
                  />
                ))}
              </div>
            </div>
          )}

          <ImportImagesIssues errors={errors} />
        </div>

        {conflictBlocked ? (
          <div className="rounded-md border border-warning/50 bg-warning/10 p-2 text-sm text-warning">
            <p className="font-semibold">Filelist alterado fora do app</p>
            <p className="mt-0.5">
              {conflict?.targets?.length ?? 0} alvo(s) deste import têm entrada diferente do backup.
              Ao Importar, escolha rebasear ou abortar; reverter não é oferecido.
            </p>
          </div>
        ) : null}

        <DialogFooter>
          <Button variant="outline" disabled={busy} onClick={() => onOpenChange(false)}>
            Cancelar
          </Button>
          <Button
            disabled={busy || planned === 0 || !hasDestination}
            onClick={() => {
              if (conflictBlocked) {
                setConflictOpen(true);
                return;
              }
              onConfirm();
            }}
          >
            {busy ? (
              'Importando…'
            ) : (
              <>
                <Check size={16} className="mr-1" />
                Importar {planned}
              </>
            )}
          </Button>
        </DialogFooter>
      </DialogContent>

      <FilelistConflictDialog
        open={conflictOpen}
        conflict={conflict}
        onOpenChange={setConflictOpen}
        onAbort={() => setConflictOpen(false)}
        onRebase={() => {
          setConflictOpen(false);
          onConfirm('rebase');
        }}
      />
    </Dialog>
  );
}
