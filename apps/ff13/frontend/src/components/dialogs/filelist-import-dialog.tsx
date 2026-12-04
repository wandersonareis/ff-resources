'use client';

import type * as dto from '@ff-resources/ui/dto';
// Import por nó do filelist (texto/binário ou imagem vista).
import { useEffect, useRef, useState } from 'react';
import { FilelistConflictDialog } from '@/components/dialogs/filelist-conflict-dialog';
import { ImportDestinationOptions } from '@/components/dialogs/import-destination-options';
import { IssueListDialog } from '@/components/dialogs/issue-list-dialog';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { parseError } from '@/lib/ffx/error-handler';
import type { GameVersionId } from '@/lib/ffx/game-version';
import { getSkipIdenticalText } from '@/lib/ffx/import-preferences';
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

export interface ImportNodeTarget {
  /** Kind da folha; ausente em nós de container/índice do filelist. */
  kind?: string;
  id: string;
  label: string;
  /** Sigla real do filelist de áudio (u/c/a/v), quando conhecida. */
  variant?: string;
  /** Imagem: a ref opaca é o próprio id. */
  image?: boolean;
}

export function FilelistImportDialog({
  open,
  target,
  version,
  onOpenChange,
  onDone,
}: {
  open: boolean;
  target: ImportNodeTarget | null;
  version: GameVersionId;
  onOpenChange: (open: boolean) => void;
  onDone: () => void;
}) {
  const [options, setOptions] = useState<dto.ImportDestination>({
    write_mods: true,
    insert_filelist: false,
  });
  const [path, setPath] = useState('');
  const [summary, setSummary] = useState<any>(null);
  const [busy, setBusy] = useState(false);
  const [issuesOpen, setIssuesOpen] = useState<'warnings' | 'errors' | null>(null);
  const [conflictOpen, setConflictOpen] = useState(false);
  const [imageMode, setImageMode] = useState<'image' | 'binary'>('image');
  const [nodeVariant, setNodeVariant] = useState('');
  // Descarta o preview de uma seleção anterior quando o destino muda no meio.
  const validateSeq = useRef(0);
  const isImage = target?.image === true;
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
    setNodeVariant(target?.variant ?? '');
  }, [target?.variant]);

  if (!target) return null;

  const effectiveVariant = target.variant || nodeVariant;
  const nodeVariants =
    version === 'part3'
      ? [
          { code: 'a', label: 'Inglês (a)' },
          { code: 'v', label: 'Japonês (v)' },
        ]
      : [
          { code: 'u', label: 'Inglês (u)' },
          { code: 'c', label: 'Japonês (c)' },
        ];

  // Opções do import de TEXTO: a preferência global entra no payload (o
  // backend não vê o localStorage). Imagem/binário não usam o campo.
  const textOptions = (opts: dto.ImportDestination): dto.TextImportOptions => ({
    ...opts,
    ...(effectiveVariant ? { variant: effectiveVariant } : {}),
    skip_identical: getSkipIdenticalText(),
  });

  const validate = async (file: string, opts: dto.ImportDestination = options): Promise<void> => {
    const seq = ++validateSeq.current;
    setPath(file);
    setSummary(null);
    if (!opts.write_mods && !opts.insert_filelist) return;
    setBusy(true);
    try {
      const s = isImage
        ? imageMode === 'binary'
          ? await previewImportImageNodeBinary(version, target.id, file, opts)
          : await previewImportImageFile(version, target.id, file, opts)
        : await previewImportNode(version, target.id, file, textOptions(opts));
      if (seq !== validateSeq.current) return;
      setSummary(s);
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

  const pick = async (): Promise<void> => {
    if (!hasDestination) {
      toast.info('Marque Converter ou Inserir.');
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
          await importImageNodeBinary(version, target.id, file, applyOptions);
        } else {
          await importImageFile(version, target.id, file, applyOptions);
        }
        toast.success(`Importado em ${target.label}.`);
      } else {
        const result = await importNode(version, target.id, file, textOptions(applyOptions));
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
  const conflict = summary?.conflict as dto.FilelistConflict | undefined;
  const conflictBlocked = options.insert_filelist && Boolean(conflict?.changed);

  return (
    <>
      <Dialog
        open={open}
        onOpenChange={(o) => {
          if (!o || !busy) onOpenChange(o);
        }}
      >
        <DialogContent className="flex max-h-[85vh] flex-col overflow-hidden sm:max-w-xl">
          <DialogHeader>
            <DialogTitle>Importar em {target.label}</DialogTitle>
            <DialogDescription className="sr-only">
              Importar um arquivo para {target.label}.
            </DialogDescription>
          </DialogHeader>

          <div className="min-h-0 flex-1 space-y-3 overflow-y-auto pr-1">
            {isImage ? (
              <div className="flex flex-wrap items-center gap-2">
                <span className="text-xs text-muted-foreground">Arquivo:</span>
                <Button
                  size="sm"
                  variant={imageMode === 'image' ? 'default' : 'outline'}
                  disabled={busy}
                  onClick={() => {
                    setImageMode('image');
                    setPath('');
                    setSummary(null);
                  }}
                >
                  Imagem (DDS)
                </Button>
                <Button
                  size="sm"
                  variant={imageMode === 'binary' ? 'default' : 'outline'}
                  disabled={busy}
                  onClick={() => {
                    setImageMode('binary');
                    setPath('');
                    setSummary(null);
                  }}
                >
                  Binário pronto
                </Button>
              </div>
            ) : null}

            <ImportDestinationOptions options={options} onChange={changeOptions} disabled={busy} />

            {!isImage ? (
              <div className="flex flex-wrap items-center gap-2 text-xs">
                <span className="text-muted-foreground">Áudio:</span>
                {target.variant ? (
                  <Badge variant="outline">Somente {target.variant}</Badge>
                ) : (
                  <>
                    {nodeVariants.map((v) => (
                      <Button
                        key={v.code}
                        size="sm"
                        variant={nodeVariant === v.code ? 'default' : 'outline'}
                        disabled={busy}
                        onClick={() => changeVariant(v.code)}
                      >
                        {v.label}
                      </Button>
                    ))}
                    {!nodeVariant ? (
                      <span className="text-muted-foreground">Automático (padrão da part)</span>
                    ) : null}
                  </>
                )}
              </div>
            ) : null}

            {insertBlocked ? (
              <p className="rounded-md border border-warning/50 bg-warning/10 p-2 text-xs text-warning">
                Inserir exige a instalação do jogo válida: {insert.reason}
              </p>
            ) : null}

            <div className="flex items-center gap-2">
              <Button
                size="sm"
                variant="outline"
                disabled={busy || !hasDestination || insertBlocked}
                onClick={() => void pick()}
              >
                Escolher arquivo…
              </Button>
              {path ? <span className="truncate text-xs text-muted-foreground">{path}</span> : null}
            </div>

            {summary && (hasIssues || incompatible) ? (
              <div className="space-y-2 rounded-md border p-2 text-xs">
                {summary.binary && summary.ref ? (
                  <p>
                    Binário de imagem:{' '}
                    {summary.compatible === false ? 'incompatível' : 'compatível'}
                  </p>
                ) : summary.binary ? (
                  <p>
                    Tamanho: original {summary.size_original} · importado {summary.size_imported} (
                    {Number(summary.size_percent ?? 0).toFixed(1)}%)
                  </p>
                ) : summary.ref ? (
                  <p>
                    DX {summary.format_expected} → {summary.format_actual}
                    {'; '}
                    {summary.width_expected}x{summary.height_expected} → {summary.width_actual}x
                    {summary.height_actual}
                    {'; '}
                    mips {summary.mips_expected} → {summary.mips_actual}
                  </p>
                ) : (
                  <p>
                    Chaves: {summary.keys_present ?? 0} presentes / {summary.keys_missing ?? 0}{' '}
                    faltando / {summary.keys_extra ?? 0} extras (unidade {summary.unit_keys ?? 0})
                  </p>
                )}

                {warnings.length > 0 ? (
                  <div className="rounded-md border border-warning/50 bg-warning/10 p-2 text-warning">
                    <p className="font-semibold">Aviso(s) ({warnings.length})</p>
                    <Button
                      size="sm"
                      variant="outline"
                      className="mt-1.5 border-warning/50 text-warning hover:text-warning"
                      onClick={() => setIssuesOpen('warnings')}
                    >
                      Ver avisos
                    </Button>
                  </div>
                ) : null}

                {errors.length > 0 ? (
                  <div className="rounded-md border border-destructive/50 bg-destructive/10 p-2 text-destructive">
                    <p className="font-semibold">Erro(s) ({errors.length})</p>
                    <Button
                      size="sm"
                      variant="outline"
                      className="mt-1.5 border-destructive/50 text-destructive hover:text-destructive"
                      onClick={() => setIssuesOpen('errors')}
                    >
                      Ver erros
                    </Button>
                  </div>
                ) : null}
              </div>
            ) : null}
          </div>

          {conflictBlocked ? (
            <div className="rounded-md border border-warning/50 bg-warning/10 p-2 text-sm text-warning">
              <p className="font-semibold">Filelist alterado fora do app</p>
              <p className="mt-0.5">
                {conflict?.targets?.length ?? 0} alvo(s) deste import têm entrada diferente do
                backup. Ao Importar, escolha rebasear ou abortar; reverter não é oferecido.
              </p>
            </div>
          ) : null}

          <DialogFooter>
            <Button variant="outline" disabled={busy} onClick={() => onOpenChange(false)}>
              Cancelar
            </Button>
            <Button
              disabled={busy || !path || !hasDestination || incompatible || insertBlocked}
              onClick={() => {
                if (conflictBlocked) {
                  setConflictOpen(true);
                  return;
                }
                void apply();
              }}
            >
              {incompatible ? 'Incompatível' : hasIssues ? 'Importar mesmo assim' : 'Importar'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <FilelistConflictDialog
        open={conflictOpen}
        conflict={conflict}
        onOpenChange={setConflictOpen}
        onAbort={() => setConflictOpen(false)}
        onRebase={() => {
          setConflictOpen(false);
          void apply(path, 'rebase');
        }}
      />

      <IssueListDialog
        open={issuesOpen !== null}
        onOpenChange={(next) => {
          if (!next) setIssuesOpen(null);
        }}
        title={
          issuesOpen === 'errors'
            ? `Erros do import (${errors.length})`
            : `Avisos do import (${warnings.length})`
        }
        description={
          issuesOpen === 'errors'
            ? `Problemas que impedem a aplicação em ${target.label}.`
            : `Itens que ficaram de fora do import em ${target.label}.`
        }
        items={issuesOpen === 'errors' ? errors : warnings}
        tone={issuesOpen === 'errors' ? 'destructive' : 'warning'}
      />
    </>
  );
}
