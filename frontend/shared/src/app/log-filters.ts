export interface LogEntry {
  time: number;
  level: string;
  action?: string;
  message: string;
  path?: string;
  status?: string;
  event?: string;
  operation_id?: string;
  result?: string;
  duration_ms?: number;
  error_code?: string;
  total?: number;
  processed?: number;
  written?: number;
  failed?: number;
  skipped?: number;
  changed_texts?: number;
}

export interface LogFilter {
  level: string;
  event: string;
  query: string;
}

export function filterLogEntries<T extends LogEntry>(
  entries: readonly T[],
  filter: LogFilter,
): T[] {
  const query = filter.query.trim().toLocaleLowerCase('pt-BR');
  const event = filter.event.trim().toLocaleLowerCase('pt-BR');
  return entries.filter((entry) => {
    if (filter.level !== 'all' && entry.level !== filter.level) return false;
    if (event && !(entry.event ?? '').toLocaleLowerCase('pt-BR').includes(event)) return false;
    if (!query) return true;
    const haystack = [
      entry.action,
      entry.message,
      entry.path,
      entry.status,
      entry.event,
      entry.operation_id,
      entry.result,
      entry.error_code,
    ]
      .filter(Boolean)
      .join(' ')
      .toLocaleLowerCase('pt-BR');
    return haystack.includes(query);
  });
}

export function formatLogDetails(entry: LogEntry): string {
  const parts: string[] = [];
  if (entry.event) parts.push(entry.event);
  if (entry.operation_id) parts.push(`op=${entry.operation_id}`);
  if (entry.result) parts.push(`resultado=${entry.result}`);
  if (entry.duration_ms !== undefined) parts.push(`${entry.duration_ms} ms`);
  if (entry.error_code) parts.push(`erro=${entry.error_code}`);
  if (entry.total) parts.push(`total=${entry.total}`);
  if (entry.processed) parts.push(`processados=${entry.processed}`);
  if (entry.written) parts.push(`gravados=${entry.written}`);
  if (entry.failed) parts.push(`falhas=${entry.failed}`);
  if (entry.skipped) parts.push(`pulados=${entry.skipped}`);
  if (entry.changed_texts) parts.push(`textos=${entry.changed_texts}`);
  return parts.join(' · ');
}
