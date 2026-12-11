import type { ContentCapabilities } from '@/bindings/ffresources/apps/ffx/backend/service/models';

/**
 * Rótulo do grupo local da árvore: "Arquivos de data/<plataforma>".
 *
 * A pasta é o workspace do app (<app>/data/steam|ps3|ps4), não a raiz
 * apontada para o dump/instalação — por isso o nome é fixo por plataforma.
 */
export function dataGroupLabel(platform: string): string {
  return `Arquivos de data/${platform}`;
}

/**
 * O grupo "data/" só aparece quando o workspace local TEM binários no disco
 * (`has_local_data`, calculado no backend). O conteúdo que vive só no
 * .vbf/PSARC não conta: ele já é navegável no grupo do container.
 *
 * `null` = capacidades ainda não chegaram; esconder evita mostrar a árvore e
 * sumir no primeiro reload.
 */
export function showsDataGroup(capabilities: ContentCapabilities | null): boolean {
  return capabilities?.has_local_data === true;
}
