'use client';

import { getCurrentApi, hasCurrentApi } from '@ff-resources/ui/api/registry';
import { Download, Loader2 } from 'lucide-react';
import { useCallback, useState } from 'react';
import { ExportMultiText } from '@/bindings/ffresources/apps/ffx/backend/service/textservice';
import type {
  MultiExportRequest,
  MultiExportResult,
} from '@/bindings/ffresources/internal/families/ffx/service/models';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Label } from '@/components/ui/label';
import { sendErrorNotification } from '@/lib/ffx/error-handler';
import { GAME_VERSIONS } from '@/lib/ffx/game-version';

/** Plataformas do export multi (mesmos ids do backend). */
const PLATFORMS: Array<{ id: string; label: string }> = [
  { id: 'steam', label: 'Steam' },
  { id: 'ps3', label: 'PS3' },
  { id: 'ps4', label: 'PS4' },
  { id: 'nsw', label: 'NSW' },
];

/** Formatos aceitos pelo export de texto (JSON é o default do backend). */
const FORMATS: Array<{ id: string; label: string }> = [
  { id: 'json', label: 'JSON' },
  { id: 'strings', label: 'Strings' },
  { id: 'csv', label: 'CSV' },
  { id: 'xlsx', label: 'XLSX (Excel)' },
  { id: 'po', label: 'PO (gettext)' },
];

function toggleInSet(prev: ReadonlySet<string>, id: string): ReadonlySet<string> {
  const next = new Set(prev);
  if (next.has(id)) next.delete(id);
  else next.add(id);
  return next;
}

/** Grupo de checkboxes com título (versões, plataformas). */
function CheckGroup({
  title,
  items,
  selected,
  disabled,
  onToggle,
}: {
  title: string;
  items: ReadonlyArray<{ id: string; label: string }>;
  selected: ReadonlySet<string>;
  disabled: boolean;
  onToggle: (id: string) => void;
}) {
  return (
    <fieldset className="space-y-1.5">
      <legend className="text-xs font-semibold opacity-75">{title}</legend>
      <div className="flex flex-wrap gap-x-4 gap-y-1.5">
        {items.map((item) => (
          <div key={item.id} className="flex items-center gap-1.5">
            <Checkbox
              id={`multi-${title}-${item.id}`}
              checked={selected.has(item.id)}
              disabled={disabled}
              onCheckedChange={() => onToggle(item.id)}
            />
            <Label htmlFor={`multi-${title}-${item.id}`} className="cursor-pointer font-normal">
              {item.label}
            </Label>
          </div>
        ))}
      </div>
    </fieldset>
  );
}

/** Contagem do resumo: `rótulo: valor`. */
function CountChip({ label, value }: { label: string; value: number }) {
  return (
    <span className="rounded-md border px-1.5 py-0.5 text-xs">
      {label}: {value}
    </span>
  );
}

/**
 * Janela "Exportar multi-escopo" do appmenu (/w/#multi-export): lê a MESMA
 * árvore de texto em várias versões × plataformas e grava em mods/exports um
 * artefato por escopo ou um único unido (com dedupe opcional das plataformas
 * portáveis em `common`). A ação é assíncrona no backend; a tela só mostra o
 * loading e o resumo devolvido.
 */
