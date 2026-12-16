'use client';

import { Loader2 } from 'lucide-react';
import type { PointedImageItem, PointedImagePreview } from '../../api/GameApi';

function formatBytes(n: number): string {
  if (n >= 1 << 20) return `${(n / (1 << 20)).toFixed(1)} MiB`;
  if (n >= 1 << 10) return `${(n / (1 << 10)).toFixed(1)} KiB`;
  return `${n} B`;
}

/**
 * Prévia da imagem ATIVA (uma por vez — container com dezenas de imagens
 * nunca é decodificado em lote). Metadados vêm dos bytes do próprio arquivo
 * (formato/dimensões do GTEX ou do header Phyre); nenhuma versão do jogo é
 * derivada de caminho ou de estado do app.
 */
export function ImageExtractPreviewPane({
  item,
  preview,
  busy,
  error,
  hasSource,
}: {
  item: PointedImageItem | undefined;
  preview: PointedImagePreview | null;
  busy: boolean;
  error: string | null;
  hasSource: boolean;
}) {
  const width = preview?.width || item?.width;
  const height = preview?.height || item?.height;
  const format = preview?.format || item?.format;
  const platform = preview?.platform || item?.platform;
  const meta = item
    ? [
        item.name,
        width && height ? `${width}×${height}` : null,
        format || null,
        platform || null,
        item.size > 0 ? formatBytes(item.size) : null,
      ]
        .filter(Boolean)
        .join(' · ')
    : null;

  return (
    <div className="flex min-h-0 min-w-0 flex-col gap-2">
      <div className="flex min-h-0 flex-1 items-center justify-center overflow-auto rounded-md border border-border bg-muted/40 p-4">
        {!hasSource ? (
          <p className="text-xs opacity-70">
            Aponte um container ou textura para ver as imagens dele aqui.
          </p>
        ) : busy && !preview ? (
          <p className="flex items-center gap-2 text-xs opacity-70">
            <Loader2 className="animate-spin" size={14} aria-hidden /> Decodificando prévia…
          </p>
        ) : error ? (
          <p className="text-xs text-destructive">
            Não foi possível decodificar esta imagem: {error}
          </p>
        ) : preview?.pngData ? (
          // biome-ignore lint/performance/noImgElement: data URL gerado pelo Go (next/image não otimiza nem precisa)
          <img
            src={preview.pngData}
            alt={item?.name ?? 'Prévia da imagem'}
            className="max-h-full max-w-full object-contain"
          />
        ) : (
          <p className="text-xs opacity-70">Sem pré-visualização disponível.</p>
        )}
      </div>
      {meta ? (
        <p className="truncate text-[11px] opacity-70" title={meta}>
          {meta}
        </p>
      ) : null}
    </div>
  );
}
