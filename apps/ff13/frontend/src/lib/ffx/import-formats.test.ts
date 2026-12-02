import { importFormatUpdated, importFormatUpdatedISO, soleFormatToSelect } from '@ff-resources/ui';
import type { BulkTextFormat } from '@ff-resources/ui/dto';
import { describe, expect, it } from 'vitest';

/**
 * Política do seletor de formato: data/hora no formato do sistema (fuso da
 * máquina, sem exibir fuso) e marcação automática só com um único formato.
 */

function fmt(format: string, newestUnix = 0): BulkTextFormat {
  return { format, files: 1, newest_unix: newestUnix };
}

describe('importFormatUpdated', () => {
  it('sem mtime não exibe nada', () => {
    expect(importFormatUpdated(fmt('json'))).toBe('');
  });

  it('exibe data e hora no formato do sistema, no fuso da máquina', () => {
    const updated = importFormatUpdated(fmt('json', 1_800_000_000));
    // Data numérica com ano de 4 dígitos + hora, sem nome de fuso.
    expect(updated).toMatch(/\d{4}/);
    expect(updated).toMatch(/\d{1,2}:\d{2}/);
    expect(updated).not.toMatch(/[A-Z]{2,5}T\d/);
    expect(updated).not.toBe(new Date(1_800_000_000 * 1000).toISOString());
  });

  it('ISO do mtime é estável (atributo dateTime)', () => {
    expect(importFormatUpdatedISO(fmt('json', 1_800_000_000))).toBe('2027-01-15T08:00:00.000Z');
    expect(importFormatUpdatedISO(fmt('json'))).toBe('');
  });
});

describe('soleFormatToSelect', () => {
  it('marca sozinho quando existe exatamente um formato', () => {
    expect(soleFormatToSelect([fmt('json')], '')).toBe('json');
  });

  it('não repete a marcação já aplicada', () => {
    expect(soleFormatToSelect([fmt('json')], 'json')).toBeNull();
  });

  it('com dois ou mais formatos a escolha continua explícita', () => {
    expect(soleFormatToSelect([fmt('json'), fmt('po')], '')).toBeNull();
  });

  it('sem formatos não escolhe nada', () => {
    expect(soleFormatToSelect([], '')).toBeNull();
  });
});
