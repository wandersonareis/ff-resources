import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { GameApi } from '../../api/GameApi';
import { setCurrentApi } from '../../api/registry';
import { SplitJoinWindowContent } from './splitjoin-window';

function fakeApi(overrides: Partial<GameApi> = {}): GameApi {
  return {
    selectArtifactFiles: vi.fn(async () => [] as string[]),
    ...overrides,
  } as GameApi;
}

const INPUT = 'C:\\work\\events_all_localizations_US_BR_steam.json';

describe('SplitJoinWindowContent — versões do artefato', () => {
  beforeEach(() => {
    localStorage.clear();
  });

  it('marca a origem legada no separar e mostra o destino v4', async () => {
    const api = fakeApi({
      selectArtifactFiles: vi.fn(async () => [INPUT]),
      previewSplitArtifacts: vi.fn(async () => ({
        items: [
          {
            input: INPUT,
            output_dir: 'C:\\work\\events_all_localizations_US_BR_steam',
            from_format: 'json',
            from_version: 3,
            to_version: 4,
            status: 'ready',
            entries: 2,
            rows: 10,
            outputs: [
              {
                entry_id: 'ev001',
                path: 'C:\\work\\events_all_localizations_US_BR_steam\\ev001.json',
                rows: 5,
                status: 'ready',
              },
            ],
            warnings: [],
          },
        ],
      })),
      splitArtifacts: vi.fn(async () => ({ items: [] })),
    });
    setCurrentApi(api);
    render(<SplitJoinWindowContent />);

    fireEvent.click(screen.getByRole('button', { name: 'Escolher…' }));

    await waitFor(() => expect(screen.getByText('JSON v3 (legado) → v4')).toBeTruthy(), {
      timeout: 3000,
    });
    expect(screen.getByLabelText('Atualizar para a versão mais recente (v4 · gtk1)')).toBeTruthy();
  });

  it('lista as versões de entrada legadas na união', async () => {
    const other = 'C:\\work\\events_all_localizations_US_BR_ps3.json';
    const api = fakeApi({
      selectArtifactFiles: vi.fn(async () => [INPUT, other]),
      previewJoinArtifacts: vi.fn(async () => ({
        output: 'C:\\work\\events_all.json',
        format: 'json',
        from_versions: [2, 3],
        to_version: 4,
        status: 'ready',
        entries: 2,
        rows: 10,
        inputs: [
          {
            input: INPUT,
            from_format: 'json',
            from_version: 2,
            status: 'ready',
            entries: 1,
            rows: 5,
          },
          {
            input: other,
            from_format: 'json',
            from_version: 3,
            status: 'ready',
            entries: 1,
            rows: 5,
          },
        ],
        warnings: [],
      })),
      joinArtifacts: vi.fn(async () => ({
        output: '',
        format: 'json',
        to_version: 4,
        status: 'ready',
        entries: 0,
        rows: 0,
        inputs: [],
        warnings: [],
      })),
    });
    setCurrentApi(api);
    render(<SplitJoinWindowContent initialOperation="join" />);

    fireEvent.click(screen.getByRole('button', { name: 'Escolher…' }));

    await waitFor(
      () => expect(screen.getByText(/v2 \(legado\), v3 \(legado\) → v4/)).toBeTruthy(),
      { timeout: 3000 },
    );
  });
});
