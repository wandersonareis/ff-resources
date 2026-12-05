import { Copy, Download, FolderOpen, Trash2, Upload } from 'lucide-react';
import {
  ContextMenuContent,
  ContextMenuItem,
  ContextMenuLabel,
  ContextMenuSeparator,
} from '@/components/ui/context-menu';
import type { EntryMenuTarget } from '@/lib/ffx/content-tree/menu-target';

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
  selectedImageCount,
  openAction,
  onReveal,
  onExport,
  onFilelistImport,
  onFilelistExport,
  onExtractImageSelection,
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
  selectedImageCount: number;
  openAction: (type: 'extract' | 'replicate' | 'delete') => void;
  onReveal: () => void;
  onExport?: () => void;
  onFilelistImport?: () => void;
  onFilelistExport?: () => void;
  onExtractImageSelection?: (source: 'filelist' | 'data') => void;
  onDeleteImageSelection?: () => void;
}) {
  return (
    <ContextMenuContent>
      {target?.label ? <ContextMenuLabel>{target.label}</ContextMenuLabel> : null}
      {!isYkd && target?.filelistRoot ? (
        <ContextMenuItem onSelect={() => onFilelistExport?.()}>
          <Download size={16} />
          Exportar…
          <span className="ml-auto pl-3 text-xs opacity-60">Converter</span>
        </ContextMenuItem>
      ) : null}
      {!isYkd && !target?.filelistRoot ? (
        <ContextMenuItem
          disabled={isImage && !canExtract}
          onSelect={() => (isImage ? openAction('extract') : onExport?.())}
        >
          <Download size={16} />
          Exportar
        </ContextMenuItem>
      ) : null}
      {target?.filelistRoot && target.id && !isYkd ? (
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
      {isImage && selectedImageCount > 0 && !readOnly ? (
        <>
          <ContextMenuItem
            onSelect={() => onExtractImageSelection?.(target?.filelistRoot ? 'filelist' : 'data')}
          >
            <Download size={16} />
            Extrair {selectedImageCount}{' '}
            {selectedImageCount === 1 ? 'imagem selecionada' : 'imagens selecionadas'}
          </ContextMenuItem>
          <ContextMenuItem variant="destructive" onSelect={onDeleteImageSelection}>
            <Trash2 size={16} />
            Deletar {selectedImageCount}{' '}
            {selectedImageCount === 1 ? 'imagem selecionada' : 'imagens selecionadas'}
          </ContextMenuItem>
        </>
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
