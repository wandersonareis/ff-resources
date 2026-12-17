import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type { GameApi } from '../../api/GameApi';
import { setCurrentApi } from '../../api/registry';
import { dismissOperationResult, getOperationResult } from '../../app/operation-result-store';
import { ImageImportWindowContent } from './image-import-window';

const listing = {
  sourcePath: 'C:\\jogo\\data\\veffs.us.win32.xfv',
  destDir: 'C:\\jogo\\data',
  ignoredRecords: 0,
  totalRecords: 1,
  items: [
    {
      id: 'ref-a',
      name: 'a.dds',
      size: 10,
      destBase: 'C:\\jogo\\data\\a',
      format: 'DXT5',
      width: 256,
      height: 256,
    },
  ],
};

function fakeApi(overrides: Partial<GameApi> = {}): GameApi {
  return {
    selectImportBinaries: vi.fn(async () => ['C:\\jogo\\data\\veffs.us.win32.xfv']),
    listPointedImages: vi.fn(async () => listing),
    previewPointedImage: vi.fn(async () => ({
      pngData: 'data:image/png;base64,x',
      width: 256,
      height: 256,
      format: 'DXT5',
    })),
    selectImportDDS: vi.fn(async () => 'C:\\jogo\\editado.dds'),
    selectImportDDSFiles: vi.fn(async () => [] as string[]),
    previewImageFile: vi.fn(async () => ({
      pngData: 'data:image/png;base64,y',
      width: 256,
      height: 256,
      format: 'DXT5',
    })),
    pointedImageIdentical: vi.fn(async () => false),
    importPointedImages: vi.fn(async () => ({
      done: ['C:\\jogo\\data\\imported\\veffs.us.win32.xfv'],
      failed: [],
      total: 1,
    })),
    // Fake parcial: só os métodos que a tela usa — o cast passa por unknown
    // porque o GameApi tem dezenas de membros obrigatórios de outros fluxos.
    ...overrides,
  } as unknown as GameApi;
}

async function apontar() {
  fireEvent.click(screen.getByRole('button', { name: 'Selecionar…' }));
  await waitFor(() => expect(screen.getByText(/imagem\(ns\)/)).toBeTruthy());
  await waitFor(() => expect(screen.getByAltText('a.dds')).toBeTruthy());
}

