import { Editor } from '@tiptap/core';
import { Color } from '@tiptap/extension-color';
import StarterKit from '@tiptap/starter-kit';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useApi } from '../api/ApiProvider';
import { CleanMarksExtension } from './clean-marks.extension';
import { createDoubleClickSelectionExtension } from './double-click-selection.extension';
import type { IconTemplate, TemplateItem } from './editor-templates';
import { GameTagExtension } from './game-tag.extension';
import { gameTextParser } from './game-text-parser';
import { GameTextStyle } from './game-text-style.extension';
import { type ColorDefinition, extractChipLabel, isLockedTagInner } from './game-text-tags';
import { LeadingEmptyBlockExtension } from './leading-empty-block.extension';
import { splitLeadingPadding } from './leading-padding';
import { LockedTagsExtension } from './locked-tags.extension';
import { createPasteHandlerExtension } from './paste-handler.extension';
import { createTagAutocompleteExtension } from './tag-autocomplete.extension';
import {
  getChipValidator,
  loadTagCatalog,
  paletteFromCatalog,
  type TagCatalog,
} from './tag-catalog';
import { createTypedTagExtension } from './typed-tag.extension';

interface ToolbarSnapshot {
  italic: boolean;
  activeTag: string | null;
  canUndo: boolean;
  canRedo: boolean;
}

const EMPTY_TOOLBAR: ToolbarSnapshot = {
  italic: false,
  activeTag: null,
  canUndo: false,
  canRedo: false,
};

function readToolbarSnapshot(editor: Editor): ToolbarSnapshot {
  return {
    italic: editor.isActive('italic'),
    activeTag: (editor.getAttributes('textStyle').gameColor as string | undefined) ?? null,
    canUndo: editor.can().undo(),
    canRedo: editor.can().redo(),
  };
}

function sameToolbar(a: ToolbarSnapshot, b: ToolbarSnapshot): boolean {
  return (
    a.italic === b.italic &&
    a.activeTag === b.activeTag &&
    a.canUndo === b.canUndo &&
    a.canRedo === b.canRedo
  );
}

/**
 * Ciclo de vida do editor de texto do jogo: catálogo de tags, criação única
 * do `Editor`, sincronização externa do `value` e handlers da toolbar.
 * O editor NÃO é recriado a cada tecla (o `value` fica fora das deps de
 * propósito); mudanças externas são aplicadas por `setContent`.
 */
