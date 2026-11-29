import {
  filterLogEntries,
  formatLogDetails,
  type LogFilter,
} from '@ff-resources/ui/app/log-filters';
import { describe, expect, it } from 'vitest';

const entries = [
  {
    time: 1,
    level: 'info',
    action: 'text.search',
    message: 'Busca concluída',
    event: 'operation.finished',
    operation_id: 'op-1',
    result: 'success',
    duration_ms: 12,
    processed: 4,
  },
  {
    time: 2,
    level: 'error',
    action: 'text.import.apply',
    message: 'Operação falhou',
    event: 'operation.finished',
    operation_id: 'op-2',
    result: 'failure',
    duration_ms: 50,
    error_code: 'decode',
    failed: 1,
  },
];

describe('filtros do log', () => {
  it('filtra por nível, evento e texto', () => {
    const filter: LogFilter = { level: 'error', event: 'operation', query: 'op-2' };
    expect(filterLogEntries(entries, filter)).toEqual([entries[1]]);
  });

  it('mantém todas as entradas com filtro vazio', () => {
    expect(filterLogEntries(entries, { level: 'all', event: '', query: '' })).toEqual(entries);
  });

  it('formata os detalhes estruturados sem caminho ou conteúdo', () => {
    const detail = formatLogDetails(entries[1]);
    expect(detail).toContain('op-2');
    expect(detail).toContain('50 ms');
    expect(detail).toContain('decode');
    expect(detail).toContain('falhas=1');
  });
});
