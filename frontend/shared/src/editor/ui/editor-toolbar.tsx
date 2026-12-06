'use client';

import type { Editor } from '@tiptap/core';
import { DoorOpen, Eraser, Italic, Redo2, Undo2 } from 'lucide-react';
import { memo } from 'react';
import { Button } from '../../components/ui/button';
import { Separator } from '../../components/ui/separator';
import { Tooltip, TooltipContent, TooltipTrigger } from '../../components/ui/tooltip';
import {
  BUTTON_ITEMS,
  DPAD_ITEMS,
  ICON_TEMPLATES,
  type IconTemplate,
  type TemplateItem,
} from '../editor-templates';
import type { ColorDefinition } from '../game-text-tags';
import { ColorPopover } from './color-popover';
import { SpriteTemplateDropdown } from './sprite-template-dropdown';
import { TemplateDropdown } from './template-dropdown';

export interface EditorToolbarProps {
  editor: Editor | null;
  palette: ColorDefinition[] | null;
  catalogError: string | null;
  lang: string;
  activeTag: string | null;
  italic: boolean;
  canUndo: boolean;
  canRedo: boolean;
  onInsert: (template: TemplateItem | IconTemplate) => void;
  onSelectColor: (color: ColorDefinition) => void;
  onResetColor: () => void;
}

/**
 * Barra de formatação do texto do jogo. Recebe apenas o snapshot necessário
 * (itálico/cor/undo/redo) para não re-renderizar a cada transação do editor.
 */
export const EditorToolbar = memo(function EditorToolbar({
  editor,
  palette,
  catalogError,
  lang,
  activeTag,
  italic,
  canUndo,
  canRedo,
  onInsert,
  onSelectColor,
  onResetColor,
}: EditorToolbarProps) {
  return (
    <div
      className="flex shrink-0 flex-wrap items-center justify-between gap-1 rounded border border-border px-2 py-1"
      role="toolbar"
      aria-label="Formatação do texto do jogo"
    >
      <Tooltip>
        <TooltipTrigger asChild>
          <Button
            variant="ghost"
            size="icon-sm"
            className="data-[active=true]:bg-accent data-[active=true]:text-accent-foreground"
            data-active={italic}
            onClick={() => editor?.chain().focus().toggleItalic().run()}
            aria-label="Itálico"
          >
            <Italic size={20} />
          </Button>
        </TooltipTrigger>
        <TooltipContent>Itálico ({'{TEXT_ITALIC}'})</TooltipContent>
      </Tooltip>

      <Tooltip>
        <TooltipTrigger asChild>
          <Button
            variant="ghost"
            size="sm"
            onClick={() => editor?.chain().focus().unsetItalic().run()}
          >
            <Eraser size={20} />
            Normal
          </Button>
        </TooltipTrigger>
        <TooltipContent>Texto normal ({'{TEXT_NORMAL}'})</TooltipContent>
      </Tooltip>

      <Separator orientation="vertical" className="my-1 w-px" />

      <SpriteTemplateDropdown
        ariaLabel="Botões ({BUTTON:…})"
        tooltip="Inserir botão ({BUTTON:…})"
        items={BUTTON_ITEMS}
        triggerCls={['gb-a']}
        onSelect={onInsert}
      />
      <SpriteTemplateDropdown
        ariaLabel="Direcionais ({BUTTON:…})"
        tooltip="Inserir direcional ({BUTTON:…})"
        items={DPAD_ITEMS}
        triggerCls={['gb-cursor']}
        onSelect={onInsert}
      />
      <TemplateDropdown
        ariaLabel="Ícones ({ICON:…})"
        tooltip="Inserir ícone ({ICON:…})"
        icon={<DoorOpen size={20} />}
        templates={ICON_TEMPLATES}
        onSelect={onInsert}
      />

      <Separator orientation="vertical" className="my-1 w-px" />

      <ColorPopover
        colors={palette}
        activeTag={activeTag}
        error={catalogError}
        lang={lang}
        onSelect={onSelectColor}
        onReset={onResetColor}
      />

      <Separator orientation="vertical" className="my-1 w-px" />

      <Tooltip>
        <TooltipTrigger asChild>
          <Button
            variant="ghost"
            size="icon-sm"
            disabled={!canUndo}
            aria-label="Desfazer"
            onClick={() => editor?.chain().focus().undo().run()}
          >
            <Undo2 size={20} />
          </Button>
        </TooltipTrigger>
        <TooltipContent>Desfazer</TooltipContent>
      </Tooltip>
      <Tooltip>
        <TooltipTrigger asChild>
          <Button
            variant="ghost"
            size="icon-sm"
            disabled={!canRedo}
            aria-label="Refazer"
            onClick={() => editor?.chain().focus().redo().run()}
          >
            <Redo2 size={20} />
          </Button>
        </TooltipTrigger>
        <TooltipContent>Refazer</TooltipContent>
      </Tooltip>
    </div>
  );
});
