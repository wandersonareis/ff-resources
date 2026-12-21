import type { SideNode } from '@/lib/ffx/content-tree/model';
import { audioSiglaLabel } from '@/lib/ffx/language-labels';
import { getSourceLang } from '@/lib/ffx/save-all';
import { entryKindOfUnit } from '@/lib/ffx/text-kind';
import type { EntryRow } from '@/lib/ffx/tree-data';

/**
 * Árvore de UNIDADES de texto do FF13 dentro de UM kind (família do texto).
 *
 * A entrada não é um arquivo: é uma UNIDADE — o conjunto de ztrs (idiomas) que
 * compartilham o nome-base na mesma pasta (`txtres/resident/book/txtres`).
 *
 * Cada unidade é apresentada por áudio (u/c no part1/2, a/v no part3) e pelos
 * seus ztrs (o `.ztr` solto ou o registro dentro do WPD no part3):
 *
 *   - 1 áudio e 1 ztr → a pasta/unidade abre o texto direto (como antes);
 *   - 1 áudio e vários ztrs → a pasta vira atalho para o ztr do source
 *     (defaultLanguage da config) e os ztrs ficam como filhos para escolha;
 *   - vários áudios e 1 ztr por áudio → a pasta mostra Inglês/Japonês, cada
 *     um abrindo seu ztr direto;
 *   - vários áudios e vários ztrs → a pasta não abre texto; Inglês/Japonês
 *     são atalhos para o ztr do source e todos os ztrs ficam visíveis.
 *
 * A montagem é híbrida e a omissão de diretórios é SÓ VISUAL:
 *
 *   - o prefixo estrutural do kind (`txtres/<kind>`, `db/ai/npc/pack` e o
 *     invólucro `zone/<z>/` do part1) sai do caminho de EXIBIÇÃO; o
 *     `entry.id` continua completo;
 *   - pasta sem unidade direta e com um único filho é colapsada (o nó
 *     visível é o diretório com conteúdo);
 *   - pasta com UMA unidade e sem subpasta → a pasta vira o item da unidade
 *     (rótulo = nome da pasta; folha direta ou grupo com filhos de áudio/ztr);
 *   - pasta com VÁRIAS unidades (ou com subpastas) → a pasta é nó comum e
 *     cada unidade é um item próprio (folha ou grupo);
 *   - cópias com o MESMO caminho visual viram UMA entrada. O `data/` do part1
 *     mantém a cópia global (`txtres/...`) e a de zona
 *     (`zone/<z>/txtres/...`); as duas são idênticas no original, mas só
 *     uma pode ter tradução em `mods/` e a membership de áudio. A escolhida é
 *     a que tem membership de áudio, depois a `modded`, e no empate a
 *     global/mais curta.
 *
 * O id do nó de unidade direta é `leaf:<kind>:<id da unidade>` — o mesmo que
 * o shared usa em `entryNodeId`/`highlightedNodeId`; os grupos de áudio/ztr
 * usam ids próprios com `sourceKey` para o realce e o menu de contexto.
 */

/** Representa um ztr já resolvido para a árvore. */
interface ZtrItem {
  unit: EntryRow;
  lang: string;
  rel: string;
  container: string;
  variants: string[];
  label: string;
  legacy: boolean;
  entry: EntryRow;
}

/** Pasta da árvore de unidades (diretório do id da unidade). */
interface DirNode {
  /** Caminho VISUAL da pasta, relativo à raiz ("" = raiz, sem barra final). */
  path: string;
  /** Nome da pasta (último segmento do caminho). */
  name: string;
  /** Unidades DIRETAS da pasta. */
  units: EntryRow[];
  /** Subpastas (por nome). */
  children: Map<string, DirNode>;
}

function newDir(path: string): DirNode {
  return {
    path,
    name: path.slice(path.lastIndexOf('/') + 1),
    units: [],
    children: new Map(),
  };
}

/**
 * Segmentos VISUAIS de uma unidade: o caminho sem o prefixo estrutural do
 * kind. O `entry.id` não muda — quem abre/exporta continua usando o caminho
 * completo.
 *
 *   txtres/event/ev_x/txtres            → ev_x/txtres
 *   txtres/resident/book/txtres         → book/txtres
 *   zone/z002/txtres/ac/ac_x/txtres     → ac_x/txtres
 *   zone/z002/txtres/zone/z002/txtres   → z002/txtres
 *   db/ai/npc/pack/auto_yus             → auto_yus
 *
 * Caminhos fora das pastas conhecidas (kind legado `ztr`) ficam inteiros.
 */
