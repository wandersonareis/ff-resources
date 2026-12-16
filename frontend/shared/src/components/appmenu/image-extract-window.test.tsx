import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type { GameApi } from '../../api/GameApi';
import { setCurrentApi } from '../../api/registry';
import { ImageExtractWindowContent } from './image-extract-window';

const listing = {
  sourcePath: 'C:\\jogo\\data\\veffs.us.win32.xfv',
  destDir: 'C:\\jogo\\data',
  ignoredRecords: 0,
  totalRecords: 1,
  items: [{ id: 'ref-a', name: 'a.vtex', size: 10, destBase: 'C:\\jogo\\data\\a.vtex' }],
};

function fakeApi(): GameApi {
  return {
    selectPointedImages: vi.fn(async () => ['C:\\jogo\\data\\veffs.us.win32.xfv']),
    listPointedImages: vi.fn(async () => listing),
    previewPointedImage: vi.fn(async () => ({
      pngData: 'data:image/png;base64,x',
      width: 4,
      height: 4,
    })),
    pointedTargetsExist: vi.fn(async () => [false]),
    extractPointedImages: vi.fn(async () => ({ done: [], failed: [], total: 0 })),
    // Fake parcial: só os métodos que a tela usa — o cast passa por unknown
    // porque o GameApi tem dezenas de membros obrigatórios de outros fluxos.
  } as unknown as GameApi;
}

/**
 * A barra de topo reserva o espaço do arquivo desde antes da seleção: o input
 * readonly é sempre renderizado (entre "Selecionar…" e o seletor de formato),
 * então escolher arquivo só preenche o valor — o mesmo nó do DOM permanece e
 * os botões de formato não deslocam.
 */
describe('ImageExtractWindowContent — campo do arquivo selecionado', () => {
  it('input readonly reserva espaço antes da seleção e recebe o caminho depois, sem trocar de nó', async () => {
    setCurrentApi(fakeApi());
    render(<ImageExtractWindowContent />);

    const input = screen.getByRole('textbox', { name: 'Arquivo selecionado' });
    expect(input).toHaveAttribute('readonly');
    expect(input).toHaveValue('');
    expect(input).toHaveAttribute('placeholder', 'Nenhum arquivo selecionado');
    // O seletor de formato já convive com o espaço reservado (antes de haver arquivo).
    expect(screen.getByRole('button', { name: 'PNG' })).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: /Selecionar/ }));

    await waitFor(() => expect(input).toHaveValue(listing.sourcePath));
    // Mesmo nó do DOM: nada é inserido/removido na barra, logo nada deslocada.
    expect(screen.getByRole('textbox', { name: 'Arquivo selecionado' })).toBe(input);
    expect(input).toHaveAttribute('readonly');
  });
});
