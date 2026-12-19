import { entryKindOfUnit } from '@/lib/ffx/text-kind';
import type { EntryRow } from '@/lib/ffx/tree-data';
import type { FilelistNode } from './filelist-common';
import { lowerName } from './filelist-common';

/**
 * A FOLHA de texto do filelist: o que ela é, que entry ela abre e como ela
 * se chama.
 *
 * A lógica mora aqui (e não na árvore nem na store) porque a folha do
 * filelist tem uma identidade própria: ela representa UM ARQUIVO — e o
 * arquivo tem IDIOMA ("txtres_us.ztr" é o inglês, "txtres_jp.ztr" o
 * japonês). A unidade de texto é a mesma nos dois casos (o id é o mesmo da
 * árvore /data), mas o idioma muda o que a tabela mostra.
 *
 * O `filelist-tree` usa este módulo para montar os nós; a store usa a entry
 * que veio no nó.
 */

/**
 * A folha é de TEXTO? (arquivo .ztr solto ou .bin container WPD — o backend
 * já resolveu isso e mandou `text` + `unitId`).
 */
export function isFilelistTextLeaf(node: FilelistNode): boolean {
  return Boolean(node.text && node.unitId);
}

/** A folha é uma imagem direta (.dds/.png) indexada pelo filelist? */
export function isFilelistImageLeaf(node: FilelistNode): boolean {
  return Boolean(node.image && node.imageRef && !node.imageContainer);
}

/** A folha é uma tabela de imagem (.xgr/.xfv/.bin/.trb) expansível? */
export function isFilelistImageContainer(node: FilelistNode): boolean {
  return Boolean(node.imageContainer && node.imageRef);
}

export function filelistImageEntryOf(node: FilelistNode): EntryRow | undefined {
  if (!isFilelistImageLeaf(node) || !node.imageRef) return undefined;
  const label = lowerName(node.name);
  return {
    kind: 'images',
    id: node.imageRef,
    key: node.imageRef,
    label,
    image: true,
    imageRef: node.imageRef,
    source: 'filelist',
  };
}

/**
 * Entry da folha de texto: a UNIDADE de texto (o mesmo id da árvore /data:
 * "txtres/resident/book/txtres"), com o IDIOMA do arquivo clicado.
 *
 * O idioma entra em `lang`: é ele que faz a tabela mostrar o idioma pedido e
 * a edição ficar bloqueada fora do default.
 */
export function filelistEntryOf(
  node: FilelistNode,
  version: string,
  root: string,
): EntryRow | undefined {
  const unitId = node.unitId;
  if (!isFilelistTextLeaf(node) || !unitId) return undefined;
  return {
    // O kind sai do DIRETÓRIO da unidade (a família do texto): é o mesmo
    // mapeamento do backend, e faz o id do nó casar com a árvore /data
    // (`leaf:<kind>:<id>`). Sem isso, clicar numa folha do filelist não
    // realçaria a unidade correspondente em /data.
    kind: entryKindOfUnit(unitId),
    id: unitId,
    key: `${version}/${unitId}`,
    label: unitId.slice(unitId.lastIndexOf('/') + 1),
    container: node.container,
    // O idioma do ARQUIVO ("us"/"jp"/…): vazio quando o nome não diz.
    lang: node.unitLang || undefined,
    // A ORIGEM separada: a leitura do texto tem de vir deste índice/white
    // bin, não do snapshot de data/.
    source: 'filelist',
    filelist: { root, path: node.path },
  };
}

/**
 * Rótulo da folha de TEXTO: o nome do arquivo em minúsculas, COM a
 * extensão ("txtres_us.ztr") — é o nome que o índice usa e o que o usuário
 * reconhece. Os arquivos fora do escopo seguem a mesma regra (o nome é o que
 * identifica o arquivo do jogo).
 */
export function filelistLeafLabel(node: FilelistNode): string {
  return lowerName(node.name);
}

/**
 * Rótulo de um arquivo que o app NÃO abre: o nome do arquivo em minúsculas,
 * COM a extensão ("system.win32.imgb") — no filelist o nome é o que identifica
 * o arquivo do jogo (é o mesmo nome que o índice usa).
 */
export function filelistOpaqueLabel(node: FilelistNode): string {
  return lowerName(node.name);
}

/**
 * XGR placeholder do jogo: `title0`/`title1` COM sufixo de idioma
 * (`title0_us.win32.xgr`, `title1_jp.win32.xgr`…). O jogo guarda o conteúdo no
 * arquivo SEM idioma; as variantes por idioma são WPDs válidos sem registros
 * (confirmado em gui/resident das três parts: as variantes voltam 0 nodes sem
 * erro, o neutro lista os registros).
 *
 * A listagem do filelist não lê container (decisão de design do backend), então
 * a linha inerte é identificada pelo NOME — o mesmo contrato vale para a árvore
 * /data, onde o placeholder do idioma padrão também aparece. Sufixos parecidos
 * que NÃO são placeholder (`system_ch.win32.xgr`, conteudista) ficam de fora.
 */
const PLACEHOLDER_XGR_PATTERN =
  /^title[01]_(us|en|jp|ja|gr|fr|de|it|sp|ru|kr|ck|ch|cn|uk)\.[a-z0-9]+\.xgr$/i;

export function isPlaceholderXgrName(name: string): boolean {
  return PLACEHOLDER_XGR_PATTERN.test(name);
}

/** Tooltip (e aviso de clique) da linha placeholder. */
export const PLACEHOLDER_HINT =
  'Container vazio (placeholder do jogo) — o conteúdo real está no arquivo sem sufixo de idioma.';
