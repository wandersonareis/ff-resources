import { describe, expect, it } from 'vitest';
import { menuTargetOf } from './menu-target';

describe('menuTargetOf', () => {
  it('prefere data-node-entry-id ao recortar o id do nó (ztr/atalho)', () => {
    const target = menuTargetOf({
      id: 'leaf:event:txtres/event/ev_x/txtres:ztr:jp',
      kind: 'event',
      label: 'txtres_jp.ztr',
      entryId: 'txtres/event/ev_x/txtres',
      source: 'data',
    });
    expect(target?.id).toBe('txtres/event/ev_x/txtres');
    expect(target?.kind).toBe('event');
  });

  it('mantém o recorte do id quando não há entryId (leaf tradicional)', () => {
    const target = menuTargetOf({
      id: 'leaf:event:txtres/event/ev_x/txtres',
      kind: 'event',
      label: 'ev_x',
      source: 'data',
    });
    expect(target?.id).toBe('txtres/event/ev_x/txtres');
  });
});
