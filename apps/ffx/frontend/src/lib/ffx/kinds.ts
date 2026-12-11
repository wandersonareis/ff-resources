import type { EntryKind } from '@/lib/ffx/display-names';
import type { GameVersionId } from '@/lib/ffx/game-version';

/** Kinds de TEXTO servidos por versão no FFX/X-2 (régua do app). */
export function entryKindsFor(version: GameVersionId): EntryKind[] {
  if (version === 'eternalcalm') return ['events'];
  if (version === 'lastmiss') return ['events', 'objects'];
  if (version === 'ffx')
    return ['events', 'objects', 'macro', 'lockit', 'help', 'battletext', 'cloud', 'menumain'];
  return ['events', 'objects', 'macro', 'lockit', 'battletext', 'cloud', 'tutorial'];
}

/** Kinds de IMAGEM (.dds.phyre): só ffx e ffx2. */
export function imageKindsFor(version: GameVersionId): EntryKind[] {
  if (version === 'lastmiss' || version === 'eternalcalm') return [];
  return ['images'];
}

/** Todos os kinds da árvore da versão (texto + imagem), em ordem canônica. */
export function allKindsFor(version: GameVersionId): EntryKind[] {
  return [...entryKindsFor(version), ...imageKindsFor(version)];
}

/**
 * Kinds carregados POR DEMANDA: o kind inteiro só é listado quando o usuário
 * abre a raiz na árvore — o mesmo esquema preguiçoso do navegador de
 * container, que busca um diretório por clique.
 *
 * `images` é o caso: são 25k+ texturas e o inventário do backend varre a
 * árvore inteira (43k+ ids no PSARC). Listar isso em toda releitura da aba
 * segurava o "loading" da UI por minutos para uma lista que ninguém pediu —
 * e que nem aparece quando o grupo `data/` está escondido (sem binários
 * extraídos no workspace local).
 */
export function lazyKindsFor(version: GameVersionId): EntryKind[] {
  return imageKindsFor(version);
}

/**
 * Kinds listados na carga da aba (tudo que não é por demanda). Derivado de
 * `allKindsFor` menos os preguiçosos: um kind novo em `lazyKindsFor` nasce
 * excluído daqui sem precisar de uma segunda lista.
 */
export function eagerKindsFor(version: GameVersionId): EntryKind[] {
  const lazy = new Set(lazyKindsFor(version));
  return allKindsFor(version).filter((kind) => !lazy.has(kind));
}
