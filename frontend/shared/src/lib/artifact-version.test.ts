import { describe, expect, it } from 'vitest';
import {
  ARTIFACT_VERSION_CURRENT,
  artifactVersion,
  artifactVersionLabel,
  artifactVersionLabelOrUnknown,
  isLegacyArtifactVersion,
} from './artifact-version';

describe('artifact-version', () => {
  it('a gramática atual é a v4 (gtk1)', () => {
    expect(ARTIFACT_VERSION_CURRENT).toBe(4);
  });

  it('ausente/0 vira a legada sem declaração (v1)', () => {
    expect(artifactVersion(undefined)).toBe(1);
    expect(artifactVersion(null)).toBe(1);
    expect(artifactVersion(0)).toBe(1);
    expect(artifactVersion(3)).toBe(3);
  });

  it('v1–v3 são legado; v4 é a atual', () => {
    for (const v of [undefined, 0, 1, 2, 3]) expect(isLegacyArtifactVersion(v)).toBe(true);
    expect(isLegacyArtifactVersion(4)).toBe(false);
    expect(isLegacyArtifactVersion(5)).toBe(false);
  });

  it('o rótulo marca o legado e mantém o v4 limpo', () => {
    expect(artifactVersionLabel(undefined)).toBe('v1 (legado)');
    expect(artifactVersionLabel(2)).toBe('v2 (legado)');
    expect(artifactVersionLabel(3)).toBe('v3 (legado)');
    expect(artifactVersionLabel(4)).toBe('v4');
  });

  it('0 em item de plano é versão desconhecida, não v1', () => {
    expect(artifactVersionLabelOrUnknown(0)).toBe('versão desconhecida');
    expect(artifactVersionLabelOrUnknown(undefined)).toBe('versão desconhecida');
    expect(artifactVersionLabelOrUnknown(3)).toBe('v3 (legado)');
    expect(artifactVersionLabelOrUnknown(4)).toBe('v4');
  });
});
