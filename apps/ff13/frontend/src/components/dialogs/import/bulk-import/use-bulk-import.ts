import { showOperationResult, soleFormatToSelect } from '@ff-resources/ui';
import type * as dto from '@ff-resources/ui/dto';
import { useEffect, useRef, useState } from 'react';
import { parseError } from '@/lib/ffx/error-handler';
import type { GameVersionId } from '@/lib/ffx/game-version';
import { setSkipIdenticalText, useSkipIdenticalText } from '@/lib/ffx/import-preferences';
import { loggedToast as toast } from '@/lib/ffx/toast-logged';
import { importBulk, listImportSources, previewBulkImport } from '@/lib/ffx/tree-data';
import { useInsertAvailability } from '@/lib/ffx/use-insert-availability';
import type { BulkMode } from './bulk-import-labels';

/**
 * Estado e efeitos do import em lote. A UI (dialog + seções) fica no
 * `bulk-import-dialog.tsx`; aqui mora o fluxo: detectar fontes, montar o
 * preview a cada mudança de modo/destino e aplicar o lote.
 */
export function useBulkImport({
  open,
  version,
  onDone,
  onOpenChange,
}: {
  open: boolean;
  version: GameVersionId;
  onDone: () => void;
  onOpenChange: (open: boolean) => void;
}) {
  const skipIdentical = useSkipIdenticalText();
  const [mode, setMode] = useState<BulkMode>('default');
  const [options, setOptions] = useState<dto.ImportDestination>({
    write_mods: true,
    insert_filelist: false,
  });
  // Fontes do lote. edits é opt-in: a pasta de exportação não deve entrar por
  // engano no import de tradução.
  const [includeExports, setIncludeExports] = useState(false);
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
      setIncludeExports(false);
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
    void listImportSources(version, mode, selectedFormat, includeExports)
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
  }, [open, version, mode, selectedFormat, includeExports]);

  useEffect(() => {
    if (!open) return;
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
      include_exports: includeExports,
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
  }, [open, mode, version, selectedFormat, options, includeExports, skipIdentical, sources]);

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
  const expanded = warnings.length > 0 || errors.length > 0;
  const showBinaryHint = mode !== 'text_image' && bin > 0 && !options.insert_filelist;
  const binaryNeedsInsert = showBinaryHint && texts + images === 0;
  // Com texto disponível e modo que inclui texto, o formato é obrigatório.
  const needsTextFormat =
    mode !== 'binary' && availableFormats.length > 0 && selectedFormat.trim() === '';
  // Nada detectado nas fontes do modo: o preview nem roda, então a UI precisa
  // dizer que não há o que importar. "sourcesBlocked" também cobre 2+ fontes
  // sem seleção; separar os dois evita pedir para selecionar o que não existe.
  const sourcesEmpty = detectedSources !== null && detectedSources.length === 0;
  const needsSourceSelection = !sourcesEmpty && sources !== null && sources.length === 0;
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

  const toggleSource = (variant: string, checked: boolean): void => {
    setSources((prev) => {
      const current = new Set(prev ?? []);
      if (checked) current.add(variant);
      else current.delete(variant);
      return [...current];
    });
  };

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
        include_exports: includeExports,
        ...(resolution ? { filelist_conflict_resolution: resolution } : {}),
      });
      const issues = result.issues ?? [];
      const warns = result.warnings ?? [];
      const groups = new Map<string, string[]>();
      for (const issue of issues) {
        const key = issue.kind || 'other';
        const list = groups.get(key) ?? [];
        list.push(`${issue.path ? `${issue.path}: ` : ''}${issue.reason}`);
        groups.set(key, list);
      }
      const kindLabels: Record<string, string> = {
        text: 'Texto',
        image: 'Imagem',
        binary: 'Binário',
      };
      const sections = [
        ...[...groups.entries()].map(([kind, items]) => ({
          title: `${kindLabels[kind] ?? kind} (${items.length})`,
          items,
          tone: 'error' as const,
        })),
        ...(warns.length > 0
          ? [{ title: `Avisos (${warns.length})`, items: warns, tone: 'warning' as const }]
          : []),
      ];
      showOperationResult({
        kind: 'import',
        tone: issues.length > 0 || warns.length > 0 ? 'warning' : 'success',
        title: 'Importar em lote',
        summary:
          `Importado: ${result.applied} arquivo(s) — ` +
          `${result.binaries_applied} binário(s), ${result.texts_applied} texto(s), ` +
          `${result.changed_texts} linha(s) alterada(s), ${result.images_applied} imagem(ns).`,
        sections,
      });
      onDone();
      onOpenChange(false);
    } catch (error) {
      toast.error(parseError(error), { id: toastId });
    } finally {
      setBusy(false);
    }
  };

  return {
    skipIdentical,
    setSkipIdentical: setSkipIdenticalText,
    mode,
    setMode,
    options,
    setOptions,
    includeExports,
    setIncludeExports,
    detectedSources,
    sources,
    toggleSource,
    selectedFormat,
    setSelectedFormat,
    preview,
    conflictOpen,
    setConflictOpen,
    busy,
    busyLabel,
    issuesOpen,
    setIssuesOpen,
    availableFormats,
    hasDestination,
    insert,
    insertBlocked,
    bin,
    texts,
    images,
    total,
    warnings,
    errors,
    expanded,
    showBinaryHint,
    binaryNeedsInsert,
    needsTextFormat,
    sourcesEmpty,
    needsSourceSelection,
    sourcesBlocked,
    canApply,
    conflict,
    conflictBlocked,
    apply,
  };
}
