import type * as dto from '@ff-resources/ui/dto';
import { useEffect, useRef, useState } from 'react';
import { parseError } from '@/lib/ffx/error-handler';
import type { GameVersionId } from '@/lib/ffx/game-version';
import { loggedToast as toast } from '@/lib/ffx/toast-logged';
import {
  importImageFile,
  importImageNodeBinary,
  importNode,
  previewImportImageFile,
  previewImportImageNodeBinary,
  previewImportNode,
  selectImageFile,
  selectImageNodeFile,
  selectImportNodeFile,
} from '@/lib/ffx/tree-data';
import { useInsertAvailability } from '@/lib/ffx/use-insert-availability';
import {
  type FilelistImportSummary,
  type ImportNodeTarget,
  nodeVariants,
  textOptions,
} from './filelist-import-model';

/**
 * Estado e efeitos do import por nó do filelist. A UI (opções, preview e
 * diálogo) fica nos componentes de seção; aqui mora a validação/aplicação.
 */
export function useFilelistImport({
  open,
  target,
  version,
  onOpenChange,
  onDone,
}: {
  open: boolean;
  target: ImportNodeTarget;
  version: GameVersionId;
  onOpenChange: (open: boolean) => void;
  onDone: () => void;
}) {
  const [options, setOptions] = useState<dto.ImportDestination>({
    write_mods: true,
    insert_filelist: false,
  });
  const [path, setPath] = useState('');
  const [summary, setSummary] = useState<FilelistImportSummary | null>(null);
  const [busy, setBusy] = useState(false);
  const [issuesOpen, setIssuesOpen] = useState<'warnings' | 'errors' | null>(null);
  const [conflictOpen, setConflictOpen] = useState(false);
  const [imageMode, setImageMode] = useState<'image' | 'binary'>('image');
  const [nodeVariant, setNodeVariant] = useState('');
  // Descarta o preview de uma seleção anterior quando o destino muda no meio.
  const validateSeq = useRef(0);
  const isImage = target.image === true;
  const hasDestination = options.write_mods || options.insert_filelist;
  const insert = useInsertAvailability(version, options.insert_filelist);
  const insertBlocked = options.insert_filelist && !insert.available;

  // O diálogo fica montado entre aberturas; sem o reset o resumo/arquivo da
  // importação anterior reaparecem ao abrir outro nó.
  useEffect(() => {
    if (open) return;
    setPath('');
    setSummary(null);
    setIssuesOpen(null);
    setConflictOpen(false);
    setImageMode('image');
    setNodeVariant('');
  }, [open]);

  useEffect(() => {
    setNodeVariant(target.variant ?? '');
  }, [target.variant]);

  const effectiveVariant = target.variant || nodeVariant;
  const nodeVariantsForVersion = nodeVariants(version);
  // Imagem não tem textOptions: a variante do nó vai nas opções para o
  // backend gravar o binário em mods/<part>_<sigla>.
  const imageOptions = (opts: dto.ImportDestination): dto.ImportDestination =>
    effectiveVariant ? { ...opts, variant: effectiveVariant } : opts;

  const validate = async (file: string, opts: dto.ImportDestination = options): Promise<void> => {
    const seq = ++validateSeq.current;
    setPath(file);
    setSummary(null);
    if (!opts.write_mods && !opts.insert_filelist) return;
    setBusy(true);
    try {
      const s = isImage
        ? imageMode === 'binary'
          ? await previewImportImageNodeBinary(version, target.id, file, imageOptions(opts))
          : await previewImportImageFile(version, target.id, file, imageOptions(opts))
        : await previewImportNode(version, target.id, file, textOptions(opts, effectiveVariant));
      if (seq !== validateSeq.current) return;
      setSummary(s as FilelistImportSummary);
    } catch (error) {
      if (seq === validateSeq.current) toast.error(parseError(error));
    } finally {
      if (seq === validateSeq.current) setBusy(false);
    }
  };

  // Trocar o destino (Converter/Inserir) muda o baseline da validação: com um
  // arquivo já escolhido, refaz o preview para o card refletir o novo destino.
  const changeOptions = (next: dto.ImportDestination): void => {
    setOptions(next);
    setIssuesOpen(null);
    if (!next.write_mods && !next.insert_filelist) {
      validateSeq.current += 1;
      setSummary(null);
      setBusy(false);
      return;
    }
    if (path) void validate(path, next);
  };

  const changeVariant = (next: string): void => {
    if (target.variant) return;
    setNodeVariant(next);
    setIssuesOpen(null);
    setPath('');
    setSummary(null);
  };

  const changeImageMode = (next: 'image' | 'binary'): void => {
    setImageMode(next);
    setPath('');
    setSummary(null);
    // Binário pronto não tem conversão (o arquivo já é o binário do jogo): o
    // destino é só Inserir — Converter desmarca/desabilita e Inserir nasce
    // marcado (não faria sentido abrir a aba sem destino).
    if (next === 'binary') {
      setOptions((o) => ({ ...o, write_mods: false, insert_filelist: true }));
    }
  };

  const pick = async (): Promise<void> => {
    if (!hasDestination) {
      // No modo binário o único destino é Inserir (não há conversão).
      toast.info(
        isImage && imageMode === 'binary' ? 'Marque Inserir.' : 'Marque Converter ou Inserir.',
      );
      return;
    }
    if (insertBlocked) {
      toast.warning(`Inserir exige a instalação do jogo válida: ${insert.reason}`);
      return;
    }
    try {
      const file = isImage
        ? imageMode === 'binary'
          ? await selectImageNodeFile(target.id, version)
          : await selectImageFile(target.id, version)
        : await selectImportNodeFile(version);
      if (file) await validate(file);
    } catch (error) {
      toast.error(parseError(error));
    }
  };

  const apply = async (file = path, resolution?: string): Promise<void> => {
    if (!file || !hasDestination || insertBlocked) return;
    const applyOptions = resolution
      ? { ...options, filelist_conflict_resolution: resolution }
      : options;
    setBusy(true);
    try {
      if (isImage) {
        if (imageMode === 'binary') {
          await importImageNodeBinary(version, target.id, file, imageOptions(applyOptions));
        } else {
          await importImageFile(version, target.id, file, imageOptions(applyOptions));
        }
        toast.success(`Importado em ${target.label}.`);
      } else {
        const result = await importNode(
          version,
          target.id,
          file,
          textOptions(applyOptions, effectiveVariant),
        );
        const changed = result?.changed_texts ?? 0;
        const resultWarnings = result?.warnings ?? [];
        if (changed === 0) {
          toast.warning(`Nada a importar em ${target.label}.`, { duration: 6000 });
        } else if (resultWarnings.length > 0) {
          toast.warning(`Importado com avisos em ${target.label}.`, { duration: 6000 });
        } else {
          toast.success(`Importado em ${target.label}.`);
        }
      }
      onDone();
      onOpenChange(false);
    } catch (error) {
      toast.error(parseError(error));
    } finally {
      setBusy(false);
    }
  };

  const errors: string[] = summary?.errors ?? [];
  const warnings: string[] = summary?.warnings ?? [];
  const incompatible = summary != null && summary.compatible === false;
  const hasIssues = errors.length > 0 || warnings.length > 0;
  const conflict = summary?.conflict;
  const conflictBlocked = options.insert_filelist && Boolean(conflict?.changed);

  return {
    target,
    isImage,
    options,
    path,
    summary,
    busy,
    issuesOpen,
    setIssuesOpen,
    conflictOpen,
    setConflictOpen,
    imageMode,
    nodeVariant,
    effectiveVariant,
    nodeVariants: nodeVariantsForVersion,
    hasDestination,
    insert,
    insertBlocked,
    changeOptions,
    changeVariant,
    changeImageMode,
    pick,
    apply,
    errors,
    warnings,
    incompatible,
    hasIssues,
    conflict,
    conflictBlocked,
  };
}
