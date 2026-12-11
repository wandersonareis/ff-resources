'use client';

import { ImportFormatSelector } from '@ff-resources/ui/components/import/format-selector';
import type * as dto from '@ff-resources/ui/dto';
import { Copy } from 'lucide-react';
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
import { copyTextToClipboard } from '@/lib/ffx/clipboard';
import { type EntryKind, KIND_LABELS } from '@/lib/ffx/display-names';
import { loggedToast as toast } from '@/lib/ffx/toast-logged';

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

  const copyLines = (label: string, lines: readonly string[]): void => {
    const unique = [...new Set(lines)];
    if (unique.length === 0) return;
    void copyTextToClipboard(unique.join('\n')).then((copied) => {
      if (copied) toast.success(`${unique.length} linha(s) de ${label} copiadas.`);
      else toast.error('Não foi possível copiar as linhas.');
    });
  };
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
                <div className="flex items-center justify-between gap-2">
                  <p className="font-semibold">Arquivo(s) pulado(s) ({errors.length}):</p>
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    className="h-6 shrink-0 gap-1 px-1.5 text-[11px] text-foreground"
                    onClick={() => copyLines('erros', errors)}
                  >
                    <Copy size={12} />
                    Copiar
                  </Button>
                </div>
                <div className="mt-1 max-h-40 overflow-y-auto">
                  <ul className="list-disc pl-5">
                    {errors.map((e) => (
                      <li key={e} className="break-all wrap-break-word">
                        {e}
                      </li>
                    ))}
                  </ul>
                </div>
              </div>
            ) : null}

            {warnings.length > 0 ? (
              <div className="rounded-md border border-warning/50 bg-warning/10 p-2 text-sm text-warning">
                <div className="flex items-center justify-between gap-2">
                  <p className="font-semibold">Aviso(s) ({warnings.length}):</p>
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    className="h-6 shrink-0 gap-1 px-1.5 text-[11px] text-foreground"
                    onClick={() => copyLines('avisos', warnings)}
                  >
                    <Copy size={12} />
                    Copiar
                  </Button>
                </div>
                <p className="mt-0.5">Itens que ficaram de fora sem bloquear o restante do lote.</p>
                <div className="mt-1 max-h-40 overflow-y-auto">
                  <ul className="list-disc pl-5">
                    {warnings.map((w) => (
                      <li key={w} className="break-all wrap-break-word">
                        {w}
                      </li>
                    ))}
                  </ul>
                </div>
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
