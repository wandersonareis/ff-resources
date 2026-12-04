'use client';

import type * as dto from '@ff-resources/ui/dto';
import { cn } from 'cn';
import { ScrollText } from 'lucide-react';
import { useEffect, useState } from 'react';
import { FilelistConflictDialog } from '@/components/dialogs/filelist-conflict-dialog';
import { ImportDestinationOptions } from '@/components/dialogs/import-destination-options';
import { ImportSummaryDetailsDialog } from '@/components/dialogs/import-summary-details-dialog';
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
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { type EntryKind, KIND_LABELS, resolveEntryLabel } from '@/lib/ffx/display-names';
import type { GameVersionId } from '@/lib/ffx/game-version';
import { useInsertAvailability } from '@/lib/ffx/use-insert-availability';

interface ImportSummaryDialogProps {
  summary: dto.ImportSummary | null;
  open: boolean;
  importing: boolean;
  options: dto.ImportDestination;
  onOptionsChange: (next: dto.ImportDestination) => void;
  onOpenChange: (open: boolean) => void;
  onConfirm: (resolution?: string) => void;
}

/**
 * Resumo da importação antes de aplicar: estatísticas do arquivo, conferência
 * por entrada (índices vs store), avisos e erros. Entradas com problema são
 * ignoradas (aviso) e o import segue com as demais; só um bloqueador global
 * desabilita o botão Importar. O limite binário é do FFX; o FF13 valida
 * apenas o limite de keys, e o import já rejeita o que estoura.
 *
 * Rows puladas (origem não encontrada / tag divergente) não bloqueiam nada e
 * ficam no modal de DETALHES — o botão que o abre pulsa quando há algo para
 * ver; num import limpo ele fica quieto.
 */
