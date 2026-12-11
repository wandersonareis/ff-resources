import { describe, expect, it } from 'vitest';
import type { EntryRow } from '../tree-data';
import { nextCheckState, type SideNode } from './model';

/** Folha de texto (data/): a seleção vive em `selectedByKind`. */
function leaf(kind: EntryRow['kind'], id: string): SideNode {
  return {
    id: `leaf:${kind}:${id}`,
    label: id,
    kind,
    entry: { kind, id, key: id, label: id },
  };
}

/** Nó do navegador de container (.vbf/PSARC): sem `entry` nos diretórios e
 *  com a seleção em OUTRO store (vbfSelection), projetada via `nodeState`.
 *  Os campos `.vbf*` são augmentação do app FFX e não existem neste pacote —
 *  o que o modelo enxerga é um nó expansível sem descendentes listados. */
function containerNode(children?: SideNode[]): SideNode {
  return {
    id: 'vbf:root|ffx_data|',
    label: 'ffx_data',
    expandable: true,
    children,
  };
}

describe('nextCheckState', () => {
  it('sem override, completa quando nada está marcado', () => {
    const node: SideNode = { id: 'g', label: 'g', kind: 'events', children: [leaf('events', 'a')] };
    expect(nextCheckState(node, new Map())).toBe(true);
  });

  it('sem override, remove quando tudo o que está listado já está marcado', () => {
    const node: SideNode = { id: 'g', label: 'g', kind: 'events', children: [leaf('events', 'a')] };
    expect(nextCheckState(node, new Map([['events', new Set(['a'])]]))).toBe(false);
  });

  it('sem override, completa quando só parte está marcada', () => {
    const node: SideNode = {
      id: 'g',
      label: 'g',
      kind: 'events',
      children: [leaf('events', 'a'), leaf('events', 'b')],
    };
    expect(nextCheckState(node, new Map([['events', new Set(['a'])]]))).toBe(true);
  });

  it('nó do container MARCADO desmarca no clique', () => {
    // O estado real vem de `vbfSelection` (via nodeState), não de
    // `selectedByKind`: sem esse parâmetro o modelo devolvia `true` para
    // sempre e o checkbox nunca desmarcava.
    expect(nextCheckState(containerNode(), new Map(), true)).toBe(false);
  });

  it('nó do container INDETERMINADO marca no clique', () => {
    expect(nextCheckState(containerNode(), new Map(), 'indeterminate')).toBe(true);
  });

  it('diretório do container sem filhos listados desmarca após marcar', () => {
    // Subárvore não listada: `nodeEntries` é vazio, então sem override o
    // modelo devolveria `true` (re-marcar) a cada clique.
    expect(nextCheckState(containerNode(), new Map())).toBe(true);
    expect(nextCheckState(containerNode(), new Map(), true)).toBe(false);
  });

  it('folha do container alterna pelo estado exibido', () => {
    const node: SideNode = {
      ...containerNode(),
      id: 'vbf:root|arquivo.bin|',
      label: 'arquivo.bin',
      expandable: false,
      entry: { kind: 'events', id: 'arquivo.bin', key: 'arquivo.bin', label: 'arquivo.bin' },
    };
    expect(nextCheckState(node, new Map(), true)).toBe(false);
    expect(nextCheckState(node, new Map(), false)).toBe(true);
  });
});
