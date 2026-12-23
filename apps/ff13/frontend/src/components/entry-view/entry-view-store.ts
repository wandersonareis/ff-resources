import * as dto from '@ff-resources/ui/dto';
import { createStore } from '@tanstack/store';
import type * as services from '@/adapters/ffxresources/backend/services/models';
import { ListImageContainers } from '@/adapters/ffxresources/imageservice';
import { InvalidateDataCollection } from '@/adapters/ffxresources/textservice';
import { isBlankSourceRow } from '@/lib/ffx/blank-us';
import {
  ancestorPathOf,
  buildNodeIndex,
  mergeLoadedChildren,
  type SideNode,
  TEXT_ROOT_NODE_ID,
} from '@/lib/ffx/content-tree/model';
import { type EntryKind, KIND_LABELS } from '@/lib/ffx/display-names';
import { editDraft, rowKey } from '@/lib/ffx/edit-draft';
import { type EntryProgress, entryProgress } from '@/lib/ffx/entry-progress';
import { sendErrorNotification, sendErrorNotificationWithMessage } from '@/lib/ffx/error-handler';
import { exportSelection } from '@/lib/ffx/export-selection';
import {
  invalidateFilelistCache,
  loadFilelistDir,
  loadFilelistRoots,
  loadFilelistZone,
  setActivePlatform,
  zoneRoot,
} from '@/lib/ffx/filelist';
import type { FilelistNode } from '@/lib/ffx/filelist-common';
import { isPlaceholderXgrName, PLACEHOLDER_HINT } from '@/lib/ffx/filelist-entry';
import { buildFilelistChildren, buildFilelistRoots } from '@/lib/ffx/filelist-tree';
import type { GameVersionId } from '@/lib/ffx/game-version';
import { allKindsFor } from '@/lib/ffx/kinds';
import { audioSiglaLabel } from '@/lib/ffx/language-labels';
import { refLinkOf, rowMatchesIdentity } from '@/lib/ffx/row-identity';
import { SOURCE_LANG } from '@/lib/ffx/save-all';
import { invalidateTextSearchResults } from '@/lib/ffx/search-store';
import { loggedToast } from '@/lib/ffx/toast-logged';
import {
  applyYkdNowLoading as applyYkdNowLoadingApi,
  applyYkdResourceRef as applyYkdResourceRefApi,
  applyYkdResourceSource as applyYkdResourceSourceApi,
  applyYkdText as applyYkdTextApi,
  type EntryRow,
  imageExists,
  loadEntry,
  loadImage,
  loadKindEntries,
  loadYkd,
} from '@/lib/ffx/tree-data';
import { partUi } from '@/lib/parts';
import { loadLocalConfigPlatform } from '@/lib/parts/local-config';
import { buildUnitTree } from '@/lib/parts/unit-tree';

/** Estado de carga de um item principal da árvore. */
export type KindLoadStatus = 'loading' | 'ready' | 'error';

/**
 * Alvo da edição: a entrada onde o rascunho registra a tradução. A célula
 * linkada abre o editor na def — mesmo que a def viva em OUTRA entrada
 * (o link anota o arquivo e o rowKey dela).
 */
export interface TranslationTarget {
  kind: EntryKind;
  id: string;
}

/**
 * Ação de imagem em curso — extrair / replicar / deletar sobre um id
 * CLICADO na árvore ou no painel (que pode não ser a entry selecionada).
 *
 * Vive no store porque o diálogo é renderizado uma vez só, na aba: menu e
 * painel só abrem. `duplicates` null = "buscar no backend" (o menu não sabe
 * as cópias do nó sob o cursor); `label` é o nome exibido no título.
 */
export type ImageActionState = {
  type: 'extract' | 'replicate' | 'delete' | 'delete-selection';
  id: string;
  label: string;
  duplicates: dto.ImageDuplicate[] | null;
  /** Presente apenas em delete-selection: arquivos explicitamente marcados. */
  ids?: string[];
  /** Fonte (árvore) dos marcados em delete-selection: data/ ou filelist. */
  source?: 'data' | 'filelist';
};

export interface EntryViewState {
  roots: SideNode[];
  /**
   * Raízes do navegador de filelist (FF13): cada filelist descoberto vira um
   * nó expansível. As folhas de TEXTO (.ztr/.bin WPD) abrem a unidade no
   * editor (como em data/); os demais formatos continuam "fora do escopo".
   * Fica separado de `roots` (data/) porque a listagem é preguiçosa e
   * independente dos kinds.
   */
  filelistRoots: SideNode[];
  /** Carga das raízes de filelist: 'loading' = descoberta em andamento. */
  filelistStatus: 'loading' | 'ready';
  expanded: Set<string>;
  activeKind: EntryKind;
  selectedEntry: EntryRow | null;
  rows: dto.TextRow[];
  /**
   * Anotações de link das rows de ref dedupada da entrada aberta
   * (rowKey → texto atual da def + origem). Vem do backend na entrega
   * dedupada (FileEntry.refs) e alimenta o texto linkado na tabela
   * (cor própria, tooltip "repetição").
   */
  refLinks: Record<string, dto.RefLink>;
  /**
   * Textura aberta (kind=images). null = nenhum / kind de texto.
   * Guardada aqui junto da seleção para o painel de imagem não precisar de
   * estado próprio (e para sobreviver à troca de componente).
   */
  image: dto.ImageEntry | null;
  /**
   * Tela .ykd aberta (kind=ykd). null = nenhum / outro kind.
   * O backend já entrega os sprites com as texturas em data URL.
   */
  ykd: dto.YkdScreen | null;
  loading: boolean;
  /**
   * Progresso de tradução da entrada aberta (por row, todos os formatos):
   * FIXA na abertura do arquivo — não acompanha rascunho em edição.
   * null = sem arquivo aberto.
   */
  progress: EntryProgress | null;
  /** Estado de carga por item principal (árvore parcial). */
  kindStatus: Record<EntryKind, KindLoadStatus>;
  /** Geração do reload — patches de geração passada são descartados. */
  generation: number;
  /** Linha aberta no modal do editor. */
  translationRow: dto.TextRow | null;
  /**
   * Alvo da edição do modal: null = a entrada aberta (selectedEntry);
   * preenchido quando o editor abre na DEF de outra entrada através do
   * link (a tradução é registrada no rascunho do arquivo da def).
   */
  translationTarget: TranslationTarget | null;
  /** Row-ref da entrada aberta — destino alternativo quando o usuário escolhe divergir. */
  translationCopyRow: dto.TextRow | null;
  /** Valor inicial do checkbox "salvar nesta cópia" ao abrir pelo ícone. */
  translationDivergent: boolean;
  dialogOpen: boolean;
  /**
   * Diálogo de ação de imagem aberto (extrair/replicar/deletar) ou null.
   * Um só por aba — menu e painel apenas abrem.
   */
  imageAction: ImageActionState | null;
  /**
   * Pedido de foco na 1ª linha da tabela (ArrowRight na folha da árvore).
   * Vive no store (igual ao antigo pendingTableFocusRef) para sobreviver ao
   * unmount/remount da tabela e ser consumido quando as rows chegarem.
   */
  pendingTableFocus: boolean;
  /** Row alvo vindo da busca; mantém também qual coluna encontrou o texto. */
  pendingTableRowFocus: services.TextSearchMatch | null;
  /**
   * Folha a REVELAR na árvore (resultado do modal de busca): o caminho
   * inteiro entra no `expanded` no mesmo patch e este id manda o ContentTree
   * rolar até o nó (consumido pelo efeito de scroll).
   */
  revealedNodeId: string | null;
  /**
   * Reveal adiado: o arquivo pedido no modal ainda não está na árvore (kind
   * em carga). Conclui sozinho quando os kinds terminam de carregar.
   */
  pendingReveal: {
    leafId: string;
    match: services.TextSearchMatch | null;
    reveal?: { root: string; path: string };
  } | null;
}