export function ImportSummaryDialog({
  summary,
  open,
  importing,
  options,
  onOptionsChange,
  onOpenChange,
  onConfirm,
}: ImportSummaryDialogProps) {
  const hasDestination = options.write_mods || options.insert_filelist;
  // O resumo sempre traz a versão; sem resumo o hook fica desligado (o modal
  // não aplica nada mesmo).
  const version = (summary?.version ?? 'part1') as GameVersionId;
  const insert = useInsertAvailability(version, options.insert_filelist && summary !== null);
  const insertBlocked = options.insert_filelist && summary !== null && !insert.available;
  const [detailsOpen, setDetailsOpen] = useState(false);
  const [warningsOpen, setWarningsOpen] = useState(false);
  const [conflictOpen, setConflictOpen] = useState(false);
  const conflict = summary?.conflict;
  const conflictBlocked = options.insert_filelist && Boolean(conflict?.changed);
  // O componente fica montado (open é prop) — sem isto o detalhe reabriria
  // sozinho na PRÓXIMA importação depois de ficar aberto numa sessão anterior.
  useEffect(() => {
    if (!open) {
      setDetailsOpen(false);
      setWarningsOpen(false);
      setConflictOpen(false);
    }
  }, [open]);
  const entries = summary?.entries ?? [];
  const errors = summary?.errors ?? [];
  const warnings = summary?.warnings ?? [];
  const skipped = summary?.skipped ?? [];
  // Atenção do revisor: rows fora do import OU entradas ignoradas — o
  // "183 atualizados" do toast esconde isso; o pulse é o único sinal.
  const needsAttention = skipped.length > 0 || warnings.length > 0;
  // Bloqueadores globais (dicionário macro): a importação inteira para.
  const blocked = errors.length > 0;
  // Entradas com problema são ignoradas — o import segue com as demais;
  // sem nenhuma entrada restante não há o que aplicar.
  const importable = entries.some((entry) => !entry.error);
  const kind = (summary?.kind ?? 'events') as EntryKind;
  const kindLabel = KIND_LABELS[kind] ?? summary?.kind ?? '';

  return (
    <>
      <Dialog
        open={open}
        onOpenChange={(o) => {
          if (!o || !importing) onOpenChange(o);
        }}
      >
        <DialogContent className="flex max-h-[85vh] flex-col overflow-hidden sm:max-w-3xl">
          <DialogHeader>
            <DialogTitle>Importar textos</DialogTitle>
            <DialogDescription>
              Confira o resumo antes de aplicar. Somente o texto em inglês (&quot;us&quot;) é
              importado; o formato não aceita entradas novas.
            </DialogDescription>
          </DialogHeader>

          <ImportDestinationOptions
            options={options}
            onChange={onOptionsChange}
            disabled={importing}
          />

          {insertBlocked ? (
            <p className="rounded-md border border-warning/50 bg-warning/10 p-2 text-xs text-warning">
              Inserir exige a instalação do jogo válida: {insert.reason}
            </p>
          ) : null}

          {summary ? (
            <div className="min-h-0 flex-1 space-y-3 overflow-y-auto pr-1">
              <div className="flex flex-wrap items-center gap-2 text-sm">
                <Badge variant="outline">{summary.format.toUpperCase()}</Badge>
                <Badge variant="outline">{kindLabel}</Badge>
                <Badge variant="outline">{summary.version}</Badge>
                {summary.source_lang && summary.target_lang ? (
                  <Badge variant="outline">
                    {summary.source_lang.toUpperCase()} → {summary.target_lang.toUpperCase()}
                  </Badge>
                ) : null}
                {summary.sources?.length ? (
                  <Badge variant="outline">fonte: {summary.sources.join(', ')}</Badge>
                ) : null}
                {summary.variant ? <Badge variant="outline">áudio: {summary.variant}</Badge> : null}
                <span className="text-muted-foreground">{summary.entry_count} entrada(s)</span>
                <span className="text-muted-foreground">{summary.total_indices} índice(s)</span>
                <span className="text-muted-foreground">
                  {summary.changed_texts} texto(s) alterado(s)
                </span>
                {summary.languages.length > 0 ? (
                  <span className="text-muted-foreground">
                    idiomas: {summary.languages.join(', ')}
                  </span>
                ) : null}
              </div>
              <p className="text-xs break-all text-muted-foreground">{summary.path}</p>

              <Button
                size="sm"
                variant="outline"
                onClick={() => setDetailsOpen(true)}
                className={cn(
                  'gap-1.5',
                  needsAttention &&
                    // Chamada para o revisor: só pulsa quando há rows fora do
                    // import ou entradas ignoradas. motion-safe respeita o
                    // prefers-reduced-motion (o Tailwind v4 embute o keyframe).
                    'motion-safe:animate-pulse border-warning bg-warning/10 text-warning hover:bg-warning/20 hover:text-warning',
                )}
                title={
                  needsAttention
                    ? 'Há rows/entradas que ficaram fora do import — abra para ver'
                    : 'Resumo detalhado (rows ignoradas, entradas ignoradas)'
                }
              >
                <ScrollText size={14} />
                Detalhes do resumo
                {needsAttention ? (
                  <Badge className="ml-1 border-warning/50 bg-warning/10 text-warning">
                    {skipped.length + warnings.length}
                  </Badge>
                ) : null}
              </Button>

              {options.write_mods ? (
                <div className="rounded-md border border-warning/50 bg-warning/10 p-2 text-sm text-warning">
                  Ao confirmar, o texto importado será <strong>salvo em binário</strong> em
                  <code className="mx-1">mods/</code> e recarregado dali nas próximas sessões
                  (continuidade da tradução).
                </div>
              ) : null}

              {options.insert_filelist ? (
                <div className="rounded-md border border-warning/50 bg-warning/10 p-2 text-sm text-warning">
                  O texto também será <strong>inserido no filelist</strong> (white bin). A
                  instalação do jogo será modificada; use &quot;Reverter inserções&quot; para
                  desfazer.
                </div>
              ) : null}

              {warnings.length > 0 ? (
                <div className="rounded-md border border-warning/50 bg-warning/10 p-2 text-sm text-warning">
                  <p className="font-semibold">Entradas ignoradas ({warnings.length})</p>
                  <p className="mt-0.5">
                    Estas entradas têm erro e serão <strong>ignoradas</strong> se você continuar —
                    as demais importam normalmente.
                  </p>
                  <Button
                    size="sm"
                    variant="outline"
                    className="mt-2 border-warning/50 text-warning hover:text-warning"
                    onClick={() => setWarningsOpen(true)}
                  >
                    Ver entradas ignoradas
                  </Button>
                </div>
              ) : null}

              {conflictBlocked ? (
                <div className="rounded-md border border-warning/50 bg-warning/10 p-2 text-sm text-warning">
                  <p className="font-semibold">Filelist alterado fora do app</p>
                  <p className="mt-0.5">
                    {conflict?.targets?.length ?? 0} alvo(s) deste import têm entrada diferente do
                    backup. Ao Importar, escolha rebasear ou abortar; reverter não é oferecido nesse
                    estado.
                  </p>
                </div>
              ) : null}

              {blocked ? (
                <div className="rounded-md border border-destructive/50 bg-destructive/10 p-2 text-sm text-destructive">
                  <p className="font-semibold">Importação bloqueada ({errors.length}):</p>
                  <ul className="list-disc pl-5">
                    {errors.map((e) => (
                      <li key={e}>{e}</li>
                    ))}
                  </ul>
                </div>
              ) : null}

              {/* Mesma régua do modal de detalhes: container único rolando nos
                dois eixos, header sticky (thead E th) para o topo travar
                enquanto o corpo rola. */}
              <Table containerClassName="max-h-64 overflow-auto rounded-md border">
                <TableHeader className="sticky top-0 z-[5]">
                  <TableRow>
                    <TableHead className="sticky top-0 z-[5] bg-popover">Entrada</TableHead>
                    <TableHead className="sticky top-0 z-[5] bg-popover">Índices</TableHead>
                    <TableHead className="sticky top-0 z-[5] bg-popover">Store</TableHead>
                    <TableHead className="sticky top-0 z-[5] bg-popover">Alterados</TableHead>
                    <TableHead
                      className={cn(
                        'sticky top-0 z-[5] bg-popover',
                        skipped.length > 0 && 'text-warning',
                      )}
                    >
                      Ignoradas
                    </TableHead>
                    <TableHead className="sticky top-0 z-[5] bg-popover">Erro</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {entries.map((entry) => (
                    <TableRow key={entry.id}>
                      <TableCell className="font-medium">
                        {resolveEntryLabel(kind, entry.id)}
                      </TableCell>
                      <TableCell>{entry.index_count}</TableCell>
                      <TableCell>{entry.store_index_count}</TableCell>
                      <TableCell>{entry.changed_texts}</TableCell>
                      <TableCell
                        className={cn(entry.skipped_rows > 0 && 'font-semibold text-warning')}
                      >
                        {entry.skipped_rows > 0 ? entry.skipped_rows : '—'}
                      </TableCell>
                      <TableCell
                        className={entry.error ? 'text-destructive' : undefined}
                        title={entry.error || undefined}
                      >
                        {entry.error || '—'}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </div>
          ) : null}

          <DialogFooter>
            <Button variant="outline" disabled={importing} onClick={() => onOpenChange(false)}>
              Cancelar
            </Button>
            <Button
              disabled={
                blocked ||
                importing ||
                !summary ||
                !hasDestination ||
                insertBlocked ||
                (entries.length > 0 && !importable)
              }
              onClick={() => {
                if (conflictBlocked && options.filelist_conflict_resolution !== 'rebase') {
                  setConflictOpen(true);
                  return;
                }
                onConfirm();
              }}
            >
              {importing ? 'Importando…' : 'Importar'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
      {/* Detalhe aninhado: abre por cima sem fechar a confirmação — o
        revisor vê o que ficou fora e decide Importar/Cancelar ali. */}
      <FilelistConflictDialog
        open={conflictOpen}
        conflict={conflict}
        onOpenChange={setConflictOpen}
        onAbort={() => setConflictOpen(false)}
        onRebase={() => {
          setConflictOpen(false);
          onConfirm('rebase');
        }}
      />
      <ImportSummaryDetailsDialog
        summary={summary}
        open={detailsOpen}
        onOpenChange={setDetailsOpen}
      />
      <IssueListDialog
        open={warningsOpen}
        onOpenChange={setWarningsOpen}
        title={`Entradas ignoradas (${warnings.length})`}
        description="Entradas com erro que ficarão de fora se você continuar; as demais importam normalmente."
        items={warnings}
      />
    </>
  );
}
