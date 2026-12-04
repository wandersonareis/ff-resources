'use client';

import { lazy, Suspense } from 'react';
import type { GameTextEditorProps } from './game-text-editor';

/**
 * Editor carregado sob demanda: Tiptap/ProseMirror só entram no bundle
 * inicial quando o diálogo de tradução monta. O fallback ocupa a mesma
 * altura mínima do editor para o diálogo não pular ao abrir.
 */
const GameTextEditorLazy = lazy(() =>
  import('./game-text-editor').then((module) => ({ default: module.GameTextEditor })),
);

function EditorFallback() {
  return (
    <div className="flex min-h-40 flex-1 items-center justify-center rounded border border-border p-3 text-sm text-muted-foreground">
      Carregando editor…
    </div>
  );
}

export function LazyGameTextEditor(props: GameTextEditorProps) {
  return (
    <Suspense fallback={<EditorFallback />}>
      <GameTextEditorLazy {...props} />
    </Suspense>
  );
}
