import { describe, expect, it } from 'vitest';
import type { SideNode } from '@/lib/ffx/content-tree/model';
import type { EntryRow } from '@/lib/ffx/tree-data';
import { buildUnitTree, displaySegments } from './unit-tree';

/** Entrada de unidade de texto (o que o backend manda para o kind). */
function unit(id: string, label: string, extra: Partial<EntryRow> = {}): EntryRow {
  return {
    kind: 'resident',
    id,
    key: `part1/${id}`,
    label,
    type: 'text',
    text: true,
    ...extra,
  };
}

/** Procura um nó pelo id em qualquer nível da árvore. */
function findNode(nodes: SideNode[], id: string): SideNode | undefined {
  for (const node of nodes) {
    if (node.id === id) return node;
    const hit = node.children ? findNode(node.children, id) : undefined;
    if (hit) return hit;
  }
  return undefined;
}

describe('displaySegments — o prefixo estrutural do kind é só visual', () => {
  it('txtres/<kind> sai do caminho; o id da unidade não muda', () => {
    expect(displaySegments(unit('txtres/resident/book/txtres', 'txtres'))).toEqual([
      'book',
      'txtres',
    ]);
    expect(
      displaySegments(unit('txtres/event/ev_comn_000/txtres', 'txtres', { kind: 'event' })),
    ).toEqual(['ev_comn_000', 'txtres']);
    expect(displaySegments(unit('txtres/ac/ac_aaea_007/txtres', 'txtres', { kind: 'ac' }))).toEqual(
      ['ac_aaea_007', 'txtres'],
    );
    expect(displaySegments(unit('txtres/zone/z000/txtres', 'txtres', { kind: 'zone' }))).toEqual([
      'z000',
      'txtres',
    ]);
  });

  it('o txtres de zona do part1 também perde o invólucro zone/<z>', () => {
    expect(
      displaySegments(unit('zone/z002/txtres/ac/ac_hgcr_051/txtres', 'txtres', { kind: 'ac' })),
    ).toEqual(['ac_hgcr_051', 'txtres']);
    expect(
      displaySegments(
        unit('zone/z002/txtres/event/ev_hgcr_000/txtres', 'txtres', { kind: 'event' }),
      ),
    ).toEqual(['ev_hgcr_000', 'txtres']);
    expect(
      displaySegments(unit('zone/z002/txtres/zone/z002/txtres', 'txtres', { kind: 'zone' })),
    ).toEqual(['z002', 'txtres']);
  });

  it('scenario perde db/ai/npc/pack', () => {
    expect(
      displaySegments(
        unit('db/ai/npc/pack/auto_yus', 'auto_yus', { kind: 'scenario', container: 'wpd' }),
      ),
    ).toEqual(['auto_yus']);
  });

  it('caminho fora das pastas conhecidas fica inteiro (kind legado ztr)', () => {
    expect(displaySegments(unit('gui/x/y', 'y', { kind: 'ztr' }))).toEqual(['gui', 'x', 'y']);
  });
});

