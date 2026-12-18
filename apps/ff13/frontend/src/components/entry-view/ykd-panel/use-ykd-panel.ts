import type { YkdResource } from '@ff-resources/ui/dto';
import { useSelector } from '@tanstack/react-store';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { toast } from 'sonner';
import type { EntryView } from '@/components/entry-view/entry-view-store';
import {
  type YkdIsolateMode,
  type YkdSourceRectDraft,
  type YkdTextDraft,
  ykdSubtreeOrdinals,
} from './ykd-model';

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
  const [textDraft, setTextDraft] = useState<YkdTextDraft | null>(null);
  const [draftRect, setDraftRect] = useState<YkdSourceRectDraft | null>(null);
  const [isolateMode, setIsolateMode] = useState<YkdIsolateMode>('off');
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

  // Os checkboxes por item são a fonte da verdade (marcado exibe, desmarcado
  // some). "Isolar" é uma ação em lote sobre esse conjunto: esconde tudo fora
  // da subárvore da seleção (subtree) ou tudo menos a própria seleção (only).
  // Mexer num checkbox qualquer derruba o modo (o usuário volta a mandar).
  const toggleIsolate = (): void => {
    const blocks = screen?.blocks ?? [];
    if (selectedBlock === null || selectedBlock >= blocks.length) return;
    if (isolateMode === 'off') {
      const subtree = ykdSubtreeOrdinals(blocks, selectedBlock);
      const hidden = new Set<number>();
      for (let index = 0; index < blocks.length; index += 1) {
        if (!subtree.has(index)) hidden.add(index);
      }
      setHiddenBlocks(hidden);
      setIsolateMode('subtree');
      return;
    }
    if (isolateMode === 'subtree') {
      const hidden = new Set<number>();
      for (let index = 0; index < blocks.length; index += 1) {
        if (index !== selectedBlock) hidden.add(index);
      }
      setHiddenBlocks(hidden);
      setIsolateMode('only');
      return;
    }
    setHiddenBlocks(new Set());
    setIsolateMode('off');
  };

  // Selecionar (ou desselecionar) um bloco derruba o modo de isolamento: o
  // isolamento pertence à seleção atual.
  const selectBlock = (index: number): void => {
    setSelectedBlock((current) => (current === index ? null : index));
    setIsolateMode('off');
  };

  // Posição na tela do primeiro item de cada bloco: rótulo da sidebar para
  // distinguir o que empilha sobre o quê ("onde tenho que mexer").
  const blockPositions = useMemo(() => {
    const map = new Map<number, { x: number; y: number }>();
    for (const item of screen?.items ?? []) {
      if (!map.has(item.blockIndex)) map.set(item.blockIndex, { x: item.x, y: item.y });
    }
    return map;
  }, [screen]);

  const textItems = useMemo(
    () => (screen?.items ?? []).filter((item) => item.kind === 'text' && item.text),
    [screen],
  );
  const selectedTextItem =
    selectedBlock === null
      ? null
      : (textItems.find((item) => item.blockIndex === selectedBlock) ?? null);
  const selectedText = selectedTextItem?.text ?? null;
  const editableFontSize = selectedTextItem?.blockType === 5;

  // Sincroniza o rascunho (largura/altura/fonte) ao trocar de caixa ou após aplicar.
  useEffect(() => {
    if (!selectedText) {
      setTextDraft(null);
      return;
    }
    setTextDraft({
      width: selectedText.width,
      height: Math.max(selectedText.height, 0),
      fontSize: selectedText.fontSize,
    });
  }, [selectedText]);

  const textDirty = Boolean(
    selectedText &&
      textDraft &&
      (textDraft.width !== selectedText.width ||
        textDraft.height !== Math.max(selectedText.height, 0) ||
        (editableFontSize && textDraft.fontSize !== selectedText.fontSize)),
  );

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

  const applyText = async (): Promise<void> => {
    if (selectedBlock === null || !selectedText || !textDraft) return;
    const width = Math.round(textDraft.width);
    const height = Math.round(textDraft.height);
    const fontSize = Math.round(textDraft.fontSize);
    if (!Number.isFinite(width) || width < 1 || width > selectedText.maxWidth) {
      toast.error(`A largura deve ficar entre 1 e ${selectedText.maxWidth}px.`);
      return;
    }
    if (!Number.isFinite(height) || height < 0 || height > 720) {
      toast.error('A altura deve ficar entre 0 (auto) e 720px.');
      return;
    }
    const heightChanged = height !== Math.max(selectedText.height, 0);
    const fontChanged = editableFontSize && fontSize !== selectedText.fontSize;
    if (fontChanged && (!Number.isFinite(fontSize) || fontSize < 4 || fontSize > 128)) {
      toast.error('O tamanho da fonte deve ficar entre 4 e 128px.');
      return;
    }
    const values: { width: number; height?: number; fontSize?: number } = { width };
    if (heightChanged) values.height = height;
    if (fontChanged) values.fontSize = fontSize;
    setApplying(true);
    try {
      await view.actions.applyYkdText(selectedBlock, values);
      toast.success('Caixa de texto atualizada (gravado em mods/).');
    } catch (error) {
      toast.error(error instanceof Error ? error.message : String(error));
    } finally {
      setApplying(false);
    }
  };

  const discardText = (): void => {
    if (!selectedText) return;
    setTextDraft({
      width: selectedText.width,
      height: Math.max(selectedText.height, 0),
      fontSize: selectedText.fontSize,
    });
  };

  const restoreTextOriginal = (): void => {
    if (!selectedText) return;
    setTextDraft({
      width: selectedText.originalWidth,
      height: Math.max(selectedText.originalHeight, 0),
      fontSize: selectedText.originalFontSize,
    });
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
    setIsolateMode('off');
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
    selectBlock,
    hiddenBlocks,
    toggleHidden,
    showAllHidden: () => {
      setHiddenBlocks(new Set());
      setIsolateMode('off');
    },
    isolateMode,
    toggleIsolate,
    blockPositions,
    textDraft,
    setTextDraft,
    editableFontSize,
    textDirty,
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
    applyText,
    discardText,
    restoreTextOriginal,
    selectSibling,
  };
}
