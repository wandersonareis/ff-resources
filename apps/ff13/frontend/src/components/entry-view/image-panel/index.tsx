'use client';

import { EntryActionsMenu } from '@/components/entry-view/entry-actions/entry-actions-menu';
import type { EntryView } from '@/components/entry-view/entry-view-store';
import { toggleImageInfo } from '@/lib/ffx/image-info-store';
import { ImagePanelPreview } from './image-panel-preview';
import { ImportImagesDetailedDialog } from './import/import-images-detailed-dialog';
import { ImageImportDialog } from './import-dialog';
import { QuadsDialog } from './quads/quads-dialog';
import { ImageToolbar } from './toolbar';
import { useImagePanel } from './use-image-panel';

/**
 * Painel da textura (kind=images): ocupa o lugar da tabela Original/
 * Traduzido e mostra a pré-visualização PNG que o backend já devolve
 * (data URL — nenhum decoder de imagem no JS).
 *
 * Ações: extrair cópias de trabalho (.dds + .png em mods/images),
 * salvar em qualquer lugar do disco, importar um .dds editado (repack só do
 * mesmo formato/dimensão nesta etapa) e, quando a imagem tem cópias
 * idênticas (otimização do DVD), propagar o import para elas.
 *
 * As duplicatas vêm do índice de duplicatas do backend (hash do PAYLOAD, não
 * do arquivo: o namespace embute o nome e tornaria inútil o hash do
 * arquivo). O índice é memoizado; "Reanalisar" o reconstrói para pegar
 * edição externa em hex editor.
 */
export function ImagePanel({ view }: { view: EntryView }) {
  const panel = useImagePanel({ view });
  const { entry, image, loading } = panel;

  if (!entry) return null;
  if (loading && !image) return <p className="mt-8 opacity-70">Carregando…</p>;
  if (!image) {
    return <p className="mt-8 opacity-70">Não foi possível carregar a textura.</p>;
  }

  const duplicates = image.duplicates ?? [];
  const copyTotal = duplicates.length + 1;
  // Xbox 360 é tiled/swizzled: o backend recusa o export/import e a prévia
  // não é confiável. A UI reflete a trava em vez de deixar o usuário tentar.
  const locked = image.writable === false;

  // Botão direito em QUALQUER ponto do painel abre o mesmo menu da árvore
  // (Exportar / Abrir até o arquivo / Replicar / Deletar).
  return (
    <EntryActionsMenu
      view={view}
      target={panel.menuTarget}
      onOpenChange={(open) => panel.setMenuTarget(open ? panel.panelTarget : null)}
      initialId={entry.id}
      initialDuplicates={duplicates}
    >
      <div
        className="flex h-full flex-col gap-4 pt-4"
        onContextMenuCapture={() =>
          panel.setMenuTarget(panel.readOnly || locked ? null : panel.panelTarget)
        }
      >
        {locked ? (
          <p className="rounded-md border border-amber-500/40 bg-amber-500/10 px-3 py-2 text-xs">
            Textura Xbox 360 (tiled/swizzled): a prévia pode parecer embaralhada e o export/import
            está desabilitado nesta versão.
          </p>
        ) : null}
        <ImageToolbar
          busy={panel.busy}
          readOnly={panel.readOnly || locked}
          flipped={panel.preview.flipped}
          duplicateCount={duplicates.length}
          infoHidden={panel.infoHidden}
          onExport={(format) => void panel.onExport(format)}
          onExtractTo={(format) => void panel.onExtractTo(format)}
          onImport={() => void panel.onImport()}
          onImportTranslated={() => void panel.openImportImages()}
          onRestoreInserts={() => void panel.onRestoreInserts()}
          extractDisabled={entry.source !== 'filelist'}
          onReplicate={() => panel.openAction('replicate')}
          onToggleFlip={panel.preview.toggleFlip}
          onToggleInfo={toggleImageInfo}
          onRefresh={() => void panel.onRefresh()}
          onOpenQuads={() => panel.setQuadsOpen(true)}
          showQuads={panel.quadCount > 0}
          showReplicate={false}
          showRefresh={false}
        />

        <ImagePanelPreview
          image={image}
          entryLabel={entry.label}
          entryVariant={entry.variant}
          duplicates={duplicates}
          preview={panel.preview}
          infoHidden={panel.infoHidden}
          defaultLayout={panel.defaultLayout}
          onLayoutChanged={panel.onLayoutChanged}
          onGoToCopy={(id, key) => void panel.goToCopy(id, key)}
        />

        <ImageImportDialog
          open={panel.pendingImport !== null}
          entryId={entry.id}
          path={panel.pendingImport}
          duplicates={duplicates}
          total={copyTotal}
          busy={panel.busy}
          options={panel.importOptions}
          onOptionsChange={panel.setImportOptions}
          onCancel={() => panel.setPendingImport(null)}
          onImportOne={() =>
            panel.pendingImport && void panel.runImport(panel.pendingImport, false)
          }
          onImportAll={() =>
            panel.pendingImport && void panel.runImport(panel.pendingImport, duplicates.length > 0)
          }
        />

        <QuadsDialog
          open={panel.quadsOpen && panel.quadCount > 0}
          onOpenChange={panel.setQuadsOpen}
          version={view.version}
          imageRef={entry.id}
          pngData={image.pngData}
          label={entry.label}
        />

        <ImportImagesDetailedDialog
          open={panel.pendingPreview !== null}
          preview={panel.pendingPreview}
          sources={panel.imageSources}
          variant={panel.imageVariant}
          onVariantChange={(next) => void panel.changeImageVariant(next)}
          busy={panel.busy === 'importBatch'}
          options={panel.importOptions}
          onOptionsChange={panel.setImportOptions}
          onOpenChange={(open) => {
            if (!open) panel.closeImportImages();
          }}
          onConfirm={(resolution) => void panel.confirmImportImages(resolution)}
          onToggleAll={() => void panel.toggleAllEntries()}
          onToggleEntry={panel.toggleEntry}
          onToggleCopy={panel.toggleCopy}
        />
      </div>
    </EntryActionsMenu>
  );
}
