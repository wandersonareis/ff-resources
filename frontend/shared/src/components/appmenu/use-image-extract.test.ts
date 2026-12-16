import { act, renderHook, waitFor } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type { GameApi } from '../../api/GameApi';
import { setCurrentApi } from '../../api/registry';
import { dismissOperationResult, getOperationResult } from '../../app/operation-result-store';
import { useImageExtract } from './use-image-extract';

const listing = {
  sourcePath: '/work/veffs.us.win32.xfv',
  destDir: '/work/veffs.us.win32',
  ignoredRecords: 3,
  totalRecords: 5,
  items: [
    { id: 'ref-a', name: 'a.vtex', size: 10, destBase: '/work/veffs.us.win32/a.vtex' },
    { id: 'ref-b', name: 'b.vtex', size: 20, destBase: '/work/veffs.us.win32/b.vtex' },
  ],
};

function fakeApi(overrides: Partial<GameApi> = {}): GameApi {
  return {
    selectPointedImages: vi.fn(async () => ['/work/veffs.us.win32.xfv']),
    listPointedImages: vi.fn(async () => listing),
    previewPointedImage: vi.fn(async () => ({
      pngData: 'data:image/png;base64,x',
      width: 4,
      height: 4,
      format: 'DXT1',
    })),
    pointedTargetsExist: vi.fn(async () => [true, false]),
    extractPointedImages: vi.fn(async () => ({
      done: ['/work/veffs.us.win32/a.vtex.dds'],
      failed: [],
      total: 1,
    })),
    ...overrides,
  } as GameApi;
}

describe('useImageExtract', () => {
  it('aponta, lista com tudo selecionado e carrega a prévia do primeiro item', async () => {
    setCurrentApi(fakeApi());
    const { result } = renderHook(() => useImageExtract());

    await act(async () => {
      await result.current.pick();
    });

    expect(result.current.items).toHaveLength(2);
    expect(result.current.selected.size).toBe(2);
    expect(result.current.activeId).toBe('ref-a');
    await waitFor(() => expect(result.current.preview?.pngData).toContain('data:image/png'));
  });

  it('colisão abre o modal tudo-ou-nada e só extrai após confirmar', async () => {
    const extract = vi.fn(async () => ({
      done: ['/work/veffs.us.win32/a.vtex.dds'],
      failed: [],
      total: 1,
    }));
    const api = fakeApi({ extractPointedImages: extract });
    setCurrentApi(api);
    const { result } = renderHook(() => useImageExtract());

    await act(async () => {
      await result.current.pick();
    });
    // Desmarca o b: só o a (com destino existente) vai para a extração.
    act(() => result.current.toggle('ref-b'));
    await act(async () => {
      await result.current.onExtractClick();
    });

    expect(result.current.collisionTargets).toEqual(['/work/veffs.us.win32/a.vtex.dds']);
    expect(extract).not.toHaveBeenCalled();

    await act(async () => {
      result.current.confirmCollision();
    });
    await waitFor(() => expect(getOperationResult()?.kind).toBe('extract'));
    expect(getOperationResult()?.destination).toBe('/work/veffs.us.win32');
    expect(getOperationResult()?.summary).toContain('1 arquivo(s) extraído(s)');
    expect(extract).toHaveBeenCalledWith(['ref-a'], 'dds', true);
    dismissOperationResult();
  });

  it('cancelar o seletor (lista vazia) volta ao idle sem preso em picking', async () => {
    setCurrentApi(
      fakeApi({
        selectPointedImages: vi.fn(async () => [] as string[]),
      }),
    );
    const { result } = renderHook(() => useImageExtract());

    await act(async () => {
      await result.current.pick();
    });

    expect(result.current.status).toBe('idle');
    expect(result.current.busy).toBe(false);
    expect(result.current.listing).toBeNull();
  });

  it('cancelar o seletor com null no binding (resolve null) também volta ao idle', async () => {
    setCurrentApi(
      fakeApi({
        // Bindings podem resolver null (Go nil → JSON null) no cancelamento;
        // o hook não pode ficar em picking para sempre.
        selectPointedImages: vi.fn(async () => null as unknown as string[]),
      }),
    );
    const { result } = renderHook(() => useImageExtract());

    await act(async () => {
      await result.current.pick();
    });

    expect(result.current.status).toBe('idle');
    expect(result.current.busy).toBe(false);
  });

  it('erro explícito da listagem (par ausente) vai para o estado de erro', async () => {
    setCurrentApi(
      fakeApi({
        listPointedImages: vi.fn(async () => {
          throw new Error('payload do container não encontrado: /work/veffs.us.win32.imgb');
        }),
      }),
    );
    const { result } = renderHook(() => useImageExtract());

    await act(async () => {
      await result.current.pick();
    });

    expect(result.current.error).toContain('payload do container não encontrado');
    expect(result.current.items).toHaveLength(0);
    expect(result.current.status).toBe('idle');
  });
});