export function displaySegments(entry: EntryRow): string[] {
  const segments = entry.id.split('/').filter(Boolean);
  if (segments.length === 0) return segments;
  const kind = (entry.kind ?? entryKindOfUnit(entry.id)).toLowerCase();
  const lower = segments.map((s) => s.toLowerCase());

  // txtres/<kind> — cobre o global e o txtres de zona do part1.
  for (let i = 0; i + 1 < lower.length; i++) {
    if (lower[i] === 'txtres' && lower[i + 1] === kind) {
      return segments.slice(i + 2);
    }
  }

  // scenario: db/ai/npc/pack/<unidade>.
  if (kind === 'scenario') {
    const prefix = ['db', 'ai', 'npc', 'pack'];
    if (prefix.every((name, i) => lower[i] === name)) {
      return segments.slice(prefix.length);
    }
  }

  // zone sem o txtres/zone (fallback): o id da zona é o que interessa.
  if (kind === 'zone') {
    const i = lower.lastIndexOf('zone');
    if (i >= 0 && i + 1 < segments.length) {
      return segments.slice(i + 1);
    }
  }

  return segments;
}

/**
 * Monta os FILHOS da raiz de um kind a partir das entradas do backend.
 *
 * O kind já foi escolhido pelo store (`loadKindEntries(kind)`); esta função
 * não cria raiz nenhuma. Se receber entradas de kinds diferentes, cada uma
 * usa o próprio prefixo — mas o contrato é uma chamada por kind.
 *
 * `sourceLang` é o source configurado (defaultLanguage; hoje "us"). Fica
 * injetável para os testes; em produção lê a config viva.
 */
export function buildUnitTree(
  entries: EntryRow[],
  sourceLang: string = getSourceLang(),
): SideNode[] {
  const source = normalizeLang(sourceLang) || 'us';
  const root = collectDirs(entries);
  return renderRoot(root, source);
}

/** Linguagem normalizada (minúscula, sem espaços). */
function normalizeLang(lang: string | undefined): string {
  return (lang ?? '').trim().toLowerCase();
}

/** Variantes de áudio normalizadas (minúsculas, sem vazios/duplicatas). */
function normalizeVariants(variants: string[] | null | undefined): string[] {
  const out: string[] = [];
  const seen = new Set<string>();
  for (const raw of variants ?? []) {
    const v = normalizeLang(raw);
    if (!v || seen.has(v)) continue;
    seen.add(v);
    out.push(v);
  }
  return out;
}

/** Rank de exibição do áudio: Inglês (u/a) antes de Japonês (c/v). */
function audioRank(variant: string): number {
  const v = normalizeLang(variant);
  if (v === 'u' || v === 'a') return 0;
  if (v === 'c' || v === 'v') return 1;
  return 2;
}

function compareAudio(a: string, b: string): number {
  const ra = audioRank(a);
  const rb = audioRank(b);
  if (ra !== rb) return ra - rb;
  return a.localeCompare(b);
}

/**
 * Quantidade de ztrs com membership de áudio conhecida (0 = cópia neutra
 * sem filelist indexando, como a cópia global antiga do part1).
 */
function audioAwareness(entry: EntryRow): number {
  return (entry.ztrs ?? []).reduce(
    (n, z) => n + (normalizeVariants(z.variants).length > 0 ? 1 : 0),
    0,
  );
}

/**
 * true quando `candidate` é a cópia que deve representar um caminho visual
 * repetido: primeiro a que tem membership de áudio (para a árvore por áudio
 * não escolher a cópia global sem filelist), depois a que já tem tradução em
 * `mods/`; no empate, a global/mais curta.
 */
function preferEntry(candidate: EntryRow, current: EntryRow): boolean {
  const candAudio = audioAwareness(candidate);
  const curAudio = audioAwareness(current);
  if (candAudio !== curAudio) return candAudio > curAudio;
  const candidateModded = candidate.modded === true;
  const currentModded = current.modded === true;
  if (candidateModded !== currentModded) return candidateModded;
  if (candidate.id.length !== current.id.length) {
    return candidate.id.length < current.id.length;
  }
  return candidate.id < current.id;
}

