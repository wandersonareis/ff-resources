import { describe, expect, it } from 'vitest';
import { languageLabel, languageOptionLabel } from './language-labels';

describe('languageLabel', () => {
  it('resolve os códigos do backend para português', () => {
    expect(languageLabel('us')).toBe('Inglês');
    expect(languageLabel('JP')).toBe('Japonês');
    expect(languageLabel('ck')).toBe('Tcheco');
  });

  it('cai para o código em maiúsculas quando não conhece', () => {
    expect(languageLabel('zz')).toBe('ZZ');
  });

  it('monta o rótulo do seletor com nome e sigla', () => {
    expect(languageOptionLabel('us')).toBe('Inglês us');
    expect(languageOptionLabel('gr')).toBe('Alemão gr');
  });
});