export function MultiExportWindowContent() {
  const [versions, setVersions] = useState<ReadonlySet<string>>(new Set());
  const [platforms, setPlatforms] = useState<ReadonlySet<string>>(new Set());
  const [format, setFormat] = useState('json');
  const [merge, setMerge] = useState(false);
  const [dedupe, setDedupe] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<MultiExportResult | null>(null);

  const close = () => {
    if (hasCurrentApi()) void getCurrentApi().closeWindow?.('multi-export');
  };

  const onExport = useCallback(async () => {
    if (busy) return;
    if (versions.size === 0 || platforms.size === 0) {
      setError('Marque ao menos uma versão e uma plataforma para exportar.');
      return;
    }
    setBusy(true);
    setError(null);
    setResult(null);
    try {
      const req: MultiExportRequest = {
        versions: [...versions],
        platforms: [...platforms],
        format,
        merge,
        // Dedupe só faz sentido no artefato unido; desligado, o backend
        // preserva a plataforma real de cada linha.
        dedupe_platforms: merge && dedupe,
      };
      setResult(await ExportMultiText(req));
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      sendErrorNotification(e);
    } finally {
      setBusy(false);
    }
  }, [busy, versions, platforms, format, merge, dedupe]);

  return (
    <div className="flex h-full min-h-0 flex-col gap-3 overflow-y-auto p-4 text-sm">
      <p className="text-muted-foreground">
        Exporta o texto da mesma árvore em várias versões e plataformas de uma vez, gravando em{' '}
        <code>mods/exports</code>. Sem unir, sai um artefato por combinação; unindo, sai um artefato
        multi (opcionalmente com as linhas portáveis reduzidas à plataforma <code>common</code>).
      </p>

      <div className="grid gap-3 sm:grid-cols-2">
        <CheckGroup
          title="Versões"
          items={GAME_VERSIONS}
          selected={versions}
          disabled={busy}
          onToggle={(id) => setVersions((prev) => toggleInSet(prev, id))}
        />
        <CheckGroup
          title="Plataformas"
          items={PLATFORMS}
          selected={platforms}
          disabled={busy}
          onToggle={(id) => setPlatforms((prev) => toggleInSet(prev, id))}
        />
      </div>

      <div className="flex flex-wrap items-center gap-4">
        <label className="flex items-center gap-1.5 text-xs">
          Formato
          <select
            className="rounded-md border border-input bg-transparent px-2 py-1 text-xs"
            value={format}
            disabled={busy}
            onChange={(e) => setFormat(e.target.value)}
          >
            {FORMATS.map((f) => (
              <option key={f.id} value={f.id}>
                {f.label}
              </option>
            ))}
          </select>
        </label>

        <div className="flex items-center gap-1.5 text-xs">
          <Checkbox
            id="multi-export-merge"
            checked={merge}
            disabled={busy}
            onCheckedChange={(checked) => setMerge(checked === true)}
          />
          <Label htmlFor="multi-export-merge" className="cursor-pointer font-normal">
            Unir em um arquivo
          </Label>
        </div>

        {merge ? (
          <div className="flex items-center gap-1.5 text-xs">
            <Checkbox
              id="multi-export-dedupe"
              checked={dedupe}
              disabled={busy}
              onCheckedChange={(checked) => setDedupe(checked === true)}
            />
            <Label htmlFor="multi-export-dedupe" className="cursor-pointer font-normal">
              Deduplicar plataformas (common)
            </Label>
          </div>
        ) : null}
      </div>

      {error ? (
        <div
          className="rounded-md border border-destructive/50 bg-destructive/10 p-2 text-sm text-destructive"
          role="alert"
        >
          <p className="font-semibold">Aviso</p>
          <p className="mt-0.5 break-all">{error}</p>
        </div>
      ) : null}

      {result ? (
        <div className="space-y-2 rounded-md border p-2">
          <p className="text-sm font-semibold">Resultado</p>
          <div className="flex flex-wrap gap-1.5">
            <CountChip label="Arquivos" value={result.files.length} />
            <CountChip label="Rows" value={result.rows} />
            <CountChip label="Comuns" value={result.common} />
            <CountChip label="Específicas" value={result.specific} />
            <CountChip label="Content-only" value={result.content_only} />
            <CountChip label="Divergências" value={result.divergences} />
            <CountChip label="Pulados" value={result.skipped} />
          </div>
          {result.files.length > 0 ? (
            <ul className="space-y-0.5 font-mono text-[11px] break-all text-muted-foreground">
              {result.files.map((file) => (
                <li key={file}>{file}</li>
              ))}
            </ul>
          ) : null}
          {result.warnings.length > 0 ? (
            <ul className="list-disc space-y-0.5 pl-5 text-xs text-warning">
              {result.warnings.map((warning) => (
                <li key={warning}>{warning}</li>
              ))}
            </ul>
          ) : null}
          {result.scopes.some((scope) => scope.error || scope.reason) ? (
            <ul className="list-disc space-y-0.5 pl-5 text-xs text-muted-foreground">
              {result.scopes
                .filter((scope) => scope.error || scope.reason)
                .map((scope) => (
                  <li key={`${scope.version}|${scope.platform}`}>
                    {scope.version}/{scope.platform}: {scope.error || scope.reason}
                  </li>
                ))}
            </ul>
          ) : null}
        </div>
      ) : null}

      <div className="mt-auto flex shrink-0 items-center gap-2">
        <span className="mr-auto text-xs text-muted-foreground">
          {versions.size} versão(ões) × {platforms.size} plataforma(s)
          {busy ? ' · exportando…' : ''}
        </span>
        <Button type="button" variant="ghost" disabled={busy} onClick={close}>
          Fechar
        </Button>
        <Button type="button" disabled={busy} onClick={() => void onExport()}>
          {busy ? (
            <Loader2 className="animate-spin" size={14} aria-hidden />
          ) : (
            <Download size={14} aria-hidden />
          )}
          Exportar
        </Button>
      </div>
    </div>
  );
}
