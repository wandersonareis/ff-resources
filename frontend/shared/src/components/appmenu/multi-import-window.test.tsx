import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { GameApi } from '../../api/GameApi';
import type {
  MultiImportPreview,
  MultiImportResult,
  MultiImportSelection,
} from '../../api/multiImport';
import { setCurrentApi } from '../../api/registry';
import { MultiImportWindowContent } from './multi-import-window';

afterEach(cleanup);

const basePreview: MultiImportPreview = {
  root: 'mods/translated/text',
  format: 'json',
  available_formats: [{ format: 'json', files: 1, newest_unix: 1_800_000_000 }],
  platforms: ['steam', 'ps3'],
  versions: ['part1'],
  platform_options: ['steam', 'ps3', 'x360'],
  version_options: ['part1', 'part2'],
  availability: [
    { platform: 'steam', version: 'part1', rows: 2, units: 1 },
    { platform: 'ps3', version: 'part1', rows: 2, units: 1 },
  ],
  scopes: [
    { platform: 'steam', version: 'part1', applied: 1, changed: 2 },
    { platform: 'ps3', version: 'part1', applied: 1, changed: 2 },
  ],
  warnings: [],
  errors: [],
};

const importResult: MultiImportResult = {
  root: basePreview.root,
  format: 'json',
  platforms: ['steam'],
  versions: ['part1'],
  scopes: [{ platform: 'steam', version: 'part1', applied: 1, changed: 2 }],
  applied: 1,
  changed: 2,
  warnings: [],
  errors: [],
};

function fakeApi() {
  const previewImportMulti = vi.fn(async (sel: MultiImportSelection) => {
    if (sel.format && (sel.platforms ?? []).length > 0) {
      return {
        ...basePreview,
        scopes: basePreview.scopes.filter((s) => (sel.platforms ?? []).includes(s.platform)),
      };
    }
    return basePreview;
  });
  const importMulti = vi.fn(async (_sel: MultiImportSelection) => importResult);
  const api = {
    previewImportMulti,
    importMulti,
    closeWindow: vi.fn(async () => {}),
  } as unknown as GameApi;
  return { api, previewImportMulti, importMulti };
}

describe('MultiImportWindowContent', () => {
  it('ativa as plataformas/versões detectadas, desativa as ausentes e mostra o aviso vermelho', async () => {
    const { api } = fakeApi();
    setCurrentApi(api);
    render(<MultiImportWindowContent />);

    const steam = await screen.findByRole('button', { name: 'Steam' });
    expect(steam.getAttribute('aria-pressed')).toBe('true');
    const ps3 = screen.getByRole('button', { name: 'PS3' });
    expect(ps3.getAttribute('aria-pressed')).toBe('true');
    const x360 = screen.getByRole('button', { name: 'Xbox 360' }) as HTMLButtonElement;
    expect(x360.disabled).toBe(true);
    const part1 = screen.getByRole('button', { name: 'FFXIII' });
    expect(part1.getAttribute('aria-pressed')).toBe('true');
    const part2 = screen.getByRole('button', { name: 'FFXIII-2' }) as HTMLButtonElement;
    expect(part2.disabled).toBe(true);
    expect(screen.getByText(/sobrescritos sem aviso/i)).toBeTruthy();
  });

  it('mostra loading durante a leitura e só exibe o aviso vermelho com artefatos válidos', async () => {
    let resolvePreview!: (p: MultiImportPreview) => void;
    const previewImportMulti = vi.fn(
      () =>
        new Promise<MultiImportPreview>((resolve) => {
          resolvePreview = resolve;
        }),
    );
    const api = {
      previewImportMulti,
      importMulti: vi.fn(),
      closeWindow: vi.fn(async () => {}),
    } as unknown as GameApi;
    setCurrentApi(api);
    render(<MultiImportWindowContent />);

    expect(screen.getByTestId('import-multi-loading')).toBeTruthy();
    expect(screen.queryByText(/sobrescritos sem aviso/i)).toBeNull();

    await act(async () => {
      resolvePreview({
        ...basePreview,
        available_formats: [],
        platforms: [],
        versions: [],
        availability: [],
        scopes: [],
      });
    });

    expect(screen.queryByTestId('import-multi-loading')).toBeNull();
    expect(screen.getByText(/Nenhum artefato de texto multi-escopo/i)).toBeTruthy();
    expect(screen.queryByText(/sobrescritos sem aviso/i)).toBeNull();
  });

  it('importa com a seleção depois de desligar a plataforma', async () => {
    const { api, importMulti } = fakeApi();
    setCurrentApi(api);
    render(<MultiImportWindowContent />);

    await screen.findByRole('button', { name: 'Steam' });
    fireEvent.click(screen.getByRole('button', { name: 'PS3' }));

    const importBtn = screen.getByRole('button', { name: 'Importar' }) as HTMLButtonElement;
    await waitFor(() => expect(importBtn.disabled).toBe(false));
    fireEvent.click(importBtn);

    await waitFor(() => expect(importMulti).toHaveBeenCalledTimes(1));
    expect(importMulti.mock.calls[0][0]).toEqual({
      format: 'json',
      platforms: ['steam'],
      versions: ['part1'],
    });
    expect(await screen.findByTestId('import-multi-result')).toBeTruthy();
  });
});
