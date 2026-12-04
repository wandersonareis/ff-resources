import type * as dto from '@ff-resources/ui/dto';
import { useEffect, useState } from 'react';
import type { EntryMenuTarget } from '@/lib/ffx/content-tree/menu-target';
import { parseError } from '@/lib/ffx/error-handler';
import { loggedToast as toast } from '@/lib/ffx/toast-logged';
import { imageDuplicates, revealEntry } from '@/lib/ffx/tree-data';
import type { EntryView } from '../entry-view-store';

/**
 * Estado/derivações do menu de contexto da árvore e do painel de imagem:
 * cópias do alvo (do chamador ou buscadas no índice leve) e flags de
 * habilitação. A UI fica em `entry-actions-items.tsx`.
 */
export function useEntryActions({
  view,
  target,
  initialId,
  initialDuplicates,
}: {
  view: EntryView;
  target: EntryMenuTarget | null;
  initialId?: string | null;
  initialDuplicates?: dto.ImageDuplicate[] | null;
}) {
  const { version, actions } = view;
  const [fetched, setFetched] = useState<{
    id: string;
    list: dto.ImageDuplicate[];
  } | null>(null);

  const targetId = target?.id ?? null;
  const isVbf = Boolean(target?.vbfRoot);
  const isImage = target?.kind === 'images';
  const isYkd = target?.kind === 'ykd';

  const duplicates =
    initialId != null && initialId === targetId && initialDuplicates
      ? initialDuplicates
      : fetched && fetched.id === targetId
        ? fetched.list
        : null;

  useEffect(() => {
    if (!targetId || !isImage) return;
    if (initialId != null && initialId === targetId && initialDuplicates) return;
    if (fetched?.id === targetId) return;
    let dead = false;
    imageDuplicates(targetId, version)
      .then((result) => {
        if (!dead) setFetched({ id: targetId, list: result.duplicates ?? [] });
      })
      .catch((error) => {
        if (dead) return;
        // Sem índice o menu não some: segue com "sem cópias" (Replicar
        // desabilitado) e o erro aparece.
        setFetched({ id: targetId, list: [] });
        toast.error(parseError(error));
      });
    return () => {
      dead = true;
    };
  }, [targetId, isImage, initialId, initialDuplicates, fetched, version]);

  const canFile = targetId !== null;
  const readOnly = Boolean(target?.readOnly);
  const canExtract = isImage && canFile;
  const loading = canExtract && duplicates === null;
  const copies = duplicates?.length ?? 0;
  const canReplicate = canExtract && !loading && copies > 0 && !readOnly;
  const canDelete = isImage && canFile && !readOnly;

  const openAction = (type: 'extract' | 'replicate' | 'delete') => {
    if (!targetId || !target) return;
    actions.openImageAction({
      type,
      id: targetId,
      label: target.label,
      duplicates,
    });
  };

  const onReveal = () => {
    if (!targetId || !target?.kind) return;
    void revealEntry(target.kind, targetId, version)
      .then(() => toast.success(`Exibido no Explorer: ${target.label}`))
      .catch((error) => toast.error(parseError(error)));
  };

  const replicateLabel = loading
    ? 'Carregando cópias…'
    : copies > 0
      ? `Replicar para ${copies} cópia${copies > 1 ? 's' : ''}`
      : 'Replicar';

  return {
    targetId,
    isVbf,
    isImage,
    isYkd,
    canFile,
    readOnly,
    canExtract,
    loading,
    copies,
    canReplicate,
    canDelete,
    openAction,
    onReveal,
    replicateLabel,
  };
}
