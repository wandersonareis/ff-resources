import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { GameApi } from '../../api/GameApi';
import { setCurrentApi } from '../../api/registry';
import { ConvertWindowContent } from './convert-window';

function fakeApi(overrides: Partial<GameApi> = {}): GameApi {
  return {
    selectArtifactFiles: vi.fn(async () => [] as string[]),
    platformChoices: vi.fn(async () => ({ current: 'steam', options: ['steam'] })),
    ...overrides,
  } as GameApi;
}

describe('ConvertWindowContent — escolha de arquivos', () => {
  beforeEach(() => {
    localStorage.clear();
  });

  it('cancelar com lista vazia não muda a seleção', async () => {
    const api = fakeApi({
      selectArtifactFiles: vi.fn(async () => [] as string[]),
    });
    setCurrentApi(api);
    render(<ConvertWindowContent />);

    fireEvent.click(screen.getByRole('button', { name: 'Escolher…' }));

    await waitFor(() => expect(api.selectArtifactFiles).toHaveBeenCalled());
    expect(screen.queryByText('a.json')).toBeNull();
    expect(screen.getByRole('button', { name: 'Escolher…' })).not.toBeDisabled();
  });

  // O binding pode RESOLVER null no cancelamento (Go nil → JSON null): o
  // .catch(() => []) não pega null (não é rejection) e o .length estouraria
  // TypeError — rejection não tratada (bug visto no log do run:server).
  it('cancelar com null do binding não quebra o pickFiles', async () => {
    const api = fakeApi({
      selectArtifactFiles: vi.fn(async () => null as unknown as string[]),
    });
    setCurrentApi(api);
    render(<ConvertWindowContent />);

    fireEvent.click(screen.getByRole('button', { name: 'Escolher…' }));

    await waitFor(() => expect(api.selectArtifactFiles).toHaveBeenCalled());
    // Sem erro na tela e o botão continua utilizável (nada preso/broken).
    expect(screen.queryByRole('alert')).toBeNull();
    expect(screen.getByRole('button', { name: 'Escolher…' })).not.toBeDisabled();
  });

  it('escolher arquivos adiciona à seleção', async () => {
    const api = fakeApi({
      selectArtifactFiles: vi.fn(async () => ['/work/a.json']),
    });
    setCurrentApi(api);
    render(<ConvertWindowContent />);

    fireEvent.click(screen.getByRole('button', { name: 'Escolher…' }));

    await waitFor(() => expect(screen.getByText('a.json')).toBeTruthy());
  });
});

describe('ConvertWindowContent — versões do artefato', () => {
  beforeEach(() => {
    localStorage.clear();
  });

  const item = (overrides: Record<string, unknown> = {}) => ({
    input: 'C:\\work\\events_all_localizations_US_BR_steam.json',
    output: 'C:\\work\\events_all_localizations_US_BR_steam.json',
    from_format: 'json',
    from_version: 3,
    to_format: 'json',
    status: 'ready',
    entries: 1,
    rows: 2,
    languages: ['us'],
    warnings: [],
    overwritten: true,
    ...overrides,
  });

  it('distingue a origem legada e marca o upgrade no lugar para v4', async () => {
    const api = fakeApi({
      selectArtifactFiles: vi.fn(async () => [
        'C:\\work\\events_all_localizations_US_BR_steam.json',
      ]),
      previewConvertBatch: vi.fn(async () => ({ target_format: 'json', items: [item()] })),
    });
    setCurrentApi(api);
    render(<ConvertWindowContent />);

    fireEvent.click(screen.getByRole('button', { name: 'Escolher…' }));

    await waitFor(() => expect(screen.getByText('JSON v3 (legado)')).toBeTruthy(), {
      timeout: 3000,
    });
    expect(screen.getByText('→ JSON v4')).toBeTruthy();
    expect(screen.getByText('upgrade no lugar')).toBeTruthy();
    expect(screen.getByText('1 legado(s) para v4')).toBeTruthy();
  });

  it('não chama de upgrade no lugar quando o destino é outro arquivo', async () => {
    const api = fakeApi({
      selectArtifactFiles: vi.fn(async () => ['C:\\work\\ev001.json']),
      previewConvertBatch: vi.fn(async () => ({
        target_format: 'csv',
        items: [
          item({ input: 'C:\\work\\ev001.json', output: 'C:\\work\\ev001.csv', from_version: 2 }),
        ],
      })),
    });
    setCurrentApi(api);
    render(<ConvertWindowContent />);

    fireEvent.click(screen.getByRole('button', { name: 'Escolher…' }));

    await waitFor(() => expect(screen.getByText('JSON v2 (legado)')).toBeTruthy(), {
      timeout: 3000,
    });
    expect(screen.queryByText('upgrade no lugar')).toBeNull();
  });

  it('mostra a origem v4 sem o marcador de legado', async () => {
    const api = fakeApi({
      selectArtifactFiles: vi.fn(async () => ['C:\\work\\ev001.json']),
      previewConvertBatch: vi.fn(async () => ({
        target_format: 'csv',
        items: [
          item({
            input: 'C:\\work\\ev001.json',
            output: 'C:\\work\\ev001.csv',
            from_version: 4,
            to_format: 'csv',
          }),
        ],
      })),
    });
    setCurrentApi(api);
    render(<ConvertWindowContent />);

    fireEvent.click(screen.getByRole('button', { name: 'Escolher…' }));

    await waitFor(() => expect(screen.getByText('JSON v4')).toBeTruthy(), { timeout: 3000 });
    expect(screen.queryByText('1 legado(s) para v4')).toBeNull();
  });
});
