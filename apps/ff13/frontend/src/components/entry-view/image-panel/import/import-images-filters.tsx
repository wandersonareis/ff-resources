import type * as dto from '@ff-resources/ui/dto';
import { AlertTriangle } from 'lucide-react';
import { sourceLabel } from '@/components/dialogs/import/bulk-import/bulk-import-labels';
import { ImportDestinationOptions } from '@/components/dialogs/import-destination-options';
import { Checkbox } from '@/components/ui/checkbox';
import { Label } from '@/components/ui/label';
import { allSelectedState } from '../import-selection';

export function ImportImagesFilters({
  preview,
  sources,
  variant,
  onVariantChange,
  busy,
  options,
  onOptionsChange,
  onToggleAll,
}: {
  preview: dto.ImageImportPreview;
  sources: dto.ImportSource[];
  variant: string;
  onVariantChange: (next: string) => void;
  busy: boolean;
  options: dto.ImageImportOptions;
  onOptionsChange: (next: dto.ImageImportOptions) => void;
  onToggleAll: () => void;
}) {
  const errors = preview.errors ?? [];
  const nothingNew = preview.new_count === 0 && preview.max > 0;
  const allState = allSelectedState(preview);

  return (
    <>
      <ImportDestinationOptions options={options} onChange={onOptionsChange} disabled={busy} />

      {sources.length > 0 ? (
        <div className="flex flex-wrap items-center gap-2 rounded-md border p-2 text-sm">
          <Label htmlFor="img-import-variant" className="text-muted-foreground">
            Fonte
          </Label>
          <select
            id="img-import-variant"
            className="h-8 min-w-40 rounded-md border bg-background px-2"
            value={variant}
            disabled={busy}
            onChange={(event) => onVariantChange(event.target.value)}
          >
            {sources.map((src) => (
              <option key={src.variant} value={src.variant}>
                {sourceLabel(src.variant)} · {src.images ?? 0} imagem(ns)
              </option>
            ))}
          </select>
          <span className="text-xs text-muted-foreground">
            Cada variante lê só a pasta dela; o neutro é legado (somente leitura).
          </span>
        </div>
      ) : null}

      {/* Origem — exibida uma vez, completa; as linhas ficam relativas. */}
      <div className="rounded-md border border-muted bg-muted/40 p-2 text-sm">
        <p className="font-medium text-muted-foreground">Origem:</p>
        <p className="break-all font-mono text-xs">{preview.root}</p>
      </div>

      {/* Todas (3 estados) + contagens. */}
      <div className="flex flex-wrap items-center gap-2 rounded-md border bg-popover px-2 py-1.5">
        <Checkbox
          id="img-import-all"
          checked={allState}
          disabled={busy}
          onCheckedChange={() => onToggleAll()}
          aria-label="Marcar todas as imagens"
        />
        <Label htmlFor="img-import-all" className="cursor-pointer text-sm font-medium">
          Todas
        </Label>
        <div className="ml-auto flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
          <span>{preview.max} candidato(s)</span>
          <span className="font-medium text-success">{preview.new_count} nova(s)</span>
          <span>{preview.identical_count} igual(is) ao payload atual</span>
          {errors.length > 0 ? (
            <span className="font-medium text-destructive">{errors.length} com erro</span>
          ) : null}
        </div>
      </div>

      {/* Nada novo: aviso pulsante (mesmo efeito do sumário de texto). */}
      {nothingNew ? (
        <div className="motion-safe:animate-pulse rounded-md border border-warning/50 bg-warning/10 p-2 text-sm text-warning">
          <p className="flex items-center gap-1 font-semibold">
            <AlertTriangle size={14} />
            Nada novo para importar.
          </p>
          <p className="mt-0.5 text-xs">
            Todos os .dds da pasta são iguais ao payload atual (mods/ ou data/). As linhas em cinza
            podem ser marcadas para forçar a regravação do payload.
          </p>
        </div>
      ) : null}
    </>
  );
}
