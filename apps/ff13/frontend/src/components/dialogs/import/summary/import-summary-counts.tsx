import type * as dto from '@ff-resources/ui/dto';
import { Badge } from '@/components/ui/badge';

export function ImportSummaryCounts({
  summary,
  kindLabel,
}: {
  summary: dto.ImportSummary;
  kindLabel: string;
}) {
  return (
    <>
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
        <span className="text-muted-foreground">{summary.changed_texts} texto(s) alterado(s)</span>
        {summary.languages.length > 0 ? (
          <span className="text-muted-foreground">idiomas: {summary.languages.join(', ')}</span>
        ) : null}
      </div>
      <p className="text-xs break-all text-muted-foreground">{summary.path}</p>
    </>
  );
}
