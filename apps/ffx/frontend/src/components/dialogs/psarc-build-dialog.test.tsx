import { dismissOperationResult, getOperationResult } from '@ff-resources/ui';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

/**
 * Diálogo "Empacotar PSARC": o repack é sempre completo, então o modal não
 * oferece mais opções — só o destino. Sem arquivo do mods que case com o
 * conjunto, o conteúdo vira o estado vazio ("Nada para empacotar").
 */

const state = vi.hoisted(() => ({
  config: { platform: 'ps3', gameVersion: 'ffx' },
  defaults: { available: true, out_dir: 'D:\\mods\\repack\\ps3', platform: 'ps3' },
  preview: {} as Record<string, unknown>,
  pick: '',
  select: vi.fn(),
  build: vi.fn(),
  ignored: vi.fn(),
  loose: vi.fn(),
  cleanupPreview: vi.fn(),
  cleanup: vi.fn(),
}));

const clipboard = vi.hoisted(() => ({ copy: vi.fn() }));

vi.mock('@/lib/ffx/clipboard', () => ({ copyTextToClipboard: clipboard.copy }));

vi.mock('@/lib/ffx/config-store', () => ({
  useAppConfig: () => state.config,
}));

vi.mock('@/lib/ffx/toast-logged', () => ({
  loggedToast: { error: vi.fn(), success: vi.fn() },
}));

vi.mock('@/bindings/ffresources/apps/ffx/backend/service/psarcservice', () => ({
  PsarcBuildDefaults: () => Promise.resolve(state.defaults),
  PreviewPsarcBuild: () => Promise.resolve(state.preview),
  SelectPsarcBuildDir: state.select,
  ListPsarcBuildIgnored: state.ignored,
  ListPsarcBuildLoose: state.loose,
  PreviewPsarcBuildCleanup: state.cleanupPreview,
  CleanPsarcBuildFiles: state.cleanup,
  BuildPsarc: state.build,
}));

import { PsarcBuildDialog } from './psarc-build-dialog';

function preview(overrides: Record<string, unknown>) {
  return {
    platform: 'ps3',
    version: 'ffx',
    out_dir: 'D:\\mods\\repack\\ps3',
    active: true,
    parts: [],
    files: 0,
    ignored: [],
    ignored_count: 0,
    loose: [],
    loose_count: 0,
    loose_bytes: 0,
    bytes_complete: 0,
    bytes_changed: 0,
    free_bytes: 0,
    warnings: [],
    errors: [],
    ...overrides,
  };
}

function renderDialog() {
  return render(<PsarcBuildDialog open onOpenChange={() => {}} />);
}

beforeEach(() => {
  state.config = { platform: 'ps3', gameVersion: 'ffx' };
  state.preview = preview({});
  state.pick = '';
  state.select.mockReset();
  state.select.mockImplementation(() => Promise.resolve(state.pick));
  state.build.mockReset();
  state.ignored.mockReset();
  state.ignored.mockResolvedValue([]);
  state.loose.mockReset();
  state.loose.mockResolvedValue([]);
  state.cleanupPreview.mockReset();
  state.cleanupPreview.mockResolvedValue({
    redundant: 0,
    redundant_bytes: 0,
    phantom: 0,
    phantom_bytes: 0,
    non_us: 0,
    non_us_bytes: 0,
    normalized: 0,
    conflicts: 0,
    sample: [],
    errors: [],
  });
  state.cleanup.mockReset();
  state.cleanup.mockResolvedValue({
    removed: 0,
    removed_bytes: 0,
    removed_redundant: 0,
    removed_phantom: 0,
    removed_non_us: 0,
    normalized: 0,
    errors: [],
  });
  clipboard.copy.mockReset();
  clipboard.copy.mockResolvedValue(true);
  dismissOperationResult();
});

