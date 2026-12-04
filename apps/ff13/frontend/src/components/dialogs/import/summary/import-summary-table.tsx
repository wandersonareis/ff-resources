import type * as dto from '@ff-resources/ui/dto';
import { cn } from 'cn';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { type EntryKind, resolveEntryLabel } from '@/lib/ffx/display-names';

export function ImportSummaryTable({
  entries,
  kind,
  skippedCount,
}: {
  entries: dto.ImportEntryInfo[];
  kind: EntryKind;
  skippedCount: number;
}) {
  return (
    // Mesma régua do modal de detalhes: container único rolando nos dois
    // eixos, header sticky (thead E th) para o topo travar enquanto o corpo rola.
    <Table containerClassName="max-h-64 overflow-auto rounded-md border">
      <TableHeader className="sticky top-0 z-[5]">
        <TableRow>
          <TableHead className="sticky top-0 z-[5] bg-popover">Entrada</TableHead>
          <TableHead className="sticky top-0 z-[5] bg-popover">Índices</TableHead>
          <TableHead className="sticky top-0 z-[5] bg-popover">Store</TableHead>
          <TableHead className="sticky top-0 z-[5] bg-popover">Alterados</TableHead>
          <TableHead
            className={cn('sticky top-0 z-[5] bg-popover', skippedCount > 0 && 'text-warning')}
          >
            Ignoradas
          </TableHead>
          <TableHead className="sticky top-0 z-[5] bg-popover">Erro</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {entries.map((entry) => (
          <TableRow key={entry.id}>
            <TableCell className="font-medium">{resolveEntryLabel(kind, entry.id)}</TableCell>
            <TableCell>{entry.index_count}</TableCell>
            <TableCell>{entry.store_index_count}</TableCell>
            <TableCell>{entry.changed_texts}</TableCell>
            <TableCell className={cn(entry.skipped_rows > 0 && 'font-semibold text-warning')}>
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
  );
}