describe('buildUnitTree — devolve os FILHOS do kind (a raiz é do store)', () => {
  it('não cria raiz kind: devolve um nó por diretório com conteúdo', () => {
    const nodes = buildUnitTree([
      unit('txtres/resident/book/txtres', 'txtres'),
      unit('txtres/resident/game/txtres', 'txtres'),
      unit('txtres/resident/mission/txtres', 'txtres'),
    ]);

    expect(nodes.map((n) => n.label)).toEqual(['book', 'game', 'mission']);
    expect(nodes.every((n) => !n.id.startsWith('kind:'))).toBe(true);
    expect(findNode(nodes, 'kind:resident')).toBeUndefined();
  });

  it('pasta com UMA unidade vira o nó clicável (rótulo = nome da pasta)', () => {
    const nodes = buildUnitTree([unit('txtres/resident/book/txtres', 'txtres')]);

    expect(nodes).toHaveLength(1);
    expect(nodes[0].label).toBe('book');
    expect(nodes[0].children).toBeUndefined();
    // O id/caminho real continua completo — só o rótulo é o da pasta.
    expect(nodes[0].entry?.id).toBe('txtres/resident/book/txtres');
    expect(nodes[0].entry?.label).toBe('book');
    expect(nodes[0].id).toBe('leaf:resident:txtres/resident/book/txtres');
  });

  it('pasta com VÁRIAS unidades mantém uma folha por unidade', () => {
    const nodes = buildUnitTree([
      unit('txtres/resident/misc/foo', 'foo'),
      unit('txtres/resident/misc/bar', 'bar'),
    ]);

    expect(nodes).toHaveLength(1);
    const misc = nodes[0];
    expect(misc.type).toBe('folder');
    expect(misc.label).toBe('misc');
    expect(misc.children?.map((n) => n.label)).toEqual(['bar', 'foo']);
    for (const child of misc.children ?? []) {
      expect(child.entry?.id).toContain('/misc/');
      expect(child.entry?.label).toBe(child.label);
    }
  });

  it('colapsa diretórios sem unidade direta e com filho único', () => {
    const nodes = buildUnitTree([unit('txtres/resident/a/b/one/txtres', 'txtres')]);

    expect(nodes).toHaveLength(1);
    expect(nodes[0].label).toBe('one');
    expect(nodes[0].entry?.id).toBe('txtres/resident/a/b/one/txtres');
  });

  it('para de colapsar no diretório que ramifica', () => {
    const nodes = buildUnitTree([
      unit('txtres/resident/a/b/one/txtres', 'txtres'),
      unit('txtres/resident/a/b/two/txtres', 'txtres'),
    ]);

    expect(nodes).toHaveLength(1);
    expect(nodes[0].label).toBe('b');
    expect(nodes[0].type).toBe('folder');
    expect(nodes[0].children?.map((n) => n.label)).toEqual(['one', 'two']);
  });

  it('o kind ZONAS mostra o id da zona direto (Zonas > zXXX)', () => {
    const nodes = buildUnitTree([
      unit('zone/z002/txtres/zone/z002/txtres', 'txtres', { kind: 'zone' }),
      unit('zone/z003/txtres/zone/z003/txtres', 'txtres', { kind: 'zone' }),
    ]);

    expect(nodes.map((n) => n.label)).toEqual(['z002', 'z003']);
    expect(nodes.map((n) => n.entry?.id)).toEqual([
      'zone/z002/txtres/zone/z002/txtres',
      'zone/z003/txtres/zone/z003/txtres',
    ]);
  });

  it('deduplica escolhendo a cópia com tradução em mods/ (modded)', () => {
    const global = unit('txtres/event/ev_comn_000/txtres', 'txtres', { kind: 'event' });
    const zone = unit('zone/z000/txtres/event/ev_comn_000/txtres', 'txtres', {
      kind: 'event',
      modded: true,
    });
    const nodes = buildUnitTree([zone, global]);

    // Uma folha só (a pasta vira o nó clicável) e o id é o da cópia que
    // realmente tem a tradução em mods/.
    expect(nodes).toHaveLength(1);
    expect(nodes[0].label).toBe('ev_comn_000');
    expect(nodes[0].entry?.id).toBe(zone.id);
  });

  it('sem tradução em nenhuma cópia, prefere a global/mais curta', () => {
    const global = unit('txtres/event/ev_comn_000/txtres', 'txtres', { kind: 'event' });
    const zone = unit('zone/z000/txtres/event/ev_comn_000/txtres', 'txtres', { kind: 'event' });
    const nodes = buildUnitTree([zone, global]);

    expect(nodes).toHaveLength(1);
    expect(nodes[0].label).toBe('ev_comn_000');
    expect(nodes[0].entry?.id).toBe(global.id);
  });

  it('cenário (WPD) isolado é folha com o rótulo sem o _us', () => {
    const nodes = buildUnitTree([
      unit('db/ai/npc/pack/auto_yus', 'auto_yus', {
        kind: 'scenario',
        container: 'wpd',
        langs: ['us'],
      }),
    ]);

    expect(nodes).toHaveLength(1);
    expect(nodes[0].label).toBe('auto_yus');
    expect(nodes[0].entry?.container).toBe('wpd');
    expect(nodes[0].entry?.langs).toEqual(['us']);
  });
});