/** Agrupa as unidades pelo caminho VISUAL (o id continua completo). */
function collectDirs(entries: EntryRow[]): DirNode {
  const root = newDir('');

  // Dedupe pelo caminho visual: cópias viram uma entrada só. A escolhida é a
  // que tem membership de áudio / tradução em mods/ (ou a global, no empate).
  const byDisplay = new Map<string, EntryRow>();
  for (const entry of entries) {
    const segments = displaySegments(entry);
    if (segments.length === 0) continue;
    const key = segments.join('/');
    const current = byDisplay.get(key);
    if (current && !preferEntry(entry, current)) continue;
    byDisplay.set(key, entry);
  }

  for (const entry of byDisplay.values()) {
    const segments = displaySegments(entry);
    let dir = root;
    for (let i = 0; i < segments.length - 1; i++) {
      const name = segments[i];
      let child = dir.children.get(name);
      if (!child) {
        child = newDir(dir.path ? `${dir.path}/${name}` : name);
        dir.children.set(name, child);
      }
      dir = child;
    }
    dir.units.push(entry);
  }
  return root;
}

/**
 * Colapsa a cadeia de diretórios sem unidade direta e com filho único. O nó
 * visível é o ÚLTIMO diretório da cadeia (o que tem conteúdo) e o caminho
 * visual completo continua no `path` do nó.
 */
function collapseChain(dir: DirNode): DirNode {
  let current = dir;
  while (current.units.length === 0 && current.children.size === 1) {
    current = current.children.values().next().value as DirNode;
  }
  return current;
}

/** Nome do ztr (txtres_us.ztr; no WPD o registro tem o mesmo nome do .bin). */
function ztrLabel(unit: EntryRow, z: { lang?: string; rel?: string; container?: string }): string {
  const rel = (z.rel ?? '').replace(/\\/g, '/');
  const base = rel.slice(rel.lastIndexOf('/') + 1).toLowerCase();
  if (base) {
    if (normalizeLang(z.container) === 'wpd' || base.endsWith('.bin')) {
      return base.replace(/\.bin$/i, '.ztr');
    }
    return base;
  }
  const lang = normalizeLang(z.lang);
  return `${unit.label.toLowerCase()}${lang ? `_${lang}` : ''}.ztr`;
}

/** Cria um item de entrada da árvore para um ztr (sourceKey = id do nó). */
function ztrEntry(unit: EntryRow, nodeId: string, lang: string, label: string): EntryRow {
  return {
    ...unit,
    key: `${unit.key}:ztr:${lang || label}`,
    label,
    lang: lang || undefined,
    sourceKey: nodeId,
    // ztrs não precisam ser copiados para cada folha.
    ztrs: undefined,
  };
}

/**
 * Resolve os ztrs de uma unidade. Backend novo manda `ztrs` com idioma,
 * caminho e membership de áudio; entrada antiga/sem `ztrs` vira UM ztr
 * legado neutro (comportamento anterior: a unidade abre direto).
 */
function ztrsOfUnit(unit: EntryRow): ZtrItem[] {
  const raw = unit.ztrs ?? [];
  if (raw.length === 0) {
    return [
      {
        unit,
        lang: '',
        rel: '',
        container: unit.container ?? '',
        variants: [],
        label: unit.label,
        legacy: true,
        entry: { ...unit, key: unit.key },
      },
    ];
  }
  const out: ZtrItem[] = [];
  const seenIds = new Set<string>();
  for (let i = 0; i < raw.length; i++) {
    const z = raw[i];
    const lang = normalizeLang(z.lang);
    const rel = z.rel ?? (lang ? (unit.files?.[lang] ?? '') : '');
    const container = normalizeLang(z.container) || unit.container || '';
    const variants = normalizeVariants(z.variants);
    const label = ztrLabel(unit, { lang, rel, container });
    let nodeId = `leaf:${unit.kind}:${unit.id}:ztr:${lang || i}`;
    // Dois ztrs sem idioma no mesmo arquivo não colidem o id do nó.
    if (seenIds.has(nodeId)) nodeId = `${nodeId}:${rel || i}`;
    seenIds.add(nodeId);
    out.push({
      unit,
      lang,
      rel,
      container,
      variants,
      label,
      legacy: false,
      entry: ztrEntry(unit, nodeId, lang, label),
    });
  }
  return out;
}

function audiosOf(ztrs: readonly ZtrItem[]): string[] {
  const seen = new Set<string>();
  for (const z of ztrs) {
    for (const v of z.variants) seen.add(v);
  }
  return [...seen].sort(compareAudio);
}

/**
 * Ztrs que pertencem a um áudio. Ztr sem membership conhecida (legado/neutro)
 * entra em todos os áudios do grupo; assim uma cópia sem índice não some da
 * árvore quando o grupo tem áudio.
 */
function ztrsForAudio(ztrs: readonly ZtrItem[], audio: string): ZtrItem[] {
  return ztrs.filter((z) => z.variants.length === 0 || z.variants.includes(audio));
}

