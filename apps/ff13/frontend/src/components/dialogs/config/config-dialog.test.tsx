import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { applyConfigSnapshot } from '@/lib/ffx/config-store';
import { applyPlatform } from '@/lib/parts/platform-store';
import { ConfigDialogContent } from './config-dialog';

/**
 * Validação da instalação no painel de Configurações: vazio é válido (não
 * pinta nada), caminho configurado e inválido pinta o input de vermelho,
 * lista o problema e notifica; caminho válido fica neutro.
 *
 * Os bindings são mockados (o teste não fala com Wails) e a config local é
 * entregue pronta - o que está sob teste é a reação da UI ao resultado do
 * ValidateGameRoot.
 */

const {
  ValidateGameRoot,
  SelectGameExeForPart,
  SetPlatform,
  EnsureGameRootResolved,
  DetectAndApplyGameRoot,
  toastError,
  roots,
} = vi.hoisted(() => ({
  ValidateGameRoot: vi.fn(),
  SelectGameExeForPart: vi.fn(),
  SetPlatform: vi.fn(),
  EnsureGameRootResolved: vi.fn(async () => undefined),
  DetectAndApplyGameRoot: vi.fn(),
  toastError: vi.fn(),
  roots: {} as Record<string, string>,
}));

vi.mock('@/adapters/ffxresources/configservice', () => ({
  ValidateGameRoot,
  SelectGameExeForPart,
  SetPlatform,
  ResolveEnableModsChange: vi.fn(async () => undefined),
}));

vi.mock('@/adapters/ffxresources/gameinstall', () => ({
  EnsureGameRootResolved,
  DetectAndApplyGameRoot,
}));

vi.mock('@/adapters/ffxresources/app', () => ({
  HasUnsavedEdits: vi.fn(async () => false),
}));

vi.mock('@/lib/ffx/toast-logged', () => ({
  loggedToast: Object.assign(vi.fn(), {
    error: toastError,
    info: vi.fn(),
    success: vi.fn(),
    warning: vi.fn(),
    loading: vi.fn(),
    message: vi.fn(),
  }),
}));

vi.mock('@/lib/parts/local-config', () => ({
  loadLocalConfig: vi.fn(async () => ({
    path: 'ff13.config.json',
    platform: 'win32',
    roots,
    binaries: {},
  })),
  reloadLocalConfig: vi.fn(async () => ({
    path: 'ff13.config.json',
    platform: 'win32',
    roots,
    binaries: {},
  })),
  invalidateLocalConfig: vi.fn(),
  localRoot: (cfg: { roots?: Record<string, string> } | null, part: string, platform = 'win32') =>
    cfg?.roots?.[
      platform === 'win32' || platform === 'steam' ? `${part}|steam` : `${part}|${platform}`
    ] ?? '',
}));

beforeEach(() => {
  ValidateGameRoot.mockReset();
  SelectGameExeForPart.mockReset();
  SetPlatform.mockReset();
  SetPlatform.mockResolvedValue(undefined);
  EnsureGameRootResolved.mockReset();
  EnsureGameRootResolved.mockResolvedValue(undefined);
  DetectAndApplyGameRoot.mockReset();
  toastError.mockReset();
  for (const key of Object.keys(roots)) delete roots[key];
  localStorage.removeItem('ff13.skipIdenticalText');
  applyConfigSnapshot({ enable_mods: true, game_version: 'part1' });
  // O store de plataforma é de módulo: o teste de troca de plataforma vaza
  // 'ps3' para os seguintes sem este reset.
  applyPlatform('win32');
});

describe('ConfigDialogContent: validação da instalação', () => {
  it('caminho vazio não valida e não pinta erro', async () => {
    ValidateGameRoot.mockResolvedValue({
      part: 'part1',
      root: '',
      configured: false,
      ok: true,
      errors: [],
    });

    render(<ConfigDialogContent />);

    const input = screen.getByLabelText('Instalação do jogo (config local)');
    expect(input).toHaveAttribute('aria-invalid', 'false');
    // Vazio também passa pela resolução/detecção; a validação devolve
    // configured=false e a UI continua neutra.
    await waitFor(() => expect(ValidateGameRoot).toHaveBeenCalledWith('part1'));
    expect(toastError).not.toHaveBeenCalled();
  });

  it('troca de plataforma persiste a escolha no backend', async () => {
    ValidateGameRoot.mockResolvedValue({
      part: 'part1',
      root: '',
      configured: false,
      ok: true,
      errors: [],
    });

    render(<ConfigDialogContent />);

    fireEvent.change(screen.getByLabelText('Plataforma'), { target: { value: 'ps3' } });

    await waitFor(() => expect(SetPlatform).toHaveBeenCalledWith('ps3'));
  });

  it('checkbox de pular linhas idênticas começa desmarcado e alterna', () => {
    localStorage.removeItem('ff13.skipIdenticalText');
    render(<ConfigDialogContent />);

    const checkbox = screen.getByRole('checkbox', { name: /Pular linhas idênticas/ });
    expect(checkbox).not.toBeChecked();

    fireEvent.click(checkbox);

    expect(checkbox).toBeChecked();
    expect(localStorage.getItem('ff13.skipIdenticalText')).toBe('1');
  });

  it('caminho configurado e inválido pinta o input e notifica', async () => {
    roots['part1|steam'] = 'D:\\Jogo\\Errado';
    ValidateGameRoot.mockResolvedValue({
      part: 'part1',
      root: 'D:\\Jogo\\Errado',
      configured: true,
      ok: false,
      errors: [
        'white bin principal não encontrado: D:\\Jogo\\Errado\\white_data\\sys\\white_imgu.win32.bin',
      ],
    });

    render(<ConfigDialogContent />);

    const input = screen.getByLabelText('Instalação do jogo (config local)');
    await screen.findByText(/white bin principal não encontrado/);
    expect(input).toHaveAttribute('aria-invalid', 'true');
    expect(toastError).toHaveBeenCalledWith(
      expect.stringContaining('Instalação inválida (FFXIII)'),
      { duration: 6000 },
    );
  });

  it('caminho configurado e válido fica neutro', async () => {
    roots['part1|steam'] = 'D:\\Jogo';
    ValidateGameRoot.mockResolvedValue({
      part: 'part1',
      root: 'D:\\Jogo',
      configured: true,
      ok: true,
      errors: [],
    });

    render(<ConfigDialogContent />);

    const input = screen.getByLabelText('Instalação do jogo (config local)');
    await screen.findByDisplayValue('D:\\Jogo');
    expect(input).toHaveAttribute('aria-invalid', 'false');
    expect(toastError).not.toHaveBeenCalled();
  });
});