export function useGameTextEditor({
  value,
  onValueChange,
  version,
  lang = 'us',
}: {
  value: string;
  onValueChange: (value: string) => void;
  version: string;
  lang?: string;
}) {
  const hostRef = useRef<HTMLDivElement | null>(null);
  /** Wrapper do editor: container de montagem do popup de sugestões. */
  const popupContainerRef = useRef<HTMLDivElement | null>(null);
  const suppressUpdate = useRef(false);
  const onValueChangeRef = useRef(onValueChange);
  /**
   * Último texto que o PRÓPRIO editor emitiu por onValueChange. O efeito de
   * sincronização só reconstrói o conteúdo quando o `value` veio de fora —
   * comparar HTML literalmente (getHTML × parser) fazia setContent a cada
   * edição em casos de marca vazia/cor, derrubando cursor e seleção.
   */
  const lastEmittedValue = useRef(value);
  /** `value` atual sem depender do closure da criação do editor. */
  const valueRef = useRef(value);
  const [editor, setEditor] = useState<Editor | null>(null);
  const [toolbar, setToolbar] = useState<ToolbarSnapshot>(EMPTY_TOOLBAR);
  // undefined = catálogo ainda carregando (o editor só nasce com ele pronto:
  // parse, colagem e tags digitadas precisam do MESMO validador).
  const api = useApi();
  const [catalog, setCatalog] = useState<TagCatalog | null | undefined>(undefined);
  const [catalogError, setCatalogError] = useState<string | null>(null);

  useEffect(() => {
    onValueChangeRef.current = onValueChange;
  }, [onValueChange]);

  useEffect(() => {
    valueRef.current = value;
  }, [value]);

  useEffect(() => {
    let alive = true;
    loadTagCatalog(version, api, lang)
      .then((loaded) => {
        if (!alive) return;
        setCatalog(loaded);
        setCatalogError(null);
      })
      .catch((err: unknown) => {
        if (!alive) return;
        setCatalog(null);
        setCatalogError(err instanceof Error ? err.message : String(err));
      });
    return () => {
      alive = false;
    };
  }, [version, api, lang]);

  // Paleta do idioma: no FF13 vem do catálogo (bytes do arquivo); null
  // significa indisponível, nunca uma paleta de outro idioma.
  const palette = useMemo(
    () => paletteFromCatalog(catalog ?? null, version),
    [catalog, version],
  );

  // O editor nasce com o catálogo da versão e NUNCA é recriado depois:
  // `value` fica FORA das deps de propósito. Recriar o editor a cada tecla
  // (o `value` muda a cada tecla/colagem) destrói o contenteditable e o foco
  // do usuário vai para o body — o bug de "digito uma letra e o foco perde".
  // As mudanças externas de `value` são aplicadas pelo efeito de sincronia
  // abaixo (setContent), que preserva o cursor.
  // biome-ignore lint/correctness/useExhaustiveDependencies: o editor não pode ser recriado a cada tecla
  useEffect(() => {
    const element = hostRef.current;
    if (catalog === undefined || !element) return;
    const validate = getChipValidator(catalog);
    const ed = new Editor({
      element,
      extensions: [
        StarterKit.configure({
          heading: false,
          bulletList: false,
          orderedList: false,
          listItem: false,
          blockquote: false,
          codeBlock: false,
          horizontalRule: false,
          bold: false,
          strike: false,
        }),
        GameTextStyle,
        Color,
        GameTagExtension,
        LockedTagsExtension,
        CleanMarksExtension,
        LeadingEmptyBlockExtension,
        createDoubleClickSelectionExtension(),
        createTypedTagExtension(validate),
        createTagAutocompleteExtension(catalog, () => popupContainerRef.current),
        createPasteHandlerExtension(gameTextParser, validate),
      ],
      content: gameTextParser.parseGameTextToHTML(splitLeadingPadding(value).body, validate),
      onUpdate: ({ editor: updated }) => {
        suppressUpdate.current = true;
        try {
          // Padding do valor ATUAL (o editor vive além da linha aberta).
          const { padding } = splitLeadingPadding(valueRef.current);
          const next =
            padding +
            gameTextParser.serializeJSONToGameText(updated.getJSON(), version, palette ?? []);
          lastEmittedValue.current = next;
          onValueChangeRef.current(next);
        } finally {
          queueMicrotask(() => (suppressUpdate.current = false));
        }
      },
      onTransaction: ({ editor: updated }) => {
        const next = readToolbarSnapshot(updated);
        setToolbar((prev) => (sameToolbar(prev, next) ? prev : next));
      },
    });
    lastEmittedValue.current = value;
    setEditor(ed);
    setToolbar(readToolbarSnapshot(ed));
    return () => {
      ed.destroy();
      setEditor(null);
      setToolbar(EMPTY_TOOLBAR);
    };
  }, [catalog, palette, version]);

  useEffect(() => {
    if (!editor || suppressUpdate.current || catalog === undefined) return;
    // Mesma string que o editor acabou de emitir = eco do onValueChange; não
    // reconstrói o documento (preserva cursor/seleção).
    if (value === lastEmittedValue.current) return;
    const html = gameTextParser.parseGameTextToHTML(
      splitLeadingPadding(value).body,
      getChipValidator(catalog),
    );
    editor.commands.setContent(html, { emitUpdate: false });
    lastEmittedValue.current = value;
  }, [editor, value, catalog]);

  const insertControlTag = useCallback(
    (template: TemplateItem | IconTemplate) => {
      if (!editor) return;
      const inner = template.value.slice(1, -1);
      editor
        .chain()
        .focus()
        .insertContent({
          type: 'gameTag',
          attrs: {
            value: template.value,
            label: extractChipLabel(inner),
            locked: isLockedTagInner(inner),
            // Mesmo critério do parse: um template que não round-tripa
            // aparece marcado, não "ok" na tela e errado no binário.
            invalid: !getChipValidator(catalog ?? null)(inner),
          },
        })
        .run();
    },
    [editor, catalog],
  );

  const { padding } = splitLeadingPadding(value);

  const selectColor = useCallback(
    (color: ColorDefinition) => {
      if (!editor) return;
      const chain = editor.chain().focus();
      if (color.tag) {
        chain.setMark('textStyle', { color: color.hex, gameColor: color.tag }).run();
      } else {
        chain.setColor(color.hex).run();
      }
    },
    [editor],
  );

  const resetColor = useCallback(() => {
    editor?.chain().focus().unsetMark('textStyle').run();
  }, [editor]);

  /**
   * Remove o padding de tela do rascunho. O prefixo fica FORA do documento
   * (o editor o esconde), então a remoção é um novo `value` sem ele — não há
   * comando do ProseMirror para isso. Atualizar valueRef/lastEmittedValue
   * evita que o próximo onUpdate reinjete o padding e que a sincronia
   * reconstrua o conteúdo (cursor/seleção ficam onde estão).
   *
   * Normaliza também o documento: quando o padding nasceu de parágrafos
   * vazios à frente (colar `{TEXT_NEWLINE}…`), deixá-los no ProseMirror faria
   * o próximo onUpdate serializar o prefixo de novo — o padding voltaria.
   */
  const removePadding = useCallback(() => {
    const { body } = splitLeadingPadding(valueRef.current);
    if (body === valueRef.current) return;
    if (editor && catalog !== undefined) {
      const current = gameTextParser.serializeJSONToGameText(
        editor.getJSON(),
        version,
        palette ?? [],
      );
      if (current !== body) {
        editor.commands.setContent(
          gameTextParser.parseGameTextToHTML(body, getChipValidator(catalog ?? null)),
          { emitUpdate: false },
        );
      }
    }
    valueRef.current = body;
    lastEmittedValue.current = body;
    onValueChangeRef.current(body);
  }, [editor, catalog, version, palette]);

  return {
    hostRef,
    popupContainerRef,
    editor,
    toolbar,
    palette,
    catalogError,
    padding,
    insertControlTag,
    selectColor,
    resetColor,
    removePadding,
  };
}