export interface EntryActions {
  /** Recarrega a árvore e revalida a entrada selecionada. */
  reload(): Promise<void>;
  /** Reload frio (botão): limpa a árvore para placeholders e recarrega tudo. */
  coldReload(): Promise<void>;
  /** Abre um arquivo na tabela (carrega rows e registra a base do rascunho). */
  selectEntry(entry: EntryRow, searchMatch?: services.TextSearchMatch): Promise<void>;
  /** Edita a caixa de um texto .ykd e grava o container em mods/. */
  applyYkdText(blockIndex: number, values: Omit<dto.YkdTextPatch, 'blockIndex'>): Promise<void>;
  /** Edita o retângulo de corte de um sprite .ykd e grava o container em mods/. */
  applyYkdResourceSource(
    resourceIndex: number,
    values: Omit<dto.YkdResourcePatch, 'resourceIndex'>,
  ): Promise<void>;
  /** Reordena a ref de uma ocorrência para outro recurso existente do YKD. */
  applyYkdResourceRef(patch: dto.YkdResourceRefPatch): Promise<void>;
  /** Aplica uma palavra ao gr_now_loading conhecido (part1/part2). */
  applyYkdNowLoading(patch: dto.YkdNowLoadingPatch): Promise<void>;
  /** Clique/Enter num nó da árvore: folha abre; grupo/raiz expande e raiz
   * de kind também troca o kind ativo. */
  selectNode(node: SideNode): Promise<void>;
  /** Alterna expandir/colapsar grupo ou raiz. */
  toggleNode(node: SideNode): void;
  /**
   * Carrega os filhos de um nó expansível SEM alternar a expansão (usado
   * pelo checkbox de grupo: marcar um diretório/container/índice ainda não
   * carregado busca as folhas antes de marcar). No-op quando já tem filhos,
   * não é expansível ou já está carregando.
   */
  loadNodeChildren(node: SideNode): Promise<void>;
  /**
   * Carga em LOTE dos containers de imagem (WPD/TRB) abaixo de um nó, sem
   * alternar a expansão. O checkbox de grupo chama isto antes de marcar para
   * as folhas dentro de containers fechados entrarem na seleção; pedidos
   * próximos são coalescidos num único IPC.
   */
  loadImageContainers(nodes: readonly SideNode[]): Promise<void>;
  /** ArrowRight na folha: pede foco na 1ª linha após o arquivo carregar. */
  requestTableFocus(): void;
  /** Tabela focou a 1ª linha: limpa o pedido pendente. */
  consumeTableFocus(): void;
  /** A tabela consumiu o locator de row vindo da busca. */
  consumeTableRowFocus(): void;
  /**
   * Resultado do modal de busca: expande o caminho do arquivo na árvore
   * (reveal + scroll) e abre a entrada com a row do match focada na tabela.
   */
  openSearchResult(
    leafId: string,
    match?: services.TextSearchMatch,
    reveal?: { root: string; path: string },
  ): Promise<void>;
  /** A árvore rolou até o revealedNodeId: limpa o pedido. */
  consumeRevealedNode(): void;
  /**
   * Abre o modal do editor para a linha clicada/teclada na tabela. target
   * preenchido = edita a DEF de outra entrada através do link (o rascunho
   * registra no arquivo da def).
   */
  openDialog(row: dto.TextRow, target?: TranslationTarget): void;
  /** Célula linkada: abre o editor na row da def apontada pelo link. */
  openLinked(row: dto.TextRow, divergent?: boolean): void;
  /** Rascunha o original desta própria row, self-target, para re-convergir. */
  revertToOriginal(row: dto.TextRow): void;
  /**
   * Busca local (substituição): garante a base do rascunho do ALVO — defs
   * em outra entrada precisam ser carregadas antes de gravar (mesmo caminho
   * do editor aberto pela ref). false = não deu para preparar (não grave).
   */
  ensureCellEditBase(target: TranslationTarget): Promise<boolean>;
  /**
   * Busca local (substituição): grava `text` na célula endereçada por
   * (target, row, lang) via rascunho e repinta a tabela — o MESMO caminho do
   * commit do editor, sem abrir diálogo. O salvar existente persiste depois.
   */
  applyCellEdit(target: TranslationTarget, row: dto.TextRow, lang: string, text: string): void;
  /** Navegação ←/→ do modal sem fechar (value aplicado como rascunho). */
  navigateRow(direction: 'prev' | 'next', value?: string): void;
  /** Fechamento do modal (value != undefined aplica a edição). */
  commitRow(value?: string, divergent?: boolean): void;
  /** Abre o diálogo de ação de imagem (extrair/replicar/deletar). */
  openImageAction(action: ImageActionState): void;
  /** Fecha o diálogo de ação de imagem (cancelar/ao concluir). */
  closeImageAction(): void;
}

export interface EntryView {
  readonly version: GameVersionId;
  readonly store: ReturnType<typeof createEntryStore>;
  readonly actions: EntryActions;
}

function createEntryStore(version: GameVersionId) {
  const kinds = allKindsFor(version);
  return createStore<EntryViewState>({
    roots: kinds.map((kind) => loadingRootNode(kind)),
    filelistRoots: [],
    filelistStatus: 'loading' as const,
    // Mantem os kinds de texto visiveis dentro do grupo de apresentacao.
    expanded: new Set([TEXT_ROOT_NODE_ID]),
    activeKind: 'events',
    selectedEntry: null,
    rows: [],
    refLinks: {},
    image: null,
    ykd: null,
    loading: true,
    progress: null,
    kindStatus: Object.fromEntries(kinds.map((k) => [k, 'loading' as const])) as Record<
      EntryKind,
      KindLoadStatus
    >,
    generation: 0,
    translationRow: null,
    translationTarget: null,
    translationCopyRow: null,
    translationDivergent: false,
    dialogOpen: false,
    imageAction: null,
    pendingTableFocus: false,
    pendingTableRowFocus: null,
    revealedNodeId: null,
    pendingReveal: null,
  });
}

/** Raiz de kind em carga: label sem contagem + spinner no lugar dos filhos. */
function loadingRootNode(kind: EntryKind): SideNode {
  return { id: `kind:${kind}`, label: KIND_LABELS[kind], kind, loading: true };
}

