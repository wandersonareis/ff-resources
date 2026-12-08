'use client';

import { AlertTriangle, FolderOpen, Package } from 'lucide-react';
import { useEffect, useState } from 'react';
import {
  BuildPsarc,
  PreviewPsarcBuild,
  PsarcBuildDefaults,
  SelectPsarcBuildDir,
} from '@/bindings/ffresources/apps/ffx/backend/service/psarcservice';
import type * as common from '@/bindings/ffresources/internal/families/ffx/profile/common/models';
import type * as dto from '@/bindings/ffresources/internal/shared/dto/models';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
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
import { countLabel, partName, partSummary } from '@/lib/ffx/psarc-build';
import { loggedToast as toast } from '@/lib/ffx/toast-logged';

/**
 * Diálogo "Empacotar PSARC…": reempacota o overlay (mods/) num CONJUNTO novo.
 *
 * O contrário do que o nome sugere, o repack não recomprime o jogo inteiro:
 * as entradas que o mods não toca são copiadas VERBATIM do archive original
 * (mesmos bytes comprimidos, mesmo alinhamento/padding) e só as substituídas
 * são comprimidas de novo. As partes sem nenhuma substituição são copiadas
 * como arquivo — o resultado é um conjunto completo, pronto para uso, sem
 * pagar o custo de recomprimir os GBs originais.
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
  const [onlyChanged, setOnlyChanged] = useState(false);
  const [deepVerify, setDeepVerify] = useState(false);
  const [busy, setBusy] = useState(false);
  const [result, setResult] = useState<common.PsarcBuildResult | null>(null);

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
    void PreviewPsarcBuild(version)
      .then((p) => {
        if (alive) setPreview(p);
      })
      .catch((error) => {
        if (!alive) return;
        setPreview(null);
        toast.error(parseError(error));
      });
    return () => {
      alive = false;
    };
  }, [open, version]);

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
      const res = await BuildPsarc(version, destDir, onlyChanged, true, deepVerify);
      setResult(res);
      toast.success(`PSARC empacotado em ${res.out_dir}`);
    } catch (error) {
      toast.error(parseError(error));
    } finally {
      setBusy(false);
    }
  };

  const blocking = preview !== null && preview.errors.length > 0;
  const nothingToDo = preview !== null && !blocking && preview.files === 0;
  const canBuild = !busy && preview !== null && !blocking && !nothingToDo;

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (!next) close();
      }}
    >
      <DialogContent id="psarc-build-dialog" className="sm:max-w-140" showCloseButton={!busy}>
        <DialogHeader>
          <DialogTitle>Empacotar PSARC</DialogTitle>
          <DialogDescription>
            Gera um conjunto novo a partir do <code>mods/</code>: as entradas não alteradas são
            copiadas <strong>verbatim</strong> (sem recomprimir) e só as substituídas são
            recomprimidas. A árvore do jogo não é tocada.
          </DialogDescription>
        </DialogHeader>

        {preview !== null && preview.errors.length > 0 ? (
          <Alert variant="destructive">
            <AlertTriangle />
            <AlertTitle>Nada a empacotar</AlertTitle>
            <AlertDescription>
              {preview.errors.map((message) => (
                <p key={message}>{message}</p>
              ))}
            </AlertDescription>
          </Alert>
        ) : null}

        {result === null ? (
          <>
            <div className="grid gap-2">
              <Label>Partes do conjunto</Label>
              {preview === null ? (
                <p className="text-xs text-muted-foreground">Lendo o conjunto…</p>
              ) : preview.parts.length === 0 ? (
                <p className="text-xs text-muted-foreground">Nenhuma parte aberta.</p>
              ) : (
                <div className="max-h-48 overflow-auto rounded-md border border-border">
                  <table className="w-full text-xs">
                    <thead className="sticky top-0 bg-muted/60 text-left">
                      <tr>
                        <th className="px-2 py-1 font-medium">Parte</th>
                        <th className="px-2 py-1 font-medium">Na saída</th>
                      </tr>
                    </thead>
                    <tbody>
                      {preview.parts.map((part) => (
                        <tr key={part.path} className="border-t border-border/60">
                          <td className="px-2 py-1 font-mono">{partName(part.path)}</td>
                          <td className="px-2 py-1">{partSummary(part)}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
              <p className="text-xs text-muted-foreground">
                {preview === null
                  ? ''
                  : `${preview.files} arquivo(s) do mods substituem entradas do archive.`}
              </p>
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
                  disabled={busy}
                  onClick={() => void pickDir()}
                >
                  <FolderOpen size={16} />
                  Escolher…
                </Button>
              </div>
              <p className="text-xs text-muted-foreground">
                Precisa ficar fora da árvore do jogo. Vazio usa{' '}
                {defaults?.out_dir ? <code>{defaults.out_dir}</code> : 'a pasta sugerida'}.
              </p>
            </div>

            <div className="grid gap-2">
              <label className="flex items-start gap-2 text-xs" htmlFor="PsarcOnlyChanged">
                <Checkbox
                  id="PsarcOnlyChanged"
                  checked={onlyChanged}
                  disabled={busy}
                  onCheckedChange={(checked) => setOnlyChanged(checked === true)}
                />
                <span>
                  <strong>Gravar só as partes alteradas.</strong> O conjunto fica incompleto (o jogo
                  continua lendo as partes originais das outras) — útil para testar uma edição sem
                  copiar os GBs.
                </span>
              </label>
              <label className="flex items-start gap-2 text-xs" htmlFor="PsarcDeepVerify">
                <Checkbox
                  id="PsarcDeepVerify"
                  checked={deepVerify}
                  disabled={busy}
                  onCheckedChange={(checked) => setDeepVerify(checked === true)}
                />
                <span>
                  <strong>Verificação profunda.</strong> Compara também os blocos intocados com a
                  fonte (lento: relê o conjunto inteiro).
                </span>
              </label>
            </div>

            {preview !== null && preview.warnings.length > 0 ? (
              <Alert variant="warning">
                <AlertTriangle />
                <AlertTitle>Atenção</AlertTitle>
                <AlertDescription>
                  {preview.warnings.map((message) => (
                    <p key={message}>{message}</p>
                  ))}
                </AlertDescription>
              </Alert>
            ) : null}

            {preview !== null && preview.ignored_count > 0 ? (
              <Alert>
                <AlertTitle>
                  {preview.ignored_count} arquivo(s) do mods ficam de fora (sem entrada no archive)
                </AlertTitle>
                <AlertDescription>
                  {preview.ignored.length === 0 ? null : (
                    <ul className="font-mono text-[11px]">
                      {preview.ignored.map((rel) => (
                        <li key={rel}>{rel}</li>
                      ))}
                    </ul>
                  )}
                </AlertDescription>
              </Alert>
            ) : null}

            <p className="text-xs text-muted-foreground">
              Espaço livre no destino: {preview === null ? '—' : formatBytes(preview.free_bytes)} ·{' '}
              conjunto completo {preview === null ? '—' : formatBytes(preview.bytes_complete)} · só
              alteradas {preview === null ? '—' : formatBytes(preview.bytes_changed)}
            </p>
          </>
        ) : (
          <div className="grid gap-2 text-sm">
            <p>
              Gravado em <code>{result.out_dir}</code>.
            </p>
            <ul className="list-disc pl-5 text-xs text-muted-foreground">
              <li>
                {countLabel(result.parts.length, 'parte reescrita', 'partes reescritas')},{' '}
                {countLabel(result.copied.length, 'parte copiada', 'partes copiadas')} e{' '}
                {countLabel(result.skipped.length, 'parte pulada', 'partes puladas')}.
              </li>
              <li>
                {countLabel(result.replaced, 'entrada substituída', 'entradas substituídas')}.
              </li>
              <li>{formatBytes(result.bytes_written)} gravados.</li>
            </ul>
          </div>
        )}

        <DialogFooter>
          {result === null ? (
            <>
              <Button variant="outline" disabled={busy} onClick={close}>
                Cancelar
              </Button>
              <Button disabled={!canBuild} onClick={() => void run()}>
                <Package size={16} />
                {busy ? 'Empacotando…' : 'Empacotar'}
              </Button>
            </>
          ) : (
            <Button onClick={close}>Concluir</Button>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
