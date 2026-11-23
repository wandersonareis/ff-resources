'use client';

import type * as dto from '@ff-resources/ui/dto';
// Import por nó do filelist (texto/binário ou imagem vista).
import { useEffect, useState } from 'react';
import { ImportDestinationOptions } from '@/components/dialogs/import-destination-options';
import { IssueListDialog } from '@/components/dialogs/issue-list-dialog';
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
  const [imageMode, setImageMode] = useState<'image' | 'binary'>('image');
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
    setImageMode('image');
  }, [open]);

  if (!target) return null;

  const validate = async (file: string): Promise<void> => {
    setPath(file);
    setSummary(null);
    if (!hasDestination) return;
    setBusy(true);
    try {
      const s = isImage
        ? imageMode === 'binary'
          ? await previewImportImageNodeBinary(version, target.id, file, options)
          : await previewImportImageFile(version, target.id, file, options)
        : await previewImportNode(version, target.id, file, options);
      setSummary(s);
      const warnings = s.warnings ?? [];
      const errors = s.errors ?? [];
      const compatible = s.compatible !== false;
      if (compatible && warnings.length === 0 && errors.length === 0) {
        await apply(file);
      }
    } catch (error) {
      toast.error(parseError(error));
    } finally {
      setBusy(false);
    }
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

  const apply = async (file = path): Promise<void> => {
    if (!file || !hasDestination || insertBlocked) return;
    setBusy(true);
    try {
      if (isImage) {
        if (imageMode === 'binary') {
          await importImageNodeBinary(version, target.id, file, options);
        } else {
          await importImageFile(version, target.id, file, options);
        }
      } else {
        await importNode(version, target.id, file, options);
      }
      toast.success(`Importado em ${target.label}.`);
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

            <ImportDestinationOptions options={options} onChange={setOptions} disabled={busy} />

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

            {summary ? (
              <div className="space-y-2 rounded-md border p-2 text-xs">
                {summary.binary && summary.ref ? (
                  <p>
                    Binário de imagem: {summary.compatible === false ? 'incompatível' : 'compatível'}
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

          <DialogFooter>
            <Button variant="outline" disabled={busy} onClick={() => onOpenChange(false)}>
              Cancelar
            </Button>
            <Button
              disabled={busy || !path || !hasDestination || incompatible || insertBlocked}
              onClick={() => void apply()}
            >
              {incompatible ? 'Incompatível' : hasIssues ? 'Importar mesmo assim' : 'Importar'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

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
