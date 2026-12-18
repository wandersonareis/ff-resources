import type { YkdResource, YkdTexture } from '@ff-resources/ui/dto';
import { describe, expect, it } from 'vitest';
import {
  atlasGroups,
  clampSourceRect,
  hitHandle,
  hitTestRect,
  proposeSourceRect,
  sortResourcesByCoords,
} from './ykd-atlas-model';

function res(
  index: number,
  name: string,
  x: number,
  y: number,
  w: number,
  h: number,
  type = 0,
): YkdResource {
  return {
    index,
    type,
    typeName: type === 5 ? 'Extra' : 'Fragment',
    name,
    sourceX: x,
    sourceY: y,
    sourceWidth: w,
    sourceHeight: h,
    viewWidth: w,
    viewHeight: h,
    flags: 0,
    colors: [],
    texture: name,
    missing: false,
  };
}

const tex = (name: string, w = 512, h = 256): Record<string, YkdTexture> => ({
  [name]: { pngData: '', width: w, height: h, source: name },
});

describe('ykd-atlas-model', () => {
  it('agrupa por atlas, só tipos editáveis com textura, ordenado por Y/X', () => {
    const resources = [
      res(1, 'us', 40, 10, 20, 20),
      res(2, 'sp', 0, 0, 10, 10),
      res(3, 'us', 5, 10, 20, 20, 5),
      res(4, 'us', 0, 0, 1, 1, 3),
      res(5, 'missing', 0, 0, 10, 10),
    ];
    const groups = atlasGroups(resources, { ...tex('us'), ...tex('sp') });
    expect(groups.map((g) => g.name)).toEqual(['sp', 'us']);
    expect(groups[1].resources.map((r) => r.index)).toEqual([3, 1]);
  });

  it('ordena cópia por Y depois X e desempata pelo índice', () => {
    const list = sortResourcesByCoords([
      res(9, 'a', 5, 20, 1, 1),
      res(2, 'a', 30, 10, 1, 1),
      res(1, 'a', 10, 10, 1, 1),
    ]);
    expect(list.map((r) => r.index)).toEqual([1, 2, 9]);
  });

  it('trava o retângulo dentro da textura com mínimo de 1px', () => {
    expect(clampSourceRect({ x: -5, y: -3, w: 20, h: 10 }, 512, 256)).toEqual({
      x: 0,
      y: 0,
      w: 15,
      h: 7,
    });
    expect(clampSourceRect({ x: 510, y: 250, w: 20, h: 20 }, 512, 256)).toEqual({
      x: 510,
      y: 250,
      w: 2,
      h: 6,
    });
    expect(clampSourceRect({ x: 5.4, y: 6.6, w: 0.2, h: 0.2 }, 512, 256)).toEqual({
      x: 5,
      y: 7,
      w: 1,
      h: 1,
    });
  });

  it('propõe mover/redimensionar e acha alça/retângulo', () => {
    const start = { x: 10, y: 20, w: 40, h: 30 };
    expect(proposeSourceRect(start, 'move', 5, -2)).toEqual({ x: 15, y: 18, w: 40, h: 30 });
    expect(proposeSourceRect(start, 'se', 5, 5)).toEqual({ x: 10, y: 20, w: 45, h: 35 });
    expect(proposeSourceRect(start, 'nw', -3, -4)).toEqual({ x: 7, y: 16, w: 43, h: 34 });
    expect(hitHandle(10, 20, start, 3)).toBe('nw');
    expect(hitHandle(50, 50, start, 3)).toBe('se');
    expect(hitHandle(25, 25, start, 3)).toBeNull();
    expect(
      hitTestRect(
        [
          { index: 1, rect: start },
          { index: 2, rect: { x: 15, y: 25, w: 5, h: 5 } },
        ],
        16,
        26,
      ),
    ).toBe(2);
  });
});
