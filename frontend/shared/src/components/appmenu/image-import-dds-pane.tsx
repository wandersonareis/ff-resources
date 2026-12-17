'use client';

import { ImagePlus, Loader2, RefreshCw } from 'lucide-react';
import type { ImageImportDDSEntry } from './use-image-import';

/**
 * Box DIREITO da tela "Importar imagens": a prévia do .dds escolhido (o
 * espelho do box do binário, lado a lado nos mesmos 50% — linhas iguais do
 * grid, então abrir o diálogo não redimensiona nada).
 *
 * A borda pontilhada existe ENQUANTO não há DDS para a imagem selecionada —
 * inclusive com o diálogo de arquivo aberto (o indicador de decodificação só
 * aparece na decodificação REAL, nunca enquanto o diálogo está aberto; nesse
 * período só os botões desabilitam). Com DDS pareado, o botão "Trocar DDS…"
 * permite escolher outro a qualquer momento.
 */
export function ImageImportDDSPane({
  dds,
  busy,
  hasListing,
  canPick,
  pickDisabled,
  onPickDDS,
}: {
  dds: ImageImportDDSEntry | null;
  /** Decodificação REAL do .dds em voo (não o diálogo aberto). */
  busy: boolean;
  hasListing: boolean;
  /** Há imagem selecionada e nenhum DDS pendente: o slot abre o diálogo. */
  canPick: boolean;
  /** Diálogo/ação em voo: desabilita os botões do painel. */
  pickDisabled: boolean;
  onPickDDS: () => void;
}) {
  const meta = dds?.preview
    ? [
        dds.name,
        dds.preview.width && dds.preview.height
          ? `${dds.preview.width}×${dds.preview.height}`
          : null,
        dds.preview.format || null,
      ]
        .filter(Boolean)
        .join(' · ')
    : dds?.name || null;

  return (
    <div className="flex min-h-0 min-w-0 flex-col gap-2">
      <div className="flex min-h-0 flex-1 items-center justify-center overflow-auto rounded-md border border-border bg-muted/40 p-4">
        {!hasListing ? (
          <p className="text-xs opacity-70">
            Aponte o binário e escolha um DDS para comparar aqui.
          </p>
        ) : busy && !dds ? (
          <p className="flex items-center gap-2 text-xs opacity-70">
            <Loader2 className="animate-spin" size={14} aria-hidden /> Decodificando DDS…
          </p>
        ) : dds?.preview?.pngData ? (
          // biome-ignore lint/performance/noImgElement: data URL gerado pelo Go (next/image não otimiza nem precisa)
          <img
            src={dds.preview.pngData}
            alt={dds.name}
            className="max-h-full max-w-full object-contain"
          />
        ) : dds?.reason ? (
          <p className="max-w-full text-center text-xs break-all text-destructive">
            {dds.name}: {dds.reason}
          </p>
        ) : canPick ? (
          <button
            type="button"
            disabled={pickDisabled}
            onClick={onPickDDS}
            className="flex h-full w-full flex-col items-center justify-center gap-2 rounded-md border border-dashed border-border p-4 text-xs opacity-70 hover:border-primary/60 hover:text-foreground hover:opacity-100 disabled:opacity-40"
          >
            <ImagePlus size={18} aria-hidden />
            <span className="max-w-full text-center">
              Nenhum DDS selecionado para esta imagem — clique para escolher o .dds
            </span>
          </button>
        ) : (
          <p className="text-xs opacity-70">
            Nenhum DDS selecionado — selecione uma imagem na lista ou use “Selecionar várias…” no
            topo.
          </p>
        )}
      </div>
      <div className="flex items-center gap-2">
        {meta ? (
          <p className="min-w-0 flex-1 truncate text-[11px] opacity-70" title={meta}>
            {meta}
          </p>
        ) : (
          <p className="min-w-0 flex-1 text-[11px] opacity-70">Imagem escolhida (.dds)</p>
        )}
        {dds && onPickDDS ? (
          <button
            type="button"
            disabled={pickDisabled || busy}
            onClick={onPickDDS}
            aria-label="Trocar DDS desta imagem"
            title="Trocar o DDS desta imagem"
            className="shrink-0 rounded p-1 text-primary hover:bg-primary/15 disabled:opacity-40"
          >
            <RefreshCw size={12} aria-hidden />
          </button>
        ) : null}
        {dds?.identical ? (
          <span className="shrink-0 rounded bg-warning/15 px-1.5 py-0.5 text-[10px] font-medium text-warning">
            conteúdo idêntico
          </span>
        ) : dds?.itemId ? (
          <span className="shrink-0 rounded bg-primary/15 px-1.5 py-0.5 text-[10px] font-medium text-primary">
            par encontrado
          </span>
        ) : null}
      </div>
    </div>
  );
}