describe('PsarcBuildDialog', () => {
  it('mostra o estado vazio quando o mods não tem arquivos', async () => {
    state.preview = preview({
      warnings: ['nenhum arquivo do mods casa com o PSARC — nada a empacotar'],
    });
    renderDialog();

    expect(await screen.findByText('Nada para empacotar')).toBeInTheDocument();
    expect(screen.getByText(/mods\/ps3\//)).toBeInTheDocument();
    expect(screen.queryByLabelText('Pasta de saída')).toBeNull();
    expect(screen.queryByRole('button', { name: 'Empacotar' })).toBeNull();
    expect(screen.getByRole('button', { name: 'Fechar' })).toBeInTheDocument();
  });

  it('detalha os arquivos fora do archive pelo botão Sumário', async () => {
    state.preview = preview({
      files: 1,
      ignored_count: 4,
      ignored: ['ffx_data/a.bin', 'ffx_data/b.bin', 'ffx_data/c.bin', 'ffx_data/d.bin'],
      parts: [
        {
          name: 'FFX_Data_P1.psarc',
          path: 'D:\\dump\\FFX_Data_P1.psarc',
          replaced: 1,
          size: 10,
          output_bytes: 20,
          action: 'build',
        },
      ],
    });
    state.ignored.mockResolvedValue([
      'ffx_data/a.bin',
      'ffx_data/b.bin',
      'ffx_data/c.bin',
      'ffx_data/d.bin',
    ]);
    renderDialog();

    expect(await screen.findByText(/4 arquivos do mods ficam de fora/)).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: /Sumário/i }));

    expect(await screen.findByText('ffx_data/a.bin')).toBeInTheDocument();
    expect(screen.getByText('ffx_data/d.bin')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /Ocultar sumário/i })).toBeInTheDocument();
    expect(state.ignored).toHaveBeenCalledTimes(1);
  });

  it('detalha os arquivos soltos fora do PSARC pelo botão Sumário', async () => {
    state.preview = preview({
      files: 1,
      loose_count: 1,
      loose: ['FFX_Data/GameData/PS3Data/LocKit/FFX_LOC_KIT_PS3_US.BIN'],
      parts: [
        {
          name: 'FFX_Data.psarc',
          path: 'D:\\dump\\FFX_Data.psarc',
          replaced: 0,
          size: 10,
          output_bytes: 10,
          action: 'copy',
        },
      ],
    });
    state.loose.mockResolvedValue(['FFX_Data/GameData/PS3Data/LocKit/FFX_LOC_KIT_PS3_US.BIN']);
    renderDialog();

    expect(
      await screen.findByText(/1 arquivo solto é copiado ao lado do PSARC/),
    ).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: /Sumário/i }));
    expect(
      await screen.findByText('FFX_Data/GameData/PS3Data/LocKit/FFX_LOC_KIT_PS3_US.BIN'),
    ).toBeInTheDocument();
    expect(state.loose).toHaveBeenCalledTimes(1);
  });

  it('limpa redundantes/fantasmas somente após confirmação', async () => {
    state.preview = preview({ files: 1 });
    state.cleanupPreview.mockResolvedValue({
      redundant: 2,
      redundant_bytes: 20,
      phantom: 1,
      phantom_bytes: 5,
      normalized: 0,
      conflicts: 0,
      sample: ['ffx_ps2/a.bin'],
      errors: [],
    });
    state.cleanup.mockResolvedValue({
      removed: 3,
      removed_bytes: 25,
      removed_redundant: 2,
      removed_phantom: 1,
      normalized: 0,
      errors: [],
    });
    renderDialog();

    fireEvent.click(await screen.findByRole('button', { name: /Limpar arquivos não usados/i }));
    expect(await screen.findByText(/2 redundantes/)).toBeInTheDocument();
    expect(screen.getByText(/1 fantasma/)).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: 'Remover' }));

    await waitFor(() => expect(state.cleanup).toHaveBeenCalledTimes(1));
    expect(await screen.findByText(/3 arquivos removidos/)).toBeInTheDocument();
  });

  it('remove binários non-us somente com a opção marcada', async () => {
    state.preview = preview({ files: 1 });
    state.cleanupPreview.mockResolvedValue({
      redundant: 0,
      redundant_bytes: 0,
      phantom: 0,
      phantom_bytes: 0,
      non_us: 2,
      non_us_bytes: 40,
      normalized: 0,
      conflicts: 0,
      sample: [],
      errors: [],
    });
    state.cleanup.mockResolvedValue({
      removed: 2,
      removed_bytes: 40,
      removed_redundant: 0,
      removed_phantom: 0,
      removed_non_us: 2,
      normalized: 0,
      errors: [],
    });
    renderDialog();

    fireEvent.click(await screen.findByRole('button', { name: /Limpar arquivos não usados/i }));
    expect(await screen.findByText(/2 binários de outros idiomas/)).toBeInTheDocument();
    // Sem redundante/fantasma e sem a opção, Remover fica desabilitado.
    expect(screen.getByRole('button', { name: 'Remover' })).toBeDisabled();

    fireEvent.click(screen.getByLabelText(/Remover também/i));
    expect(screen.getByRole('button', { name: 'Remover' })).toBeEnabled();
    fireEvent.click(screen.getByRole('button', { name: 'Remover' }));

    await waitFor(() => expect(state.cleanup).toHaveBeenCalledWith(true));
    expect(await screen.findByText(/2 arquivos removidos/)).toBeInTheDocument();
  });

  it('copia o quadro de avisos do repack como texto', async () => {
    state.preview = preview({ files: 1, warnings: ['aviso A', 'aviso B'] });
    renderDialog();

    expect(await screen.findByText('aviso A')).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: 'Copiar Atenção' }));
    await waitFor(() => expect(clipboard.copy).toHaveBeenCalledWith('aviso A\naviso B'));
  });

  it('escolhe a pasta de saída pelo botão de ícone', async () => {
    state.preview = preview({ files: 1 });
    state.pick = 'E:\\saida-psarc';
    renderDialog();

    await waitFor(() =>
      expect(screen.getByLabelText('Pasta de saída')).toHaveValue('D:\\mods\\repack\\ps3'),
    );
    // O botão é só ícone: o texto saiu, o rótulo acessível ficou.
    expect(screen.queryByText(/Escolher/)).toBeNull();
    fireEvent.click(screen.getByRole('button', { name: 'Escolher pasta de saída' }));

    await waitFor(() => expect(state.select).toHaveBeenCalledTimes(1));
    await waitFor(() =>
      expect(screen.getByLabelText('Pasta de saída')).toHaveValue('E:\\saida-psarc'),
    );
  });

  it('empacota o conjunto completo sem opções de partes', async () => {
    state.preview = preview({
      files: 2,
      parts: [
        {
          name: 'FFX_Data_P1.psarc',
          path: 'D:\\dump\\FFX_Data_P1.psarc',
          replaced: 1,
          size: 10,
          output_bytes: 20,
          action: 'build',
        },
        {
          name: 'FFX_Data_P2.psarc',
          path: 'D:\\dump\\FFX_Data_P2.psarc',
          replaced: 0,
          size: 10,
          output_bytes: 10,
          action: 'copy',
        },
      ],
      bytes_complete: 30,
      free_bytes: 100,
    });
    state.build.mockResolvedValue({
      out_dir: 'D:\\mods\\repack\\ps3',
      parts: ['D:\\mods\\repack\\ps3\\FFX_Data_P1.psarc'],
      copied: ['D:\\mods\\repack\\ps3\\FFX_Data_P2.psarc'],
      skipped: [],
      replaced: 1,
      ignored_count: 0,
      loose: [],
      loose_count: 0,
      redundant: 0,
      bytes_written: 30,
    });
    renderDialog();

    expect(await screen.findByText('2 partes: 1 reescrita, 1 copiada')).toBeInTheDocument();
    expect(screen.queryByText(/só as partes alteradas/i)).toBeNull();
    expect(screen.queryByText(/verificação profunda/i)).toBeNull();

    await waitFor(() =>
      expect(screen.getByLabelText('Pasta de saída')).toHaveValue('D:\\mods\\repack\\ps3'),
    );
    fireEvent.click(screen.getByRole('button', { name: 'Empacotar' }));

    await waitFor(() => expect(state.build).toHaveBeenCalledWith('ffx', 'D:\\mods\\repack\\ps3'));
    await waitFor(() => expect(getOperationResult()?.kind).toBe('build'));
    expect(getOperationResult()?.destination).toBe('D:\\mods\\repack\\ps3');
    expect(getOperationResult()?.summary).toContain('Conjunto gravado em');
    dismissOperationResult();
  });
});
