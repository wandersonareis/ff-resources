import { act, renderHook, waitFor } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type { GameApi } from '../../api/GameApi';
import { setCurrentApi } from '../../api/registry';
import { dismissOperationResult, getOperationResult } from '../../app/operation-result-store';
import { ddsMatchesItem, imageStem, useImageImport } from './use-image-import';

const listing = {
  sourcePath: '/work/veffs.us.win32.xfv',
  destDir: '/work/veffs.us.win32',
  ignoredRecords: 0,
  totalRecords: 2,
  items: [
    {
      id: 'ref-a',
      name: 'a.dds',
      size: 10,
      destBase: '/work/veffs.us.win32/a',
      format: 'DXT5',
      width: 256,
      height: 256,
    },
    {
      id: 'ref-b',
      name: 'b.dds',
      size: 20,
      destBase: '/work/veffs.us.win32/b',
      format: 'DXT1',
      width: 128,
      height: 128,
    },
  ],
};

const dds256 = { pngData: 'data:image/png;base64,y', width: 256, height: 256, format: 'DXT5' };
const dds128 = { pngData: 'data:image/png;base64,z', width: 128, height: 128, format: 'DXT1' };
const dds64 = { pngData: 'data:image/png;base64,w', width: 64, height: 64, format: 'DXT1' };

function fakeApi(overrides: Partial<GameApi> = {}): GameApi {
  return {
    selectImportBinaries: vi.fn(async () => ['/work/veffs.us.win32.xfv']),
    listPointedImages: vi.fn(async () => listing),
    previewPointedImage: vi.fn(async () => ({
      pngData: 'data:image/png;base64,x',
      width: 256,
      height: 256,
      format: 'DXT5',
    })),
    selectImportDDS: vi.fn(async () => '/work/a.dds'),
    selectImportDDSFiles: vi.fn(async () => [] as string[]),
    previewImageFile: vi.fn(async () => dds256),
    pointedImageIdentical: vi.fn(async () => false),
    importPointedImages: vi.fn(async () => ({
      done: ['/work/imported/veffs.us.win32.xfv', '/work/imported/veffs.us.win32.imgb'],
      failed: [],
      total: 1,
    })),
    ...overrides,
  } as GameApi;
}

async function pointed(result: { current: ReturnType<typeof useImageImport> }) {
  await act(async () => {
    await result.current.pick();
  });
  await waitFor(() => expect(result.current.preview?.pngData).toContain('data:image/png'));
}

describe('imageStem', () => {
  it('remove extensões de imagem/conteiner (repetidas) e espaços', () => {
    expect(imageStem('help10.dds')).toBe('help10');
    expect(imageStem('help10.dds.phyre')).toBe('help10');
    expect(imageStem('veffs.us.win32.xfv')).toBe('veffs.us.win32');
    expect(imageStem('  tex.png  ')).toBe('tex');
    expect(imageStem('a.dds.dds')).toBe('a');
    expect(imageStem('a.dds.ddds')).toBe('a.dds.ddds');
  });
});

describe('ddsMatchesItem', () => {
  const item = listing.items[0];

  it('avulso (byName=false): formato+dimensões bastam, o nome é dispensado', () => {
    const ok = ddsMatchesItem({ name: 'qualquer-nome.dds', ...dds256 }, item, false);
    expect(ok.ok).toBe(true);
    expect(ok.reasons).toEqual([]);
  });

  it('lote (byName=true): nome também precisa casar (por stem)', () => {
    const ok = ddsMatchesItem({ name: 'a.dds', ...dds256 }, item, true);
    const bad = ddsMatchesItem({ name: 'zzz.dds', ...dds256 }, item, true);
    expect(ok.ok).toBe(true);
    expect(bad.ok).toBe(false);
    expect(bad.reasons.join(' ')).toContain('nome');
  });

  it('formato ou dimensões divergentes viram motivos legíveis', () => {
    const fmt = ddsMatchesItem({ name: 'a.dds', ...dds128 }, item, false);
    expect(fmt.ok).toBe(false);
    expect(fmt.reasons.join(' ')).toContain('formato');
    const dims = ddsMatchesItem(
      { name: 'a.dds', width: 64, height: 64, format: 'DXT5' },
      item,
      false,
    );
    expect(dims.ok).toBe(false);
    expect(dims.reasons.join(' ')).toContain('dimensões');
  });

  it('metadados ausentes impedem o par (sem retrato não há encaixe garantido)', () => {
    const noItem = ddsMatchesItem(
      { name: 'a.dds', ...dds256 },
      { ...item, format: undefined },
      false,
    );
    const noDds = ddsMatchesItem({ name: 'a.dds' }, item, false);
    expect(noItem.ok).toBe(false);
    expect(noDds.ok).toBe(false);
  });
});

