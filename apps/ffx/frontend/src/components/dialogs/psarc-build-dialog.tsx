'use client';

import { FolderOpen, Package } from 'lucide-react';
import { useCallback, useEffect, useState } from 'react';
import {
  BuildPsarc,
  PreviewPsarcBuild,
  PsarcBuildDefaults,
  SelectPsarcBuildDir,
} from '@/bindings/ffresources/apps/ffx/backend/service/psarcservice';
import type * as common from '@/bindings/ffresources/internal/families/ffx/profile/common/models';
import type * as dto from '@/bindings/ffresources/internal/shared/dto/models';
import { PsarcBuildCleanupNotice } from '@/components/dialogs/psarc-build-cleanup';
import { PsarcBuildEmptyState } from '@/components/dialogs/psarc-build-empty-state';
import { PsarcBuildIgnoredNotice } from '@/components/dialogs/psarc-build-ignored-notice';
import { PsarcBuildLooseNotice } from '@/components/dialogs/psarc-build-loose-notice';
import { PsarcBuildMessages } from '@/components/dialogs/psarc-build-messages';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { formatBytes } from '@/lib/ffx/bytes';
import { useAppConfig } from '@/lib/ffx/config-store';
import { parseError } from '@/lib/ffx/error-handler';
import { countLabel, partsSummary } from '@/lib/ffx/psarc-build';
import { loggedToast as toast } from '@/lib/ffx/toast-logged';

/**
 * Diálogo "Empacotar PSARC…": reempacota o overlay (mods/) num CONJUNTO novo.
 *
 * O repack é sempre completo e transparente: as entradas que o mods não toca
 * são copiadas VERBATIM do archive original (mesmos bytes comprimidos, mesmo
 * alinhamento/padding) e só as substituídas são comprimidas de novo. O
 * usuário escolhe apenas o destino — não existe "conjunto incompleto".
 *
 * A fonte (o PSARC aberto) nunca é sobrescrita: a saída é uma pasta fora da
 * árvore do jogo (padrão <mods>/repack/<plataforma>).
 */
