import type { YkdResource } from '@ff-resources/ui/dto';
import { useSelector } from '@tanstack/react-store';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { toast } from 'sonner';
import type { EntryView } from '@/components/entry-view/entry-view-store';
import { type YkdSourceRectDraft, ykdSubtreeOrdinals } from './ykd-model';

/**
 * Estado e efeitos do preview .ykd: zoom/encaixe, seleção de bloco, largura da
 * caixa de texto e aplicação em mods/. A renderização fica nos componentes.
 */
export function useYkdPanel(view: EntryView) {
  const entry = useSelector(view.store, (s) => s.selectedEntry);
  const screen = useSelector(view.store, (s) => s.ykd);
  const loading = useSelector(view.store, (s) => s.loading);

  const [zoom, setZoom] = useState(0.6);
  const [showIds, setShowIds] = useState(false);
  const [usePivot, setUsePivot] = useState(false);
  const [wireframe, setWireframe] = useState(false);
  const [selectedBlock, setSelectedBlock] = useState<number | null>(null);
  const [hiddenBlocks, setHiddenBlocks] = useState<Set<number>>(() => new Set());
  const [draftWidth, setDraftWidth] = useState(0);
  const [draftRect, setDraftRect] = useState<YkdSourceRectDraft | null>(null);
  const [isolated, setIsolated] = useState<number | null>(null);
  const [applying, setApplying] = useState(false);
  const wrapRef = useRef<HTMLDivElement>(null);

  const fitCanvas = useCallback(() => {
    const element = wrapRef.current;
    if (!element || !screen) return;
    const rect = element.getBoundingClientRect();
    if (rect.width <= 0 || rect.height <= 0) return;
    const next = Math.min(
      (rect.width - 48) / screen.canvasWidth,
      (rect.height - 48) / screen.canvasHeight,
    );
    setZoom(Math.max(0.15, Math.min(2, next)));
  }, [screen]);

  // Encaixa ao abrir/trocar de arquivo (e quando o painel ganha tamanho).
  useEffect(() => {
    fitCanvas();
  }, [fitCanvas]);

  const resources = useMemo(() => {
    const map = new Map<number, YkdResource>();
    for (const resource of screen?.resources ?? []) map.set(resource.index, resource);
    return map;
  }, [screen]);

  // "Isolar" esconde tudo fora da subárvore da seleção: o preview estático
  // desenha todos os estados do mesmo elemento (ativo/inativo/sombra) ao mesmo
  // tempo, e sem isolar a tela vira um amontoado sobreposto.
  const isolatedSubtree = useMemo(() => {
    const blocks = screen?.blocks ?? [];
    if (isolated === null || isolated >= blocks.length) return null;
    return ykdSubtreeOrdinals(blocks, isolated);
  }, [isolated, screen]);

  const effectiveHidden = useMemo(() => {
    if (!isolatedSubtree) return hiddenBlocks;
    const out = new Set<number>();
    for (let index = 0; index < (screen?.blocks?.length ?? 0); index += 1) {
      if (!isolatedSubtree.has(index)) out.add(index);
    }
    return out;
  }, [isolatedSubtree, hiddenBlocks, screen]);

  // Trocar de tela (ou limpar a seleção) derruba o isolamento.
  useEffect(() => {
    if (isolated !== null && selectedBlock === null) setIsolated(null);
  }, [isolated, selectedBlock]);

  const textItems = useMemo(
    () => (screen?.items ?? []).filter((item) => item.kind === 'text' && item.text),
    [screen],
  );
  const selectedTextItem =
    selectedBlock === null
      ? null
      : (textItems.find((item) => item.blockIndex === selectedBlock) ?? null);
  const selectedText = selectedTextItem?.text ?? null;
  const selectedTextWidth = selectedText?.width;

  // Sincroniza o rascunho da largura ao trocar de caixa ou após aplicar.
  useEffect(() => {
    if (selectedBlock === null) return;
    if (selectedTextWidth !== undefined) setDraftWidth(selectedTextWidth);
  }, [selectedBlock, selectedTextWidth]);

  const spriteItems = useMemo(
    () => (screen?.items ?? []).filter((item) => item.kind === 'sprite'),
    [screen],
  );
  const selectedSpriteItem =
    selectedBlock === null
      ? null
      : (spriteItems.find((item) => item.blockIndex === selectedBlock) ?? null);
  const spriteTexture = useMemo(() => {
    const key = selectedSpriteItem?.texture;
    return key ? (screen?.textures?.[key] ?? null) : null;
  }, [screen, selectedSpriteItem]);

  // Sincroniza o rascunho do recorte ao trocar de sprite ou após aplicar.
  useEffect(() => {
    if (!selectedSpriteItem) {
      setDraftRect(null);
      return;
    }
    setDraftRect({
      sourceX: selectedSpriteItem.sourceX,
      sourceY: selectedSpriteItem.sourceY,
      sourceWidth: selectedSpriteItem.sourceWidth,
      sourceHeight: selectedSpriteItem.sourceHeight,
    });
  }, [selectedSpriteItem]);

  const applySourceRect = async (): Promise<void> => {
    if (!selectedSpriteItem || !draftRect) return;
    const { sourceX, sourceY, sourceWidth, sourceHeight } = draftRect;
    if (
      !Number.isFinite(sourceX) ||
      !Number.isFinite(sourceY) ||
      sourceX < 0 ||
      sourceY < 0 ||
      sourceWidth < 1 ||
      sourceHeight < 1
    ) {
      toast.error('O recorte precisa de X/Y >= 0 e tamanho >= 1px.');
      return;
    }
    setApplying(true);
    try {
      await view.actions.applyYkdResourceSource(selectedSpriteItem.resourceIndex, draftRect);
      toast.success('Recorte do sprite atualizado (gravado em mods/).');
    } catch (error) {
      toast.error(error instanceof Error ? error.message : String(error));
    } finally {
      setApplying(false);
    }
  };

  const zoomBy = (delta: number) =>
    setZoom((current) => Math.max(0.15, Math.min(2, Number((current + delta).toFixed(2)))));

  const applyWidth = async (): Promise<void> => {
    if (selectedBlock === null || !selectedText) return;
    const width = Math.round(draftWidth);
    if (!Number.isFinite(width) || width < 1 || width > selectedText.maxWidth) {
      toast.error(`A largura deve ficar entre 1 e ${selectedText.maxWidth}px.`);
      return;
    }
    setApplying(true);
    try {
      await view.actions.applyYkdText(selectedBlock, { width });
      toast.success(`Largura da caixa atualizada para ${width}px (gravado em mods/).`);
    } catch (error) {
      toast.error(error instanceof Error ? error.message : String(error));
    } finally {
      setApplying(false);
    }
  };

  const selectSibling = (ref: string): void => {
    const sibling = screen?.siblings?.find((item) => item.ref === ref);
    if (!sibling || !entry) return;
    void view.actions.selectEntry({
      kind: 'ykd',
      id: sibling.ref,
      key: sibling.ref,
      label: sibling.name,
      source: entry.source,
    });
  };

  const toggleHidden = (index: number): void => {
    setHiddenBlocks((current) => {
      const next = new Set(current);
      if (next.has(index)) next.delete(index);
      else next.add(index);
      return next;
    });
  };

  return {
    entry,
    screen,
    loading,
    zoom,
    showIds,
    setShowIds,
    usePivot,
    setUsePivot,
    wireframe,
    setWireframe,
    selectedBlock,
    setSelectedBlock,
    hiddenBlocks,
    toggleHidden,
    showAllHidden: () => {
      setHiddenBlocks(new Set());
      setIsolated(null);
    },
    isolated,
    effectiveHidden,
    toggleIsolate: () =>
      setIsolated((current) => (current === selectedBlock ? null : selectedBlock)),
    draftWidth,
    setDraftWidth,
    applying,
    wrapRef,
    fit: fitCanvas,
    resources,
    textItems,
    selectedText,
    selectedSpriteItem,
    spriteTexture,
    draftRect,
    setDraftRect,
    applySourceRect,
    zoomBy,
    applyWidth,
    selectSibling,
  };
}
