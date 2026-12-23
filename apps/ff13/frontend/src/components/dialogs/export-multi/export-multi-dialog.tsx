'use client';

import { Loader2 } from 'lucide-react';
import { useState } from 'react';
import type {
  MultiExportRequest,
  MultiExportResult,
} from '@/adapters/ffxresources/backend/services/models';
import { ExportMultiText } from '@/adapters/ffxresources/textservice';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Label } from '@/components/ui/label';
import { parseError } from '@/lib/ffx/error-handler';
import { loggedToast as toast } from '@/lib/ffx/toast-logged';
import { artifactPlatformLabel } from '@/lib/parts/platform-store';

/** Opções fixas do export multi (espelham o vocabulário do backend). */
const PARTS = [
  { value: 'part1', label: 'Parte 1' },
  { value: 'part2', label: 'Parte 2' },
  { value: 'part3', label: 'Parte 3' },
] as const;

const PLATFORMS = [
  { value: 'steam', label: 'Steam' },
  { value: 'ps3', label: 'PS3' },
  { value: 'x360', label: 'Xbox 360' },
] as const;

const VARIANTS = [
  { value: 'u', label: 'u' },
  { value: 'c', label: 'c' },
  { value: 'a', label: 'a' },
  { value: 'v', label: 'v' },
] as const;

const FORMATS = [
  { value: 'json', label: 'JSON' },
  { value: 'strings', label: '.strings' },
  { value: 'csv', label: 'CSV' },
  { value: 'xlsx', label: 'XLSX' },
  { value: 'po', label: 'PO' },
] as const;

type Option = { value: string; label: string };

function toggle(list: string[], value: string): string[] {
  return list.includes(value) ? list.filter((item) => item !== value) : [...list, value];
}

/** Grupo de checkboxes com legenda e dica opcional. */
function CheckGroup({
  idPrefix,
  legend,
  items,
  selected,
  disabled,
  hint,
  onChange,
}: {
  idPrefix: string;
  legend: string;
  items: readonly Option[];
  selected: string[];
  disabled?: boolean;
  hint?: string;
  onChange: (value: string) => void;
}) {
  return (
    <fieldset className="space-y-1.5">
      <legend className="text-xs font-semibold text-muted-foreground">{legend}</legend>
      <div className="flex flex-wrap gap-x-4 gap-y-1.5">
        {items.map((item) => (
          <div key={item.value} className="flex items-center gap-1.5">
            <Checkbox
              id={`${idPrefix}-${item.value}`}
              checked={selected.includes(item.value)}
              disabled={disabled}
              onCheckedChange={() => onChange(item.value)}
            />
            <Label htmlFor={`${idPrefix}-${item.value}`} className="font-normal">
              {item.label}
            </Label>
          </div>
        ))}
      </div>
      {hint ? <p className="text-xs text-muted-foreground">{hint}</p> : null}
    </fieldset>
  );
}

/** Resumo do MultiExportResult: totais, arquivos, avisos e escopos pulados. */
function ExportMultiResultView({ result }: { result: MultiExportResult }) {
  const totals: Array<{ label: string; value: number }> = [
    { label: 'arquivos', value: result.files.length },
    { label: 'rows', value: result.rows },
    { label: 'comuns', value: result.common },
    { label: 'específicas', value: result.specific },
    { label: 'content-only', value: result.content_only },
    { label: 'divergências', value: result.divergences },
    { label: 'pulados', value: result.skipped },
  ];
  const problemScopes = result.scopes.filter((scope) => scope.error || scope.reason);
  return (
    <div className="space-y-2 rounded-md border p-2 text-sm" data-testid="export-multi-result">
      <div className="flex flex-wrap gap-1.5">
        {totals.map((total) => (
          <Badge key={total.label} variant="outline">
            {total.label}: {total.value}
          </Badge>
        ))}
      </div>
      {result.files.length > 0 ? (
        <details>
          <summary className="cursor-pointer text-xs font-semibold">
            Arquivos gerados ({result.files.length})
          </summary>
          <ul className="mt-1 list-disc space-y-0.5 pl-5 font-mono text-xs">
            {result.files.map((file) => (
              <li key={file} className="break-all">
                {file}
              </li>
            ))}
          </ul>
        </details>
      ) : null}
      {result.warnings.length > 0 ? (
        <div>
          <p className="text-xs font-semibold text-warning">Avisos</p>
          <ul className="list-disc pl-5 text-xs text-muted-foreground">
            {result.warnings.map((warning) => (
              <li key={warning}>{warning}</li>
            ))}
          </ul>
        </div>
      ) : null}
      {problemScopes.length > 0 ? (
        <details>
          <summary className="cursor-pointer text-xs font-semibold">
            Escopos com problema ({problemScopes.length})
          </summary>
          <ul className="mt-1 list-disc pl-5 text-xs text-muted-foreground">
            {problemScopes.map((scope) => (
              <li key={`${scope.part}-${scope.platform}-${scope.variant ?? ''}`}>
                {scope.part}/{artifactPlatformLabel(scope.platform)}
                {scope.variant ? `/${scope.variant}` : ''}: {scope.error || scope.reason}
              </li>
            ))}
          </ul>
        </details>
      ) : null}
    </div>
  );
}

