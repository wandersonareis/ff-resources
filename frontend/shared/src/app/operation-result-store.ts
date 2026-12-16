'use client';

import { useSyncExternalStore } from 'react';

/** Tom visual do resultado de uma operação (export/import/extração/build). */
export type OperationResultTone = 'success' | 'warning' | 'error';

export interface OperationResultSection {
  title: string;
  items: string[];
  tone?: 'default' | 'warning' | 'error';
}

/**
 * Resultado final de uma operação exibido pelo modal compartilhado.
 * `destination` é o caminho mostrado como link clicável: clicar abre no
 * gerenciador de arquivos (GameApi.revealPath).
 */
export interface OperationResult {
  kind: 'export' | 'import' | 'extract' | 'build' | string;
  tone: OperationResultTone;
  title: string;
  summary?: string;
  destination?: string;
  sections?: OperationResultSection[];
}

/**
 * Store módulo do modal de conclusão (mesmo padrão do progress-store): quem
 * conclui uma operação chama showOperationResult; o OperationResultHost
 * montado no app renderiza. O backend do appmenu publica pelo evento Wails
 * "OperationResult", também roteado para cá.
 */
let snapshot: OperationResult | null = null;
const listeners = new Set<() => void>();

function publish(next: OperationResult | null): void {
  snapshot = next;
  for (const listener of listeners) listener();
}

export function subscribeOperationResult(listener: () => void): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

export function getOperationResult(): OperationResult | null {
  return snapshot;
}

export function useOperationResult(): OperationResult | null {
  return useSyncExternalStore(subscribeOperationResult, getOperationResult);
}

export function showOperationResult(result: OperationResult): void {
  publish(result);
}

export function dismissOperationResult(): void {
  publish(null);
}