export function PsarcBuildDialog({
  open,
  onOpenChange,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const config = useAppConfig();
  const version = config.gameVersion as common.GameVersion;

  const [defaults, setDefaults] = useState<dto.PsarcBuildDefaults | null>(null);
  const [preview, setPreview] = useState<common.PsarcBuildPreview | null>(null);
  const [destDir, setDestDir] = useState('');
  const [busy, setBusy] = useState(false);
  const [result, setResult] = useState<common.PsarcBuildResult | null>(null);

  const loadPreview = useCallback((): void => {
    void PreviewPsarcBuild(version)
      .then((p) => setPreview(p))
      .catch((error) => {
        setPreview(null);
        toast.error(parseError(error));
      });
  }, [version]);

  // Recarrega o preview a cada abertura: o overlay muda com a plataforma, a
  // pasta do jogo e as edições salvas — um resumo velho levaria a um build
  // com outra cara.
  useEffect(() => {
    if (!open) return;
    let alive = true;
    void PsarcBuildDefaults()
      .then((d) => {
        if (!alive) return;
        setDefaults(d);
        setDestDir((current) => (current === '' ? d.out_dir : current));
      })
      .catch(() => {
        if (alive) setDefaults(null);
      });
    if (alive) loadPreview();
    return () => {
      alive = false;
    };
  }, [open, loadPreview]);

  const close = () => {
    if (busy) return;
    // A próxima abertura começa do zero (nada de resultado antigo na tela).
    setResult(null);
    onOpenChange(false);
  };

  const pickDir = async (): Promise<void> => {
    try {
      const chosen = await SelectPsarcBuildDir();
      if (!chosen) return;
      setDestDir(chosen);
    } catch (error) {
      toast.error(parseError(error));
    }
  };

  const run = async (): Promise<void> => {
    setBusy(true);
    try {
      const res = await BuildPsarc(version, destDir);
      setResult(res);
      toast.success(`PSARC empacotado em ${res.out_dir}`);
    } catch (error) {
      toast.error(parseError(error));
    } finally {
      setBusy(false);
    }
  };

  const blocked = preview !== null && preview.errors.length > 0;
  const empty = preview !== null && !blocked && preview.files === 0;
  const showForm = result === null && !blocked && !empty;
  const canBuild = !busy && preview !== null && !blocked && !empty;

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (!next) close();
      }}
    >
      <DialogContent id="psarc-build-dialog" className="sm:max-w-lg" showCloseButton={!busy}>
        <DialogHeader>
          <DialogTitle>Empacotar PSARC</DialogTitle>
          <DialogDescription>
            Gera um conjunto novo com os arquivos do <code>mods/</code>. O resto do archive é
            copiado intacto — a árvore do jogo não é tocada.
          </DialogDescription>
        </DialogHeader>

        {blocked ? (
          <PsarcBuildMessages
            title="Não dá para empacotar"
            messages={preview.errors}
            tone="destructive"
          />
        ) : null}

        {empty ? (
          <PsarcBuildEmptyState
            platform={preview?.platform ?? ''}
            ignored={preview?.ignored_count ?? 0}
            onCleaned={loadPreview}
          />
        ) : null}

        {showForm ? (
          <>
            <div className="grid gap-1">
              {preview === null ? (
                <p className="text-sm text-muted-foreground">Lendo o conjunto…</p>
              ) : (
                <>
                  <p className="text-sm text-muted-foreground">
                    <span className="font-medium text-foreground">{preview.files}</span> arquivo(s)
                    do mods · ~{formatBytes(preview.bytes_complete)} a gravar
                    {preview.free_bytes > 0 ? (
                      <> · {formatBytes(preview.free_bytes)} livres</>
                    ) : null}
                  </p>
                  {preview.parts.length > 1 ? (
                    <p className="text-xs text-muted-foreground">{partsSummary(preview.parts)}</p>
                  ) : null}
                  {preview.loose_count > 0 ? (
                    <PsarcBuildLooseNotice count={preview.loose_count} />
                  ) : null}
                  {preview.ignored_count > 0 ? (
                    <PsarcBuildIgnoredNotice count={preview.ignored_count} />
                  ) : null}
                  <PsarcBuildCleanupNotice onCleaned={loadPreview} />
                </>
              )}
            </div>

            <div className="grid gap-1.5">
              <Label htmlFor="PsarcBuildDir">Pasta de saída</Label>
              <div className="flex gap-2">
                <Input
                  id="PsarcBuildDir"
                  value={destDir}
                  placeholder={defaults?.out_dir ?? ''}
                  disabled={busy}
                  onChange={(event) => setDestDir(event.target.value)}
                />
                <Button
                  type="button"
                  variant="outline"
                  size="icon"
                  disabled={busy}
                  onClick={() => void pickDir()}
                  aria-label="Escolher pasta de saída"
                  title="Escolher pasta de saída"
                >
                  <FolderOpen size={16} />
                </Button>
              </div>
              <p className="text-xs text-muted-foreground">
                Precisa ficar fora da árvore do jogo. Vazio usa{' '}
                {defaults?.out_dir ? <code>{defaults.out_dir}</code> : 'a pasta sugerida'}.
              </p>
            </div>

            {preview !== null && preview.warnings.length > 0 ? (
              <PsarcBuildMessages title="Atenção" messages={preview.warnings} tone="warning" />
            ) : null}
          </>
        ) : null}

        {result !== null ? (
          <div className="grid gap-1.5 text-sm">
            <p>
              Conjunto gravado em <code className="break-all">{result.out_dir}</code>.
            </p>
            <p className="text-xs text-muted-foreground">
              {countLabel(result.replaced, 'entrada substituída', 'entradas substituídas')} ·{' '}
              {countLabel(result.parts.length, 'parte reescrita', 'partes reescritas')} ·{' '}
              {countLabel(result.copied.length, 'parte copiada', 'partes copiadas')}
              {result.loose_count > 0
                ? ` · ${countLabel(result.loose_count, 'arquivo solto copiado', 'arquivos soltos copiados')}`
                : ''}
              {result.redundant > 0
                ? ` · ${countLabel(result.redundant, 'redundante pulado', 'redundantes pulados')}`
                : ''}
              {' · '}
              {formatBytes(result.bytes_written)} gravados
            </p>
            {result.loose_count > 0 ? (
              <div className="grid gap-1 rounded-md border border-muted bg-muted/30 p-2">
                <p className="text-xs font-medium">
                  Copiados ao lado do PSARC (fora do archive), com o caminho real:
                </p>
                <ul className="max-h-24 space-y-0.5 overflow-auto font-mono text-[11px] break-all text-muted-foreground">
                  {result.loose.map((rel) => (
                    <li key={rel}>{rel}</li>
                  ))}
                </ul>
              </div>
            ) : null}
            {result.ignored_count > 0 ? (
              <PsarcBuildIgnoredNotice count={result.ignored_count} />
            ) : null}
          </div>
        ) : null}

        <DialogFooter>
          {result !== null ? (
            <Button onClick={close}>Concluir</Button>
          ) : blocked || empty ? (
            <Button variant="outline" disabled={busy} onClick={close}>
              Fechar
            </Button>
          ) : (
            <>
              <Button variant="outline" disabled={busy} onClick={close}>
                Cancelar
              </Button>
              <Button disabled={!canBuild} onClick={() => void run()}>
                <Package size={16} />
                {busy ? 'Empacotando…' : 'Empacotar'}
              </Button>
            </>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
