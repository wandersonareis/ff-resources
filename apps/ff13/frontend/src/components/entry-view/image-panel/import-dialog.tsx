'use client';

import type * as dto from '@ff-resources/ui/dto';
import { Copy } from 'lucide-react';
import { DuplicateList } from '@/components/dialogs/image-duplicate-list';
import { ImportDestinationOptions } from '@/components/dialogs/import-destination-options';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import type { ImageBusy } from './use-image-actions';

/**
 * SUMÁRIO do import de UMA imagem: o .dds já está escolhido e aqui ficam o
 * destino (Converter/Inserir) e, quando existem cópias idênticas, o alcance
 * (só a textura aberta ou todas as cópias do grupo).
 *
 * Cópias divergentes serão sobrescritas — por isso a lista mostra o estado de
 * cada uma antes da confirmação.
 */
export function ImageImportDialog({
  open,
  entryId,
  path,
  duplicates,
  total,
  busy,
  options,
  onOptionsChange,
  onCancel,
  onImportOne,
  onImportAll,
}: {
  open: boolean;
  entryId: string;
  /** Arquivo .dds escolhido. */
  path: string | null;
  duplicates: dto.ImageDuplicate[];
  /** Total a receber o arquivo: esta textura + cópias idênticas. */
  total: number;
  busy: ImageBusy;
  options: dto.ImageImportOptions;
  onOptionsChange: (next: dto.ImageImportOptions) => void;
  onCancel: () => void;
  onImportOne: () => void;
  onImportAll: () => void;
}) {
  const hasDestination = options.write_mods || options.insert_filelist;
  const hasCopies = duplicates.length > 0;
  const fileName = path ? path.replace(/\\/g, '/').split('/').pop() : null;

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (!next) onCancel();
      }}
    >
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>
            {hasCopies ? `Importar em ${total} texturas?` : 'Importar imagem'}
          </DialogTitle>
          <DialogDescription>
            {hasCopies
              ? `Esta imagem tem ${duplicates.length} cópias idênticas — a otimização do DVD repetiu o mesmo conteúdo por caminho. O mesmo .dds pode ser reempacotado sobre todas para mantê-las sincronizadas. Cópias divergentes serão sobrescritas.`
              : 'O .dds escolhido será reempacotado no container da imagem aberta.'}
          </DialogDescription>
        </DialogHeader>

        {fileName ? (
          <p className="truncate rounded-md border bg-muted/40 px-2 py-1 font-mono text-xs">
            {fileName}
          </p>
        ) : null}

        <ImportDestinationOptions
          options={options}
          onChange={onOptionsChange}
          disabled={busy !== null}
          idPrefix="image-import-dest"
        />

        {hasCopies ? <DuplicateList id={entryId} list={duplicates} /> : null}

        <DialogFooter>
          <Button variant="outline" disabled={busy !== null} onClick={onCancel}>
            Cancelar
          </Button>
          {hasCopies ? (
            <Button
              variant="outline"
              disabled={busy !== null || !hasDestination}
              onClick={onImportOne}
            >
              Só nesta
            </Button>
          ) : null}
          <Button disabled={busy !== null || !hasDestination} onClick={onImportAll}>
            {hasCopies ? (
              <>
                <Copy size={16} className="mr-1" />
                Importar em {total}
              </>
            ) : (
              'Importar'
            )}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
