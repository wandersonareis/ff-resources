import { describe, expect, it } from 'vitest';

import { vbfRootsForVersion } from './vbf-roots';

describe('vbfRootsForVersion', () => {
  const roots = [
    { name: 'FFX_Data.vbf', version: 'ffx', versions: ['ffx'] },
    { name: 'FFX2_Data.vbf', version: 'ffx2', versions: ['ffx2'] },
    { name: 'Common_Data.vbf', version: 'ffx', versions: ['ffx', 'ffx2'] },
    { name: 'metamenu.vbf', version: 'ffx', versions: ['ffx'] },
  ];

  it('mostra o container misto nas duas abas', () => {
    expect(vbfRootsForVersion(roots, 'ffx').map((r) => r.name)).toEqual([
      'FFX_Data.vbf',
      'Common_Data.vbf',
      'metamenu.vbf',
    ]);
    expect(vbfRootsForVersion(roots, 'ffx2').map((r) => r.name)).toEqual([
      'FFX2_Data.vbf',
      'Common_Data.vbf',
    ]);
  });

  it('sem versions cai no version principal (resposta antiga)', () => {
    const old = [
      { name: 'FFX_Data.vbf', version: 'ffx' },
      { name: 'FFX2_Data.vbf', version: 'ffx2' },
    ];
    expect(vbfRootsForVersion(old, 'ffx').map((r) => r.name)).toEqual(['FFX_Data.vbf']);
    expect(vbfRootsForVersion(old, 'ffx2').map((r) => r.name)).toEqual(['FFX2_Data.vbf']);
  });
});
