import { describe, expect, it } from 'vitest';
import { exportOptionsOf } from './export-output';

/**
 * O checkbox único do filelist: marcado converte (mods), desmarcado extrai
 * (data, sobrescrevendo). É o mapeamento que o backend recebe.
 */
describe('exportOptionsOf', () => {
  it('Converter marcado: decode sem extract', () => {
    expect(exportOptionsOf(true)).toEqual({ decode: true, extract: false });
  });

  it('Converter desmarcado: extract com overwrite', () => {
    expect(exportOptionsOf(false)).toEqual({
      decode: false,
      extract: true,
      overwrite: true,
    });
  });
});
