'use client';

import { useSelector } from '@tanstack/react-store';
import { lazy, Suspense, useEffect, useMemo, useRef, useState } from 'react';
import { PreloadVersions, SetUnsavedEdits } from '@/adapters/ffxresources/app';
import {
  EnsureGameRootResolved,
  GameRootStatus,
  type PartRootStatus,
} from '@/adapters/ffxresources/gameinstall';
import { ContentTree } from '@/components/entry-view/content-tree';
import { EntryTable } from '@/components/entry-view/entry-table';
import { TableBar } from '@/components/entry-view/entry-table/table-bar';
import { createEntryView, type EntryView } from '@/components/entry-view/entry-view-store';
import { FindBar } from '@/components/entry-view/find/find-bar';
import { useEntryFind } from '@/components/entry-view/find/use-entry-find';
import { ImagePanel } from '@/components/entry-view/image-panel';
import { YkdPanel } from '@/components/entry-view/ykd-panel';
import { GameRootMissing } from '@/components/game-root-missing';
import { ResizableHandle, ResizablePanel, ResizablePanelGroup } from '@/components/ui/resizable';
import { setActiveFile } from '@/lib/ffx/active-file-store';
import { onEnableModsChanged, onSourceLanguageChanged } from '@/lib/ffx/config-store';
import { KIND_LABELS } from '@/lib/ffx/display-names';
import { useEditDraft } from '@/lib/ffx/edit-draft';
import { setActivePlatform } from '@/lib/ffx/filelist';
import type { GameVersionId } from '@/lib/ffx/game-version';
import { GAME_VERSIONS } from '@/lib/ffx/game-version';
import { LAYOUT_DEFAULTS_PX } from '@/lib/ffx/layout-storage';
import { saveAllDrafts } from '@/lib/ffx/save-all';
import { invalidateTextSearchResults } from '@/lib/ffx/search-store';
import { warmTextSearch } from '@/lib/ffx/tree-data';
import { NARROW_QUERY, useMediaQuery } from '@/lib/ffx/use-media-query';
import { usePersistedLayout } from '@/lib/ffx/use-persisted-layout';
import { useWailsEvent } from '@/lib/ffx/use-wails-event';
import { onPlatformChanged } from '@/lib/parts/platform-store';

/** Diálogos pesados da aba só entram quando abertos. */
const TranslationDialog = lazy(() =>
  import('@/components/dialogs/translation-dialog').then((module) => ({
    default: module.TranslationDialog,
  })),
);
const ImageActionDialogs = lazy(() =>
  import('@/components/dialogs/image-action-dialogs').then((module) => ({
    default: module.ImageActionDialogs,
  })),
);

/**
 * Aba de uma versão do jogo: só orquestra. O estado compartilhado entre
 * árvore, tabela e diálogo vive no store da view (createEntryView) — um por
 * aba — e cada filho se assina com useSelector.
 */