/** Escolhe o ztr do source configurado; fallback determinístico. */
function pickSourceZtr(ztrs: readonly ZtrItem[], sourceLang: string): ZtrItem | undefined {
  if (ztrs.length === 0) return undefined;
  const sorted = [...ztrs].sort((a, b) => {
    if (a.label !== b.label) return a.label.localeCompare(b.label);
    return a.unit.id.localeCompare(b.unit.id);
  });
  return sorted.find((z) => z.lang === sourceLang) ?? sorted.find((z) => z.legacy) ?? sorted[0];
}

function directLeafNode(z: ZtrItem, label: string, variant: string | undefined): SideNode {
  const legacy = z.legacy;
  const entry: EntryRow = legacy
    ? { ...z.unit, label, key: z.unit.key }
    : {
        ...z.entry,
        label,
        // O item direto (1 áudio/1 ztr) usa o id histórico da unidade.
        sourceKey: undefined,
        key: z.unit.key,
        lang: z.lang || undefined,
        variant: z.variants[0] ?? variant,
      };
  return {
    id: `leaf:${z.unit.kind}:${z.unit.id}`,
    label,
    kind: z.unit.kind,
    type: z.unit.type ?? 'text',
    entry,
  };
}

/** Nó de atalho de áudio (Inglês/Japonês) que abre um ztr do áudio. */
function audioShortcutNode(
  unit: EntryRow,
  groupId: string,
  audio: string,
  target: ZtrItem,
): SideNode {
  const label = audioSiglaLabel(audio) || audio.toUpperCase();
  const nodeId = `data-audio:${groupId}:${audio}`;
  const entry: EntryRow = {
    ...target.entry,
    key: `${unit.key}:audio:${audio}`,
    label: target.label,
    lang: target.lang || undefined,
    variant: audio,
    sourceKey: nodeId,
  };
  return {
    id: nodeId,
    label,
    kind: unit.kind,
    type: 'audio',
    variant: audio,
    hint: target.label,
    entry,
  };
}

/** Nó de folha de ztr (filho de um grupo de áudio/ztr). */
function ztrLeafNode(z: ZtrItem): SideNode {
  const nodeId = z.entry.sourceKey ?? `leaf:${z.unit.kind}:${z.unit.id}:ztr:${z.lang}`;
  const entry: EntryRow = z.legacy
    ? { ...z.unit, sourceKey: nodeId }
    : { ...z.entry, label: z.label, sourceKey: nodeId };
  return {
    id: nodeId,
    label: z.legacy ? z.unit.label : z.label,
    kind: z.unit.kind,
    type: z.unit.type ?? 'text',
    entry,
  };
}

interface UnitPresentation {
  /** Nó folha direto (1 áudio/1 ztr): sem filhos. */
  direct?: SideNode;
  /** Nó grupo (vários áudios/ztrs) com filhos. */
  group?: SideNode;
}

/**
 * Monta a apresentação de UMA unidade (o item atual, que pode ser uma pasta
 * colapsada ou uma folha dentro de uma pasta com várias unidades).
 *
 * `context` define id/rótulo do nó quando a unidade é o próprio item da
 * pasta (`folder`) ou uma folha solta (`unit`).
 */
