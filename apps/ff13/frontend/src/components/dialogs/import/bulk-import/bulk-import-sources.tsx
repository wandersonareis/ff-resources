import type * as dto from '@ff-resources/ui/dto';
import { Badge } from '@/components/ui/badge';
import { neutralDestination, sourceLabel } from './bulk-import-labels';

export function BulkImportSources({
  detectedSources,
  sources,
  onToggleSource,
  busy,
}: {
  detectedSources: dto.ImportSource[] | null;
  sources: string[] | null;
  onToggleSource: (variant: string, checked: boolean) => void;
  busy: boolean;
}) {
  if (detectedSources === null) return null;

  return (
    <div className="space-y-2 rounded-md border p-2">
      <div className="flex items-center justify-between gap-2">
        <p className="text-sm font-medium">Fontes detectadas</p>
        <span className="text-xs text-muted-foreground">
          A sigla substitui o neutro no áudio dela.
        </span>
      </div>
      {detectedSources.length === 0 ? (
        <p className="text-xs text-muted-foreground">Nenhuma fonte detectada.</p>
      ) : (
        <>
          {detectedSources.map((src) => {
            const checked = (sources ?? []).includes(src.variant);
            const destination =
              src.variant === 'neutral'
                ? (sources ?? []).length > 0
                  ? neutralDestination(sources ?? [])
                  : '—'
                : `Somente ${sourceLabel(src.variant)}`;
            return (
              <label
                key={src.variant}
                className="flex items-start gap-2 rounded-md border p-2 text-sm"
              >
                <input
                  type="checkbox"
                  className="mt-0.5 accent-primary"
                  checked={checked}
                  disabled={busy}
                  onChange={(event) => onToggleSource(src.variant, event.target.checked)}
                />
                <span className="min-w-0 flex-1">
                  <span className="font-medium">{sourceLabel(src.variant)}</span>
                  <span className="block truncate text-xs text-muted-foreground">
                    {src.root} · {src.count} arquivo(s)
                  </span>
                </span>
                <Badge variant="outline" className="shrink-0">
                  {destination}
                </Badge>
              </label>
            );
          })}
          <p className="text-xs text-muted-foreground">
            Unidades ausentes na pasta da sigla não são preenchidas pelo neutro.
          </p>
        </>
      )}
    </div>
  );
}
