'use client';

import { Trash2 } from 'lucide-react';
import { useState } from 'react';
import {
  CleanPsarcBuildFiles,
  PreviewPsarcBuildCleanup,
} from '@/bindings/ffresources/apps/ffx/backend/service/psarcservice';
import type * as common from '@/bindings/ffresources/internal/families/ffx/profile/common/models';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { formatBytes } from '@/lib/ffx/bytes';
import { parseError } from '@/lib/ffx/error-handler';
import { countLabel } from '@/lib/ffx/psarc-build';
import { loggedToast as toast } from '@/lib/ffx/toast-logged';

/**
 * Ação explícita de limpeza do overlay: lista (sob demanda) os binários
 * redundantes (idênticos à fonte) e fantasmas (caminho que o jogo não tem).
 * Nada é apagado sem a confirmação do diálogo; arquivos com tradução real
 * (bytes diferentes da fonte) nunca entram na lista.
 */
export function PsarcBuildCleanupNotice({ onCleaned }: { onCleaned: () => void }) {
  const [open, setOpen] = useState(false);
  const [preview, setPreview] = useState<common.PsarcBuildCleanupPreview | null>(null);
  const [result, setResult] = useState<common.PsarcBuildCleanupResult | null>(null);
  const [busy, setBusy] = useState(false);
  const [includeNonUS, setIncludeNonUS] = useState(false);

  const load = async (): Promise<void> => {
    setBusy(true);
    setPreview(null);
    setResult(null);
    try {
      setPreview(await PreviewPsarcBuildCleanup());
    } catch (error) {
      toast.error(parseError(error));
      setOpen(false);
    } finally {
      setBusy(false);
    }
  };

  const openDialog = (): void => {
    setOpen(true);
    void load();
  };

  const run = async (): Promise<void> => {
    setBusy(true);
    try {
      const res = await CleanPsarcBuildFiles(includeNonUS);
      setResult(res);
      onCleaned();
    } catch (error) {
      toast.error(parseError(error));
    } finally {
      setBusy(false);
    }
  };

  const nonUS = preview?.non_us ?? 0;
  const removable = preview ? preview.redundant + preview.phantom + (includeNonUS ? nonUS : 0) : 0;

  return (
    <>
      <Button
        type="button"
        variant="outline"
        size="sm"
        className="justify-self-start text-xs"
        disabled={busy}
        onClick={openDialog}
      >
        <Trash2 size={14} />
        Limpar arquivos não usados…
      </Button>

      <Dialog
        open={open}
        onOpenChange={(next) => {
          if (!next || busy) return;
          setOpen(false);
        }}
      >
        <DialogContent className="sm:max-w-md" showCloseButton={!busy}>
          <DialogHeader>
            <DialogTitle>Limpar arquivos não usados</DialogTitle>
            <DialogDescription>
              Remove do <code>mods/</code> os binários idênticos à fonte e os caminhos que a
              plataforma não tem. Traduções reais (bytes diferentes) não são apagadas.
            </DialogDescription>
          </DialogHeader>

          {preview === null ? (
            <p className="text-sm text-muted-foreground">Lendo o mods…</p>
          ) : result !== null ? (
            <div className="grid gap-1 text-sm">
              <p>
                {countLabel(result.removed, 'arquivo removido', 'arquivos removidos')} ·{' '}
                {formatBytes(result.removed_bytes)}
              </p>
              <p className="text-xs text-muted-foreground">
                {countLabel(result.removed_redundant, 'redundante', 'redundantes')} ·{' '}
                {countLabel(result.removed_phantom, 'fantasma', 'fantasmas')}
                {result.removed_non_us > 0
                  ? ` · ${countLabel(result.removed_non_us, 'binário de outro idioma', 'binários de outros idiomas')}`
                  : ''}
                {result.normalized > 0
                  ? ` · ${countLabel(result.normalized, 'caixa normalizada', 'caixas normalizadas')}`
                  : ''}
              </p>
              {result.errors.length > 0 ? (
                <Alert variant="warning">
                  <AlertTitle>Atenção</AlertTitle>
                  <AlertDescription>
                    {result.errors.map((message) => (
                      <p key={message}>{message}</p>
                    ))}
                  </AlertDescription>
                </Alert>
              ) : null}
            </div>
          ) : (
            <div className="grid gap-2 text-sm">
              {preview.redundant + preview.phantom === 0 ? (
                <p className="text-muted-foreground">Nada redundante ou fantasma no mods.</p>
              ) : (
                <div className="grid gap-1">
                  <p className="text-warning">
                    {countLabel(preview.redundant, 'redundante', 'redundantes')} ·{' '}
                    {formatBytes(preview.redundant_bytes)}
                  </p>
                  <p className="text-warning">
                    {countLabel(preview.phantom, 'fantasma', 'fantasmas')} ·{' '}
                    {formatBytes(preview.phantom_bytes)}
                  </p>
                  {preview.normalized > 0 ? (
                    <p className="text-xs text-muted-foreground">
                      {countLabel(
                        preview.normalized,
                        'caixa será normalizada',
                        'caixas serão normalizadas',
                      )}
                    </p>
                  ) : null}
                  {preview.conflicts > 0 ? (
                    <p className="text-xs text-destructive">
                      {countLabel(preview.conflicts, 'conflito de caixa', 'conflitos de caixa')} —
                      não serão apagados.
                    </p>
                  ) : null}
                  <ul className="max-h-32 space-y-0.5 overflow-auto rounded-md border p-2 font-mono text-[11px] break-all">
                    {preview.sample.map((rel) => (
                      <li key={rel}>{rel}</li>
                    ))}
                  </ul>
                </div>
              )}
              {nonUS > 0 ? (
                <label
                  className="flex cursor-pointer items-start gap-2 text-xs text-muted-foreground"
                  htmlFor="psarc-cleanup-nonus"
                >
                  <input
                    id="psarc-cleanup-nonus"
                    type="checkbox"
                    className="mt-0.5"
                    checked={includeNonUS}
                    onChange={(e) => setIncludeNonUS(e.target.checked)}
                  />
                  <span>
                    Remover também{' '}
                    {countLabel(nonUS, 'binário de outro idioma', 'binários de outros idiomas')} (
                    {formatBytes(preview.non_us_bytes)}) — raízes <code>new_&lt;loc&gt;pc</code> e
                    lockit não-us.
                  </span>
                </label>
              ) : null}
              {preview.errors.length > 0 ? (
                <Alert variant="warning">
                  <AlertTitle>Atenção</AlertTitle>
                  <AlertDescription>
                    {preview.errors.map((message) => (
                      <p key={message}>{message}</p>
                    ))}
                  </AlertDescription>
                </Alert>
              ) : null}
            </div>
          )}

          <DialogFooter>
            {result !== null ? (
              <Button
                onClick={() => {
                  setOpen(false);
                  onCleaned();
                }}
              >
                Concluir
              </Button>
            ) : (
              <>
                <Button variant="outline" disabled={busy} onClick={() => setOpen(false)}>
                  Cancelar
                </Button>
                <Button
                  variant="destructive"
                  disabled={busy || preview === null || removable === 0}
                  onClick={() => void run()}
                >
                  <Trash2 size={16} />
                  {busy ? 'Removendo…' : 'Remover'}
                </Button>
              </>
            )}
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  );
}
