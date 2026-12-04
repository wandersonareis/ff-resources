'use client';

import { useGameTextEditor } from './use-game-text-editor';
import { EditorToolbar } from './ui/editor-toolbar';
import { PaddingNotice } from './ui/padding-notice';

export interface GameTextEditorProps {
  /** Texto canônico com tags (ex: linha de TextRow.text[lang]). */
  value: string;
  /** Emite o texto canônico serializado a cada edição. */
  onValueChange: (value: string) => void;
  /** Versão do jogo: define o catálogo de tags (autocomplete/validação). */
  version: string;
  /** Idioma da paleta/tabela (default "us"). */
  lang?: string;
}

export function GameTextEditor({
  value,
  onValueChange,
  version,
  lang = 'us',
}: GameTextEditorProps) {
  const editor = useGameTextEditor({ value, onValueChange, version, lang });

  return (
    <div
      ref={editor.popupContainerRef}
      className="relative flex min-h-0 flex-1 flex-col gap-2"
    >
      <EditorToolbar
        editor={editor.editor}
        palette={editor.palette}
        catalogError={editor.catalogError}
        lang={lang}
        activeTag={editor.toolbar.activeTag}
        italic={editor.toolbar.italic}
        canUndo={editor.toolbar.canUndo}
        canRedo={editor.toolbar.canRedo}
        onInsert={editor.insertControlTag}
        onSelectColor={editor.selectColor}
        onResetColor={editor.resetColor}
      />

      <PaddingNotice padding={editor.padding} onRemove={editor.removePadding} />
      <div
        ref={editor.hostRef}
        // Host é flex coluna + rolagem interna: o contenteditable (.tiptap)
        // estica com flex-1 e texto maior que a caixa rola aqui dentro.
        //
        // O FOCO é UM efeito só: a própria borda da caixa troca para a cor
        // de foco (focus-within), como um input ganhando foco. O retângulo
        // não muda de tamanho, posição nem raio. Sem anel/halo extra: o
        // box-shadow de 3px em DPI fracionário (125%/150%) desenhava uma
        // segunda linha assimétrica (parecia 1px mais baixa) e lia como
        // "outra área". Antes o outline nativo do Chromium ficava no
        // .tiptap, 12px para dentro (host p-3): uma segunda área menor que
        // surgia no clique, com o texto a só 4px (p-1) dela. Ambos zerados.
        //
        // Respiro do texto: host p-3 (12px) + p-1 DENTRO do .tiptap (4px),
        // mais o 1px da borda = 17px até a borda, igual com e sem foco.
        data-testid="editor-surface"
        className="flex min-h-40 flex-1 flex-col overflow-y-auto rounded border border-border p-3 outline-none transition-colors focus-within:border-ring [&_.tiptap]:flex-1 [&_.tiptap]:p-1 [&_.tiptap]:outline-none [&_.tiptap_p]:mb-2 [&_.tiptap_p:last-child]:mb-0"
      />
    </div>
  );
}
