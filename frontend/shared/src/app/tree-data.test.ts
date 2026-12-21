import { describe, expect, it, vi } from 'vitest';
import type { EntrySummary, GameApi } from '../api/GameApi';
import { setCurrentApi } from '../api/registry';
import { loadKindEntries } from './tree-data';

describe('loadKindEntries', () => {
  it('preserva variant e ztrs do sumário (FF13 /data por áudio)', async () => {
    const summaries: EntrySummary[] = [
      {
        kind: 'images',
        id: 'ref-u',
        key: 'gui/system.win32.xgr',
        label: 'system.win32.xgr',
        image: true,
        variant: 'u',
      },
      {
        kind: 'event',
        id: 'txtres/event/ev_x/txtres',
        key: 'txtres/event/ev_x/txtres',
        label: 'txtres',
        text: true,
        ztrs: [
          {
            lang: 'us',
            rel: 'txtres/event/ev_x/txtres_us.ztr',
            container: 'ztr',
            variants: ['u', 'c'],
          },
        ],
      },
    ];
    setCurrentApi({
      listEntries: vi.fn(async () => summaries),
    } as unknown as GameApi);

    const images = await loadKindEntries('images', 'part1');
    expect(images[0].variant).toBe('u');

    const text = await loadKindEntries('event', 'part1');
    expect(text.find((row) => row.id === 'txtres/event/ev_x/txtres')?.ztrs).toEqual([
      {
        lang: 'us',
        rel: 'txtres/event/ev_x/txtres_us.ztr',
        container: 'ztr',
        variants: ['u', 'c'],
      },
    ]);
  });
});