function loadingStatuses(kinds: EntryKind[]): Record<EntryKind, KindLoadStatus> {
  return Object.fromEntries(kinds.map((k) => [k, 'loading' as const])) as Record<
    EntryKind,
    KindLoadStatus
  >;
}

/** Estado "sem arquivo aberto" — limpa tabela, progresso e imagem juntos. */
const NO_SELECTION: Partial<EntryViewState> = {
  selectedEntry: null,
  rows: [],
  refLinks: {},
  progress: null,
  image: null,
  ykd: null,
  pendingTableRowFocus: null,
};

/** Pasta da árvore de imagens do FF13 (pastas reais de data/partN). */
interface ImageDirNode {
  path: string;
  name: string;
  entries: EntryRow[];
  children: Map<string, ImageDirNode>;
}

function newImageDir(path: string): ImageDirNode {
  return {
    path,
    name: path.slice(path.lastIndexOf('/') + 1),
    entries: [],
    children: new Map(),
  };
}

function imageDisplayPath(entry: EntryRow): string {
  // O backend manda o caminho relativo a data/partN no `title` (id original
  // da entrada) e o imageRef no id.
  return String(entry.title ?? entry.id).replace(/\\/g, '/');
}

/** Registro devolvido por `ListImageContainer`/`ListImageContainers`. */
interface ImageContainerRecord {
  id: string;
  name: string;
  path: string;
  size?: number;
  kind: string;
  imageRef?: string;
  container?: string;
  expandable?: boolean;
  pair?: string;
}

/**
 * Filhos de um container de imagem (WPD/TRB) como nós da árvore. Puro: o
 * nó só define o `source` da folha (data/ vs filelist) e o prefixo dos ids
 * dos arquivos não decodificáveis.
 */
function imageContainerChildren(
  node: SideNode,
  records: readonly ImageContainerRecord[],
): SideNode[] {
  // Os filhos HERDAM a fonte do container (filelist ou data/): sem isto a
  // folha perdia o filelistRoot no DOM e o menu a tratava como nó de data/.
  const inherited = {
    filelist: node.filelist || undefined,
    filelistRoot: node.filelistRoot,
    variant: node.variant,
    filelistPath: node.filelistPath,
  };
  return records.map((child) => {
    if (child.kind === 'image') {
      const imageRef = child.imageRef ?? child.id;
      return {
        id: `leaf:images:${imageRef}`,
        label: child.name,
        kind: 'images',
        type: 'image',
        ...inherited,
        entry: {
          kind: 'images',
          id: imageRef,
          key: imageRef,
          label: child.name,
          image: true,
          imageRef,
          pair: child.pair,
          variant: node.variant,
          source: node.filelist ? 'filelist' : 'data',
        },
      } satisfies SideNode;
    }
    if (child.kind === 'ykd') {
      const ykdRef = child.imageRef ?? child.id;
      return {
        id: `leaf:ykd:${ykdRef}`,
        label: child.name,
        kind: 'ykd',
        type: 'ykd',
        ...inherited,
        entry: {
          kind: 'ykd',
          id: ykdRef,
          key: ykdRef,
          label: child.name,
          source: node.filelist ? 'filelist' : 'data',
        },
      } satisfies SideNode;
    }
    return {
      id: `imagefile:${node.id}:${child.path}`,
      label: child.name,
      type: 'file',
      unsupported: true,
      ...inherited,
    } satisfies SideNode;
  });
}

/** Pedido de carga de UM container: o nó dono, o ref e se deve abrir. */
interface ImageLoadRequest {
  node: SideNode;
  ref: string;
  expand: boolean;
}

/** Pedido pendente de um ref: nós que o esperam e se ele abre o container. */
interface PendingImageLoad {
  ids: Set<string>;
  expand: boolean;
  waiters: Array<() => void>;
}

/** Janela de coalescência dos pedidos de container (um IPC por janela). */
const IMAGE_LOAD_WINDOW_MS = 120;

/**
 * Teto de containers por clique. Marcar uma pasta patológica não pode virar
 * um lote gigante (cada ref é uma leitura + parse no backend); o que passar
 * do teto fica de fora e a pasta continua `indeterminate` na árvore.
 */
const IMAGE_LOAD_MAX_REFS = 400;

/** Ref opaca de imagem do nó (container ou folha). */
function imageRefOf(node: SideNode): string {
  return node.imageRef ?? node.entry?.imageRef ?? '';
}

function collapseImageDir(dir: ImageDirNode): ImageDirNode {
  let current = dir;
  while (current.entries.length === 0 && current.children.size === 1) {
    current = current.children.values().next().value as ImageDirNode;
  }
  return current;
}

/**
 * Rótulo da folha de imagem na árvore /data: o nome do arquivo + a indicação
 * de áudio (Inglês/Japonês) quando a entrada nasceu de um nó POR ÁUDIO. O
 * `entry.label` fica LIMPO (o placeholder de XGR casa contra ele); a indicação
 * é só de apresentação, a partir da sigla (`variant`).
 */
function imageNodeLabel(entry: EntryRow): string {
  const audio = entry.variant ? audioSiglaLabel(entry.variant) : '';
  return audio ? `${entry.label} · ${audio}` : entry.label;
}

/**
 * Árvore única do grupo Data (FF13): pastas reais de data/partN com texto e
 * imagem misturados. As unidades de texto mantêm o id de unidade; as imagens
 * usam o `title` (caminho em data/) porque o id delas é a ref opaca.
 */
function buildDataRoot(
  entries: EntryRow[],
  id: string,
  label: string,
  kind?: EntryKind,
): SideNode | null {
  if (entries.length === 0) return null;
  const root = newImageDir('');
  for (const entry of entries) {
    const rel = entry.kind === 'images' ? imageDisplayPath(entry) : entry.id;
    const segments = rel.split('/').filter(Boolean);
    if (segments.length === 0) continue;
    let dir = root;
    for (let i = 0; i < segments.length - 1; i++) {
      const name = segments[i];
      let child = dir.children.get(name);
      if (!child) {
        child = newImageDir(dir.path ? `${dir.path}/${name}` : name);
        dir.children.set(name, child);
      }
      dir = child;
    }
    dir.entries.push(entry);
  }

  const render = (dir: ImageDirNode): SideNode[] => {
    const nodes: SideNode[] = dir.entries.map((entry) => {
      if (entry.kind === 'images' && entry.imageContainer) {
        // Placeholder por idioma (title0_us.win32.xgr): WPD sem registros —
        // linha inerte (sem chevron/checkbox); o clique explica em vez de
        // colapsar em silêncio. Mesma regra de nome do filelist.
        const placeholder = isPlaceholderXgrName(entry.label);
        return {
          id: `imagecontainer:${entry.id}`,
          label: imageNodeLabel(entry),
          kind: 'images',
          type: 'folder',
          variant: entry.variant,
          imageContainer: true,
          imageRef: entry.imageRef ?? entry.id,
          expandable: !placeholder,
          placeholder: placeholder || undefined,
          hint: placeholder ? PLACEHOLDER_HINT : undefined,
        } satisfies SideNode;
      }
      if (entry.kind === 'images') {
        return {
          id: `leaf:images:${entry.id}`,
          label: imageNodeLabel(entry),
          kind: 'images',
          type: 'image',
          variant: entry.variant,
          entry,
        } satisfies SideNode;
      }
      return {
        id: `leaf:${entry.kind}:${entry.id}`,
        label: entry.label,
        kind: entry.kind,
        type: entry.type ?? 'text',
        entry,
      } satisfies SideNode;
    });
    for (const child of dir.children.values()) {
      const collapsed = collapseImageDir(child);
      nodes.push({
        id: `datadir:${id}:${collapsed.path}`,
        label: collapsed.name,
        type: 'folder',
        children: render(collapsed),
      });
    }
    return nodes.sort((a, b) => a.label.localeCompare(b.label));
  };

  return {
    id,
    label,
    kind,
    children: render(root),
  };
}

