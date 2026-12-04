'use client';

import { ImportFormatSelector, importFormatLabel, soleFormatToSelect } from '@ff-resources/ui';
import type * as dto from '@ff-resources/ui/dto';
import { cn } from 'cn';
import { CircleHelp } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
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
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { parseError } from '@/lib/ffx/error-handler';
import type { GameVersionId } from '@/lib/ffx/game-version';
import { setSkipIdenticalText, useSkipIdenticalText } from '@/lib/ffx/import-preferences';
import { loggedToast as toast } from '@/lib/ffx/toast-logged';
import { importBulk, listImportSources, previewBulkImport } from '@/lib/ffx/tree-data';
import { useInsertAvailability } from '@/lib/ffx/use-insert-availability';
import { BulkImportLoadingDialog } from './bulk-import-loading-dialog';
import { BulkImportReportDialog } from './bulk-import-report-dialog';
import { FilelistConflictDialog } from './filelist-conflict-dialog';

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

const ARTIFACT_STATE_LABELS: Record<string, string> = {
  applied: 'Aplicar',
  ignored_binary: 'Ignorado (binário)',
  unchanged: 'Sem alteração',
  partial: 'Parcial',
  error: 'Erro',
  duplicate: 'Duplicado',
  empty: 'Vazio',
};

function sourceLabel(variant: string): string {
  if (variant === 'neutral') return 'Neutro';
  if (variant === 'u' || variant === 'a') return `Inglês (${variant})`;
  if (variant === 'c' || variant === 'v') return `Japonês (${variant})`;
  return variant;
}

function neutralDestination(sources: string[]): string {
  const selected = new Set(sources);
  const hasEnglish = selected.has('u') || selected.has('a');
  const hasJapanese = selected.has('c') || selected.has('v');
  if (hasEnglish && hasJapanese) return 'Não usado';
  if (hasEnglish) return 'Japonês';
  if (hasJapanese) return 'Inglês';
  return 'Inglês + Japonês';
}

function artifactStateClass(state: string): string {
  switch (state) {
    case 'applied':
      return 'text-success';
    case 'partial':
      return 'text-warning';
    case 'error':
      return 'text-destructive';
    default:
      return 'text-muted-foreground';
  }
}

/**
 * Contagens do que foi encontrado, em um bloco único, com a explicação do
 * sumário num help de HOVER — o texto longo não ocupa mais o topo do modal.
 */
