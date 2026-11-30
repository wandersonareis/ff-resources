'use client';

import type * as dto from '@ff-resources/ui/dto';
import { cn } from 'cn';
import { CircleHelp } from 'lucide-react';
import { useEffect, useState } from 'react';
import { ImportDestinationOptions } from '@/components/dialogs/import-destination-options';
import { IssueListDialog } from '@/components/dialogs/issue-list-dialog';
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
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { parseError } from '@/lib/ffx/error-handler';
import type { GameVersionId } from '@/lib/ffx/game-version';
import { getSkipIdenticalText } from '@/lib/ffx/import-preferences';
import { loggedToast as toast } from '@/lib/ffx/toast-logged';
import { importBulk, previewBulkImport } from '@/lib/ffx/tree-data';
import { useInsertAvailability } from '@/lib/ffx/use-insert-availability';
import { BulkImportReportDialog } from './bulk-import-report-dialog';

export type BulkMode = 'default' | 'binary' | 'text_image';

// Sumário do IMPORT EM LOTE do FF13.
//
// Fontes: mods/<part> (binários já comprimidos), mods/translated/text
// (artefatos no formato global de export) e mods/translated/images.
//
// A tela SEMPRE aparece. Sem avisos/erros ela é compacta; com problemas ela
// cresce (o Dialog não tem altura fixa — só as listas internas rolam).

const MODE_LABELS: Record<BulkMode, { label: string; hint: string }> = {
  default: {
    label: 'Padrão',
    hint: 'Importa binário e completa com texto/imagem',
  },
  binary: {
    label: 'Binário',
    hint: 'Apenas binários de mods/<part>',
  },
  text_image: {
    label: 'Texto/Imagem',
    hint: 'Apenas textos e imagens',
  },
};

/**
 * Contagens do que foi encontrado, em um bloco único, com a explicação do
 * sumário num help de HOVER — o texto longo não ocupa mais o topo do modal.
 */
function BulkCounts({
  preview,
  busy,
  version,
  format,
}: {
  preview: dto.BulkImportPreview | null;
  busy: boolean;
  version: GameVersionId;
  format: string;
}) {
  return (
    <div className="flex flex-wrap items-center gap-2">
      <Badge variant="outline">{preview?.binaries ?? 0} binário(s)</Badge>
      <Badge variant="outline">{preview?.texts ?? 0} texto(s)</Badge>
      <Badge variant="outline">{preview?.images ?? 0} imagem(ns)</Badge>
      {preview?.source_lang && preview?.target_lang ? (
        <Badge variant="outline">
          {preview.source_lang.toUpperCase()} → {preview.target_lang.toUpperCase()}
        </Badge>
      ) : null}
      {(preview?.ignored_language_artifacts ?? 0) > 0 ? (
        <Badge variant="outline" className="border-warning/50 text-warning">
          {preview?.ignored_language_artifacts ?? 0} fora do par
        </Badge>
      ) : null}
      {busy ? <span className="text-xs text-muted-foreground">lendo…</span> : null}
      <Tooltip>
        <TooltipTrigger asChild>
          <button
            type="button"
            className="inline-flex size-4 shrink-0 items-center justify-center rounded-full text-muted-foreground hover:text-foreground"
            aria-label="Detalhes do import em lote"
          >
            <CircleHelp size={14} />
          </button>
        </TooltipTrigger>
        <TooltipContent
          side="bottom"
          align="start"
          sideOffset={6}
          className="flex w-[32rem] max-w-[90vw] flex-col items-start gap-1.5 p-3 text-left text-xs leading-relaxed"
        >
          <p className="font-medium">Import em lote</p>
          <ul className="list-disc space-y-1 pl-4">
            <li>
              Fontes: binários de <code>mods/{version}</code>, textos no formato{' '}
              <b>{format.toUpperCase()}</b> (seletor global) e imagens exportadas (edits/images e
              translated/images).
            </li>
            <li>
              Compatibilidade validada em memória contra o destino: Comprimir lê o filelist/white
              bin primeiro e cai para <code>data/{version}</code>; só Inserir exige jogo válido e lê
              o filelist.
            </li>
            <li>Binário de texto: nenhuma chave em comum = incompatível; parcial = aviso.</li>
            <li>Binário de imagem: nome do registro + DX, dimensões e mipmaps.</li>
            <li>Binário válido vence texto e imagem no mesmo alvo.</li>
          </ul>
        </TooltipContent>
      </Tooltip>
    </div>
  );
}

