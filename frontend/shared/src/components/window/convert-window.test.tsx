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