/**
 * Raiz de TEXTO: mantém o agrupamento por família (Residentes, Eventos…) e a
 * projeção do `buildUnitTree`, que remove o prefixo estrutural
 * (`txtres/<kind>`) e as cópias de zona. É o comportamento anterior — o
 * diretório `txtres` não aparece como pasta.
 */
function buildTextRoot(entries: EntryRow[]): SideNode | null {
  if (entries.length === 0) return null;
  const byKind = new Map<EntryKind, EntryRow[]>();
  for (const entry of entries) {
    const list = byKind.get(entry.kind) ?? [];
    list.push(entry);
    byKind.set(entry.kind, list);
  }
  const children: SideNode[] = [...byKind.entries()]
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([kind, list]) => ({
      id: `kind:${kind}`,
      label: `${KIND_LABELS[kind]} (${list.length})`,
      kind,
      children: buildUnitTree(list),
    }));
  return {
    id: TEXT_ROOT_NODE_ID,
    label: `Texto (${entries.length})`,
    children,
  };
}

/** Separação VIRTUAL do /data: Texto e Imagens têm árvores próprias. */
function buildDataRoots(entries: EntryRow[]): SideNode[] {
  const text = entries.filter((entry) => entry.kind !== 'images');
  const images = entries.filter((entry) => entry.kind === 'images');
  return [
    buildTextRoot(text),
    buildDataRoot(images, 'kind:images', `Imagens (${images.length})`, 'images'),
  ].filter((node): node is SideNode => Boolean(node));
}

/**
 * Store por aba de versão (TanStack Store): concentra o estado compartilhado
 * entre árvore, tabela e diálogo de tradução, eliminando prop drilling entre
 * os componentes de entry-view. Uma instância por GameVersionTab — trocar de
 * aba não preserva seleção (como no original com useState).
 */
