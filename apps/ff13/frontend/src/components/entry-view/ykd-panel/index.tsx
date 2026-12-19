'use client';

import { useEffect, useRef, useState } from 'react';
import type { EntryView } from '@/components/entry-view/entry-view-store';
import { YkdAtlasView } from './atlas/ykd-atlas-view';
import { YkdNowLoadingPanel } from './now-loading-panel';
import { useYkdPanel } from './use-ykd-panel';
import { YkdAnimationsView } from './ykd-animations-view';
import { YkdBlocksList } from './ykd-blocks-list';
import { YkdDrawItem } from './ykd-draw-item';
import { YkdMissingTextures } from './ykd-missing-textures';
import { YkdSpriteBox } from './ykd-sprite-box';
import { YkdTextBox } from './ykd-text-box';
import { YkdToolbar } from './ykd-toolbar';

/**
 * Preview de uma TELA .ykd: desenha os sprites dos blocos (posição, escala,
 * rotação, pivô e flip) e placeholders dos nós de texto. O layout base vem do
 * transform dos blocos; as animações (in/loop/out) ainda não são tocadas.
 *
 * O backend já resolveu as texturas do próprio container e, quando preciso,
 * do índice global de GUI da part — o que não resolveu vira placeholder e
 * aparece na lista de "texturas ausentes".
 */
export function YkdPanel({ view }: { view: EntryView }) {
  const panel = useYkdPanel(view);
  const [mode, setMode] = useState<'screen' | 'atlas' | 'animations' | 'nowloading'>('screen');
  const { entry, screen } = panel;
  const openedEntryRef = useRef<string | null>(null);

  useEffect(() => {
    if (!entry || !screen) return;
    if (openedEntryRef.current === entry.id) return;
    openedEntryRef.current = entry.id;
    setMode(screen.nowLoading ? 'nowloading' : 'screen');
  }, [entry, screen]);

  if (!entry) return null;
  if (panel.loading && !screen) return <p className="mt-8 opacity-70">Carregando tela…</p>;
  if (!screen) return <p className="mt-8 opacity-70">Não foi possível carregar a tela .ykd.</p>;

  const canvasWidth = screen.canvasWidth * panel.zoom;
  const canvasHeight = screen.canvasHeight * panel.zoom;
  const items = screen.items ?? [];
  const blocks = screen.blocks ?? [];
  const missing = screen.missingTextures ?? [];

  return (
    <div className="flex h-full min-h-0 flex-col gap-3 pt-4">
      <YkdToolbar
        entryLabel={entry.label}
        entryId={entry.id}
        screen={screen}
        missingCount={missing.length}
        wireframe={panel.wireframe}
        usePivot={panel.usePivot}
        showIds={panel.showIds}
        onWireframeChange={panel.setWireframe}
        onUsePivotChange={panel.setUsePivot}
        onShowIdsChange={panel.setShowIds}
        zoom={panel.zoom}
        onZoomBy={panel.zoomBy}
        onFit={panel.fit}
        onSelectSibling={panel.selectSibling}
        mode={mode}
        onModeChange={setMode}
      />

      {mode === 'atlas' ? (
        <YkdAtlasView view={view} screen={screen} />
      ) : mode === 'animations' ? (
        <YkdAnimationsView view={view} screen={screen} />
      ) : mode === 'nowloading' && screen.nowLoading ? (
        <YkdNowLoadingPanel view={view} screen={screen} />
      ) : (
        <div className="flex min-h-0 flex-1 gap-3">
          <div
            ref={panel.wrapRef}
            className="relative min-w-0 flex-1 overflow-auto rounded-md border bg-muted/40 p-4"
          >
            <div
              style={{
                width: canvasWidth,
                height: canvasHeight,
                position: 'relative',
                overflow: 'hidden',
                background:
                  'repeating-conic-gradient(#17171d 0% 25%, #101015 0% 50%) 50% / 24px 24px',
              }}
            >
              {items.map((item) => (
                <YkdDrawItem
                  key={`${item.blockIndex}:${item.resourceIndex}:${item.texture ?? ''}:${item.rotation}`}
                  item={item}
                  screen={screen}
                  resources={panel.resources}
                  zoom={panel.zoom}
                  usePivot={panel.usePivot}
                  showId={panel.showIds}
                  wireframe={panel.wireframe}
                  selected={panel.selectedBlock !== null && item.blockIndex === panel.selectedBlock}
                  hidden={panel.hiddenBlocks.has(item.blockIndex)}
                  onSelect={(blockIndex) => panel.selectBlock(blockIndex)}
                />
              ))}
            </div>
          </div>

          <aside className="flex w-72 shrink-0 flex-col gap-3 overflow-auto border-l pl-3 text-xs">
            <YkdTextBox
              selectedBlock={panel.selectedBlock}
              selectedText={panel.selectedText}
              editableFontSize={panel.editableFontSize}
              draft={panel.textDraft}
              setDraft={panel.setTextDraft}
              dirty={panel.textDirty}
              applying={panel.applying}
              applyText={panel.applyText}
              discardText={panel.discardText}
              restoreOriginal={panel.restoreTextOriginal}
            />
            <YkdSpriteBox
              item={panel.selectedSpriteItem}
              texture={panel.spriteTexture}
              draft={panel.draftRect}
              setDraft={panel.setDraftRect}
              applying={panel.applying}
              applySourceRect={panel.applySourceRect}
            />
            <YkdMissingTextures missing={missing} />
            <YkdBlocksList
              blocks={blocks}
              resources={panel.resources}
              positions={panel.blockPositions}
              selectedBlock={panel.selectedBlock}
              hiddenBlocks={panel.hiddenBlocks}
              isolateMode={panel.isolateMode}
              onToggleSelect={(index) => panel.selectBlock(index)}
              onToggleHidden={panel.toggleHidden}
              onShowAll={panel.showAllHidden}
              onIsolate={panel.toggleIsolate}
            />
          </aside>
        </div>
      )}
    </div>
  );
}