/** Unidade com ztrs reais por áudio (o que o backend manda após a mudança). */
function unitWithZtrs(
  id: string,
  ztrs: Array<{ lang: string; variants: string[]; container?: string }>,
  extra: Partial<EntryRow> = {},
): EntryRow {
  const label = id.slice(id.lastIndexOf('/') + 1);
  const files: Record<string, string> = {};
  for (const z of ztrs) {
    const ext = z.container === 'wpd' ? 'bin' : 'ztr';
    files[z.lang] = `${id.slice(0, id.lastIndexOf('/'))}/${label}_${z.lang}.${ext}`;
  }
  return unit(id, label, {
    files,
    langs: ztrs.map((z) => z.lang),
    ztrs: ztrs.map((z) => ({
      lang: z.lang,
      rel: files[z.lang],
      container: z.container ?? 'ztr',
      variants: z.variants,
    })),
    ...extra,
  });
}

describe('buildUnitTree — áudio e ztr no /data', () => {
  it('1 áudio e 1 ztr: pasta abre direto, sem filhos', () => {
    const nodes = buildUnitTree(
      [
        unitWithZtrs('txtres/event/ev_x/txtres', [{ lang: 'us', variants: ['u'] }], {
          kind: 'event',
        }),
      ],
      'us',
    );

    expect(nodes).toHaveLength(1);
    expect(nodes[0].label).toBe('ev_x');
    expect(nodes[0].children).toBeUndefined();
    expect(nodes[0].entry?.id).toBe('txtres/event/ev_x/txtres');
    expect(nodes[0].entry?.lang).toBe('us');
    expect(nodes[0].entry?.variant).toBe('u');
  });

  it('1 áudio e vários ztrs: pasta é atalho para o source e lista todos os ztrs', () => {
    const entry = unitWithZtrs(
      'txtres/event/ev_x/txtres',
      [
        { lang: 'us', variants: ['u'] },
        { lang: 'jp', variants: ['u'] },
      ],
      { kind: 'event' },
    );
    const nodes = buildUnitTree([entry], 'us');

    expect(nodes).toHaveLength(1);
    const folder = nodes[0];
    expect(folder.label).toBe('ev_x');
    expect(folder.type).toBe('folder');
    expect(folder.entry?.lang).toBe('us');
    expect(folder.entry?.sourceKey).toBe(folder.id);
    expect(folder.children?.map((n) => n.label)).toEqual(['txtres_jp.ztr', 'txtres_us.ztr']);
    expect(folder.children?.every((n) => n.type !== 'audio')).toBe(true);

    // Trocar o source na config muda o alvo do atalho da pasta.
    const jp = buildUnitTree([entry], 'jp');
    expect(jp[0].entry?.lang).toBe('jp');
  });

  it('vários áudios e 1 ztr por áudio: Inglês/Japonês abrem cada ztr direto', () => {
    const entry = unitWithZtrs(
      'txtres/event/ev_x/txtres',
      [
        { lang: 'us', variants: ['u'] },
        { lang: 'jp', variants: ['c'] },
      ],
      { kind: 'event' },
    );
    const nodes = buildUnitTree([entry], 'us');

    expect(nodes).toHaveLength(1);
    const folder = nodes[0];
    expect(folder.entry).toBeUndefined();
    expect(folder.children?.map((n) => n.label)).toEqual(['Inglês', 'Japonês']);
    const [en, ja] = folder.children ?? [];
    expect(en.variant).toBe('u');
    expect(en.entry?.lang).toBe('us');
    expect(ja.variant).toBe('c');
    expect(ja.entry?.lang).toBe('jp');
    // Sem folhas de ztr duplicadas: os próprios atalhos são as folhas.
    expect(folder.children?.some((n) => n.label.endsWith('.ztr'))).toBe(false);
  });

  it('vários áudios e vários ztrs: pasta não abre; Inglês/Japonês vão ao source e os ztrs ficam visíveis', () => {
    const entry = unitWithZtrs(
      'txtres/event/ev_x/txtres',
      [
        { lang: 'us', variants: ['u', 'c'] },
        { lang: 'jp', variants: ['u', 'c'] },
        { lang: 'fr', variants: ['u', 'c'] },
      ],
      { kind: 'event' },
    );
    const nodes = buildUnitTree([entry], 'us');

    expect(nodes).toHaveLength(1);
    const folder = nodes[0];
    expect(folder.entry).toBeUndefined();
    expect(folder.children?.map((n) => n.label)).toEqual([
      'Inglês',
      'Japonês',
      'txtres_fr.ztr',
      'txtres_jp.ztr',
      'txtres_us.ztr',
    ]);
    const [en, ja, ...leaves] = folder.children ?? [];
    expect(en.type).toBe('audio');
    expect(ja.type).toBe('audio');
    expect(en.entry?.lang).toBe('us');
    expect(ja.entry?.lang).toBe('us');
    expect(en.entry?.id).toBe(entry.id);
    expect(ja.entry?.id).toBe(entry.id);
    expect(leaves.map((n) => n.entry?.lang)).toEqual(['fr', 'jp', 'us']);
    expect(new Set(leaves.map((n) => n.id)).size).toBe(3);

    const jp = buildUnitTree([entry], 'jp');
    expect(jp[0].entry).toBeUndefined();
    expect(jp[0].children?.[0].entry?.lang).toBe('jp');
    expect(jp[0].children?.[1].entry?.lang).toBe('jp');
  });

  it('parte 3 (a/v) usa os mesmos rótulos de áudio e ztr interno do WPD vira .ztr', () => {
    const entry = unitWithZtrs(
      'db/ai/npc/pack/auto_c01',
      [
        { lang: 'us', variants: ['a', 'v'], container: 'wpd' },
        { lang: 'jp', variants: ['a', 'v'], container: 'wpd' },
      ],
      { kind: 'scenario', container: 'wpd' },
    );
    const nodes = buildUnitTree([entry], 'us');

    expect(nodes).toHaveLength(1);
    const group = nodes[0];
    expect(group.label).toBe('auto_c01');
    expect(group.entry).toBeUndefined();
    expect(group.children?.map((n) => n.label)).toEqual([
      'Inglês',
      'Japonês',
      'auto_c01_jp.ztr',
      'auto_c01_us.ztr',
    ]);
    expect(group.children?.[0].variant).toBe('a');
    expect(group.children?.[1].variant).toBe('v');
  });

  it('dedupe prefere a cópia com membership de áudio (zona) à cópia global neutra', () => {
    const global = unit('txtres/zone/z002/txtres', 'txtres', {
      kind: 'zone',
      files: { us: 'txtres/zone/z002/txtres_us.ztr' },
      ztrs: [{ lang: 'us', rel: 'txtres/zone/z002/txtres_us.ztr', variants: [] }],
    });
    const zone = unitWithZtrs(
      'zone/z002/txtres/zone/z002/txtres',
      [
        { lang: 'us', variants: ['u', 'c'] },
        { lang: 'jp', variants: ['u', 'c'] },
      ],
      { kind: 'zone' },
    );
    const nodes = buildUnitTree([global, zone], 'us');

    expect(nodes).toHaveLength(1);
    const folder = nodes[0];
    expect(folder.label).toBe('z002');
    expect(folder.children?.some((n) => n.entry?.lang === 'us' && n.label.endsWith('.ztr'))).toBe(
      true,
    );
    expect(folder.children?.find((n) => n.label === 'Inglês')?.entry?.id).toContain('zone/z002');
  });
});
