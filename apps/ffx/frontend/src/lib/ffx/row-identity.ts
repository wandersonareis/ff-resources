import type * as dto from '@ff-resources/ui/dto';
import { tryParseTextKey } from '@ff-resources/ui/lib/textkey';
import { rowKey } from '@/lib/ffx/edit-draft';

/**
 * Chave POSICIONAL de uma row (`Index:Name`) — a identidade que os mapas do
 * backend ainda usam (`RefLink` em `FileEntry.refs`, locator da busca,
 * relatório de órfãs). Numa row v4 (`row.key` gtk1) ela continua sendo a
 * coordenada do binário, e por isso é o alias de compatibilidade.
 */
export function legacyRowKey(row: Pick<dto.TextRow, 'index' | 'name'>): string {
  return `${row.index}:${row.name ?? ''}`;
}

/**
 * Anotação de link de uma row: o `rowKey` do rascunho privilegia a identidade
 * gtk1 da row v4, mas `RefLink` é endereçado por `Index:Name` (dto.RowKey).
 * Tenta a chave nova primeiro e cai no par posicional para não perder o link
 * de refs antigas.
 */
export function refLinkOf(
  refLinks: Record<string, dto.RefLink>,
  row: dto.TextRow,
): dto.RefLink | undefined {
  return refLinks[rowKey(row)] ?? refLinks[legacyRowKey(row)];
}

/**
 * A row é a endereçada por um locator posicional (`Index:Name`)? A busca do
 * backend devolve esse par; a row v4 tem identidade gtk1 e precisa do alias
 * para ser localizada.
 */
export function rowMatchesLegacyKey(
  row: Pick<dto.TextRow, 'index' | 'name' | 'key'>,
  key: string,
): boolean {
  return rowKey(row) === key || legacyRowKey(row) === key;
}

/** Primeira row endereçada pelo par posicional (Index + Name) da busca. */
export function findRowByLegacyKey(
  rows: readonly dto.TextRow[],
  index: number,
  name?: string,
): dto.TextRow | undefined {
  const key = `${index}:${name ?? ''}`;
  return rows.find((row) => rowMatchesLegacyKey(row, key));
}

/**
 * Locales do par a promover (`editDraft.promoteTranslation`): o par `src`/`dst`
 * declarado na chave gtk1 da row quando existe; sem par, o FFX tem um único
 * slot editável e a promoção não tem destino distinto (cai no `fallback` para
 * os dois lados, e o rascunho recusa a operação).
 */
export function promoteLocalesOf(
  row: Pick<dto.TextRow, 'key'>,
  fallback: string,
): { sourceLang: string; targetLang: string } {
  const key = tryParseTextKey(row.key);
  if (key?.src !== undefined && key.dst !== undefined) {
    return { sourceLang: key.src, targetLang: key.dst };
  }
  return { sourceLang: fallback, targetLang: fallback };
}
