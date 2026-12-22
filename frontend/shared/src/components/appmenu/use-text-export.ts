'use client';

import { useCallback, useState } from 'react';
import type { PointedTextFile } from '../../api/GameApi';
import { getCurrentApi, hasCurrentApi } from '../../api/registry';
import { showOperationResult } from '../../app/operation-result-store';
import { ARTIFACT_VERSION_CURRENT } from '../../lib/artifact-version';

export type TextExportFormat = 'json' | 'strings' | 'csv' | 'xlsx' | 'po';

/** Versão do artefato gravada por este export: a atual (v4, identidade gtk1). */
export const TEXT_EXPORT_VERSION = ARTIFACT_VERSION_CURRENT;

/** Formatos de artefato de texto (mesmas chaves do export da árvore). */
export const TEXT_EXPORT_FORMATS: Array<{ key: TextExportFormat; label: string }> = [
  { key: 'json', label: 'JSON' },
  { key: 'strings', label: 'Strings' },
  { key: 'csv', label: 'CSV' },
  { key: 'xlsx', label: 'XLSX (Excel)' },
  { key: 'po', label: 'PO (gettext)' },
];

export type TextExportStatus = 'idle' | 'picking' | 'searching' | 'exporting';

/**
 * Estado da tela "Exportar texto" do appmenu (/w/#text-export).
 *
 * Fluxo APONTADO avulso e independente do app: seleciona binários de texto
 * (one-shot) OU busca uma pasta recursivamente, e exporta UM artefato por
 * binário ao lado de cada um (dedupe OFF — o padrão do avulso), com o nome do
 * próprio binário + a extensão do formato. Nenhuma aba ativa, part ou caminho
 * canônico do app participa. O visualizador (duplo clique) e a aba Data são
 * fatias próprias.
 *
 * A saída é sempre a gramática atual (v4, identidade `gtk1`); artefatos
 * legados (v1–v3) continuam legíveis pelo caminho de compatibilidade
 * (`SourceKey`) na importação.
 */
export function useTextExport() {
  const supported = hasCurrentApi() && Boolean(getCurrentApi().selectPointedTextFiles);
  const [status, setStatus] = useState<TextExportStatus>('idle');
  const [files, setFiles] = useState<PointedTextFile[]>([]);
  const [selected, setSelected] = useState<ReadonlySet<string>>(new Set());
  const [format, setFormat] = useState<TextExportFormat>('json');
  const [dedupe, setDedupe] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const busy = status !== 'idle';
  const selectedFiles = files.filter((f) => selected.has(f.path));

  const applyFiles = useCallback((list: PointedTextFile[]) => {
    setFiles(list);
    setSelected(new Set(list.map((f) => f.path)));
  }, []);

  const pick = useCallback(async () => {
    const api = getCurrentApi();
    if (!hasCurrentApi() || !api.selectPointedTextFiles) {
      setError('Exportar texto indisponível neste app.');
      return;
    }
    setStatus('picking');
    setError(null);
    try {
      const list = (await api.selectPointedTextFiles()) ?? [];
      applyFiles(list);
      setStatus('idle');
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      setStatus('idle');
    }
  }, [applyFiles]);

  const searchFolder = useCallback(async () => {
    const api = getCurrentApi();
    if (!hasCurrentApi() || !api.selectPointedTextFolder || !api.searchPointedTextFolder) {
      setError('Exportar texto indisponível neste app.');
      return;
    }
    setStatus('searching');
    setError(null);
    try {
      const dir = await api.selectPointedTextFolder();
      if (!dir) {
        setStatus('idle');
        return;
      }
      const list = (await api.searchPointedTextFolder(dir)) ?? [];
      applyFiles(list);
      if (list.length === 0) {
        setError(`Nenhum binário de texto encontrado em ${dir}.`);
      }
      setStatus('idle');
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      setStatus('idle');
    }
  }, [applyFiles]);

  const toggle = useCallback((path: string) => {
    setSelected((prev) => {
      const next = new Set(prev);
      if (next.has(path)) next.delete(path);
      else next.add(path);
      return next;
    });
  }, []);

  const selectAll = useCallback(() => {
    setSelected(new Set(files.map((f) => f.path)));
  }, [files]);

  const selectNone = useCallback(() => setSelected(new Set()), []);

  const onExportClick = useCallback(async () => {
    const api = getCurrentApi();
    if (selectedFiles.length === 0) return;
    if (dedupe) {
      // Artefato único (fusão de todos os textos em <pasta>/export/) — o
      // backend de fusão é a próxima fatia; por ora orienta manter OFF.
      setError(
        'Dedupe ligado (artefato único com todos os textos em export/) entra na próxima fatia — exporte com ele desligado por enquanto.',
      );
      return;
    }
    setStatus('exporting');
    setError(null);
    try {
      const res = (await api.exportPointedText?.(
        selectedFiles.map((f) => f.path),
        format,
        false,
      )) ?? {
        done: [],
        failed: [],
        skipped: [],
        total: 0,
      };
      const done = res.done ?? [];
      const failed = res.failed ?? [];
      const total = res.total ?? selectedFiles.length;
      showOperationResult({
        kind: 'export',
        tone: failed.length > 0 ? (done.length > 0 ? 'warning' : 'error') : 'success',
        title: 'Exportar texto',
        summary:
          failed.length > 0
            ? `Exportados ${done.length} de ${total} arquivo(s).`
            : `${done.length} arquivo(s) exportado(s) ao lado de cada binário.`,
        destination: done.length > 0 ? done[0] : undefined,
        sections:
          failed.length > 0
            ? [{ title: 'Falhas', items: failed, tone: 'error' as const }]
            : undefined,
      });
      setStatus('idle');
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      setStatus('idle');
    }
  }, [dedupe, format, selectedFiles]);

  return {
    supported,
    status,
    busy,
    version: TEXT_EXPORT_VERSION,
    files,
    selected,
    selectedFiles,
    format,
    setFormat,
    dedupe,
    setDedupe,
    error,
    pick,
    searchFolder,
    toggle,
    selectAll,
    selectNone,
    onExportClick,
  };
}
