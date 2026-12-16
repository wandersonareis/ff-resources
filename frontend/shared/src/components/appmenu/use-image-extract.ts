'use client';

import { useCallback, useEffect, useRef, useState } from 'react';
import type { PointedImageItem, PointedImageListing, PointedImagePreview } from '../../api/GameApi';
import { getCurrentApi, hasCurrentApi } from '../../api/registry';
import { type ImageExportFormat, useImageExportFormat } from '../../app/image-export-selection';
import { showOperationResult } from '../../app/operation-result-store';

export type ImageExtractStatus =
  | 'idle'
  | 'picking'
  | 'listing'
  | 'ready'
  | 'checking'
  | 'extracting';

/** Arquivos gerados por item em cada formato da store compartilhada. */
export function formatsOf(format: ImageExportFormat): string[] {
  return format === 'dds+png' ? ['dds', 'png'] : [format];
}

/**
 * Estado da tela "Extrair imagens" do appmenu (janela /w/#image-extract).
 *
 * Independente da janela principal por construção: nenhum estado vem de
 * aba ativa, seleção ou stores do app — só dos métodos apontados do
 * adapter (`selectPointedImages`, `listPointedImages`,
 * `previewPointedImage`, `extractPointedImages`) com argumentos explícitos
 * da própria tela. A prévia decodifica UM item por vez (o ativo); a
 * extração confere os destinos e, havendo colisão, pede confirmação única
 * (tudo ou nada) antes de gravar qualquer arquivo.
 */
