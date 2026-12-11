import { describe, expect, it } from 'vitest';
import type { PsarcBuildPart } from '@/bindings/ffresources/internal/families/ffx/profile/common/models';
import { countLabel, isPsarcPlatform, partsSummary } from './psarc-build';

function part(overrides: Partial<PsarcBuildPart>): PsarcBuildPart {
  return {
    name: 'FFX_Data_P1.psarc',
    path: 'D:\\dump\\FFX_Data_P1.psarc',
    replaced: 0,
    size: 1024,
    output_bytes: 1024,
    action: 'copy',
    ...overrides,
  } as PsarcBuildPart;
}

describe('partsSummary', () => {
  it('sem partes abertas', () => {
    expect(partsSummary([])).toBe('Nenhuma parte aberta.');
  });

  it('partes só copiadas', () => {
    expect(partsSummary([part({}), part({})])).toBe('2 partes copiadas');
  });

  it('parte única reescrita', () => {
    expect(partsSummary([part({ replaced: 3, action: 'build' })])).toBe('1 parte: 1 reescrita');
  });

  it('todas as partes reescritas', () => {
    expect(
      partsSummary([
        part({ replaced: 1, action: 'build' }),
        part({ replaced: 2, action: 'build' }),
      ]),
    ).toBe('2 partes: 2 reescritas');
  });

  it('mistura partes reescritas e copiadas', () => {
    expect(partsSummary([part({ replaced: 1, action: 'build' }), part({}), part({})])).toBe(
      '3 partes: 1 reescrita, 2 copiadas',
    );
  });
});

describe('countLabel', () => {
  it('pluraliza pela contagem', () => {
    expect(countLabel(1, 'parte', 'partes')).toBe('1 parte');
    expect(countLabel(13, 'parte', 'partes')).toBe('13 partes');
    expect(countLabel(0, 'parte', 'partes')).toBe('0 partes');
  });
});

describe('isPsarcPlatform', () => {
  it('só PS3 e PS4 têm repack', () => {
    expect(isPsarcPlatform('ps3')).toBe(true);
    expect(isPsarcPlatform('ps4')).toBe(true);
    expect(isPsarcPlatform('steam')).toBe(false);
    expect(isPsarcPlatform('')).toBe(false);
  });
});