describe('useImageImport', () => {
  it('aponta, lista e carrega a prévia do primeiro item', async () => {
    setCurrentApi(fakeApi());
    const { result } = renderHook(() => useImageImport());

    await pointed(result);

    expect(result.current.items).toHaveLength(2);
    expect(result.current.activeId).toBe('ref-a');
    expect(result.current.matchedItemIds.size).toBe(0);
  });

  it('avulso: DDS que serve vira pendência na imagem pedida e forma 1 par', async () => {
    setCurrentApi(fakeApi());
    const { result } = renderHook(() => useImageImport());
    await pointed(result);

    await act(async () => {
      await result.current.pickDDSFor('ref-a');
    });

    expect(result.current.rejection).toBeNull();
    expect(result.current.ddsSingle?.itemId).toBe('ref-a');
    expect(result.current.matchedItemIds.has('ref-a')).toBe(true);
    expect(result.current.pairs).toEqual([{ itemId: 'ref-a', ddsPath: '/work/a.dds' }]);
    expect(result.current.activeDds?.name).toBe('a.dds');
  });

  it('avulso: o ícone de uma imagem NÃO selecionada a torna a selecionada', async () => {
    setCurrentApi(
      fakeApi({ previewImageFile: vi.fn(async () => dds128) }), // ref-b é DXT1 128×128
    );
    const { result } = renderHook(() => useImageImport());
    await pointed(result);
    expect(result.current.activeId).toBe('ref-a');

    await act(async () => {
      await result.current.pickDDSFor('ref-b');
    });

    expect(result.current.activeId).toBe('ref-b');
    expect(result.current.ddsSingle?.itemId).toBe('ref-b');
    expect(result.current.activeDds?.name).toBe('a.dds');
  });

  it('avulso: DDS que NÃO serve vira rejeição (modal) e a seleção anterior fica', async () => {
    setCurrentApi(
      fakeApi({ previewImageFile: vi.fn(async () => dds128) }), // ref-a é DXT5 256×256
    );
    const { result } = renderHook(() => useImageImport());
    await pointed(result);

    await act(async () => {
      await result.current.pickDDSFor('ref-a');
    });

    expect(result.current.ddsSingle).toBeNull();
    expect(result.current.pairs).toHaveLength(0);
    expect(result.current.rejection?.name).toBe('a.dds');
    expect(result.current.rejection?.reasons.join(' ')).toContain('formato');
    expect(result.current.activeId).toBe('ref-a');

    act(() => result.current.closeRejection());
    expect(result.current.rejection).toBeNull();
  });

  it('avulso: conteúdo idêntico é aviso (não erro) e desliga o importar', async () => {
    setCurrentApi(fakeApi({ pointedImageIdentical: vi.fn(async () => true) }));
    const { result } = renderHook(() => useImageImport());
    await pointed(result);

    await act(async () => {
      await result.current.pickDDSFor('ref-a');
    });

    expect(result.current.rejection).toBeNull();
    expect(result.current.ddsSingle?.identical).toBe(true);
    expect(result.current.pairs).toHaveLength(0);
    expect(result.current.identicalBatch).toEqual([{ name: 'a.dds' }]);
    // Par idêntico não tem nada a inserir: sai do azul.
    expect(result.current.matchedItemIds.size).toBe(0);
  });

  it('avulso: cancelar o seletor de DDS volta ao idle sem pendência', async () => {
    setCurrentApi(fakeApi({ selectImportDDS: vi.fn(async () => '') }));
    const { result } = renderHook(() => useImageImport());
    await pointed(result);

    await act(async () => {
      await result.current.pickDDSFor('ref-a');
    });

    expect(result.current.status).toBe('idle');
    expect(result.current.ddsSingle).toBeNull();
  });

  it('lote: casa por nome+formato+dimensões; sem par vai com motivo', async () => {
    setCurrentApi(
      fakeApi({
        selectImportDDSFiles: vi.fn(async () => ['/work/a.dds', '/work/zz.dds', '/work/b.dds']),
        previewImageFile: vi.fn(async (path: string) => {
          if (path.includes('zz')) return dds64;
          if (path.includes('/a.')) return dds256;
          return dds128;
        }),
      }),
    );
    const { result } = renderHook(() => useImageImport());
    await pointed(result);

    await act(async () => {
      await result.current.pickBatchDDS();
    });

    expect(result.current.ddsBatch).toHaveLength(3);
    expect(result.current.ddsBatch[0]).toMatchObject({ itemId: 'ref-a', reason: null });
    expect(result.current.ddsBatch[1]).toMatchObject({ itemId: null });
    expect(result.current.ddsBatch[1].reason).toContain('sem par');
    expect(result.current.ddsBatch[2]).toMatchObject({ itemId: 'ref-b', reason: null });
    expect(result.current.matchedItemIds.has('ref-a')).toBe(true);
    expect(result.current.matchedItemIds.has('ref-b')).toBe(true);
    expect(result.current.unmatchedBatch).toHaveLength(1);
    expect(result.current.pairs).toHaveLength(2);
  });

  it('lote: par idêntico sai do lote de importação e vira aviso', async () => {
    setCurrentApi(
      fakeApi({
        selectImportDDSFiles: vi.fn(async () => ['/work/a.dds', '/work/b.dds']),
        previewImageFile: vi.fn(async (path: string) => (path.includes('/a.') ? dds256 : dds128)),
        pointedImageIdentical: vi.fn(async (itemId: string) => itemId === 'ref-a'),
      }),
    );
    const { result } = renderHook(() => useImageImport());
    await pointed(result);

    await act(async () => {
      await result.current.pickBatchDDS();
    });

    expect(result.current.pairs).toEqual([{ itemId: 'ref-b', ddsPath: '/work/b.dds' }]);
    expect(result.current.identicalBatch).toEqual([{ name: 'a.dds' }]);
    expect(result.current.matchedItemIds.has('ref-a')).toBe(false);
    expect(result.current.matchedItemIds.has('ref-b')).toBe(true);
  });

  it('lote: 1:1 — dois DDS com o mesmo stem só emparelham o primeiro', async () => {
    setCurrentApi(
      fakeApi({
        selectImportDDSFiles: vi.fn(async () => ['/x/a.dds', '/y/a.dds']),
        previewImageFile: vi.fn(async () => dds256),
      }),
    );
    const { result } = renderHook(() => useImageImport());
    await pointed(result);

    await act(async () => {
      await result.current.pickBatchDDS();
    });

    expect(result.current.ddsBatch[0].itemId).toBe('ref-a');
    expect(result.current.ddsBatch[1].itemId).toBeNull();
  });

  it('comparador indisponível (erro) assume não idêntico — importação segue', async () => {
    setCurrentApi(
      fakeApi({
        pointedImageIdentical: vi.fn(async () => {
          throw new Error('binding ausente');
        }),
      }),
    );
    const { result } = renderHook(() => useImageImport());
    await pointed(result);

    await act(async () => {
      await result.current.pickDDSFor('ref-a');
    });

    expect(result.current.ddsSingle?.identical).toBe(false);
    expect(result.current.pairs).toHaveLength(1);
  });

  it('importar envia os pares e publica o resultado; sucesso limpa a seleção', async () => {
    const importPointedImages = vi.fn(async () => ({
      done: ['/work/imported/veffs.us.win32.xfv'],
      failed: [],
      total: 1,
    }));
    setCurrentApi(fakeApi({ importPointedImages }));
    const { result } = renderHook(() => useImageImport());
    await pointed(result);
    await act(async () => {
      await result.current.pickDDSFor('ref-a');
    });

    await act(async () => {
      await result.current.importAll();
    });

    expect(importPointedImages).toHaveBeenCalledWith([{ itemId: 'ref-a', ddsPath: '/work/a.dds' }]);
    expect(getOperationResult()?.kind).toBe('import');
    expect(getOperationResult()?.summary).toContain('1 arquivo(s) gravado(s)');
    expect(result.current.ddsSingle).toBeNull();
    dismissOperationResult();
  });

  it('falhas da importação aparecem no resultado e a seleção é mantida', async () => {
    setCurrentApi(
      fakeApi({
        importPointedImages: vi.fn(async () => ({
          done: [],
          failed: ['a.dds: incompatível — dimensões: phyre 256x256, DDS 128x128'],
          total: 1,
        })),
      }),
    );
    const { result } = renderHook(() => useImageImport());
    await pointed(result);
    await act(async () => {
      await result.current.pickDDSFor('ref-a');
    });

    await act(async () => {
      await result.current.importAll();
    });

    expect(getOperationResult()?.tone).toBe('error');
    expect(result.current.ddsSingle?.itemId).toBe('ref-a');
    dismissOperationResult();
  });

  it('trocar a imagem ativa mantém o par preso ao itemId original (box direito segue a visualizada)', async () => {
    setCurrentApi(fakeApi());
    const { result } = renderHook(() => useImageImport());
    await pointed(result);
    await act(async () => {
      await result.current.pickDDSFor('ref-a');
    });

    act(() => result.current.activate('ref-b'));

    // O par continua em ref-a (onde foi validado); o box direito de ref-b
    // fica vazio (não há DDS para ele).
    expect(result.current.ddsSingle?.itemId).toBe('ref-a');
    expect(result.current.activeDds).toBeNull();
    expect(result.current.pairs).toEqual([{ itemId: 'ref-a', ddsPath: '/work/a.dds' }]);
  });
});