describe('ImageImportWindowContent', () => {
  it('sem arquivo apontado: estado vazio e importação desabilitada', () => {
    setCurrentApi(fakeApi());
    render(<ImageImportWindowContent />);

    expect(screen.getByText('Nenhum arquivo apontado ainda')).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Importar imagens' })).toHaveProperty(
      'disabled',
      true,
    );
  });

  it('o topo não tem mais o botão único de DDS — apenas o de várias', async () => {
    setCurrentApi(fakeApi());
    render(<ImageImportWindowContent />);
    await apontar();

    expect(screen.queryByRole('button', { name: 'Selecionar DDS…' })).toBeNull();
    expect(screen.getByRole('button', { name: 'Selecionar várias…' })).toBeTruthy();
  });

  it('apontado: prévia do binário à esquerda e slot pontilhado clicável à direita', async () => {
    setCurrentApi(fakeApi());
    render(<ImageImportWindowContent />);
    await apontar();

    expect(screen.getByAltText('a.dds')).toBeTruthy();
    expect(screen.getByText('Nenhum DDS selecionado')).toBeTruthy();
    expect(screen.getByText(/0 com par/)).toBeTruthy();
    // Os dois boxes de prévia ficam lado a lado (50% cada) e quebram a linha
    // em telas estreitas: o grid é 1 coluna abaixo de lg e 2 colunas acima.
    const grid = screen.getByAltText('a.dds').closest('[class*="lg:grid-cols-2"]');
    expect(grid).toBeTruthy();
    expect(grid?.className).toContain('grid-cols-1');
    // Linhas em fração FIXA do espaço (empilhadas iguais / lado a lado):
    // abrir o diálogo ou trocar de estado não redimensiona os boxes.
    expect(grid?.className).toContain('grid-rows-2');
    expect(grid?.className).toContain('lg:grid-rows-1');
    // O slot que espera o DDS é botão (borda pontilhada) e abre o diálogo.
    const slot = screen.getByRole('button', {
      name: /Nenhum DDS selecionado para esta imagem/,
    });
    expect(slot.className).toContain('border-dashed');
    fireEvent.click(slot);
    await waitFor(() => expect(screen.getByAltText('editado.dds')).toBeTruthy());
    expect(screen.getByText('par encontrado')).toBeTruthy();
  });

  it('avulso pelo slot do preview: DDS que serve vira par, destaca em azul e permite trocar', async () => {
    setCurrentApi(fakeApi());
    render(<ImageImportWindowContent />);
    await apontar();

    fireEvent.click(
      screen.getByRole('button', { name: /Nenhum DDS selecionado para esta imagem/ }),
    );

    await waitFor(() => expect(screen.getByAltText('editado.dds')).toBeTruthy());
    expect(screen.getByText('par encontrado')).toBeTruthy();
    const row = screen.getByText('a.dds').closest('li');
    expect(row?.className).toContain('bg-primary/20');
    // Mudança permitida a qualquer momento: trocar o DDS da imagem selecionada.
    expect(screen.getByRole('button', { name: 'Trocar DDS desta imagem' })).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: 'Importar imagem' }));
    await waitFor(() => expect(getOperationResult()?.kind).toBe('import'));
    expect(getOperationResult()?.tone).toBe('success');
    dismissOperationResult();
  });

  it('avulso: DDS que NÃO serve abre o modal de rejeição e nada fica pendente', async () => {
    setCurrentApi(
      fakeApi({
        previewImageFile: vi.fn(async () => ({
          pngData: 'data:image/png;base64,y',
          width: 128,
          height: 128,
          format: 'DXT1',
        })),
      }),
    );
    render(<ImageImportWindowContent />);
    await apontar();

    fireEvent.click(
      screen.getByRole('button', { name: /Nenhum DDS selecionado para esta imagem/ }),
    );

    await waitFor(() => expect(screen.getByText('DDS rejeitado')).toBeTruthy());
    expect(screen.getByText(/formato/)).toBeTruthy();
    expect(screen.getByText('Nenhum DDS selecionado')).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: 'Entendi' }));
    await waitFor(() => expect(screen.queryByText('DDS rejeitado')).toBeNull());
  });

  it('conteúdo idêntico: só o badge avisa (sem banner) e o importar fica desligado', async () => {
    setCurrentApi(fakeApi({ pointedImageIdentical: vi.fn(async () => true) }));
    render(<ImageImportWindowContent />);
    await apontar();

    fireEvent.click(
      screen.getByRole('button', { name: /Nenhum DDS selecionado para esta imagem/ }),
    );

    // O badge no box do DDS é a única leitura de "idêntico" — sem banner.
    await waitFor(() => expect(screen.getByText('conteúdo idêntico')).toBeTruthy());
    expect(screen.queryByText(/DDS com conteúdo idêntico ao binário/)).toBeNull();
    expect(screen.getByRole('button', { name: 'Importar imagens' })).toHaveProperty(
      'disabled',
      true,
    );
  });

  it('lote: importa os pares emparelhados', async () => {
    const importPointedImages = vi.fn(async () => ({
      done: ['C:\\jogo\\data\\imported\\veffs.us.win32.xfv'],
      failed: [],
      total: 1,
    }));
    setCurrentApi(
      fakeApi({
        // O lote exige nome+formato+dimensões: o DDS casado com a.dds
        // (DXT5 256×256) precisa do MESMO stem.
        selectImportDDSFiles: vi.fn(async () => ['C:\\jogo\\a.dds']),
        importPointedImages,
      }),
    );
    render(<ImageImportWindowContent />);
    await apontar();

    fireEvent.click(screen.getByRole('button', { name: 'Selecionar várias…' }));

    await waitFor(() => expect(screen.getByText(/1 par\(es\) · 0 sem par/)).toBeTruthy());
    fireEvent.click(screen.getByRole('button', { name: 'Importar 1 par(es)' }));

    await waitFor(() =>
      expect(importPointedImages).toHaveBeenCalledWith([
        { itemId: 'ref-a', ddsPath: 'C:\\jogo\\a.dds' },
      ]),
    );
    await waitFor(() => expect(getOperationResult()?.kind).toBe('import'));
    dismissOperationResult();
  });
});