export function createEntryView(version: GameVersionId): EntryView {
  const store = createEntryStore(version);

  const patch = (partial: Partial<EntryViewState>): void => {
    store.setState((prev) => ({ ...prev, ...partial }));
  };

  /** Atualiza UM nó da árvore em qualquer profundidade. */
  const patchNode = (id: string, partial: Partial<SideNode>): void => {
    const walk = (list: SideNode[]): SideNode[] =>
      list.map((node) =>
        node.id === id
          ? { ...node, ...partial }
          : node.children
            ? { ...node, children: walk(node.children) }
            : node,
      );
    store.setState((prev) => ({
      ...prev,
      roots: walk(prev.roots),
      filelistRoots: walk(prev.filelistRoots),
    }));
  };

  /**
   * Mesmo patch de `patchNode`, para VÁRIOS nós numa notificação só (lote de
   * containers): uma passada por raiz e um `setState`, em vez de N.
   */
  const patchNodes = (patches: ReadonlyMap<string, Partial<SideNode>>): void => {
    if (patches.size === 0) return;
    const walk = (list: SideNode[]): SideNode[] =>
      list.map((node) => {
        const partial = patches.get(node.id);
        const merged = partial ? { ...node, ...partial } : node;
        // `children` no patch = filhos novos: não desce nos antigos.
        if (!merged.children || partial?.children) return merged;
        return { ...merged, children: walk(merged.children) };
      });
    store.setState((prev) => ({
      ...prev,
      roots: walk(prev.roots),
      filelistRoots: walk(prev.filelistRoots),
    }));
  };

  const selectEntry = async (
    entry: EntryRow,
    searchMatch?: services.TextSearchMatch,
  ): Promise<void> => {
    patch({
      loading: true,
      pendingTableFocus: false,
      pendingTableRowFocus: searchMatch ?? null,
    });
    try {
      patch({ activeKind: entry.kind, selectedEntry: entry });
      if (entry.kind === 'images') {
        // Textura: sem rows/progresso — só a imagem (data URL) + metadados.
        const image = await loadImage(entry.id, version);
        patch({ image, ykd: null, rows: [], progress: null });
        return;
      }
      if (entry.kind === 'ykd') {
        // Tela de UI: o backend entrega o layout + sprites (PNG em data URL).
        // Não tem rows/progresso nem rascunho de tradução.
        const screen = await loadYkd(entry.id, version);
        patch({ ykd: screen, image: null, rows: [], progress: null, refLinks: {} });
        return;
      }
      patch({ image: null, ykd: null });
      const full = await loadEntry(entry.kind, entry.id, version, entry.lang, entry.filelist);
      editDraft.setBase(version, entry.kind, entry.id, full, '');
      // Progresso por row: FIXO na abertura (não acompanha rascunho).
      patch({ progress: entryProgress(full) });
      // Anotações de link das refs dedupadas (texto da def + origem) —
      // alimenta o texto linkado na tabela (cor própria, tooltip).
      // O v3 gera `refs` como `{ [_ in string]?: RefLink }` (valor opcional),
      // enquanto o v2 gerava `Record<string, RefLink>`. O mapa vem de um
      // `map[string]RefLink` do Go, cujo valor nunca é nil — o cast devolve
      // exatamente a tipagem que os consumidores já assumem.
      patch({ refLinks: (full.refs ?? {}) as Record<string, dto.RefLink> });
      // Filtro de linhas: a folha do filelist de idioma não-us mostra o
      // texto DESTE binário; o `lang` da entry é o idioma do arquivo clicado.
      const viewLoc = entry.lang && entry.lang !== SOURCE_LANG ? entry.lang : SOURCE_LANG;
      const rows = (full.rows ?? []).filter(
        (r) =>
          !isBlankSourceRow(r.text?.[viewLoc]) ||
          (searchMatch !== undefined && rowMatchesIdentity(r, searchMatch.index, searchMatch.name)),
      );
      patch({ rows });
    } catch (error) {
      sendErrorNotification(error);
      patch({ ...NO_SELECTION });
    } finally {
      patch({ loading: false });
    }
  };

  /** Contador de geração: patches de geração passada são descartados. */
  const generationCounter = { current: 0 };

  /**
   * Carga da árvore em PARTES para uma geração: todos os kinds disparam em
   * paralelo e cada um entra na árvore assim que chega (upsert, na ordem
   * canônica dos kinds — nós não trocam de posição). A árvore NUNCA colapsa
   * o que já está aberto (expansão em union).
   */
  const loadAllKinds = async (gen: number): Promise<void> => {
    const kinds = allKindsFor(version);
    const results = await Promise.allSettled(
      kinds.map(async (kind) => ({ kind, entries: await loadKindEntries(kind, version) })),
    );
    if (gen !== generationCounter.current) return;

    const status = { ...store.state.kindStatus };
    const all: EntryRow[] = [];
    for (let i = 0; i < results.length; i++) {
      const result = results[i];
      const kind = kinds[i];
      if (result.status === 'fulfilled') {
        status[kind] = 'ready';
        all.push(...result.value.entries);
      } else {
        status[kind] = 'error';
        sendErrorNotification(result.reason);
      }
    }
    const roots = buildDataRoots(all);
    store.setState((prev) => ({
      ...prev,
      roots,
      kindStatus: status,
    }));

    // Revalida a seleção no fim da carga: entrada removida por import/delete
    // limpa a tabela; imagem ainda servível continua aberta.
    const current = store.state.selectedEntry;
    if (current) {
      const found = all.find((e) => e.kind === current.kind && e.id === current.id);
      if (found) {
        // Preserva a identidade visual do nó (ztr/atalho/pasta) para o realce
        // e o menu continuarem no mesmo item após reload.
        await selectEntry({
          ...found,
          label: current.label || found.label,
          lang: current.lang,
          variant: current.variant,
          sourceKey: current.sourceKey,
          key: current.key,
        });
      } else if (current.kind === 'images' && (await imageExists(current.id, version))) {
        await selectEntry(current);
      } else {
        patch({ ...NO_SELECTION });
      }
    }
  };

  /**
   * Raízes do navegador de filelist: o backend varre o game root e a árvore
   * extraída, devolve um nó por índice `filelist*.bin` e cada árvore é
   * aberta sob demanda (nada é indexado inteiro de uma vez).
   *
   * A MONTAGEM dos nós é do `filelist-tree` (rótulo, ordem e a regra da
   * zona são do frontend); aqui só mora a carga.
   */
  const loadFilelistRootNodes = async (gen: number): Promise<void> => {
    // A plataforma ativa entra na chave do cache: sem ela, trocar de
    // plataforma serviria a árvore anterior (mesmos nomes, dados outros).
    setActivePlatform(await loadLocalConfigPlatform());
    try {
      const roots = await loadFilelistRoots(version);
      if (gen !== generationCounter.current) return;
      const part = partUi(version);
      const nextRoots = buildFilelistRoots(roots, part);
      store.setState((prev) => ({
        ...prev,
        filelistStatus: 'ready' as const,
        // A listagem é preguiçosa: as raízes novas vêm SEM filhos. Sem a
        // fusão, todo reload (imagem/save/import) fecharia o que estava
        // aberto no filelist.
        filelistRoots: mergeLoadedChildren(nextRoots, prev.filelistRoots),
      }));
    } catch (error) {
      if (gen !== generationCounter.current) return;
      patch({ filelistStatus: 'ready', filelistRoots: [] });
      sendErrorNotification(error);
    }
  };

  /** Expansão preguiçosa de um diretório do filelist (uma consulta por nó). */
  const loadingFilelist = new Set<string>();
  const loadFilelistChildren = async (node: SideNode): Promise<void> => {
    const zone = node.filelistZone;
    const root = node.filelistRoot;
    if ((!zone && !root) || loadingFilelist.has(node.id)) return;
    loadingFilelist.add(node.id);
    patchNode(node.id, { loading: true });
    try {
      const part = partUi(version);
      let list: FilelistNode[];
      let rootParam: string;
      if (zone) {
        // Nó de ZONA: o conteúdo é a UNIÃO da zona (índice de zona +
        // entradas "zone/<z>/…" dos demais índices da part).
        rootParam = zoneRoot(zone);
        list = await loadFilelistZone(version, zone);
      } else {
        // Índice EMBUTIDO (filelist dentro de um white bin): o backend
        // recebe "pai#caminho/virtual" e a listagem é a RAIZ desse índice
        // (o caminho virtual é o do índice no pai, não uma pasta dentro
        // dele).
        const embedded = node.nestedFilelist === true;
        rootParam = embedded ? `${root}#${node.filelistPath ?? ''}` : (root as string);
        const dir = embedded ? '' : (node.filelistPath ?? '');
        list = await loadFilelistDir(version, rootParam, dir);
      }
      const children = buildFilelistChildren(rootParam, list, part, version);
      patchNode(node.id, {
        children,
        loading: false,
        expandable: children.length > 0,
      });
      if (children.length > 0) {
        store.setState((prev) => ({
          ...prev,
          expanded: new Set(prev.expanded).add(node.id),
        }));
      }
    } catch (error) {
      patchNode(node.id, { loading: false, expandable: false });
      sendErrorNotification(error);
    } finally {
      loadingFilelist.delete(node.id);
    }
  };

  /**
   * Expansão preguiçosa de containers de imagem (WPD/TRB) — em LOTE e com
   * janela de coalescência: marcar uma pasta pede todos os containers
   * fechados abaixo dela de uma vez, e cliques individuais rápidos caem na
   * mesma janela em vez de virar um IPC por clique.
   */
  const pendingImageLoads = new Map<string, PendingImageLoad>();
  /** Refs com lote EM VOO (quem pede de novo espera o mesmo lote). */
  const inFlightImageLoads = new Map<string, Promise<void>>();
  let imageLoadTimer: ReturnType<typeof setTimeout> | null = null;

  /**
   * Enfileira os refs e devolve a promessa que resolve quando o lote aplicar
   * (ou quando o lote em voo do mesmo ref terminar).
   */
  const queueImageChildren = (requests: readonly ImageLoadRequest[]): Promise<void> => {
    const waiting: Array<Promise<void>> = [];
    for (const request of requests) {
      const inFlight = inFlightImageLoads.get(request.ref);
      if (inFlight) {
        waiting.push(inFlight);
        continue;
      }
      let pending = pendingImageLoads.get(request.ref);
      if (!pending) {
        pending = { ids: new Set<string>(), expand: false, waiters: [] };
        pendingImageLoads.set(request.ref, pending);
      }
      const target = pending;
      target.ids.add(request.node.id);
      target.expand = target.expand || request.expand;
      waiting.push(new Promise<void>((resolve) => target.waiters.push(resolve)));
    }
    if (pendingImageLoads.size > 0 && imageLoadTimer === null) {
      imageLoadTimer = setTimeout(() => {
        void flushImageLoads();
      }, IMAGE_LOAD_WINDOW_MS);
    }
    return Promise.all(waiting).then(() => undefined);
  };

  /** Um IPC para todos os refs da janela; um `setState` com todos os filhos. */
  const flushImageLoads = async (): Promise<void> => {
    imageLoadTimer = null;
    const batch = [...pendingImageLoads.entries()];
    pendingImageLoads.clear();
    if (batch.length === 0) return;
    const refs = batch.map(([ref]) => ref);
    const ids = batch.flatMap(([, pending]) => [...pending.ids]);
    const finish = batch.flatMap(([, pending]) => pending.waiters);
    const loading = new Map<string, Partial<SideNode>>();
    for (const id of ids) loading.set(id, { loading: true });
    patchNodes(loading);

    const run = (async () => {
      try {
        const listings = (await ListImageContainers(version, refs)) ?? [];
        const byRef = new Map(listings.map((item) => [item.ref, item]));
        const index = buildNodeIndex(store.state.roots, [], store.state.filelistRoots);
        const patches = new Map<string, Partial<SideNode>>();
        const expand: string[] = [];
        const failures: string[] = [];
        for (const [ref, pending] of batch) {
          const listing = byRef.get(ref);
          for (const id of pending.ids) {
            const node = index.get(id);
            if (!node) {
              patches.set(id, { loading: false });
              continue;
            }
            if (!listing || listing.error) {
              patches.set(id, { loading: false, expandable: false });
              if (listing?.error) failures.push(`${node.label}: ${listing.error}`);
              continue;
            }
            const children = imageContainerChildren(
              node,
              (listing.nodes ?? []) as ImageContainerRecord[],
            );
            patches.set(id, { children, loading: false, expandable: children.length > 0 });
            if (children.length > 0 && pending.expand) expand.push(id);
          }
        }
        patchNodes(patches);
        if (expand.length > 0) {
          store.setState((prev) => ({
            ...prev,
            expanded: new Set([...prev.expanded, ...expand]),
          }));
        }
        if (failures.length > 0) sendErrorNotificationWithMessage(failures[0]);
      } catch (error) {
        // Falha do IPC inteiro: não deixa nenhum nó preso no spinner.
        const reset = new Map<string, Partial<SideNode>>();
        for (const id of ids) reset.set(id, { loading: false, expandable: false });
        patchNodes(reset);
        sendErrorNotification(error);
      } finally {
        for (const ref of refs) inFlightImageLoads.delete(ref);
        for (const resolve of finish) resolve();
      }
    })();
    for (const ref of refs) inFlightImageLoads.set(ref, run);
    return run;
  };

  /** Chevron/seleção do container: carrega e ABRE o nó. */
  const loadImageChildren = async (node: SideNode): Promise<void> => {
    const ref = imageRefOf(node);
    if (!ref) return;
    await queueImageChildren([{ node, ref, expand: true }]);
  };

  /**
   * Carga de containers SEM alternar a expansão — o checkbox de grupo usa
   * esta via para ter as folhas antes de marcar.
   */
  const loadImageContainers = async (nodes: readonly SideNode[]): Promise<void> => {
    const requests: ImageLoadRequest[] = [];
    for (const node of nodes) {
      const ref = imageRefOf(node);
      // Placeholder vazio: sem registros — o lote do checkbox não gasta IPC
      // em container que sempre volta vazio.
      if (!ref || node.placeholder === true || (node.children?.length ?? 0) > 0) continue;
      requests.push({ node, ref, expand: false });
    }
    if (requests.length === 0) return;
    if (requests.length > IMAGE_LOAD_MAX_REFS) {
      loggedToast.warning(
        `Esta pasta tem ${requests.length} containers; carregando os ${IMAGE_LOAD_MAX_REFS} primeiros. Expanda o restante para marcar.`,
      );
      requests.length = IMAGE_LOAD_MAX_REFS;
    }
    await queueImageChildren(requests);
  };

  /** Carga da aba: marca todos os principais como loading e carrega. */
  const reload = async (): Promise<void> => {
    const gen = ++generationCounter.current;
    const kinds = allKindsFor(version);
    patch({ loading: true, kindStatus: loadingStatuses(kinds) });
    void loadFilelistRootNodes(gen);
    await loadAllKinds(gen);
    if (gen === generationCounter.current) {
      patch({ loading: false });
      resolvePendingReveal();
    }
  };

  /**
   * Reload frio (botão da sidebar): a aba perde os arquivos — raízes voltam
   * aos placeholders de carga e a carga recomeça do zero, com o mesmo
   * efeito da carga inicial (kinds em paralelo, expandidos ao completar).
   */
  const coldReload = async (): Promise<void> => {
    const gen = ++generationCounter.current;
    const kinds = allKindsFor(version);
    // Recarregar desmarca tudo desta aba (as duas árvores): a marcação é
    // estado da sessão e não sobrevive ao reload. Exportar nunca limpa.
    exportSelection.clear(version);
    invalidateFilelistCache();
    // A coleção de data/partN é o inventário cacheado no backend: o cold
    // reload descarta para a varredura refazer o que está no disco agora (o
    // mods/ pode ter mudado por fora do app).
    await InvalidateDataCollection(version);
    // Resultados do modal de busca apontam para a base ANTIGA: descarta (o
    // termo fica) — o modal stale re-executa a consulta sozinho ao reabrir.
    invalidateTextSearchResults(version);
    patch({
      roots: [
        { id: TEXT_ROOT_NODE_ID, label: 'Texto', loading: true },
        { id: 'kind:images', label: 'Imagens', loading: true },
      ],
      filelistRoots: [],
      filelistStatus: 'loading' as const,
      // Mantem os kinds de texto visiveis apos reload frio.
      expanded: new Set([TEXT_ROOT_NODE_ID]),
      selectedEntry: null,
      rows: [],
      image: null,
      ykd: null,
      kindStatus: loadingStatuses(kinds),
      generation: gen,
      loading: true,
      revealedNodeId: null,
      pendingReveal: null,
    });
    void loadFilelistRootNodes(gen);
    await loadAllKinds(gen);
    if (gen === generationCounter.current) {
      patch({ loading: false });
      resolvePendingReveal();
    }
  };

  /**
   * Alterna expandir/colapsar. Um nó ainda sem filhos busca no backend
   * ANTES de abrir (expansão preguiçosa, com spinner no chevron).
   */
  const toggleNode = (node: SideNode): void => {
    if (node.imageContainer && node.expandable && !node.children) {
      void loadImageChildren(node);
      return;
    }
    if (node.filelist && node.expandable && !node.children) {
      void loadFilelistChildren(node);
      return;
    }
    store.setState((prev) => {
      const next = new Set(prev.expanded);
      if (next.has(node.id)) next.delete(node.id);
      else next.add(node.id);
      return { ...prev, expanded: next };
    });
  };

  /**
   * Carga sob demanda dos filhos de um nó expansível, SEM alternar a
   * expansão. O checkbox de grupo usa isto: marcar um diretório/container/
   * índice ainda não carregado precisa das folhas antes de marcar. Os
   * loaders já são idempotentes (guard de `loading` + cache do backend).
   */
  const loadNodeChildren = async (node: SideNode): Promise<void> => {
    if (node.loading || (node.children && node.children.length > 0)) return;
    if (!node.expandable) return;
    if (node.imageContainer && node.imageRef) {
      // Sem expandir: o checkbox não deve abrir a árvore ao marcar.
      await loadImageContainers([node]);
      return;
    }
    if (node.filelist) {
      await loadFilelistChildren(node);
    }
  };

  /**
   * Reveal da busca: expande o caminho da folha em UNION (o resto do que o
   * usuário abriu permanece) e marca o nó para o ContentTree rolar até ele.
   * Procura nas árvores de /data e do filelist.
   */
  const revealNodePath = (leafId: string): boolean => {
    const path =
      ancestorPathOf(store.state.roots, leafId).length > 0
        ? ancestorPathOf(store.state.roots, leafId)
        : ancestorPathOf(store.state.filelistRoots, leafId);
    if (path.length === 0) return false;
    store.setState((prev) => {
      const expanded = new Set(prev.expanded).add(TEXT_ROOT_NODE_ID);
      for (const id of path) expanded.add(id);
      return { ...prev, expanded, revealedNodeId: leafId };
    });
    return true;
  };

  const searchNodeIndex = () => buildNodeIndex(store.state.roots, [], store.state.filelistRoots);

  const isPathPrefix = (dir: string, filePath: string): boolean => {
    const d = dir.replace(/\\/g, '/').toLowerCase();
    const f = filePath.replace(/\\/g, '/').toLowerCase();
    return d === '' || f === d || f.startsWith(`${d}/`);
  };

  /**
   * Revela um arquivo do filelist carregando os diretórios no caminho sob
   * demanda (a árvore do filelist não é indexada inteira).
   */
  const revealFilelistPath = async (
    root: string,
    filePath: string,
    targetId: string,
  ): Promise<boolean> => {
    const rootId = root.startsWith('zone:') ? `filelist:${root}` : `filelist:${root}|`;
    const rootNode = searchNodeIndex().get(rootId);
    if (!rootNode) return false;
    let current: SideNode = rootNode;
    const ancestors: string[] = [rootId];
    for (let guard = 0; guard < 128; guard++) {
      if (searchNodeIndex().get(targetId)) {
        store.setState((prev) => {
          const expanded = new Set(prev.expanded);
          for (const id of ancestors) expanded.add(id);
          return { ...prev, expanded, revealedNodeId: targetId };
        });
        return true;
      }
      if (!current.children?.length && current.expandable !== false) {
        await loadFilelistChildren(current);
        const refreshed = searchNodeIndex().get(current.id);
        if (refreshed) current = refreshed;
      }
      const next: SideNode | undefined = (current.children ?? []).find(
        (child) =>
          child.type === 'folder' &&
          child.filelistPath != null &&
          isPathPrefix(child.filelistPath, filePath),
      );
      if (!next) return false;
      ancestors.push(next.id);
      current = next;
    }
    return false;
  };

  /**
   * Resultado do modal de busca: revela o arquivo na árvore e abre a entrada
   * com a row do match (o pendingTableRowFocus cuida do foco/scroll na
   * tabela). Folha fora da árvore (kind ainda em carga) fica pendente e
   * conclui sozinha quando os kinds terminam.
   */
  const openSearchResult = async (
    leafId: string,
    match?: services.TextSearchMatch,
    reveal?: { root: string; path: string },
  ): Promise<void> => {
    let node = searchNodeIndex().get(leafId);
    if (!node && reveal) {
      await revealFilelistPath(reveal.root, reveal.path, leafId);
      node = searchNodeIndex().get(leafId);
    }
    if (!node) {
      patch({ pendingReveal: { leafId, match: match ?? null, reveal } });
      return;
    }
    revealNodePath(leafId);
    if (!node.entry) return;
    await selectEntry(node.entry, match);
  };

  /** Conclui um reveal adiado — a árvore terminou de carregar. */
  const resolvePendingReveal = (): void => {
    const pending = store.state.pendingReveal;
    if (!pending) return;
    if (
      !pending.reveal &&
      !buildNodeIndex(store.state.roots, [], store.state.filelistRoots).get(pending.leafId)
    ) {
      return;
    }
    patch({ pendingReveal: null });
    void openSearchResult(pending.leafId, pending.match ?? undefined, pending.reveal);
  };

  /**
   * Garante a BASE do rascunho do alvo da edição — é o que torna possível
   * editar PELA REF: a def pode viver em um arquivo que o usuário nunca
   * abriu, e sem base o editDraft.setCell descarta a edição em silêncio (o
   * payload de apply é montado a partir dela). Devolve false quando a def
   * não pôde ser carregada: nesse caso o editor NÃO abre — gravar sem base
   * fabricaria um payload incompleto do arquivo da def.
   */
  const ensureDraftBase = async (t: TranslationTarget): Promise<boolean> => {
    if (editDraft.hasBase(version, t.kind, t.id, '')) return true;
    try {
      const full = await loadEntry(t.kind, t.id, version);
      editDraft.setBase(version, t.kind, t.id, full, '');
      return true;
    } catch (error) {
      sendErrorNotification(error);
      return false;
    }
  };

  const actions: EntryActions = {
    reload,
    coldReload,
    selectEntry,
    applyYkdText: async (blockIndex, values) => {
      const entry = store.state.selectedEntry;
      if (!entry || entry.kind !== 'ykd') return;
      const screen = await applyYkdTextApi(entry.id, version, { blockIndex, ...values });
      patch({ ykd: screen });
    },
    applyYkdResourceSource: async (resourceIndex, values) => {
      const entry = store.state.selectedEntry;
      if (!entry || entry.kind !== 'ykd') return;
      const screen = await applyYkdResourceSourceApi(entry.id, version, {
        resourceIndex,
        ...values,
      });
      patch({ ykd: screen });
    },
    applyYkdResourceRef: async (values) => {
      const entry = store.state.selectedEntry;
      if (!entry || entry.kind !== 'ykd') return;
      const screen = await applyYkdResourceRefApi(entry.id, version, values);
      patch({ ykd: screen });
    },
    applyYkdNowLoading: async (values) => {
      const entry = store.state.selectedEntry;
      if (!entry || entry.kind !== 'ykd') return;
      const screen = await applyYkdNowLoadingApi(entry.id, version, values);
      patch({ ykd: screen });
    },
    selectNode: async (node) => {
      if (node.placeholder) {
        // Placeholder vazio do jogo: nada a abrir/expandir — o clique explica
        // em vez de colapsar em silêncio (o tooltip da linha é o mesmo aviso).
        loggedToast.info(
          `«${node.label}» está vazio — placeholder do jogo; o conteúdo real está no arquivo sem sufixo de idioma.`,
        );
        return;
      }
      if (node.imageContainer && !node.entry) {
        toggleNode(node);
        return;
      }
      if (node.filelist) {
        // Filelist: folha de texto/imagem abre; diretório/índice embutido
        // expande. O `entry` tem prioridade porque um .bin de texto também
        // pode ser um container expansível (o chevron continua expandindo).
        if (node.entry) {
          await selectEntry(node.entry);
          return;
        }
        if (!node.unsupported && (node.expandable || node.children?.length)) {
          toggleNode(node);
          return;
        }
        sendErrorNotificationWithMessage(`Formato fora do escopo do app: ${node.label}`);
        return;
      }
      if (node.unsupported) {
        // Arquivo que o app não decodifica (imgb, xgr, xfv…): aparece na
        // árvore, mas o clique avisa que o formato está fora do escopo.
        sendErrorNotificationWithMessage(`Formato fora do escopo do app: ${node.label}`);
        return;
      }
      if (node.entry && node.kind) {
        await selectEntry(node.entry);
      } else if (node.kind) {
        // Grupo/raiz de kind de data/: o clique no nome também
        // expande/colapsa (além de ativar o kind da aba).
        toggleNode(node);
        patch({ activeKind: node.kind });
      } else if (node.children?.length || node.expandable) {
        // Grupo visual sem kind de backend apenas alterna a expansao.
        toggleNode(node);
      }
    },
    toggleNode,
    loadNodeChildren,
    loadImageContainers,
    requestTableFocus: () => patch({ pendingTableFocus: true }),
    consumeTableFocus: () => patch({ pendingTableFocus: false }),
    consumeTableRowFocus: () => patch({ pendingTableRowFocus: null }),
    openSearchResult,
    consumeRevealedNode: () => patch({ revealedNodeId: null }),
    openDialog: (row, target) => {
      const entry = store.state.selectedEntry;
      // Folha de OUTRO idioma (filelist): somente leitura. O jogo traduz o
      // slot default ("us"); os demais idiomas são referência.
      if (entry?.lang != null && entry.lang !== SOURCE_LANG) {
        sendErrorNotificationWithMessage(
          `A folha "${entry.lang}" é somente leitura — a edição acontece no idioma padrão (${SOURCE_LANG}).`,
        );
        return;
      }
      const current = entry
        ? editDraft.editOf(version, entry.kind, entry.id, row, SOURCE_LANG, '')
        : undefined;
      const dialogRow =
        current === undefined
          ? row
          : dto.textRow({
              ...row,
              text: { ...(row.text ?? {}), [SOURCE_LANG]: current },
            });
      patch({
        translationRow: dialogRow,
        translationTarget: target ?? null,
        translationCopyRow: null,
        translationDivergent: false,
        dialogOpen: true,
      });
    },
    openLinked: async (row, divergent = false) => {
      const entry = store.state.selectedEntry;
      if (!entry) return;
      const link = refLinkOf(store.state.refLinks, row);
      if (!link) {
        actions.openDialog(row);
        return;
      }
      // Def na MESMA entrada (ou sem origem anotada): usa a row real.
      let def: dto.TextRow | undefined;
      if (!link.sourceId || link.sourceId === entry.id) {
        def = store.state.rows.find(
          (r) => r.index === link.sourceIndex && (r.name ?? '') === (link.sourceName ?? ''),
        );
      }
      // Def em OUTRA entrada (ex.: ref de 236 apontando o 235): row
      // sintetizada + alvo override. Sempre prepara a base da def porque o
      // checkbox ainda pode escolher o fluxo padrão (editar a def).
      const rKey = `${link.sourceIndex}:${link.sourceName ?? ''}`;
      const target: TranslationTarget = {
        kind: entry.kind,
        id: link.sourceId ?? entry.id,
      };
      if (target.id !== entry.id && !(await ensureDraftBase(target))) return;
      const live = editDraft.editTextOf(version, target.kind, target.id, rKey, SOURCE_LANG, '');
      const defRow =
        def ??
        dto.textRow({
          index: link.sourceIndex,
          name: link.sourceName,
          hash: { [SOURCE_LANG]: row.hash?.[SOURCE_LANG] ?? '' },
          text: { [SOURCE_LANG]: live ?? link.text ?? '' },
          // Pristine da def em TODOS os idiomas (RefLink.Originals): sem o
          // mapa inteiro, a def em OUTRO arquivo perdia os idiomas extras no
          // editor (só 'us' aparecia). Fallback para o 'us' único do tooltip.
          original:
            link.originals ??
            (link.original !== undefined ? { [SOURCE_LANG]: link.original } : undefined),
        });
      const defText =
        live ??
        editDraft.editOf(version, entry.kind, target.id, defRow, SOURCE_LANG, '') ??
        link.text ??
        '';
      const dialogRow = dto.textRow({
        ...defRow,
        text: { ...(defRow.text ?? {}), [SOURCE_LANG]: defText },
      });
      patch({
        translationRow: dialogRow,
        translationTarget: target.id === entry.id ? null : target,
        translationCopyRow: row,
        translationDivergent: divergent,
        dialogOpen: true,
      });
    },
    navigateRow: (direction, value) => {
      const { translationRow: row, translationTarget: target, translationCopyRow } = store.state;
      if (translationCopyRow) return;
      const entry = store.state.selectedEntry;
      const owner = target ?? (entry ? { kind: entry.kind, id: entry.id } : null);
      if (value !== undefined && row && owner) {
        editDraft.setCell(version, owner.kind, owner.id, row, SOURCE_LANG, value, '');
        patch({ rows: [...store.state.rows] });
      }
      if (target) return; // alvo override: navegação desabilitada (row única)
      const idx = store.state.rows.findIndex((r) => rowKey(r) === (row ? rowKey(row) : null));
      const next = store.state.rows[idx + (direction === 'next' ? 1 : -1)];
      if (next) patch({ translationRow: next });
    },
    commitRow: (value, divergentChoice) => {
      const { translationRow: row, translationTarget: target, translationCopyRow } = store.state;
      const entry = store.state.selectedEntry;
      const owner = target ?? (entry ? { kind: entry.kind, id: entry.id } : null);
      if (value !== undefined && row && owner) {
        if (divergentChoice && translationCopyRow && entry) {
          editDraft.setCell(
            version,
            entry.kind,
            entry.id,
            translationCopyRow,
            SOURCE_LANG,
            value,
            '',
            true,
          );
        } else {
          editDraft.setCell(version, owner.kind, owner.id, row, SOURCE_LANG, value, '');
        }
        patch({ rows: [...store.state.rows] });
      }
      patch({
        dialogOpen: false,
        translationRow: null,
        translationTarget: null,
        translationCopyRow: null,
        translationDivergent: false,
      });
    },
    revertToOriginal: (row) => {
      const entry = store.state.selectedEntry;
      const original = row.original?.[SOURCE_LANG];
      if (!entry || original === undefined || original === '') return;
      editDraft.setCell(version, entry.kind, entry.id, row, SOURCE_LANG, original, '', true);
      patch({ rows: [...store.state.rows] });
    },
    ensureCellEditBase: async (target) => {
      const entry = store.state.selectedEntry;
      // Alvo da própria entrada aberta: a base já foi registrada na abertura.
      if (!entry || target.id === entry.id) {
        return !!entry;
      }
      // Def em outra entrada: prepara o rascunho dela.
      return ensureDraftBase(target);
    },
    applyCellEdit: (target, row, lang, text) => {
      // Folha de outro idioma: somente leitura (defesa no store, não só na
      // coluna da tabela).
      const entry = store.state.selectedEntry;
      if (entry?.lang != null && entry.lang !== SOURCE_LANG) return;
      editDraft.setCell(version, target.kind, target.id, row, lang, text, '');
      patch({ rows: [...store.state.rows] });
    },
    openImageAction: (action) => {
      patch({ imageAction: action });
    },
    closeImageAction: () => patch({ imageAction: null }),
  };

  return { version, store, actions };
}
