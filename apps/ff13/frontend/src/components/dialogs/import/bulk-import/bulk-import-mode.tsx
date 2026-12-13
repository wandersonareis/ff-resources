import { type BulkMode, MODE_LABELS } from './bulk-import-labels';

export function BulkImportMode({
  mode,
  onModeChange,
  includeExports,
  onIncludeExportsChange,
  skipIdentical,
  onSkipIdenticalChange,
  busy,
}: {
  mode: BulkMode;
  onModeChange: (mode: BulkMode) => void;
  includeExports: boolean;
  onIncludeExportsChange: (value: boolean) => void;
  skipIdentical: boolean;
  onSkipIdenticalChange: (value: boolean) => void;
  busy: boolean;
}) {
  return (
    <>
      <fieldset className="space-y-1.5">
        <legend className="text-xs font-medium text-muted-foreground">Modo</legend>
        <div className="flex flex-wrap gap-2">
          {(Object.keys(MODE_LABELS) as BulkMode[]).map((m) => (
            <label
              key={m}
              title={MODE_LABELS[m].hint}
              className="flex min-w-30 flex-1 cursor-pointer items-center gap-2 rounded-md border p-2 text-sm has-checked:border-primary"
            >
              <input
                type="radio"
                name="bulk-mode"
                className="accent-primary"
                checked={mode === m}
                disabled={busy}
                onChange={() => onModeChange(m)}
              />
              <span className="font-medium">{MODE_LABELS[m].label}</span>
            </label>
          ))}
        </div>
      </fieldset>

      <div className="grid gap-2 sm:grid-cols-2">
        <label className="flex items-start gap-2 rounded-md border p-2 text-sm">
          <input
            type="checkbox"
            className="mt-0.5 accent-primary"
            checked={includeExports}
            disabled={busy}
            onChange={(event) => onIncludeExportsChange(event.target.checked)}
          />
          <span>
            <span className="font-medium">Incluir exportados (mods/exports)</span>
            <span className="block text-xs text-muted-foreground">
              Textos de <code>mods/exports</code> e DDS de <code>mods/exports/images</code>.
              Desmarcado, o lote usa só <code>translated/</code>.
            </span>
          </span>
        </label>
        <label className="flex items-start gap-2 rounded-md border p-2 text-sm">
          <input
            type="checkbox"
            className="mt-0.5 accent-primary"
            checked={skipIdentical}
            disabled={busy || mode === 'binary'}
            onChange={(event) => onSkipIdenticalChange(event.target.checked)}
          />
          <span>
            <span className="font-medium">Pular linhas idênticas no import</span>
            <span className="block text-xs text-muted-foreground">
              Ligado: pula as linhas iguais ao ZTR atual e ao original; só entram as modificadas.
              Desligado: as iguais também entram (inclusive voltar ao original).
            </span>
          </span>
        </label>
      </div>
    </>
  );
}
