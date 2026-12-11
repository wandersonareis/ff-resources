/**
 * Raiz de container com as versões que ela serve. `version` é a principal,
 * derivada do nome do arquivo; `versions` (quando o backend manda) é a lista
 * completa — um container misto como o Common_Data.vbf serve FFX e FFX-2.
 */
export interface VbfRootVersions {
  version: string;
  versions?: string[];
}

/**
 * Filtra as raízes que aparecem na aba da versão. `versions` manda quando
 * existe; sem ela (resposta de backend antiga) cai no `version` de sempre.
 */
export function vbfRootsForVersion<T extends VbfRootVersions>(roots: T[], version: string): T[] {
  return roots.filter((root) =>
    root.versions && root.versions.length > 0
      ? root.versions.includes(version)
      : root.version === version,
  );
}
