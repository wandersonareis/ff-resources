'use client';

// Relatório pós-aplicação do bulk: só aparece quando algo falhou.
// Contagem por tipo (texto / imagem / binário) + detalhes e total aplicado.
import type * as dto from '@ff-resources/ui/dto';
import { useState } from 'react';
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

const KIND_LABELS: Record<string, string> = {
  text: 'Texto',
  image: 'Imagem',
  binary: 'Binário',
};

function groupIssues(issues: dto.BulkImportIssue[]) {
  const groups = new Map<string, dto.BulkImportIssue[]>();
  for (const issue of issues) {
    const key = issue.kind || 'other';
    const list = groups.get(key) ?? [];
    list.push(issue);
    groups.set(key, list);
  }
  return groups;
}

export function BulkImportReportDialog({
  report,
  open,
  onOpenChange,
}: {
  report: dto.BulkImportResult | null;
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const [warningsOpen, setWarningsOpen] = useState(false);
  const issues = report?.issues ?? [];
  const warnings = report?.warnings ?? [];
  const groups = groupIssues(issues);

  return (
    <>
      <Dialog open={open} onOpenChange={onOpenChange}>
        <DialogContent className="flex max-h-[85vh] flex-col overflow-hidden sm:max-w-3xl">
          <DialogHeader>
            <DialogTitle>Relatório do import em lote</DialogTitle>
            <DialogDescription>
              {report?.applied ?? 0} arquivo(s) aplicado(s) · {report?.changed_texts ?? 0} linha(s)
              alterada(s). As falhas abaixo estão agrupadas por tipo.
            </DialogDescription>
          </DialogHeader>

          <div className="min-h-0 flex-1 space-y-3 overflow-y-auto pr-1">
            <div className="flex flex-wrap items-center gap-2 text-sm">
              <span className="rounded-md border px-2 py-1">
                Texto: <b>{report?.text_errors ?? 0}</b> erro(s)
              </span>
              <span className="rounded-md border px-2 py-1">
                Imagem: <b>{report?.image_errors ?? 0}</b> erro(s)
              </span>
              <span className="rounded-md border px-2 py-1">
                Binário: <b>{report?.binary_errors ?? 0}</b> erro(s)
              </span>
            </div>

            {issues.length > 0 ? (
              <div className="max-h-72 overflow-y-auto rounded-md border">
                <div className="space-y-3 p-2">
                  {[...groups.entries()].map(([kind, list]) => (
                    <div key={kind}>
                      <p className="text-xs font-semibold text-destructive">
                        {KIND_LABELS[kind] ?? kind} ({list.length})
                      </p>
                      <ul className="list-disc pl-5 text-sm">
                        {list.map((issue) => (
                          <li
                            key={`${issue.kind}-${issue.path}-${issue.reason}`}
                            className="break-all wrap-break-word"
                          >
                            {issue.path ? <span className="font-mono">{issue.path}: </span> : null}
                            {issue.reason}
                          </li>
                        ))}
                      </ul>
                    </div>
                  ))}
                </div>
              </div>
            ) : null}

            {warnings.length > 0 ? (
              <div className="rounded-md border border-warning/50 bg-warning/10 p-2 text-sm text-warning">
                <p className="font-semibold">Aviso(s) ({warnings.length})</p>
                <p className="mt-0.5 text-xs">
                  Itens que ficaram de fora sem bloquear o restante do lote.
                </p>
                <Button
                  size="sm"
                  variant="outline"
                  className="mt-2 border-warning/50 text-warning hover:text-warning"
                  onClick={() => setWarningsOpen(true)}
                >
                  Ver avisos
                </Button>
              </div>
            ) : null}
          </div>

          <DialogFooter>
            <Button onClick={() => onOpenChange(false)}>Fechar</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <IssueListDialog
        open={warningsOpen}
        onOpenChange={setWarningsOpen}
        title={`Avisos do import em lote (${warnings.length})`}
        description="Itens que ficaram de fora sem bloquear o restante do lote."
        items={warnings}
      />
    </>
  );
}