export function GameVersionTab({ version }: { version: GameVersionId }) {
  const view: EntryView = useMemo(() => createEntryView(version), [version]);
  const { store: drafts, snapshot } = useEditDraft();
  const translationOpen = useSelector(view.store, (s) => s.dialogOpen);
  const imageActionOpen = useSelector(view.store, (s) => s.imageAction !== null);
  const activeKind = useSelector(view.store, (s) => s.activeKind);
  const selectedEntry = useSelector(view.store, (s) => s.selectedEntry);
  const loading = useSelector(view.store, (s) => s.loading);
  const progress = useSelector(view.store, (s) => s.progress);
  const [saving, setSaving] = useState(false);
  // Estado da instalação desta part: o aviso só aparece depois de a
  // resolução terminar (resolved) e quando não há caminho válido.
  const [rootStatus, setRootStatus] = useState<PartRootStatus | null>(null);
  // Busca & substituição local no arquivo aberto (Ctrl+F). O estado fica no
  // find-store por versão; os matches derivam das rows aqui montadas.
  const find = useEntryFind(view);
  // A barra só faz sentido com um arquivo de TEXTO aberto (images/ykd não
  // têm rows).
  const showFind = find.open && !!selectedEntry && activeKind !== 'images' && activeKind !== 'ykd';
  // Largura da sidebar persistida (percentual do grupo por id de painel).
  const { defaultLayout, onLayoutChanged } = usePersistedLayout('sidebar');

  const hasDirty = snapshot.hasDirty;

  useEffect(() => {
    void SetUnsavedEdits(hasDirty);
  }, [hasDirty]);

  // Publica o arquivo ativo (progresso por row) para a barra de status.
  // O progresso é fixo na abertura; troca de arquivo/aba atualiza aqui.
  useEffect(() => {
    setActiveFile({
      version,
      kind: activeKind,
      entryId: selectedEntry?.id ?? null,
      entryLabel: selectedEntry?.label ?? null,
      progress,
    });
  }, [version, activeKind, selectedEntry, progress]);

  useEffect(() => {
    // A aba ATIVA é resolvida primeiro. As demais parts são resolvidas em
    // background, mas o preload espera a resolução de cada uma antes de ler
    // filelists — sem estado transitório de "sem instalação".
    let alive = true;
    void EnsureGameRootResolved(version)
      .then(() => GameRootStatus(version))
      .then((status) => {
        if (alive) setRootStatus(status);
      })
      .then(() => {
        if (!alive) return;
        return view.actions.reload();
      })
      .then(() => {
        if (!alive) return;
        // Índice de busca da aba aquecido em background: o primeiro Ctrl+K
        // não paga a construção síncrona do índice.
        warmTextSearch(version);
        const others = GAME_VERSIONS.filter((t) => t.id !== version);
        void Promise.all(others.map((t) => EnsureGameRootResolved(t.id))).then(() =>
          PreloadVersions(others.map((t) => t.id)),
        );
      });
    return () => {
      alive = false;
    };
  }, [view, version]);

  useEffect(
    () =>
      drafts.onSaved(() => {
        // Salvou = os textos mudaram: resultados do modal ficaram velhos.
        invalidateTextSearchResults(version);
        void view.actions.reload();
      }),
    [drafts, view, version],
  );

  // Após importar, o backend emite ImportDone → recarrega árvore e tabela.
  useWailsEvent('ImportDone', () => {
    invalidateTextSearchResults(version);
    void view.actions.reload();
  });

  // Raiz do jogo trocada no seletor de executável (janela de config): o
  // backend já invalidou o cache da part e avisa qual mudou. A aba recarrega
  // a frio para os filelists/white bins saírem da instalação nova.
  useWailsEvent('GameRootChanged', (data) => {
    const payload = (data ?? {}) as { part?: unknown };
    if (payload.part !== version) return;
    void GameRootStatus(version).then(setRootStatus);
    invalidateTextSearchResults(version);
    void view.actions.coldReload();
  });

  // Preferência de mods virou no backend (eco AppConfigChanged): todo o
  // conteúdo da aba é recarregado a frio — mesmo caminho do botão Refresh
  // da sidebar. Os caches do backend caíram dentro de SetEnableMods
  // (antes do eco), então a recarga lê com a preferência nova: a
  // tradução liga/desliga de fato, nada fica no estado anterior.
  useEffect(() => onEnableModsChanged(() => void view.actions.coldReload()), [view]);
  // Trocar o source muda o primário de cada unidade e o filtro de imagens:
  // recarrega pelo mesmo caminho do toggle de mods.
  useEffect(() => onSourceLanguageChanged(() => void view.actions.coldReload()), [view]);
  // A plataforma ativa mudou (store): os mesmos nomes de arquivo apontam para
  // outros dados — a árvore, os kinds e o conteúdo são recarregados a frio.
  useEffect(
    () =>
      onPlatformChanged((platform) => {
        // O cache do front é só por part; a plataforma entra na chave para
        // não servir a árvore anterior.
        setActivePlatform(platform);
        void view.actions.coldReload();
      }),
    [view],
  );

  const onSaveAll = () => {
    void saveAllDrafts(() => saving, setSaving);
  };

  // Janela estreita (browser/celular ou janela pequena no desktop): a
  // sidebar sai do fluxo e vira gaveta; a tabela ocupa a largura toda.
  const narrow = useMediaQuery(NARROW_QUERY);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const previousEntryId = useRef<string | null>(null);

  // Escolher um arquivo na gaveta a fecha: o foco vai para a tabela.
  useEffect(() => {
    const id = selectedEntry?.id ?? null;
    if (id && id !== previousEntryId.current) setDrawerOpen(false);
    previousEntryId.current = id;
  }, [selectedEntry]);

  // Escape fecha a gaveta (teclado físico em janela estreita).
  useEffect(() => {
    if (!drawerOpen) return;
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') setDrawerOpen(false);
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [drawerOpen]);

  const mainPanel = (
    <main className="h-full min-w-0 flex-1 flex flex-col p-2 px-4">
      <TableBar
        kindLabel={KIND_LABELS[activeKind]}
        entryLabel={selectedEntry?.label ?? null}
        progress={progress}
        hasDirty={hasDirty}
        saving={saving}
        onSave={() => void onSaveAll()}
        onOpenFind={activeKind !== 'images' && activeKind !== 'ykd' ? find.openFind : undefined}
        onToggleSidebar={narrow ? () => setDrawerOpen(true) : undefined}
      />
      {/* Busca & substituição local: fora do rolante (shrink-0), abaixo
          da save bar — digita já destaca e salta ao 1º match da tabela. */}
      {showFind ? <FindBar find={find} /> : null}
      {/* Único rolante da aba: a barra está fora do overflow, então só
          as linhas rolam (o cabeçalho gruda em top-0 desse wrapper). */}
      <div className="min-h-0 flex-1 overflow-y-auto">
        {selectedEntry ? (
          // images não tem rows: ocupa o lugar da tabela a pré-visualização
          // + ações (extrair/salvar/importar) da textura.
          activeKind === 'images' ? (
            <ImagePanel view={view} />
          ) : activeKind === 'ykd' ? (
            <YkdPanel key={selectedEntry.id} view={view} />
          ) : (
            <EntryTable
              view={view}
              matchesByRow={find.matchesByRow}
              activeRowKey={find.activeMatch?.rowKey ?? null}
            />
          )
        ) : loading ? (
          <p className="mt-4 opacity-70">Carregando…</p>
        ) : (
          <p className="mt-4 opacity-70">Selecione um arquivo no sidebar.</p>
        )}
      </div>
    </main>
  );

  return (
    <div className="flex h-full min-h-0 flex-col border-t">
      {rootStatus?.resolved && !rootStatus.ok ? <GameRootMissing part={version} /> : null}
      <div className="flex min-h-0 flex-1">
        {narrow ? (
          mainPanel
        ) : (
          <ResizablePanelGroup
            orientation="horizontal"
            className="min-w-0 flex-1"
            defaultLayout={defaultLayout}
            onLayoutChanged={onLayoutChanged}
          >
            <ResizablePanel
              id="tree"
              defaultSize={LAYOUT_DEFAULTS_PX.sidebar}
              minSize={200}
              maxSize={600}
            >
              <ContentTree view={view} />
            </ResizablePanel>
            <ResizableHandle withHandle />

            <ResizablePanel id="main" minSize={300}>
              {mainPanel}
            </ResizablePanel>
          </ResizablePanelGroup>
        )}
      </div>

      {/* Gaveta da sidebar (só no estreito): overlay + painel à esquerda. */}
      {narrow && drawerOpen ? (
        <div className="fixed inset-0 z-40">
          <button
            type="button"
            aria-label="Fechar conteúdo"
            className="absolute inset-0 bg-black/50"
            onClick={() => setDrawerOpen(false)}
          />
          <div className="absolute inset-y-0 left-0 flex w-[85%] max-w-[360px] flex-col border-r bg-background shadow-xl">
            <ContentTree view={view} />
          </div>
        </div>
      ) : null}

      {translationOpen ? (
        <Suspense fallback={null}>
          <TranslationDialog view={view} />
        </Suspense>
      ) : null}
      {/* Ações de imagem (extrair/replicar/deletar): um diálogo só, aberto
          pelo menu da árvore ou pelos botões do painel. */}
      {imageActionOpen ? (
        <Suspense fallback={null}>
          <ImageActionDialogs view={view} />
        </Suspense>
      ) : null}
    </div>
  );
}
