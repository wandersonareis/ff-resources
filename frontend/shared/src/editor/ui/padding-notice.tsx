'use client';

import { Trash2 } from 'lucide-react';
import { memo } from 'react';
import { summarizePadding } from '../leading-padding';

/**
 * Aviso do padding de tela (espaços/quebras iniciais preservados fora do
 * documento) com a lixeira que remove o prefixo do rascunho.
 */
export const PaddingNotice = memo(function PaddingNotice({
  padding,
  onRemove,
}: {
  padding: string;
  onRemove: () => void;
}) {
  if (padding === '') return null;

  return (
    <div
      className="group/padding flex w-fit shrink-0 items-center gap-1 text-xs text-muted-foreground"
      title="Espaços/quebras intencionais do jogo, preservados automaticamente. Use a lixeira para removê-los."
    >
      <span>␍ padding de tela:</span>
      <code className="rounded bg-muted px-1">{summarizePadding(padding)}</code>
      <button
        type="button"
        aria-label="Remover padding de tela"
        title="Remover o padding de tela (espaços/quebras iniciais) desta tradução"
        className="pointer-events-none shrink-0 rounded p-0.5 text-muted-foreground opacity-0 transition-opacity hover:bg-destructive/10 hover:text-destructive focus-visible:pointer-events-auto focus-visible:opacity-100 group-focus-within/padding:pointer-events-auto group-focus-within/padding:opacity-100 group-hover/padding:pointer-events-auto group-hover/padding:opacity-100"
        onClick={onRemove}
      >
        <Trash2 size={14} aria-hidden />
      </button>
    </div>
  );
});
