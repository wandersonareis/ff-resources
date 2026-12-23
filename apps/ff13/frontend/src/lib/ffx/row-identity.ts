import type * as dto from '@ff-resources/ui/dto';
import { rowKey } from '@/lib/ffx/edit-draft';

/**
 * Compatibilidade entre as duas identidades da row:
 *
 * - a NOVA, `rowKey(row)` (chave `gtk1` quando o artefato é v4);
 * - a LEGADA posicional, `${index}:${name}` (dto.RowKey), que ainda é o
 *   formato dos `RefLink` e dos matches de busca do backend.
 *
 * O rascunho resolve o alias por dentro (edit-draft), mas a tabela, os links e
 * a busca comparam chaves na mão: centralizar aqui evita que uma row v4 deixe
 * de casar com uma referência antiga.
 */

/** Identidade posicional legada da row (a mesma dos RefLink). */
export function legacyRowKey(row: Pick<dto.TextRow, 'index' | 'name'>): string {
  return `${row.index}:${row.name ?? ''}`;
}

/** A row corresponde ao par posicional (index, name)? */
export function rowMatchesIdentity(
  row: Pick<dto.TextRow, 'index' | 'name'>,
  index: number,
  name?: string,
): boolean {
  return row.index === index && (row.name ?? '') === (name ?? '');
}

/**
 * Anotação de link da row: tenta a identidade atual primeiro e o alias
 * posicional depois. `undefined` = a row não é referência dedupada.
 */
export function refLinkOf(
  refLinks: Record<string, dto.RefLink>,
  row: dto.TextRow,
): dto.RefLink | undefined {
  return refLinks[rowKey(row)] ?? refLinks[legacyRowKey(row)];
}
