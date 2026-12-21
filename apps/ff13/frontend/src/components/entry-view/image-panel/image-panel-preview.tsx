import type * as dto from '@ff-resources/ui/dto';
import { ImagePreview } from '@/components/entry-view/image-panel/image-preview';
import type { useImagePreview } from '@/components/entry-view/image-panel/use-image-preview';
import { ResizableHandle, ResizablePanel, ResizablePanelGroup } from '@/components/ui/resizable';
import { LAYOUT_DEFAULTS_PX } from '@/lib/ffx/layout-storage';
import type { usePersistedLayout } from '@/lib/ffx/use-persisted-layout';
import { ImageInfoPanel } from './image-info-panel';

export function ImagePanelPreview({
  image,
  entryLabel,
  entryVariant,
  duplicates,
  preview,
  infoHidden,
  defaultLayout,
  onLayoutChanged,
  onGoToCopy,
}: {
  image: dto.ImageEntry;
  entryLabel: string;
  entryVariant?: string;
  duplicates: dto.ImageDuplicate[];
  preview: ReturnType<typeof useImagePreview>;
  infoHidden: boolean;
  defaultLayout: ReturnType<typeof usePersistedLayout>['defaultLayout'];
  onLayoutChanged: ReturnType<typeof usePersistedLayout>['onLayoutChanged'];
  onGoToCopy: (id: string, key: string) => void;
}) {
  return (
    // O grupo preenche a altura DISPONÍVEL da aba — não mede mais pelo
    // conteúdo. O wrapper tem flex-1/min-h-0 (altura definida dentro do
    // flex-col do painel), o height:100% inline do grupo resolve contra
    // ele, e a página deixa de crescer/rolar por causa de textura alta:
    // a rolagem mora DENTRO do box da prévia (imagem maior que o
    // container) e do wrapper da coluna de info (metadados altos).
    <div className="min-h-0 flex-1">
      <ResizablePanelGroup
        orientation="horizontal"
        defaultLayout={defaultLayout}
        onLayoutChanged={onLayoutChanged}
      >
        <ResizablePanel id="preview" minSize={280}>
          <ImagePreview
            src={image.pngData}
            alt={entryLabel}
            width={image.width}
            height={image.height}
            zoomLevel={preview.zoomLevel}
            flipped={preview.flipped}
            pixelated={preview.pixelated}
            onZoomIn={preview.zoomIn}
            onResetZoom={preview.resetZoom}
            onSetZoomLevel={preview.setZoomLevel}
            onTogglePixelated={preview.togglePixelated}
          />
        </ResizablePanel>
        {/*
            Coluna oculta (botão Info da barra): handle e painel saem do
            grupo juntos e a prévia fica com 100% da largura. Ocultar não
            polui a largura PERSISTIDA — o re-layout programático chega no
            onLayoutChanged com isUserInteraction=false e não grava; ao
            reexibir, o painel volta pela defaultLayout/defaultSize (a
            largura salva, ou 320px pelo padrão).
        */}
        {!infoHidden ? (
          <>
            <ResizableHandle withHandle />
            <ResizablePanel
              id="info"
              // relative: containing block do card absoluto da coluna
              // (o visual full-height). A v4 aplica o className no
              // wrapper interno do painel — exatamente quem precisa
              // posicionar o card.
              className="relative"
              defaultSize={LAYOUT_DEFAULTS_PX.imageInfo}
              minSize={180}
              maxSize={480}
            >
              <ImageInfoPanel
                image={image}
                duplicates={duplicates}
                onGoToCopy={onGoToCopy}
                entryVariant={entryVariant}
              />
            </ResizablePanel>
          </>
        ) : null}
      </ResizablePanelGroup>
    </div>
  );
}
