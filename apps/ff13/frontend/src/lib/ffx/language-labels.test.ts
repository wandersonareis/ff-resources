import { describe, expect, it } from 'vitest';
import { languageLabel } from './language-labels';

describe('languageLabel', () => {
  it('resolve os códigos do backend para português', () => {
    expect(languageLabel('us')).toBe('Inglês');
    expect(languageLabel('JP')).toBe('Japonês');
    expect(languageLabel('ck')).toBe('Tcheco');
  });

  it('cai para o código em maiúsculas quando não conhece', () => {
    expect(languageLabel('zz')).toBe('ZZ');
  });
});
