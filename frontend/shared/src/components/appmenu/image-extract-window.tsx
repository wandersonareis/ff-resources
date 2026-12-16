'use client';

import { AlertTriangle, Download, FolderOpen, Loader2 } from 'lucide-react';
import { getCurrentApi } from '../../api/registry';
import { IMAGE_EXPORT_FORMAT_LABELS } from '../../app/image-export-selection';
import { Button } from '../ui/button';
import { Input } from '../ui/input';
import { ImageExtractCollisionDialog } from './image-extract-collision-dialog';
import { ImageExtractFormatSelector } from './image-extract-format-selector';
import { ImageExtractList } from './image-extract-list';
import { ImageExtractPreviewPane } from './image-extract-preview-pane';
import { useImageExtract } from './use-image-extract';

function cappedLines(lines: string[], max: number): { shown: string[]; extra: number } {
  return { shown: lines.slice(0, max), extra: Math.max(0, lines.length - max) };
}

/**
 * Janela filha "Extrair imagens" do appmenu (/w/#image-extract): conteúdo do
 * pacote compartilhado, montado pelo host de cada app (o WindowChrome é do
 * host). Fluxo APONTADO e independente do app: apontar arquivo → ver as
 * imagens (prévia de uma por vez) → escolher formato e seleção → extrair ao
 * lado do binário. Nenhuma aba ativa, part ou caminho canônico participa.
 * Molde visual do editor de quads (palco + lista lateral), sem edição.
 */
export function ImageExtractWindowContent() {
  const ex = useImageExtract();
  const hasListing = ex.listing !== null;
  const listingErrors = cappedLines(ex.listing?.errors ?? [], 6);
  const formatLabel =
    ex.format === 'dds+png' ? '.dds + .png' : ex.format === 'png' ? '.png' : '.dds';

  const close = () => {
    void getCurrentApi().closeWindow?.('image-extract');
  };

  return (
    <div className="flex h-full min-h-0 flex-col gap-3 overflow-hidden p-4 text-sm">
      <p className="text-muted-foreground">
        Extrai só as imagens escolhidas para ao lado do arquivo apontado (ou na pasta do container).
        O jogo e as pastas do app não são tocados.
      </p>

      <div className="flex flex-wrap items-end gap-3">
        <Button
          type="button"
          variant="outline"
          disabled={ex.busy || !ex.supported}
          onClick={() => void ex.pick()}
        >
          {ex.status === 'picking' || ex.status === 'listing' ? (
            <Loader2 className="animate-spin" size={14} aria-hidden />
          ) : (
            <FolderOpen size={14} aria-hidden />
          )}
          {ex.status === 'listing' ? 'Lendo…' : 'Selecionar…'}
        </Button>
        <Input
          readOnly
          value={ex.listing?.sourcePath ?? ''}
          placeholder="Nenhum arquivo selecionado"
          title={ex.listing?.sourcePath}
          aria-label="Arquivo selecionado"
          className="min-w-0 flex-1 font-mono text-[11px]"
        />
        <ImageExtractFormatSelector disabled={ex.busy} />
      </div>

      {!ex.supported ? (
        <div className="rounded-md border border-destructive/50 bg-destructive/10 p-2 text-sm text-destructive">
          <p className="font-semibold">Não foi possível concluir</p>
          <p className="mt-0.5">Extrair imagens indisponível neste app.</p>
        </div>
      ) : null}

      {ex.error ? (
        <div
          className="rounded-md border border-destructive/50 bg-destructive/10 p-2 text-sm text-destructive"
          role="alert"
        >
          <p className="font-semibold">Não foi possível concluir</p>
          <p className="mt-0.5 break-all">{ex.error}</p>
        </div>
      ) : null}

      {listingErrors.shown.length > 0 ? (
        <div className="rounded-md border border-warning/50 bg-warning/10 p-2 text-sm text-warning">
          <p className="flex items-center gap-1.5 font-semibold">
            <AlertTriangle size={14} aria-hidden />
            {ex.listing?.errors?.length} arquivo(s) ignorado(s) na seleção
          </p>
          <ul className="mt-1 space-y-0.5">
            {listingErrors.shown.map((line) => (
              <li key={line} className="font-mono text-[11px] break-all text-muted-foreground">
                {line}
              </li>
            ))}
            {listingErrors.extra > 0 ? (
              <li className="text-[11px] text-muted-foreground">… e mais {listingErrors.extra}</li>
            ) : null}
          </ul>
        </div>
      ) : null}

      {hasListing ? (
        <>
          <p className="text-xs text-muted-foreground">
            {ex.items.length} imagem(ns)
            {ex.listing && ex.listing.ignoredRecords > 0
              ? ` · ${ex.listing.ignoredRecords} registro(s) não-imagem ignorado(s)`
              : ''}
            {' · Destino: '}
            <span className="font-mono" title={ex.listing?.destDir}>
              {ex.listing?.destDir}
            </span>{' '}
            (ao lado do binário)
          </p>
          <div className="grid min-h-0 flex-1 grid-cols-1 gap-3 lg:grid-cols-[minmax(0,1fr)_340px]">
            <ImageExtractPreviewPane
              item={ex.activeItem}
              preview={ex.preview}
              busy={ex.previewBusy}
              error={ex.previewError}
              hasSource={hasListing}
            />
            <ImageExtractList
              items={ex.items}
              selected={ex.selected}
              activeId={ex.activeId}
              disabled={ex.busy}
              onToggle={ex.toggle}
              onActivate={ex.activate}
              onSelectAll={ex.selectAll}
              onSelectNone={ex.selectNone}
            />
          </div>
        </>
      ) : (
        <div
          className="flex min-h-0 flex-1 items-center justify-center rounded-md border border-muted bg-muted/40 p-3 text-sm"
          role="status"
        >
          <div className="space-y-1 text-center">
            <p className="font-medium">Nenhum arquivo apontado ainda</p>
            <p className="text-xs text-muted-foreground">
              Selecione um container de imagem ou uma textura para ver as imagens dele aqui antes de
              extrair.
            </p>
          </div>
        </div>
      )}

      <div className="flex shrink-0 items-center gap-2">
        <span className="mr-auto text-xs text-muted-foreground">
          {ex.selectedItems.length} de {ex.items.length} selecionadas ·{' '}
          {IMAGE_EXPORT_FORMAT_LABELS[ex.format]} · {ex.fileCount} arquivo(s)
          {ex.status === 'checking' ? ' · conferindo destinos…' : ''}
        </span>
        <Button type="button" variant="ghost" disabled={ex.busy} onClick={close}>
          Fechar
        </Button>
        <Button
          type="button"
          disabled={ex.busy || !ex.supported || ex.selectedItems.length === 0}
          onClick={() => void ex.onExtractClick()}
        >
          {ex.status === 'extracting' ? (
            <Loader2 className="animate-spin" size={14} aria-hidden />
          ) : (
            <Download size={14} aria-hidden />
          )}
          {ex.status === 'extracting'
            ? 'Extraindo…'
            : ex.selectedItems.length === 0
              ? 'Extrair imagens'
              : `Extrair ${ex.selectedItems.length} imagem(ns) (${formatLabel})`}
        </Button>
      </div>

      <ImageExtractCollisionDialog
        targets={ex.collisionTargets}
        busy={ex.status === 'extracting'}
        onConfirm={ex.confirmCollision}
        onCancel={ex.cancelCollision}
      />
    </div>
  );
}
