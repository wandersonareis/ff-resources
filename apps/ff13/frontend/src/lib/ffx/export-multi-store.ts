import { createStore, useSelector } from '@tanstack/react-store';

/**
 * Diálogo "Exportar multi-escopo" — estado de MÓDULO (mesmo padrão do
 * config-dialog-store): o item do menu do header só chama `openExportMulti` e
 * o AppShell, que sobrevive ao fechamento do dropdown, é o único renderizador.
 * Guardar o `open` no item do menu perderia o estado quando o Radix
 * desmontasse o conteúdo ao selecionar.
 */
export const exportMultiStore = createStore<{ open: boolean }>({
  open: false,
});

/** Abre/fecha o diálogo (o AppShell assina e renderiza). */
export function setExportMultiOpen(open: boolean): void {
  exportMultiStore.setState((prev) => ({ ...prev, open }));
}

/** Abre o diálogo pelo item "Exportar multi-escopo" do menu. */
export function openExportMulti(): void {
  setExportMultiOpen(true);
}

/** `open` reativo para o AppShell. */
export function useExportMultiOpen(): boolean {
  return useSelector(exportMultiStore, (s) => s.open);
}