export function BulkImportDialog({
  open,
  version,
  format,
  onOpenChange,
  onDone,
}: {
  open: boolean;
  version: GameVersionId;
  /** Formato do seletor global de export (json|strings|csv|xlsx|po). */
  format: string;
  onOpenChange: (open: boolean) => void;
  onDone: () => void;
}) {
  const [mode, setMode] = useState<BulkMode>('default');
  const [options, setOptions] = useState<dto.ImportDestination>({
    write_mods: true,
    insert_filelist: false,
  });
  const [preview, setPreview] = useState<dto.BulkImportPreview | null>(null);
  const [busy, setBusy] = useState(false);
  const [report, setReport] = useState<dto.BulkImportResult | null>(null);
  // Lista longa (275 avisos num caso real) vive em modal próprio; o sumário
  // só mostra a contagem e o gatilho.
  const [issuesOpen, setIssuesOpen] = useState<'warnings' | 'errors' | null>(null);

  useEffect(() => {
    if (!open || report !== null) return;
    let cancelled = false;
    setBusy(true);
    setPreview(null);
    previewBulkImport(version, mode, format, {
      ...options,
      skip_identical: getSkipIdenticalText(),
    })
      .then((p) => {
        if (!cancelled) setPreview(p);
      })
      .catch((error) => {
        if (!cancelled) toast.error(parseError(error));
      })
      .finally(() => {
        if (!cancelled) setBusy(false);
      });
    return () => {
      cancelled = true;
    };
  }, [open, mode, version, format, options, report]);

  const hasDestination = options.write_mods || options.insert_filelist;
  const insert = useInsertAvailability(version, options.insert_filelist);
  const insertBlocked = options.insert_filelist && !insert.available;
  const bin = mode === 'text_image' ? 0 : (preview?.selected_binaries ?? 0);
  const texts = mode === 'binary' ? 0 : (preview?.selected_texts ?? 0);
  const images = mode === 'binary' ? 0 : (preview?.selected_images ?? 0);
  const total = bin + texts + images;
  const warnings = preview?.warnings ?? [];
  const errors = preview?.errors ?? [];
  const expanded = warnings.length > 0 || errors.length > 0;
  const showBinaryHint = mode !== 'text_image' && bin > 0 && !options.insert_filelist;
  const binaryNeedsInsert = showBinaryHint && texts + images === 0;
  const canApply =
    preview !== null &&
    total > 0 &&
    hasDestination &&
    !binaryNeedsInsert &&
    !insertBlocked &&
    !busy;

  const apply = async (): Promise<void> => {
    if (!canApply) return;
    setBusy(true);
    const toastId = 'bulk-import';
    toast.loading('Importando em lote…', { id: toastId });
    try {
      const result = await importBulk(version, mode, format, {
        ...options,
        skip_identical: getSkipIdenticalText(),
      });
      const issues = result.issues ?? [];
      const warns = result.warnings ?? [];
      if (issues.length === 0 && warns.length === 0) {
        toast.success(
          `Importado: ${result.applied} arquivo(s) — ` +
            `${result.binaries_applied} binário(s), ${result.texts_applied} texto(s), ` +
            `${result.images_applied} imagem(ns).`,
          { id: toastId },
        );
        onDone();
        onOpenChange(false);
        return;
      }
      toast.info('Importação concluída com pendências.', { id: toastId });
      setReport(result);
    } catch (error) {
      toast.error(parseError(error), { id: toastId });
    } finally {
      setBusy(false);
    }
  };

  return (
    <>
      <Dialog
        open={open && report === null}
        onOpenChange={(next) => {
          if (!next && !busy) onOpenChange(false);
        }}
      >
        <DialogContent
          className={cn(
            'flex max-h-[85vh] flex-col overflow-hidden',
            expanded ? 'sm:max-w-3xl' : 'sm:max-w-md',
          )}
        >
          <DialogHeader>
            <DialogTitle>Importar em lote</DialogTitle>
            <DialogDescription>
              Confira o que será aplicado e escolha o modo e o destino.
            </DialogDescription>
          </DialogHeader>

          <div className="min-h-0 flex-1 space-y-3 overflow-y-auto pr-1">
            <BulkCounts preview={preview} busy={busy} version={version} format={format} />

            <div className="space-y-1 rounded-md border p-2">
              <p className="text-xs font-medium text-muted-foreground">O que será aplicado</p>
              <p className="text-sm">
                {bin} binário(s) · {texts} texto(s) · {images} imagem(ns)
              </p>
              {(preview?.ignored_texts ?? 0) + (preview?.ignored_images ?? 0) > 0 ? (
                <p className="text-xs text-muted-foreground">
                  Ignorados pela precedência: {preview?.ignored_texts ?? 0} texto(s) e{' '}
                  {preview?.ignored_images ?? 0} imagem(ns).
                </p>
              ) : null}
            </div>

            <fieldset className="space-y-1.5">
              <legend className="text-xs font-medium text-muted-foreground">Modo</legend>
              <div className="flex flex-wrap gap-2">
                {(Object.keys(MODE_LABELS) as BulkMode[]).map((m) => (
                  <label
                    key={m}
                    title={MODE_LABELS[m].hint}
                    className="flex min-w-[7.5rem] flex-1 cursor-pointer items-center gap-2 rounded-md border p-2 text-sm has-checked:border-primary"
                  >
                    <input
                      type="radio"
                      name="bulk-mode"
                      checked={mode === m}
                      disabled={busy}
                      onChange={() => setMode(m)}
                    />
                    <span className="font-medium">{MODE_LABELS[m].label}</span>
                  </label>
                ))}
              </div>
            </fieldset>

            <ImportDestinationOptions
              options={options}
              onChange={setOptions}
              disabled={busy}
              idPrefix="bulk-import-dest"
            />

            {showBinaryHint ? (
              <p className="text-xs text-warning">
                Os binários já estão em mods/. Marque <b>Inserir</b> para indexá-los no filelist.
              </p>
            ) : null}

            {!hasDestination ? (
              <p className="text-xs text-warning">Marque Converter ou Inserir.</p>
            ) : null}

            {insertBlocked ? (
              <p className="rounded-md border border-warning/50 bg-warning/10 p-2 text-xs text-warning">
                Inserir exige a instalação do jogo válida: {insert.reason}
              </p>
            ) : null}

            {preview && total === 0 && !busy ? (
              <p className="text-sm text-muted-foreground">
                Nada a importar neste modo com as fontes atuais.
              </p>
            ) : null}

            {errors.length > 0 ? (
              <div className="rounded-md border border-destructive/50 bg-destructive/10 p-2 text-sm text-destructive">
                <p className="font-semibold">Erro(s) encontrado(s) ({errors.length})</p>
                <p className="mt-0.5 text-xs">
                  Falhas por arquivo já detectadas no preview; o restante do lote segue.
                </p>
                <Button
                  size="sm"
                  variant="outline"
                  className="mt-2 border-destructive/50 text-destructive hover:text-destructive"
                  onClick={() => setIssuesOpen('errors')}
                >
                  Ver erros
                </Button>
              </div>
            ) : null}

            {warnings.length > 0 ? (
              <div className="rounded-md border border-warning/50 bg-warning/10 p-2 text-sm text-warning">
                <p className="font-semibold">Aviso(s) ({warnings.length})</p>
                <p className="mt-0.5 text-xs">
                  Itens que não existem em data/{version} ou não puderam ser lidos. Eles ficam de
                  fora; o restante importa normalmente.
                </p>
                <Button
                  size="sm"
                  variant="outline"
                  className="mt-2 border-warning/50 text-warning hover:text-warning"
                  onClick={() => setIssuesOpen('warnings')}
                >
                  Ver avisos
                </Button>
              </div>
            ) : null}
          </div>

          <DialogFooter>
            <Button variant="outline" disabled={busy} onClick={() => onOpenChange(false)}>
              Cancelar
            </Button>
            <Button disabled={!canApply} onClick={() => void apply()}>
              {expanded ? 'Importar mesmo assim' : 'Importar'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <IssueListDialog
        open={issuesOpen !== null}
        onOpenChange={(next) => {
          if (!next) setIssuesOpen(null);
        }}
        title={
          issuesOpen === 'errors'
            ? `Erros do import (${errors.length})`
            : `Avisos do import (${warnings.length})`
        }
        description={
          issuesOpen === 'errors'
            ? 'Falhas por arquivo detectadas no preview deste lote.'
            : 'Itens ignorados porque o alvo não existe em data/ ou não pôde ser lido.'
        }
        items={issuesOpen === 'errors' ? errors : warnings}
        tone={issuesOpen === 'errors' ? 'destructive' : 'warning'}
      />

      <BulkImportReportDialog
        report={report}
        open={report !== null}
        onOpenChange={(next) => {
          if (next) return;
          setReport(null);
          onDone();
          onOpenChange(false);
        }}
      />
    </>
  );
}