export function useImageExtract() {
  const { format } = useImageExportFormat();
  const supported = hasCurrentApi() && Boolean(getCurrentApi().selectPointedImages);

  const [status, setStatus] = useState<ImageExtractStatus>('idle');
  const [listing, setListing] = useState<PointedImageListing | null>(null);
  const [selected, setSelected] = useState<ReadonlySet<string>>(new Set());
  const [activeId, setActiveId] = useState<string | null>(null);
  const [preview, setPreview] = useState<PointedImagePreview | null>(null);
  const [previewBusy, setPreviewBusy] = useState(false);
  const [previewError, setPreviewError] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  /** Destinos existentes quando o modal de colisão está aberto. */
  const [collisionTargets, setCollisionTargets] = useState<string[] | null>(null);
  const seqRef = useRef(0);

  const busy =
    status === 'picking' ||
    status === 'listing' ||
    status === 'checking' ||
    status === 'extracting';
  const items = listing?.items ?? [];
  const activeItem: PointedImageItem | undefined = items.find((i) => i.id === activeId);
  const selectedItems = items.filter((i) => selected.has(i.id));
  const fileCount = selectedItems.length * formatsOf(format).length;

  const pick = useCallback(async () => {
    if (!hasCurrentApi() || !getCurrentApi().selectPointedImages) {
      setError('Extrair imagens indisponível neste app.');
      return;
    }
    const api = getCurrentApi();
    const seq = ++seqRef.current;
    setStatus('picking');
    setError(null);
    try {
      const paths = (await api.selectPointedImages?.()) ?? [];
      if (seq !== seqRef.current || paths.length === 0) {
        setStatus(listing ? 'ready' : 'idle');
        return;
      }
      setStatus('listing');
      const next = await api.listPointedImages?.(paths);
      if (seq !== seqRef.current) return;
      if (!next) {
        setError('Nenhuma imagem pôde ser listada no arquivo apontado.');
        setStatus('idle');
        return;
      }
      setListing(next);
      setSelected(new Set(next.items.map((i) => i.id)));
      setActiveId(next.items[0]?.id ?? null);
      setPreview(null);
      setPreviewBusy(next.items.length > 0);
      setPreviewError(null);
      setStatus('ready');
    } catch (e) {
      if (seq !== seqRef.current) return;
      setError(e instanceof Error ? e.message : String(e));
      setStatus(listing ? 'ready' : 'idle');
    }
  }, [listing]);

  /** Ativa um item e marca a prévia como carregando (o efeito só busca). */
  const activate = useCallback((id: string) => {
    setActiveId(id);
    setPreviewBusy(true);
    setPreviewError(null);
  }, []);

  // Prévia sob demanda do item ativo (nunca o lote inteiro).
  useEffect(() => {
    if (!activeId || !supported) return;
    let dead = false;
    const api = getCurrentApi();
    api
      .previewPointedImage?.(activeId)
      .then((p) => {
        if (dead) return;
        setPreview(p ?? null);
        setPreviewBusy(false);
      })
      .catch((e: unknown) => {
        if (dead) return;
        setPreview(null);
        setPreviewBusy(false);
        setPreviewError(e instanceof Error ? e.message : String(e));
      });
    return () => {
      dead = true;
    };
  }, [activeId, supported]);

  const toggle = useCallback((id: string) => {
    setSelected((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }, []);

  const selectAll = useCallback(() => {
    setSelected(new Set(items.map((i) => i.id)));
  }, [items]);

  const selectNone = useCallback(() => {
    setSelected(new Set());
  }, []);

  const runExtract = useCallback(
    async (overwrite: boolean) => {
      const api = getCurrentApi();
      setStatus('extracting');
      setError(null);
      try {
        const res = (await api.extractPointedImages?.(
          selectedItems.map((i) => i.id),
          format,
          overwrite,
        )) ?? { done: [], failed: [], total: 0 };
        const done = res.done ?? [];
        const failed = res.failed ?? [];
        const total = res.total ?? 0;
        showOperationResult({
          kind: 'extract',
          tone: failed.length > 0 ? (done.length > 0 ? 'warning' : 'error') : 'success',
          title: 'Extrair imagens',
          summary:
            failed.length > 0
              ? `Extraídos ${done.length} de ${total} arquivo(s).`
              : `${done.length} arquivo(s) extraído(s).`,
          destination: listing?.destDir,
          sections:
            failed.length > 0
              ? [{ title: 'Falhas', items: failed, tone: 'error' as const }]
              : undefined,
        });
        setStatus('ready');
      } catch (e) {
        setError(e instanceof Error ? e.message : String(e));
        setStatus('ready');
      }
    },
    [format, listing?.destDir, selectedItems],
  );

  const onExtractClick = useCallback(async () => {
    if (selectedItems.length === 0) return;
    const api = getCurrentApi();
    setStatus('checking');
    setError(null);
    try {
      const formats = formatsOf(format);
      // Destino idêntico à fonte (imagem direta no mesmo formato) não é
      // colisão a confirmar: o backend recusa essa identidade por item.
      const sourcePath = listing?.sourcePath.toLocaleLowerCase('pt-BR');
      const targets = selectedItems
        .flatMap((i) => formats.map((f) => `${i.destBase}.${f}`))
        .filter((t) => t.toLocaleLowerCase('pt-BR') !== sourcePath);
      const exists = (await api.pointedTargetsExist?.(targets)) ?? targets.map(() => false);
      const collisions = targets.filter((_, idx) => exists[idx]);
      if (collisions.length > 0) {
        setCollisionTargets(collisions);
        setStatus('ready');
        return;
      }
      await runExtract(false);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      setStatus('ready');
    }
  }, [format, listing, runExtract, selectedItems]);

  const confirmCollision = useCallback(() => {
    setCollisionTargets(null);
    void runExtract(true);
  }, [runExtract]);

  const cancelCollision = useCallback(() => {
    setCollisionTargets(null);
  }, []);

  return {
    supported,
    format,
    status,
    busy,
    listing,
    items,
    selected,
    selectedItems,
    fileCount,
    activeId,
    activeItem,
    preview,
    previewBusy,
    previewError,
    error,
    collisionTargets,
    pick,
    toggle,
    selectAll,
    selectNone,
    setActiveId,
    activate,
    onExtractClick,
    confirmCollision,
    cancelCollision,
  };
}
