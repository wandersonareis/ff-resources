'use client';

import { ImportFormatSelector } from '@ff-resources/ui/components/import/format-selector';
import type * as dto from '@ff-resources/ui/dto';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { ScrollArea } from '@/components/ui/scroll-area';
import { type EntryKind, KIND_LABELS } from '@/lib/ffx/display-names';

interface ImportTranslatedDialogProps {
  batch: dto.ImportBatch | null;
  open: boolean;
  importing: boolean;
  selectedFormat: string;
  onSelectFormat: (format: string) => void;
  onOpenChange: (open: boolean) => void;
  onConfirm: () => void;
}

export function ImportTranslatedDialog({
  batch,
  open,
  importing,
  selectedFormat,
  onSelectFormat,
  onOpenChange,
  onConfirm,
}: ImportTranslatedDialogProps) {
  const kinds = batch?.kinds ?? [];
  const files = batch?.files ?? [];
  const errors = batch?.errors ?? [];
  const warnings = batch?.warnings ?? [];
  const availableFormats = batch?.available_formats ?? [];
  const needsFormat = availableFormats.length > 0 && selectedFormat.trim() === '';
  const nada =
    open &&
    batch !== null &&
    availableFormats.length === 0 &&
    kinds.length === 0 &&
    errors.length === 0;
  return (
    <Dialog
      open={open}
      onOpenChange={(o) => {
        if (!o || !importing) onOpenChange(o);
      }}
    >
      <DialogContent className="sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>Importar textos de mods/translated</DialogTitle>
          <DialogDescription>
            Confira os tipos que serão importados antes de aplicar. Somente o texto em inglês
            (&quot;us&quot;) é importado; ao confirmar, os binários são reconstruídos e gravados em
            mods/.
          </DialogDescription>
        </DialogHeader>

        {batch ? (
          <div className="space-y-3 overflow-hidden">
            <ImportFormatSelector
              formats={availableFormats}
              selected={selectedFormat}
              onSelect={onSelectFormat}
              disabled={importing}
              emptyText="Nenhum arquivo de texto na raiz de translated/text."
            />

            <div className="flex flex-wrap items-center gap-2 text-sm">
              {kinds.map((k) => (
                <Badge key={k} variant="outline">
                  {KIND_LABELS[k as EntryKind] ?? k}
                </Badge>
              ))}
              {batch.source_lang && batch.target_lang ? (
                <Badge variant="outline">
                  {batch.source_lang.toUpperCase()} → {batch.target_lang.toUpperCase()}
                </Badge>
              ) : null}
            </div>

            {needsFormat ? (
              <p className="text-sm text-muted-foreground">
                Selecione o formato do texto para validar os arquivos desta versão.
              </p>
            ) : (
              <div className="flex flex-wrap gap-x-4 gap-y-1 text-sm text-muted-foreground">
                <span>{files.length} arquivo(s)</span>
                <span>{batch.entry_count} entrada(s)</span>
                <span>{batch.changed_texts} texto(s) alterado(s)</span>
                {batch.ignored_language_files > 0 ? (
                  <span className="text-warning">
                    {batch.ignored_language_files} arquivo(s) fora do par
                  </span>
                ) : null}
              </div>
            )}

            <p className="break-all wrap-break-word text-xs text-muted-foreground">{batch.root}</p>
            {nada ? (
              <div className="rounded-md border border-muted bg-muted/40 p-2 text-sm wrap-break-word">
                Nenhum arquivo compatível em {batch.root} — exporte para translated/text ou use
                &quot;Importar de…&quot;.
              </div>
            ) : null}

            {errors.length > 0 ? (
              <div className="rounded-md border border-destructive/50 bg-destructive/10 p-2 text-sm text-destructive">
                <p className="font-semibold">Arquivo(s) pulado(s) ({errors.length}):</p>
                <ScrollArea className="mt-1 max-h-40">
                  <ul className="list-disc pl-5">
                    {errors.map((e) => (
                      <li key={e} className="break-all wrap-break-word">
                        {e}
                      </li>
                    ))}
                  </ul>
                </ScrollArea>
              </div>
            ) : null}

            {warnings.length > 0 ? (
              <div className="rounded-md border border-warning/50 bg-warning/10 p-2 text-sm text-warning">
                <p className="font-semibold">Aviso(s) ({warnings.length}):</p>
                <p className="mt-0.5">Itens que ficaram de fora sem bloquear o restante do lote.</p>
                <ScrollArea className="mt-1 max-h-40">
                  <ul className="list-disc pl-5">
                    {warnings.map((w) => (
                      <li key={w} className="break-all wrap-break-word">
                        {w}
                      </li>
                    ))}
                  </ul>
                </ScrollArea>
              </div>
            ) : null}
          </div>
        ) : null}

        <DialogFooter>
          <Button variant="outline" disabled={importing} onClick={() => onOpenChange(false)}>
            Cancelar
          </Button>
          <Button
            disabled={importing || !batch || batch.kinds.length === 0 || needsFormat}
            onClick={onConfirm}
          >
            {importing ? 'Importando...' : 'Importar'}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