function presentUnit(
  unit: EntryRow,
  context: { kind: 'folder'; path: string; name: string } | { kind: 'unit' },
  sourceLang: string,
): UnitPresentation {
  const ztrs = ztrsOfUnit(unit);
  const legacy = ztrs.every((z) => z.legacy);
  const label = context.kind === 'folder' ? context.name : unit.label;
  const groupId =
    context.kind === 'folder' ? `dir:${context.path}` : `datagroup:${unit.kind}:${unit.id}`;

  if (legacy) {
    // Comportamento anterior: unidade legada é uma folha direta.
    return { direct: directLeafNode(ztrs[0], label, undefined) };
  }

  const audios = audiosOf(ztrs);
  const singleAudio = audios.length <= 1;
  const perAudio = audios.length > 0 ? audios.map((a) => ztrsForAudio(ztrs, a)) : [ztrs];
  const maxZ = Math.max(1, ...perAudio.map((list) => list.length));

  // 1 áudio (ou neutro) e 1 ztr: a pasta/unidade abre o texto direto.
  if (singleAudio && maxZ <= 1) {
    const audio = audios[0];
    const only = audio ? ztrsForAudio(ztrs, audio)[0] : ztrs[0];
    return { direct: directLeafNode(only ?? ztrs[0], label, audio) };
  }

  const children: SideNode[] = [];
  // Vários áudios: Inglês/Japonês na frente. Cada atalho abre o ztr único do
  // áudio (regra 1) ou o ztr do source (regra 4).
  if (audios.length > 1) {
    for (const audio of audios) {
      const list = ztrsForAudio(ztrs, audio);
      const target = list.length === 1 ? list[0] : pickSourceZtr(list, sourceLang);
      if (!target) continue;
      const node = audioShortcutNode(unit, groupId, audio, target);
      // A chave fica no sourceKey do entry; o id não pode colidir entre
      // unidades do mesmo kind.
      if (context.kind === 'unit') node.id = `data-audio:${context.kind}:${unit.id}:${audio}`;
      if (node.entry) node.entry.sourceKey = node.id;
      children.push(node);
    }
  }

  // Vários ztrs no grupo: todos ficam visíveis para escolha. Quando cada
  // áudio tem só 1 ztr, os próprios atalhos de áudio já são as folhas.
  if (maxZ > 1) {
    const leaves = ztrs
      .map((z) => ztrLeafNode(z))
      .sort((a, b) => a.label.localeCompare(b.label) || a.id.localeCompare(b.id));
    children.push(...leaves);
  }

  // 1 áudio e vários ztrs: a pasta é atalho para o ztr do source (regra 3).
  // Vários áudios: a pasta não abre texto (regra 4).
  let shortcutEntry: EntryRow | undefined;
  if (singleAudio) {
    const target = pickSourceZtr(ztrs, sourceLang) ?? ztrs[0];
    if (target) {
      shortcutEntry = {
        ...target.entry,
        key: unit.key,
        label,
        lang: target.lang || undefined,
        variant: audios[0] ?? undefined,
        sourceKey: groupId,
      };
    }
  }

  if (children.length === 0 && shortcutEntry) {
    // Segurança: grupo sem filhos não deveria existir; vira folha direta.
    return { direct: directLeafNode(ztrs[0], label, audios[0]) };
  }

  const group: SideNode = {
    id: groupId,
    label,
    kind: unit.kind,
    type: 'folder',
    ...(shortcutEntry ? { entry: shortcutEntry } : {}),
    children,
  };
  return { group };
}

function sortNodes(nodes: SideNode[]): SideNode[] {
  const rank = (n: SideNode): number => {
    if (n.type === 'audio') return 0;
    if (n.entry) return 1;
    return 2;
  };
  return nodes.sort((a, b) => {
    const ra = rank(a);
    const rb = rank(b);
    if (ra !== rb) return ra - rb;
    if (ra === 0) return compareAudio(a.variant ?? '', b.variant ?? '');
    return a.label.localeCompare(b.label) || a.id.localeCompare(b.id);
  });
}

/** Monta o nó de uma pasta (já colapsada) e seus filhos. */
function folderNode(dir: DirNode, sourceLang: string): SideNode | null {
  const childNodes: SideNode[] = [];
  for (const child of dir.children.values()) {
    const node = folderNode(collapseChain(child), sourceLang);
    if (node) childNodes.push(node);
  }

  // Pasta com UMA unidade e sem subpastas: a pasta é o item da unidade.
  if (dir.units.length === 1 && childNodes.length === 0) {
    const presented = presentUnit(
      dir.units[0],
      { kind: 'folder', path: dir.path, name: dir.name },
      sourceLang,
    );
    return presented.direct ?? presented.group ?? null;
  }

  const contentNodes: SideNode[] = [];
  for (const unit of dir.units) {
    const presented = presentUnit(unit, { kind: 'unit' }, sourceLang);
    if (presented.direct) contentNodes.push(presented.direct);
    else if (presented.group) contentNodes.push(presented.group);
  }

  if (dir.units.length === 0) {
    if (childNodes.length === 0) return null;
    return sortNodes([
      {
        id: `dir:${dir.path}`,
        label: dir.name,
        type: 'folder',
        children: sortNodes(childNodes),
      },
    ])[0];
  }

  return {
    id: `dir:${dir.path}`,
    label: dir.name,
    type: 'folder',
    children: sortNodes([...contentNodes, ...childNodes]),
  };
}

function renderRoot(root: DirNode, sourceLang: string): SideNode[] {
  const nodes: SideNode[] = [];
  for (const child of root.children.values()) {
    const node = folderNode(collapseChain(child), sourceLang);
    if (node) nodes.push(node);
  }
  // Unidades sem diretório visual (ex.: scenario do part3, que perde
  // db/ai/npc/pack em displaySegments): cada unidade é um item próprio.
  for (const unit of root.units) {
    const presented = presentUnit(unit, { kind: 'unit' }, sourceLang);
    if (presented.direct) nodes.push(presented.direct);
    else if (presented.group) nodes.push(presented.group);
  }
  return sortNodes(nodes);
}
