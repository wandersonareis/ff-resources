import { describe, expect, it } from 'vitest';
import type { ContentCapabilities } from '@/bindings/ffresources/apps/ffx/backend/service/models';
import { dataGroupLabel, showsDataGroup } from './groups';

function caps(patch: Partial<ContentCapabilities>): ContentCapabilities {
  return {
    format: 'psarc',
    label: 'Conteúdo do PSARC',
    read_only: true,
    can_extract: false,
    can_apply: true,
    can_repack: true,
    has_local_data: false,
    ...patch,
  } as ContentCapabilities;
}

describe('dataGroupLabel', () => {
  it('restaura o nome de data/ com a plataforma', () => {
    expect(dataGroupLabel('steam')).toBe('Arquivos de data/steam');
    expect(dataGroupLabel('ps3')).toBe('Arquivos de data/ps3');
    expect(dataGroupLabel('ps4')).toBe('Arquivos de data/ps4');
  });
});

describe('showsDataGroup', () => {
  it('esconde enquanto as capacidades não chegaram', () => {
    expect(showsDataGroup(null)).toBe(false);
  });

  it('esconde quando o workspace local não tem binários', () => {
    expect(showsDataGroup(caps({ has_local_data: false }))).toBe(false);
  });

  it('mostra quando o workspace local tem binários, independente do formato', () => {
    expect(showsDataGroup(caps({ has_local_data: true }))).toBe(true);
    expect(showsDataGroup(caps({ format: 'vbf', has_local_data: true }))).toBe(true);
  });
});
