import { useSelector } from '@tanstack/react-store';
import { useEffect, useState } from 'react';
import { ImageQuadCount } from '@/adapters/ffxresources/imageservice';
import type { EntryView } from '@/components/entry-view/entry-view-store';
import { useImagePreview } from '@/components/entry-view/image-panel/use-image-preview';
import type { EntryMenuTarget } from '@/lib/ffx/content-tree/menu-target';
import { resolveEntryLabel } from '@/lib/ffx/display-names';
import { imageInfoStore } from '@/lib/ffx/image-info-store';
import type { EntryRow } from '@/lib/ffx/tree-data';
import { usePersistedLayout } from '@/lib/ffx/use-persisted-layout';
import { useImageActions } from './use-image-actions';

/**
 * Estado do painel da textura: seleção, ação pendente, editor de quads,
 * layout persistido da coluna de info e o hook de ações/import.
 */
export function useImagePanel({ view }: { view: EntryView }) {
  const { store } = view;
  const entry = useSelector(store, (s) => s.selectedEntry);
  const image = useSelector(store, (s) => s.image);
  const imageAction = useSelector(store, (s) => s.imageAction);
  const loading = useSelector(store, (s) => s.loading);
  /**
   * Menu de contexto do painel (o mesmo da árvore). O alvo é SEMPRE a
   * textura aberta — todo o painel é o nó — então o target é fixo quando
   * aberto e null quando fechado.
   */
  const [menuTarget, setMenuTarget] = useState<EntryMenuTarget | null>(null);
  /** Editor de quads vanm/veff do container (botão "Quads" da barra). */
  const [quadsOpen, setQuadsOpen] = useState(false);
  const [quadCount, setQuadCount] = useState(0);

  useEffect(() => {
    let alive = true;
    setQuadCount(0);
    void ImageQuadCount(view.version, entry?.id ?? '').then((n) => {
      if (alive) setQuadCount(Number(n) || 0);
    });
    return () => {
      alive = false;
    };
  }, [entry?.id, view.version]);

  /** Largura da coluna de informações persistida. */
  const { defaultLayout, onLayoutChanged } = usePersistedLayout('imageInfo');
  /**
   * Coluna de informações OCULTA (sessão): sobrevive à troca imagem↔texto e
   * entre abas de versão, mas não ao fechamento do app (padrão = aberta).
   */
  const infoHidden = useSelector(imageInfoStore, (s) => s.hidden);

  const imageActions = useImageActions({
    view,
    entry,
    duplicates: image?.duplicates ?? [],
  });

  // Painel sem overlay por cima (diálogo de escopo, diálogo de ação ou menu
  // de contexto) — os atalhos só valem para a textura em exibição.
  const panelIdle =
    entry !== null &&
    imageActions.pendingImport === null &&
    imageActions.pendingPreview === null &&
    imageAction === null &&
    menuTarget === null &&
    imageActions.busy === null;

  const preview = useImagePreview({ entryId: entry?.id ?? '', enabled: panelIdle });

  /** Navega para uma cópia (a árvore já tem o entry — é só selecionar). */
  const goToCopy = async (id: string, key: string, vbfPath?: string): Promise<void> => {
    if (!entry) return;
    const target: EntryRow = {
      kind: 'images',
      id,
      key,
      label: resolveEntryLabel('images', id),
      ...(entry.vbf && vbfPath ? { vbf: { root: entry.vbf.root, path: vbfPath } } : {}),
    };
    await view.actions.selectEntry(target);
  };

  // Alvo do menu de contexto: o painel inteiro é a textura aberta. Textura
  // vinda do .vbf não tem menu (as ações são sobre data/ + mods/).
  const panelTarget: EntryMenuTarget | null =
    !entry || imageActions.readOnly
      ? null
      : {
          kind: 'images',
          id: entry.id,
          label: entry.label,
        };

  return {
    entry,
    image,
    imageAction,
    loading,
    menuTarget,
    setMenuTarget,
    quadsOpen,
    setQuadsOpen,
    quadCount,
    defaultLayout,
    onLayoutChanged,
    infoHidden,
    preview,
    goToCopy,
    panelTarget,
    ...imageActions,
  };
}
