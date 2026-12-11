import { beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('@/bindings/ffresources/apps/ffx/backend/service/configservice', () => ({
  GetConfigSnapshot: vi.fn(),
  SetEnableMods: vi.fn(),
  SetExportsLocation: vi.fn(),
  SetGameExeLocation: vi.fn(),
  SetGameLocation: vi.fn(),
  SetModsLocation: vi.fn(),
  SetPlatform: vi.fn(),
  SetTranslateLocation: vi.fn(),
}));
vi.mock('@/lib/ffx/toast-logged', () => ({
  loggedToast: { error: vi.fn(), info: vi.fn(), success: vi.fn() },
}));
vi.mock('./vbf', () => ({ invalidateVbfCache: vi.fn() }));

import { applyConfigSnapshot, onSourceChanged } from './config-store';

const base = {
  game_files_location: 'C:/app/data/steam',
  steam_game_files_location: 'C:/app/data/steam',
  ps3_game_files_location: '',
  ps4_game_files_location: '',
  nsw_game_files_location: '',
  mods_location: 'C:/app/data/mods',
  translate_location: 'C:/app/data/mods/translated',
  exports_location: 'C:/app/data/mods/exports',
  game_exe_location: '',
  enable_mods: true,
  game_version: 'ffx',
  platform: 'steam',
  psarc_active: false,
  psarc_path: '',
  psarc_parts: 0,
  psarc_entries: 0,
};

describe('config-store source change', () => {
  beforeEach(() => {
    applyConfigSnapshot(base, false);
  });

  it('dispara onSourceChanged só no eco quando plataforma/caminho muda', () => {
    const listener = vi.fn();
    const off = onSourceChanged(listener);

    applyConfigSnapshot({ ...base, platform: 'ps3', game_files_location: 'D:/PS3/USRDIR' }, true);
    expect(listener).toHaveBeenCalledTimes(1);

    // Mesma fonte de novo: não recarrega.
    applyConfigSnapshot({ ...base, platform: 'ps3', game_files_location: 'D:/PS3/USRDIR' }, true);
    expect(listener).toHaveBeenCalledTimes(1);

    // Carga inicial/otimista (fromEvent=false) não dispara.
    applyConfigSnapshot(
      { ...base, platform: 'steam', game_files_location: base.game_files_location },
      false,
    );
    expect(listener).toHaveBeenCalledTimes(1);

    off();
  });
});
