import { Copy, Download, FolderOpen, HardDriveDownload, Trash2, Upload } from 'lucide-react';
import {
  ContextMenuContent,
  ContextMenuItem,
  ContextMenuLabel,
  ContextMenuSeparator,
} from '@/components/ui/context-menu';
import type { EntryMenuTarget } from '@/lib/ffx/content-tree/menu-target';
import { EXPORT_FORMAT_LABELS, exportSelection } from '@/lib/ffx/export-selection';

export function EntryActionsItems({
  target,
  isVbf,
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
  onVbfExtract,
  onVbfExtractImages,
  onVbfExport,
  onExtractImageSelection,
  onDeleteImageSelection,
}: {
  target: EntryMenuTarget | null;
  isVbf: boolean;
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
  onVbfExtract?: (mode: 'data' | 'choose') => void;
  onVbfExtractImages?: (mode: 'default' | 'choose') => void;
  onVbfExport?: () => void;
  onExtractImageSelection?: (source: 'filelist' | 'data') => void;
  onDeleteImageSelection?: () => void;
}) {
  return (
    <ContextMenuContent>
      {target?.label ? <ContextMenuLabel>{target.label}</ContextMenuLabel> : null}
      {isVbf ? (
        <>
          <ContextMenuItem onSelect={() => onVbfExtract?.('data')}>
            <HardDriveDownload size={16} />
            Extrair binário em data/
          </ContextMenuItem>
          <ContextMenuItem onSelect={() => onVbfExtract?.('choose')}>
            <FolderOpen size={16} />
            Extrair para…
          </ContextMenuItem>
          <ContextMenuSeparator />
          <ContextMenuItem onSelect={() => onVbfExtractImages?.('default')}>
            <Download size={16} />
            Extrair imagens (.dds + .png)
          </ContextMenuItem>
          <ContextMenuItem onSelect={() => onVbfExtractImages?.('choose')}>
            <FolderOpen size={16} />
            Extrair imagens para…
          </ContextMenuItem>
          <ContextMenuSeparator />
          <ContextMenuItem onSelect={onVbfExport}>
            <Download size={16} />
            Extrair texto ({EXPORT_FORMAT_LABELS[exportSelection.formatOf()]})
          </ContextMenuItem>
        </>
      ) : null}
      {!isVbf ? (
        <>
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
                onSelect={() =>
                  onExtractImageSelection?.(target?.filelistRoot ? 'filelist' : 'data')
                }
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
        </>
      ) : null}
    </ContextMenuContent>
  );
}
