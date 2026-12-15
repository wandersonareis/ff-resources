import { Copy, Download, FolderOpen, Trash2, Upload } from 'lucide-react';
import {
  ContextMenuContent,
  ContextMenuItem,
  ContextMenuLabel,
  ContextMenuSeparator,
} from '@/components/ui/context-menu';
import type { EntryMenuTarget } from '@/lib/ffx/content-tree/menu-target';

/**
 * Itens do menu de contexto (árvore e painel de imagem).
 *
 * Exportar é UM item por fonte: com marcados na árvore do nó clicado,
 * exporta todos eles (de qualquer nó, de qualquer kind); sem marcados,
 * exporta o próprio nó. No filelist abre o diálogo (lá mora o Converter);
 * em data/ imagem sem marcados abre o diálogo de extração da textura.
 * Deletar em lote segue a mesma regra de fonte (contagem da árvore-alvo).
 */
export function EntryActionsItems({
  target,
  isImage,
  isYkd,
  canFile,
  canExtract,
  canReplicate,
  canDelete,
  readOnly,
  replicateLabel,
  imageSelectionCount,
  openAction,
  onReveal,
  onExport,
  onFilelistImport,
  onFilelistExport,
  onDeleteImageSelection,
}: {
  target: EntryMenuTarget | null;
  isImage: boolean;
  isYkd: boolean;
  canFile: boolean;
  canExtract: boolean;
  canReplicate: boolean;
  canDelete: boolean;
  readOnly: boolean;
  replicateLabel: string;
  /** Imagens marcadas NA FONTE do alvo (0 no painel de imagem). */
  imageSelectionCount: number;
  openAction: (type: 'extract' | 'replicate' | 'delete') => void;
  onReveal: () => void;
  onExport?: () => void;
  onFilelistImport?: () => void;
  onFilelistExport?: () => void;
  onDeleteImageSelection?: () => void;
}) {
  const fromFilelist = target?.source === 'filelist';
  return (
    <ContextMenuContent>
      {target?.label ? <ContextMenuLabel>{target.label}</ContextMenuLabel> : null}
      {!isYkd && fromFilelist ? (
        <ContextMenuItem onSelect={() => onFilelistExport?.()}>
          <Download size={16} />
          Exportar…
        </ContextMenuItem>
      ) : null}
      {!isYkd && !fromFilelist ? (
        <ContextMenuItem
          disabled={isImage && !canExtract && imageSelectionCount === 0}
          onSelect={() =>
            isImage && imageSelectionCount === 0 ? openAction('extract') : onExport?.()
          }
        >
          <Download size={16} />
          Exportar
        </ContextMenuItem>
      ) : null}
      {fromFilelist && target?.id && !isYkd ? (
        <ContextMenuItem onSelect={() => onFilelistImport?.()}>
          <Upload size={16} />
          Importar…
        </ContextMenuItem>
      ) : null}

      {!isYkd ? (
        <ContextMenuItem disabled={!canFile} onSelect={onReveal}>
          <FolderOpen size={16} />
          Abrir até o arquivo
        </ContextMenuItem>
      ) : null}
      {isImage ? (
        <>
          <ContextMenuItem disabled={!canReplicate} onSelect={() => openAction('replicate')}>
            <Copy size={16} />
            {replicateLabel}
          </ContextMenuItem>
          <ContextMenuSeparator />
        </>
      ) : null}
      {isImage && imageSelectionCount > 0 && !readOnly ? (
        <ContextMenuItem variant="destructive" onSelect={onDeleteImageSelection}>
          <Trash2 size={16} />
          Deletar {imageSelectionCount}{' '}
          {imageSelectionCount === 1 ? 'imagem selecionada' : 'imagens selecionadas'}
        </ContextMenuItem>
      ) : null}
      {!isYkd ? (
        <ContextMenuItem
          variant="destructive"
          disabled={!canDelete}
          onSelect={() => openAction('delete')}
        >
          <Trash2 size={16} />
          Deletar
        </ContextMenuItem>
      ) : null}
    </ContextMenuContent>
  );
}