/**
 * Diálogo do export multi-escopo: a mesma árvore de texto lida em várias
 * parts, plataformas e variantes de áudio. A chamada ao backend é assíncrona
 * (a UI continua interativa); o resultado fica no próprio diálogo com os
 * totais do MultiExportResult e os arquivos gerados.
 */
export function ExportMultiDialog({
  open,
  onOpenChange,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const [parts, setParts] = useState<string[]>(PARTS.map((part) => part.value));
  const [platforms, setPlatforms] = useState<string[]>(PLATFORMS.map((platform) => platform.value));
  // Vazio = todas as variantes de áudio de cada part (a decisão é do backend).
  const [variants, setVariants] = useState<string[]>([]);
  const [format, setFormat] = useState('json');
  const [merge, setMerge] = useState(false);
  const [dedupePlatforms, setDedupePlatforms] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<MultiExportResult | null>(null);

  const validation =
    parts.length === 0
      ? 'Marque ao menos uma parte.'
      : platforms.length === 0
        ? 'Marque ao menos uma plataforma.'
        : null;

  const onExport = async (): Promise<void> => {
    if (busy) return;
    if (validation) {
      setError(validation);
      return;
    }
    const request: MultiExportRequest = {
      parts,
      platforms,
      variants,
      format,
      merge,
      // Só faz sentido deduplicar quando tudo vai para um artefato só.
      dedupe_platforms: merge && dedupePlatforms,
    };
    setBusy(true);
    setError(null);
    setResult(null);
    try {
      const res = await ExportMultiText(request);
      setResult(res);
      toast.success(`Export multi-escopo: ${res.files.length} arquivo(s) gerado(s).`);
    } catch (err) {
      const message = parseError(err);
      setError(message);
      toast.error(message);
    } finally {
      setBusy(false);
    }
  };

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        // Durante o export o diálogo fica travado: fechar perderia o resumo.
        if (!next && busy) return;
        onOpenChange(next);
      }}
    >
      <DialogContent className="flex max-h-[85vh] flex-col overflow-hidden sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>Exportar textos multi-escopo</DialogTitle>
          <DialogDescription>
            Exporta as mesmas unidades de texto de várias partes, plataformas e variantes de áudio.
            Cada escopo vira um artefato, ou tudo num só com “Unir em um arquivo”.
          </DialogDescription>
        </DialogHeader>

        <div className="min-h-0 flex-1 space-y-4 overflow-y-auto pr-1">
          <CheckGroup
            idPrefix="multi-export-part"
            legend="Partes"
            items={PARTS}
            selected={parts}
            disabled={busy}
            onChange={(value) => setParts((prev) => toggle(prev, value))}
          />
          <CheckGroup
            idPrefix="multi-export-platform"
            legend="Plataformas"
            items={PLATFORMS}
            selected={platforms}
            disabled={busy}
            onChange={(value) => setPlatforms((prev) => toggle(prev, value))}
          />
          <CheckGroup
            idPrefix="multi-export-variant"
            legend="Variantes de áudio"
            items={VARIANTS}
            selected={variants}
            disabled={busy}
            hint="Nenhuma marcada = todas as variantes de cada parte."
            onChange={(value) => setVariants((prev) => toggle(prev, value))}
          />

          <div className="flex flex-wrap items-end gap-x-6 gap-y-3">
            <div className="space-y-1.5">
              <Label htmlFor="multi-export-format">Formato</Label>
              <select
                id="multi-export-format"
                className="border-input bg-background h-8 rounded-md border px-2 text-sm"
                value={format}
                disabled={busy}
                onChange={(event) => setFormat(event.currentTarget.value)}
              >
                {FORMATS.map((option) => (
                  <option key={option.value} value={option.value}>
                    {option.label}
                  </option>
                ))}
              </select>
            </div>

            <div className="flex items-center gap-1.5">
              <Checkbox
                id="multi-export-merge"
                checked={merge}
                disabled={busy}
                onCheckedChange={(checked) => setMerge(checked === true)}
              />
              <Label htmlFor="multi-export-merge" className="font-normal">
                Unir em um arquivo
              </Label>
            </div>

            {merge ? (
              <div className="flex items-center gap-1.5">
                <Checkbox
                  id="multi-export-dedupe"
                  checked={dedupePlatforms}
                  disabled={busy}
                  onCheckedChange={(checked) => setDedupePlatforms(checked === true)}
                />
                <Label htmlFor="multi-export-dedupe" className="font-normal">
                  Deduplicar plataformas (common)
                </Label>
              </div>
            ) : null}
          </div>

          {error ? (
            <p
              role="alert"
              className="rounded-md border border-destructive/40 bg-destructive/10 p-2 text-sm text-destructive"
            >
              {error}
            </p>
          ) : null}

          {result ? <ExportMultiResultView result={result} /> : null}
        </div>

        <DialogFooter>
          <Button variant="outline" disabled={busy} onClick={() => onOpenChange(false)}>
            Fechar
          </Button>
          <Button disabled={busy} onClick={() => void onExport()}>
            {busy ? <Loader2 size={14} className="animate-spin" /> : null}
            {busy ? 'Exportando…' : 'Exportar'}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
