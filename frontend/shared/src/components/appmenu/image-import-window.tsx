'use client';

import { AlertTriangle, FolderOpen, Images, Loader2, Upload } from 'lucide-react';
import { useCallback } from 'react';
import { getCurrentApi } from '../../api/registry';
import { Button } from '../ui/button';
import { Input } from '../ui/input';
import { ImageExtractPreviewPane } from './image-extract-preview-pane';
import { ImageImportDDSPane } from './image-import-dds-pane';
import { ImageImportList } from './image-import-list';
import { ImageImportRejectDialog } from './image-import-reject-dialog';
import { useImageImport } from './use-image-import';

function cappedLines(lines: string[], max: number): { shown: string[]; extra: number } {
  return { shown: lines.slice(0, max), extra: Math.max(0, lines.length - max) };
}

/**
 * Janela filha "Importar imagens" do appmenu (/w/#image-import): conteúdo do
 * pacote compartilhado, montado pelo host de cada app (o WindowChrome é do
 * host). Fluxo APONTADO e independente do app — espelho da extração: o
 * binário é apontado, a imagem é visualizada (box esquerdo) e o DDS
 * escolhido aparece ao lado (box direito, 50% cada, quebrando a linha em
 * telas estreitas). O avulso casa por formato+dimensões (dispensa nome, só
 * na visualizada); o lote casa sozinho por nome+formato+dimensões. A saída é
 * a pasta `imported/` ao lado do binário — reaproveitável para todos os
 * importados da mesma origem; nenhuma aba ativa, part ou caminho canônico
 * do app participa.
 */
