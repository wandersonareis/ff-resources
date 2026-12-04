import type * as dto from '@ff-resources/ui/dto';

/**
 * Estado visual do checkbox de uma linha: o checkbox controla SÓ a imagem,
 * mas o desenho é o agregado imagem + cópias — por isso os 3 estados
 * (indeterminate quando um lado tem marcações e o outro não).
 */
export function rowCheckboxState(entry: dto.ImageImportPreviewEntry): boolean | 'indeterminate' {
  const copies = entry.copies ?? [];
  const marked = copies.filter((copy) => copy.selected).length;
  if (copies.length === 0) return entry.selected;
  if (entry.selected && marked === copies.length) return true;
  if (!entry.selected && marked === 0) return false;
  return 'indeterminate';
}
