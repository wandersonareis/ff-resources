import type * as dto from '@ff-resources/ui/dto';
import type { GameVersionId } from '@/lib/ffx/game-version';
import { getSkipIdenticalText } from '@/lib/ffx/import-preferences';

/** Campos do resumo usados pelo card (texto e imagem; o binding é `any`). */
export interface FilelistImportSummary {
  compatible?: boolean;
  binary?: boolean;
  ref?: string;
  size_original?: number;
  size_imported?: number;
  size_percent?: number;
  format_expected?: string;
  format_actual?: string;
  width_expected?: number;
  height_expected?: number;
  width_actual?: number;
  height_actual?: number;
  mips_expected?: number;
  mips_actual?: number;
  keys_present?: number;
  keys_missing?: number;
  keys_extra?: number;
  unit_keys?: number;
  warnings?: string[];
  errors?: string[];
  conflict?: dto.FilelistConflict;
}

export interface ImportNodeTarget {
  /** Kind da folha; ausente em nós de container/índice do filelist. */
  kind?: string;
  id: string;
  label: string;
  /** Sigla real do filelist de áudio (u/c/a/v), quando conhecida. */
  variant?: string;
  /** Imagem: a ref opaca é o próprio id. */
  image?: boolean;
}

/** Variantes de áudio oferecidas quando a folha não fixa a sigla. */
export function nodeVariants(version: GameVersionId): Array<{ code: string; label: string }> {
  return version === 'part3'
    ? [
        { code: 'a', label: 'Inglês (a)' },
        { code: 'v', label: 'Japonês (v)' },
      ]
    : [
        { code: 'u', label: 'Inglês (u)' },
        { code: 'c', label: 'Japonês (c)' },
      ];
}

/** Opções do import de TEXTO: a preferência global entra no payload. */
export function textOptions(
  opts: dto.ImportDestination,
  effectiveVariant: string,
): dto.TextImportOptions {
  return {
    ...opts,
    ...(effectiveVariant ? { variant: effectiveVariant } : {}),
    skip_identical: getSkipIdenticalText(),
  };
}