export function ImageImportWindowContent() {
  const im = useImageImport();
  const hasListing = im.listing !== null;
  const unmatched = cappedLines(
    im.unmatchedBatch.map((e) => `${e.name} — ${e.reason ?? 'sem par'}`),
    6,
  );

  const close = () => {
    void getCurrentApi().closeWindow?.('image-import');
  };

  const pairedNameOf = (itemId: string): string | null => {
    if (im.ddsSingle?.itemId === itemId) return im.ddsSingle.name;
    return im.ddsBatch.find((e) => e.itemId === itemId)?.name ?? null;
  };

  // Conteúdo idêntico não ganha banner próprio: o badge "conteúdo idêntico"
  // no box do DDS é a única leitura, e o botão de importar fica desabilitado.
  // O rodapé só resume o LOTE; o par avulso se comunica pelo próprio box do
  // DDS (prévia + badge) — sem aviso "pendente".
  const statusText =
    im.ddsBatch.length > 0
      ? `${im.pairs.length} par(es) · ${im.unmatchedBatch.length} sem par`
      : im.ddsSingle
        ? ''
        : 'Nenhum DDS selecionado';

  const sourcePath = im.listing?.sourcePath ?? '';
  // Em repouso o input mostra o FINAL do caminho (o arquivo sempre visível);
  // clicar/focar seleciona o caminho inteiro e perder o foco volta ao final.
  // A ref estável + key no caminho remontam o input só quando o arquivo
  // muda — o resto do tempo o scroll do usuário fica intacto.
  const scrollPathToEnd = useCallback((el: HTMLInputElement | null) => {
    if (el) el.scrollLeft = el.scrollWidth;
  }, []);

  return (
    <div className="flex h-full min-h-0 flex-col gap-3 overflow-hidden p-4 text-sm">
      <div className="flex flex-wrap items-end gap-3">
        <Button
          type="button"
          variant="outline"
          disabled={im.busy || !im.supported}
          onClick={() => void im.pick()}
        >
          {im.status === 'picking' || im.status === 'listing' ? (
            <Loader2 className="animate-spin" size={14} aria-hidden />
          ) : (
            <FolderOpen size={14} aria-hidden />
          )}
          {im.status === 'listing' ? 'Lendo…' : 'Selecionar…'}
        </Button>
        <Input
          key={sourcePath}
          ref={scrollPathToEnd}
          readOnly
          value={sourcePath}
          placeholder="Nenhum arquivo selecionado"
          title={sourcePath}
          aria-label="Arquivo selecionado"
          className="min-w-0 flex-1 font-mono text-[11px]"
          onFocus={(e) => e.currentTarget.setSelectionRange(0, e.currentTarget.value.length)}
          onBlur={(e) => {
            e.currentTarget.scrollLeft = e.currentTarget.scrollWidth;
          }}
        />
        <Button
          type="button"
          variant="outline"
          disabled={im.busy || !hasListing}
          onClick={() => void im.pickBatchDDS()}
        >
          {im.status === 'dds' ? (
            <Loader2 className="animate-spin" size={14} aria-hidden />
          ) : (
            <Images size={14} aria-hidden />
          )}
          Selecionar várias…
        </Button>
      </div>

      {!im.supported ? (
        <div className="rounded-md border border-destructive/50 bg-destructive/10 p-2 text-sm text-destructive">
          <p className="font-semibold">Não foi possível concluir</p>
          <p className="mt-0.5">Importar imagens indisponível neste app.</p>
        </div>
      ) : null}

      {im.error ? (
        <div
          className="rounded-md border border-destructive/50 bg-destructive/10 p-2 text-sm text-destructive"
          role="alert"
        >
          <p className="font-semibold">Não foi possível concluir</p>
          <p className="mt-0.5 break-all">{im.error}</p>
        </div>
      ) : null}

      {im.unmatchedBatch.length > 0 ? (
        <div className="rounded-md border border-warning/50 bg-warning/10 p-2 text-sm text-warning">
          <p className="flex items-center gap-1.5 font-semibold">
            <AlertTriangle size={14} aria-hidden />
            {im.unmatchedBatch.length} DDS sem par no binário
          </p>
          <ul className="mt-1 space-y-0.5">
            {unmatched.shown.map((line) => (
              <li key={line} className="font-mono text-[11px] break-all text-muted-foreground">
                {line}
              </li>
            ))}
            {unmatched.extra > 0 ? (
              <li className="text-[11px] text-muted-foreground">… e mais {unmatched.extra}</li>
            ) : null}
          </ul>
        </div>
      ) : null}

      {hasListing ? (
        <>
          <p className="text-xs text-muted-foreground">
            {im.items.length} imagem(ns) · {im.matchedItemIds.size} com par · Destino: pasta{' '}
            <span className="font-mono">imported/</span> ao lado do binário
          </p>
          {/* Linhas do grid em fração FIXA do espaço (grid-rows-2 empilhado,
              lg:grid-rows-1 lado a lado): os dois boxes de prévia têm sempre
              as MESMAS dimensões — abrir o diálogo de DDS, carregar prévia ou
              trocar de estado não redimensiona o layout. */}
          <div className="grid min-h-0 flex-1 grid-cols-1 grid-rows-2 gap-3 lg:grid-cols-2 lg:grid-rows-1">
            <ImageExtractPreviewPane
              item={im.activeItem}
              preview={im.preview}
              busy={im.previewBusy}
              error={im.previewError}
              hasSource={hasListing}
            />
            <ImageImportDDSPane
              dds={im.activeDds}
              busy={im.ddsPreviewBusy}
              hasListing={hasListing}
              canPick={hasListing && Boolean(im.activeItem) && !im.activeDds}
              pickDisabled={im.busy}
              onPickDDS={() => {
                if (im.activeId) void im.pickDDSFor(im.activeId);
              }}
            />
          </div>
          <div className="flex min-h-0 flex-1 flex-col">
            <ImageImportList
              items={im.items}
              activeId={im.activeId}
              matchedItemIds={im.matchedItemIds}
              pairedNameOf={pairedNameOf}
              disabled={im.busy}
              onActivate={im.activate}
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
              importar.
            </p>
          </div>
        </div>
      )}

      <div className="flex shrink-0 items-center gap-2">
        <span className="mr-auto truncate text-xs text-muted-foreground">{statusText}</span>
        {im.ddsSingle || im.ddsBatch.length > 0 ? (
          <Button type="button" variant="ghost" disabled={im.busy} onClick={im.clearDDS}>
            Limpar DDS
          </Button>
        ) : null}
        <Button type="button" variant="ghost" disabled={im.busy} onClick={close}>
          Fechar
        </Button>
        <Button
          type="button"
          disabled={im.busy || !im.supported || im.pairs.length === 0}
          onClick={() => void im.importAll()}
        >
          {im.status === 'importing' ? (
            <Loader2 className="animate-spin" size={14} aria-hidden />
          ) : (
            <Upload size={14} aria-hidden />
          )}
          {im.status === 'importing'
            ? 'Importando…'
            : im.pairs.length === 0
              ? 'Importar imagens'
              : im.ddsSingle
                ? 'Importar imagem'
                : `Importar ${im.pairs.length} par(es)`}
        </Button>
      </div>

      <ImageImportRejectDialog rejection={im.rejection} onClose={im.closeRejection} />
    </div>
  );
}