function BulkCounts({
  preview,
  version,
  selectedFormat,
}: {
  preview: dto.BulkImportPreview | null;
  version: GameVersionId;
  selectedFormat: string;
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
          className="flex w-lg max-w-[90vw] flex-col items-start gap-1.5 p-3 text-left text-xs leading-relaxed"
        >
          <p className="font-medium">Import em lote</p>
          <ul className="list-disc space-y-1 pl-4">
            <li>
              Fontes: binários de <code>mods/{version}</code>, textos de{' '}
              <code>mods/translated/text</code> e imagens de <code>mods/translated/images</code>.
            </li>
            <li>
              <code>mods/edits</code> e <code>mods/edits/images</code> só entram com{' '}
              <b>Incluir exportados</b> marcado.
            </li>
            <li>
              O formato do texto é uma escolha explícita: o lote lê só o formato selecionado
              {selectedFormat ? ` (${importFormatLabel(selectedFormat)})` : ''} e não faz fallback.
              Quando existe só um formato na pasta, ele é marcado automaticamente.
            </li>
            <li>
              Compatibilidade validada em memória contra o destino: Comprimir lê o filelist/white
              bin primeiro e cai para <code>data/{version}</code>; só Inserir exige jogo válido e lê
              o filelist.
            </li>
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
  onOpenChange,
  onDone,
}: {
  open: boolean;
  version: GameVersionId;
  onOpenChange: (open: boolean) => void;
  onDone: () => void;
}) {
  const skipIdentical = useSkipIdenticalText();
  const [mode, setMode] = useState<BulkMode>('default');
  const [options, setOptions] = useState<dto.ImportDestination>({
    write_mods: true,
    insert_filelist: false,
  });
  // Fontes do lote. edits é opt-in: a pasta de exportação não deve entrar por
  // engano no import de tradução.
  const [includeEdits, setIncludeEdits] = useState(false);
  // null = binding antigo sem detector (fluxo legado, sem seletor).
  const [detectedSources, setDetectedSources] = useState<dto.ImportSource[] | null>(null);
  const [sources, setSources] = useState<string[] | null>(null);
  // Binding antigo pode não ter ListImportSources; nesse caso o preview do
  // bulk já devolve detected_sources e inicializa o seletor.
  const sourcesInitialized = useRef(false);
  // Formato do texto: a lista vem de preview.available_formats. Sem escolha
  // manual só quando há mais de um formato — com um único detectado o lote
  // marca sozinho (não existe ambiguidade a resolver).
  const [selectedFormat, setSelectedFormat] = useState('');
  const [preview, setPreview] = useState<dto.BulkImportPreview | null>(null);
  const [conflictOpen, setConflictOpen] = useState(false);
  const [busy, setBusy] = useState(false);
  const [busyLabel, setBusyLabel] = useState({
    title: 'Lendo o lote…',
    detail: 'Verificando binários, textos e imagens nas fontes.',
  });
  const [report, setReport] = useState<dto.BulkImportResult | null>(null);
  // Lista longa (275 avisos num caso real) vive em modal próprio; o sumário
  // só mostra a contagem e o gatilho.
  const [issuesOpen, setIssuesOpen] = useState<'warnings' | 'errors' | null>(null);

  // Cada abertura começa sem formato escolhido (nada de herdar o formato do
  // export ou a última escolha: evita importar um formato desatualizado).
  // Com um único formato detectado, o efeito abaixo marca sozinho.
  // O reset acontece no FECHAMENTO para a próxima abertura já nascer limpa.
  useEffect(() => {
    if (!open) {
      setSelectedFormat('');
      setIncludeEdits(false);
      setDetectedSources(null);
      setSources(null);
      sourcesInitialized.current = false;
    }
  }, [open]);

  // Detector de fontes: só aparece se o binding existir. Com 1 fonte ela já vem
  // marcada; com 2+ o usuário escolhe (nada marcado).
  useEffect(() => {
    if (!open) return;
    if (typeof listImportSources !== 'function') {
      setDetectedSources(null);
      setSources(null);
      sourcesInitialized.current = false;
      return;
    }
    let cancelled = false;
    void listImportSources(version, mode, selectedFormat, includeEdits)
      .then((list) => {
        if (cancelled) return;
        setDetectedSources(list);
        if (list === null) {
          sourcesInitialized.current = false;
          setSources(null);
          return;
        }
        sourcesInitialized.current = true;
        setSources((prev) => {
          const valid = (prev ?? []).filter((v) => list.some((src) => src.variant === v));
          if (valid.length > 0) return valid;
          return list.length === 1 ? [list[0].variant] : [];
        });
      })
      .catch((error) => {
        if (!cancelled) toast.error(parseError(error));
      });
    return () => {
      cancelled = true;
    };
  }, [open, version, mode, selectedFormat, includeEdits]);

  useEffect(() => {
    if (!open || report !== null) return;
    if (sources !== null && sources.length === 0) {
      setPreview(null);
      setBusy(false);
      return;
    }
    let cancelled = false;
    setBusyLabel({
      title: 'Lendo o lote…',
      detail: 'Verificando binários, textos e imagens nas fontes.',
    });
    setBusy(true);
    previewBulkImport(version, mode, selectedFormat, {
      ...options,
      ...(sources !== null ? { sources } : {}),
      skip_identical: skipIdentical,
      include_edits: includeEdits,
    })
      .then((p) => {
        if (cancelled) return;
        setPreview(p);
        if (!sourcesInitialized.current && Array.isArray(p?.detected_sources)) {
          sourcesInitialized.current = true;
          setDetectedSources(p.detected_sources);
          setSources(p.detected_sources.length === 1 ? [p.detected_sources[0].variant] : []);
        }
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
  }, [open, mode, version, selectedFormat, options, report, includeEdits, skipIdentical, sources]);

  // Se o formato escolhido sumir da detecção (ex.: checkbox edits mudou),
  // limpa a seleção para o usuário escolher de novo.
  useEffect(() => {
    if (!selectedFormat || !preview) return;
    if (!(preview.available_formats ?? []).some((f) => f.format === selectedFormat)) {
      setSelectedFormat('');
    }
  }, [preview, selectedFormat]);

  // Um único formato detectado em translated/text/<part>: não há ambiguidade,
  // então marca sozinho. Com 2+ a escolha continua explícita — o lote lê um
  // formato só e não pode adivinhar qual está atualizado.
  useEffect(() => {
    if (!open || !preview || mode === 'binary') return;
    const only = soleFormatToSelect(preview.available_formats ?? [], selectedFormat);
    if (only) setSelectedFormat(only);
  }, [open, preview, mode, selectedFormat]);

  const availableFormats = preview?.available_formats ?? [];
  const hasDestination = options.write_mods || options.insert_filelist;
  const insert = useInsertAvailability(version, options.insert_filelist);
  const insertBlocked = options.insert_filelist && !insert.available;
  const bin = mode === 'text_image' ? 0 : (preview?.selected_binaries ?? 0);
  const texts = mode === 'binary' ? 0 : (preview?.selected_texts ?? 0);
  const images = mode === 'binary' ? 0 : (preview?.selected_images ?? 0);
  const total = bin + texts + images;
  const warnings = preview?.warnings ?? [];
  const errors = preview?.errors ?? [];
  const artifacts = preview?.artifacts ?? [];
  const expanded = warnings.length > 0 || errors.length > 0;
  const showBinaryHint = mode !== 'text_image' && bin > 0 && !options.insert_filelist;
  const binaryNeedsInsert = showBinaryHint && texts + images === 0;
  // Com texto disponível e modo que inclui texto, o formato é obrigatório.
  const needsTextFormat =
    mode !== 'binary' && availableFormats.length > 0 && selectedFormat.trim() === '';
  const sourcesBlocked = sources !== null && sources.length === 0;
  const canApply =
    preview !== null &&
    total > 0 &&
    hasDestination &&
    !binaryNeedsInsert &&
    !insertBlocked &&
    !needsTextFormat &&
    !sourcesBlocked &&
    !busy;

  const conflict = preview?.conflict;
  const conflictBlocked = options.insert_filelist && Boolean(conflict?.changed);

  const apply = async (resolution?: string): Promise<void> => {
    if (!canApply) return;
    setBusyLabel({
      title: 'Importando em lote…',
      detail: 'Gravando os arquivos no destino escolhido.',
    });
    setBusy(true);
    const toastId = 'bulk-import';
    try {
      const result = await importBulk(version, mode, selectedFormat, {
        ...options,
        ...(sources !== null ? { sources } : {}),
        skip_identical: skipIdentical,
        include_edits: includeEdits,
        ...(resolution ? { filelist_conflict_resolution: resolution } : {}),
      });
      const issues = result.issues ?? [];
      const warns = result.warnings ?? [];
      if (issues.length === 0 && warns.length === 0) {
        toast.success(
          `Importado: ${result.applied} arquivo(s) — ` +
            `${result.binaries_applied} binário(s), ${result.texts_applied} texto(s), ` +
            `${result.changed_texts} linha(s) alterada(s), ${result.images_applied} imagem(ns).`,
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
        <DialogContent className="flex max-h-[85vh] flex-col overflow-hidden sm:max-w-2xl">
          <DialogHeader>
            <DialogTitle>Importar em lote</DialogTitle>
            <DialogDescription>
              Escolha o formato do texto, o modo e o destino antes de importar.
            </DialogDescription>
          </DialogHeader>

          <div className="min-h-0 flex-1 space-y-3 overflow-y-auto pr-1">
            <BulkCounts preview={preview} version={version} selectedFormat={selectedFormat} />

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
                      onChange={() => setMode(m)}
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
                  checked={includeEdits}
                  disabled={busy}
                  onChange={(event) => setIncludeEdits(event.target.checked)}
                />
                <span>
                  <span className="font-medium">Incluir exportados (mods/edits)</span>
                  <span className="block text-xs text-muted-foreground">
                    Textos de <code>mods/edits</code> e DDS de <code>mods/edits/images</code>.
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
                  onChange={(event) => setSkipIdenticalText(event.target.checked)}
                />
                <span>
                  <span className="font-medium">Pular linhas idênticas no import</span>
                  <span className="block text-xs text-muted-foreground">
                    Ligado: pula as linhas iguais ao ZTR atual e ao original; só entram as
                    modificadas. Desligado: as iguais também entram (inclusive voltar ao original).
                  </span>
                </span>
              </label>
            </div>

            {sourcesBlocked ? (
              <p className="text-sm text-muted-foreground">
                Selecione uma fonte acima para carregar os formatos de texto.
              </p>
            ) : (
              <ImportFormatSelector
                formats={availableFormats}
                selected={selectedFormat}
                onSelect={setSelectedFormat}
                disabled={busy || mode === 'binary'}
              />
            )}

            {detectedSources !== null ? (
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
                            onChange={(event) => {
                              setSources((prev) => {
                                const current = new Set(prev ?? []);
                                if (event.target.checked) current.add(src.variant);
                                else current.delete(src.variant);
                                return [...current];
                              });
                            }}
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
            ) : null}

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

            {needsTextFormat ? (
              <p className="text-sm text-warning">Selecione o formato do texto para continuar.</p>
            ) : null}

            {sourcesBlocked ? (
              <p className="text-sm text-warning">
                Selecione ao menos uma fonte detectada para continuar.
              </p>
            ) : null}

            {preview && total === 0 && !busy && !needsTextFormat ? (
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
                  Itens que ficaram de fora do lote ou não têm o que importar. O restante importa
                  normalmente.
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

            <div className="space-y-1 rounded-md border p-2">
              <p className="text-xs font-medium text-muted-foreground">O que será aplicado</p>
              <p className="text-sm">
                {bin} binário(s) · {texts} texto(s) · {images} imagem(ns)
              </p>
              {mode !== 'binary' ? (
                <p className="text-sm">
                  <b>{preview?.changed_texts ?? 0}</b> linha(s) modificada(s) a aplicar
                </p>
              ) : null}
              {(preview?.ignored_texts ?? 0) + (preview?.ignored_images ?? 0) > 0 ? (
                <p className="text-xs text-muted-foreground">
                  Ignorados pela precedência: {preview?.ignored_texts ?? 0} texto(s) e{' '}
                  {preview?.ignored_images ?? 0} imagem(ns).
                </p>
              ) : null}
              {(preview?.unchanged_texts ?? 0) > 0 ? (
                <p className="text-xs text-muted-foreground">
                  {preview?.unchanged_texts} texto(s) sem alteração (idênticos ao original) — nada a
                  aplicar.
                </p>
              ) : null}
              {(preview?.ignored_texts ?? 0) > 0 && mode === 'default' ? (
                <p className="text-xs text-warning">
                  Já existe binário em mods/{version} para o mesmo alvo. Use o modo Texto/Imagem
                  para reaplicar os textos.
                </p>
              ) : null}
              {mode !== 'binary' && artifacts.length > 0 ? (
                <div className="space-y-1 pt-1">
                  <p className="text-xs font-medium text-muted-foreground">Por artefato</p>
                  <Table containerClassName="max-h-48 overflow-auto rounded-md border">
                    <TableHeader className="sticky top-0 z-5">
                      <TableRow>
                        <TableHead className="sticky top-0 z-5 bg-popover">Artefato</TableHead>
                        <TableHead className="sticky top-0 z-5 bg-popover text-right">
                          Unidades
                        </TableHead>
                        <TableHead className="sticky top-0 z-5 bg-popover text-right">
                          Linhas
                        </TableHead>
                        <TableHead className="sticky top-0 z-5 bg-popover text-right">
                          Modificadas
                        </TableHead>
                        <TableHead className="sticky top-0 z-5 bg-popover">Situação</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {artifacts.map((artifact) => (
                        <TableRow key={artifact.path}>
                          <TableCell
                            className="max-w-[18rem] truncate font-mono text-xs"
                            title={artifact.path}
                          >
                            {artifact.path}
                          </TableCell>
                          <TableCell className="text-right tabular-nums">
                            {artifact.units}
                          </TableCell>
                          <TableCell className="text-right tabular-nums">{artifact.rows}</TableCell>
                          <TableCell
                            className={cn(
                              'text-right tabular-nums',
                              artifact.changed > 0 && 'font-semibold',
                            )}
                          >
                            {artifact.changed}
                          </TableCell>
                          <TableCell className={cn('text-xs', artifactStateClass(artifact.state))}>
                            {ARTIFACT_STATE_LABELS[artifact.state] ?? artifact.state}
                          </TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                  <p className="text-[11px] text-muted-foreground">
                    “Modificadas” é a contagem do artefato; o total acima é o que será aplicado
                    (binário vence e “Pular linhas” pode ignorar linhas).
                  </p>
                </div>
              ) : null}
            </div>
          </div>

          {conflictBlocked ? (
            <div className="rounded-md border border-warning/50 bg-warning/10 p-2 text-sm text-warning">
              <p className="font-semibold">Filelist alterado fora do app</p>
              <p className="mt-0.5">
                {conflict?.targets?.length ?? 0} alvo(s) do lote têm entrada diferente do backup. Ao
                Importar, escolha rebasear ou abortar; reverter não é oferecido nesse estado.
              </p>
            </div>
          ) : null}

          <DialogFooter>
            <Button variant="outline" disabled={busy} onClick={() => onOpenChange(false)}>
              Cancelar
            </Button>
            <Button
              disabled={!canApply}
              onClick={() => {
                if (conflictBlocked) {
                  setConflictOpen(true);
                  return;
                }
                void apply();
              }}
            >
              {expanded ? 'Importar mesmo assim' : 'Importar'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <FilelistConflictDialog
        open={conflictOpen}
        conflict={conflict}
        onOpenChange={setConflictOpen}
        onAbort={() => setConflictOpen(false)}
        onRebase={() => {
          setConflictOpen(false);
          void apply('rebase');
        }}
      />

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
            : 'Itens ignorados no preview: alvo ausente, ilegível ou sem nada a importar.'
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

      <BulkImportLoadingDialog open={busy} title={busyLabel.title} detail={busyLabel.detail} />
    </>
  );
}
