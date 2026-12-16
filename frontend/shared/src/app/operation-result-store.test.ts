import { describe, expect, it } from 'vitest';
import {
  dismissOperationResult,
  getOperationResult,
  showOperationResult,
} from './operation-result-store';

describe('operation-result-store', () => {
  it('mostra e limpa o resultado corrente', () => {
    showOperationResult({
      kind: 'export',
      tone: 'success',
      title: 'Exportar Eventos',
      destination: 'C:/exports',
    });
    expect(getOperationResult()?.title).toBe('Exportar Eventos');
    expect(getOperationResult()?.destination).toBe('C:/exports');
    dismissOperationResult();
    expect(getOperationResult()).toBeNull();
  });
});
