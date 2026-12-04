'use client';

import type * as dto from '@ff-resources/ui/dto';
import type { ReactNode } from 'react';
import { ContextMenu, ContextMenuTrigger } from '@/components/ui/context-menu';
import type { EntryMenuTarget } from '@/lib/ffx/content-tree/menu-target';
import type { EntryView } from '../entry-view-store';
import { EntryActionsItems } from './entry-actions-items';
import { useEntryActions } from './use-entry-actions';

/**
 * Menu de contexto compartilhado da árvore e do painel de imagem — MESMO
 * menu nos dois lugares.
 *
 * Exportar (imagem: o diálogo de extração; texto: o que o chamador marcou),
 * Abrir até o arquivo e Deletar vêm em todo kind; Replicar só aparece para
 * imagem e Deletar só HABILITA para imagem (apagar binário de texto não tem
 * escopo). O alvo é o NÓ CLICADO, não a entry selecionada.
 *
 * Controlado pelo chamador: `target === null` = fechado. As cópias do alvo
 * vêm do painel quando ele as tem (`initialDuplicates`), senão são buscadas
 * aqui num binding leve (índice memoizado, sem decode de imagem) — é o que
 * habilita Replicar e põe a contagem no rótulo.
 */
export function EntryActionsMenu({
  view,
  target,
  onOpenChange,
  initialId,
  initialDuplicates,
  onExport,
  onFilelistImport,
  onFilelistExport,
  onVbfExtract,
  onVbfExtractImages,
  onVbfExport,
  selectedImageCount = 0,
  onExtractImageSelection,
  onDeleteImageSelection,
  children,
}: {
  view: EntryView;
  target: EntryMenuTarget | null;
  onOpenChange: (open: boolean) => void;
  /** Cópias já conhecidas pelo chamador (id a que pertencem). */
  initialId?: string | null;
  initialDuplicates?: dto.ImageDuplicate[] | null;
  /** Exportar de TEXTO — a lógica de seleção/formato fica no chamador. */
  onExport?: () => void;
  /** Importar um arquivo no nó do filelist (texto/binário ou imagem vista). */
  onFilelistImport?: () => void;
  /** Exportar a seleção do filelist (diálogo com Converter). */
  onFilelistExport?: () => void;
  /** Extrai os caminhos marcados do container em data/ ou pasta escolhida. */
  onVbfExtract?: (mode: 'data' | 'choose') => void;
  /** Extrai DDS/PNG das imagens VBF selecionadas. */
  onVbfExtractImages?: (mode: 'default' | 'choose') => void;
  /** Exporta em JSON/.strings os caminhos marcados no container. */
  onVbfExport?: () => void;
  /** Operações em lote na seleção de imagens da árvore data/. */
  selectedImageCount?: number;
  onExtractImageSelection?: (source: 'filelist' | 'data') => void;
  onDeleteImageSelection?: () => void;
  children: ReactNode;
}) {
  const actions = useEntryActions({ view, target, initialId, initialDuplicates });

  return (
    <ContextMenu open={target !== null} onOpenChange={onOpenChange}>
      {/* `asChild` encaminha ao FILHO as props do trigger — entre elas o
          `onContextMenu` que grava a posição do clique e chama
          preventDefault(). O filho precisa, portanto, ser (ou renderizar) um
          ELEMENTO DOM que repasse props: um componente que só ignora props
          desconhecidas quebra o posicionamento e libera o menu do navegador. */}
      <ContextMenuTrigger asChild>{children}</ContextMenuTrigger>
      <EntryActionsItems
        target={target}
        isVbf={actions.isVbf}
        isImage={actions.isImage}
        isYkd={actions.isYkd}
        canFile={actions.canFile}
        canExtract={actions.canExtract}
        canReplicate={actions.canReplicate}
        canDelete={actions.canDelete}
        readOnly={actions.readOnly}
        replicateLabel={actions.replicateLabel}
        selectedImageCount={selectedImageCount}
        openAction={actions.openAction}
        onReveal={actions.onReveal}
        onExport={onExport}
        onFilelistImport={onFilelistImport}
        onFilelistExport={onFilelistExport}
        onVbfExtract={onVbfExtract}
        onVbfExtractImages={onVbfExtractImages}
        onVbfExport={onVbfExport}
        onExtractImageSelection={onExtractImageSelection}
        onDeleteImageSelection={onDeleteImageSelection}
      />
    </ContextMenu>
  );
}
