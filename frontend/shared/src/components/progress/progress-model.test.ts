import { describe, expect, it } from 'vitest';
import type { ProgressStep } from '../../app/progress-store';
import { stepCount, stepCountReserve, UNIT_BYTES } from './progress-model';

function step(patch: Partial<ProgressStep>): ProgressStep {
  return {
    label: 'Empacotando',
    total: 0,
    processed: 0,
    issueCount: 0,
    state: 'running',
    ...patch,
  };
}

const GB = 1024 ** 3;

describe('stepCount', () => {
  it('conta itens quando não há unidade', () => {
    expect(stepCount(step({ total: 301, processed: 42 }))).toBe('42/301');
  });

  it('formata volume quando a unidade é bytes', () => {
    const s = step({ unit: UNIT_BYTES, total: 5 * GB, processed: 2 * GB });
    expect(stepCount(s)).toBe('2.0 GB/5.0 GB');
  });

  it('sem total mostra só o processado (na unidade certa)', () => {
    expect(stepCount(step({ total: 0, processed: 7 }))).toBe('7');
    expect(stepCount(step({ unit: UNIT_BYTES, processed: 1536 }))).toBe('1.5 KB');
  });
});

describe('stepCountReserve', () => {
  it('reserva a largura do total nos dois lados', () => {
    expect(stepCountReserve(step({ total: 301, processed: 42 }))).toBe('301/301');
  });

  it('reserva o volume máximo formatado', () => {
    const s = step({ unit: UNIT_BYTES, total: 5 * GB, processed: 2 * GB });
    expect(stepCountReserve(s)).toBe('5.0 GB/5.0 GB');
  });

  it('sem total reserva só o processado', () => {
    expect(stepCountReserve(step({ total: 0, processed: 12 }))).toBe('12');
    expect(stepCountReserve(step({ total: 0, processed: 0 }))).toBe('');
  });
});
