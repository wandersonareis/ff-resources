/**
 * Versões dos artefatos de texto (v1–v4).
 *
 * A gramática atual é a v4 (identidade `gtk1`, ver `docs/textkey.md`). As
 * versões v1–v3 são legado: continuam legíveis pelo caminho de
 * compatibilidade da `SourceKey` (hash do texto-fonte + ocorrência). O
 * backend grava v4 no export e no conversor; separar/unir podem manter a
 * versão da entrada (v2/v3) ou subir para v4 com o "atualizar" marcado, e o
 * v1 sobe sempre porque não tem gravador.
 */

/** Gramática atual gravada pelo backend (v4: identidade `gtk1`). */
export const ARTIFACT_VERSION_CURRENT = 4;

/**
 * Versão efetiva do artefato: ausente/0 é a gramática legada sem declaração
 * (o backend a reporta como v1).
 */
export function artifactVersion(version: number | null | undefined): number {
  return version !== null && version !== undefined && version > 0 ? version : 1;
}

/** Legado = abaixo da atual (v1–v3, lido por compatibilidade via `SourceKey`). */
export function isLegacyArtifactVersion(version: number | null | undefined): boolean {
  return artifactVersion(version) < ARTIFACT_VERSION_CURRENT;
}

/** Rótulo curto com o marcador de legado: `v4`, `v3 (legado)`, `v1 (legado)`. */
export function artifactVersionLabel(version: number | null | undefined): string {
  const v = artifactVersion(version);
  return isLegacyArtifactVersion(v) ? `v${v} (legado)` : `v${v}`;
}

/**
 * Rótulo de um item de plano em que 0 significa "não declarada" (erro de
 * leitura do arquivo): `versão desconhecida`. Fora disso, igual a
 * `artifactVersionLabel`.
 */
export function artifactVersionLabelOrUnknown(version: number | null | undefined): string {
  return version !== null && version !== undefined && version > 0
    ? artifactVersionLabel(version)
    : 'versão desconhecida';
}
