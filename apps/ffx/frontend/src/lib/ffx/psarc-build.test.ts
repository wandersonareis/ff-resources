import { describe, expect, it } from 'vitest';
import type { PsarcBuildPart } from '@/bindings/ffresources/internal/families/ffx/profile/common/models';
import { countLabel, isPsarcPlatform, partActionLabel, partName, partSummary } from './psarc-build';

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

describe('partActionLabel', () => {
  it('traduz as ações do preview', () => {
    expect(partActionLabel('build')).toBe('reescreve');
    expect(partActionLabel('copy')).toBe('copia');
    expect(partActionLabel('skip')).toBe('pula');
  });

  it('cai em "pula" para ação desconhecida', () => {
    expect(partActionLabel('')).toBe('pula');
  });
});

describe('partName', () => {
  it('devolve o basename nos dois separadores', () => {
    expect(partName('D:\\dump\\FFX_Data_P2.psarc')).toBe('FFX_Data_P2.psarc');
    expect(partName('/mnt/dump/FFX-2_Data_P8.psarc')).toBe('FFX-2_Data_P8.psarc');
  });
});

describe('partSummary', () => {
  it('parte copiada mostra o tamanho e a ação', () => {
    expect(partSummary(part({ output_bytes: 2048, action: 'copy' }))).toBe('2.0 KB — copia');
  });

  it('parte reescrita conta as substituições', () => {
    expect(partSummary(part({ replaced: 1, action: 'build' }))).toBe(
      '1.0 KB — 1 arquivo substituído(s), reescreve',
    );
    expect(partSummary(part({ replaced: 3, action: 'build' }))).toBe(
      '1.0 KB — 3 arquivos substituído(s), reescreve',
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
