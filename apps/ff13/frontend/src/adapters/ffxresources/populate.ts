// Adaptador FF13 do "popular dados" (janela /w/#populate): delega para os
// bindings do FF13Service (métodos promovidos do núcleo filelist) e
// normaliza o DTO para PopulateSummary do contrato compartilhado.
import type { PopulateChoices, PopulateSummary } from '@ff-resources/ui/api/GameApi';
import {
  Parts as parts,
  PopulateData as populateData,
  PopulateInitialSelection as populateInitialSelection,
  PreviewPopulateData as previewPopulateData,
} from '@/bindings/ffresources/apps/ff13/backend/service/ff13service';

/** DTO cru do binding (filelist.PopulateResult) antes da normalização. */
interface RawPopulateResult {
  part?: string;
  platform?: string;
  dest?: string;
  total?: number;
  found?: number;
  missing?: number;
  written?: number;
  repaired?: number;
  skipped?: number;
  existingCorrupt?: number;
  toWrite?: number;
  divergent?: number;
  bytes?: number;
  missingPaths?: string[];
  corruptPaths?: string[];
  divergentPaths?: string[];
  failed?: string[];
}

function toSummary(r: RawPopulateResult): PopulateSummary {
  return {
    part: r.part,
    platform: r.platform ?? '',
    dest: r.dest ?? '',
    total: r.total ?? 0,
    found: r.found,
    missing: r.missing ?? 0,
    written: r.written,
    repaired: r.repaired,
    skipped: r.skipped ?? 0,
    existingCorrupt: r.existingCorrupt ?? 0,
    toWrite: r.toWrite,
    divergent: r.divergent ?? 0,
    bytes: r.bytes ?? 0,
    missingSample: r.missingPaths,
    corruptSample: r.corruptPaths,
    divergentSample: r.divergentPaths,
    failed: r.failed,
  };
}

/** Análise antecipada (preview) da part/plataforma escolhidas — não grava nada. */
export async function PreviewPopulateData(
  part: string,
  platform: string,
): Promise<PopulateSummary> {
  return toSummary((await previewPopulateData(part, platform)) as unknown as RawPopulateResult);
}

/** Popula data/<plataforma>/<part> por complemento. */
export async function PopulateData(part: string, platform: string): Promise<PopulateSummary> {
  return toSummary((await populateData(part, platform)) as unknown as RawPopulateResult);
}

/** Plataformas/parts do seletor + seleção inicial (ativas do app). */
export async function GetPopulateChoices(): Promise<PopulateChoices> {
  const [list, initial] = await Promise.all([
    parts() as Promise<Array<{ id: string; display?: string }>>,
    populateInitialSelection() as Promise<{ platform?: string; part?: string }>,
  ]);
  return {
    platforms: [
      { id: 'steam', label: 'Steam' },
      { id: 'ps3', label: 'PS3' },
      { id: 'x360', label: 'Xbox 360' },
    ],
    parts: list.map((p) => ({ id: p.id, label: p.display ?? p.id })),
    initial: {
      platform: initial.platform === 'win32' ? 'steam' : initial.platform,
      part: initial.part,
    },
  };
}
