import type { EntryKind } from '@/lib/ffx/display-names';
import type { EntryRow } from '@/lib/ffx/tree-data';

/**
 * Kinds de TEXTO editáveis quando a entrada vem de um container (.vbf ou
 * PSARC).
 *
 * O container é SOMENTE LEITURA (o app nunca escreve nele e não há inserção
 * direta — o mesmo tratamento do PSARC, cujo conjunto é reempacotado à parte
 * em "Empacotar PSARC"). A entrada de texto aberta pelo navegador de container
 * é editável no editor e o Salvar grava o binário em `mods/`; o overlay o serve
 * por cima. Espelha o apply do backend (`applyVbfCollectionScoped`).
 */
const EDITABLE_CONTAINER_KINDS: ReadonlySet<EntryKind> = new Set([
  'events',
  'battletext',
  'cloud',
  'tutorial',
  'menumain',
  'help',
  'macro',
  'objects',
  'lockit',
]);

/** O kind de texto de container tem fluxo de edição/save (vai para mods/). */
export function isEditableContainerKind(kind: EntryKind): boolean {
  return EDITABLE_CONTAINER_KINDS.has(kind);
}

/**
 * Apenas o CONTAINER é somente leitura: uma entrada de texto do `.vbf` ou do
 * PSARC é editável e o Salvar grava em `mods/` (nunca no container). Entrada da
 * árvore de `data/` nunca é somente leitura. Kind fora da lista (ex.: imagens,
 * que têm fluxo próprio) não abre no editor de tradução.
 */
export function isContainerEntryReadOnly(
  entry: Pick<EntryRow, 'kind' | 'vbf'> | null | undefined,
): boolean {
  if (!entry?.vbf) return false;
  return !isEditableContainerKind(entry.kind);
}
