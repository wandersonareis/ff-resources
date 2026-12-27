import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { applyConfigSnapshot } from '@/lib/ffx/config-store';
import { loadLocalConfig } from '@/lib/parts/local-config';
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
  vi.mocked(loadLocalConfig).mockClear();
  for (const key of Object.keys(roots)) delete roots[key];
  localStorage.removeItem('ff13.skipIdenticalText');
  applyConfigSnapshot({ enable_mods: true, game_version: 'part1' });
  // O store de plataforma é de módulo: o teste de troca de plataforma vaza
  // 'ps3' para os seguintes sem este reset.
  applyPlatform('win32');
});

/** Snapshot devolvido pelo binding LocalConfig nos testes. */
function platformSnapshot(platform: string) {
  return { path: 'ff13.config.json', platform, roots, binaries: {} };
}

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

  it('mostra a plataforma persistida (x360) mesmo com o store no default', async () => {
    // Janela filha /w/#config: store recém-criado no default win32, sem o
    // bootstrap do AppShell. O seletor tem de mostrar o valor do config.
    applyPlatform('win32');
    vi.mocked(loadLocalConfig).mockResolvedValueOnce(platformSnapshot('x360'));
    ValidateGameRoot.mockResolvedValue({
      part: 'part1',
      root: '',
      configured: false,
      ok: true,
      errors: [],
    });

    render(<ConfigDialogContent />);

    const trigger = screen.getByRole('button', { name: /^Plataforma:/ });
    await waitFor(() => expect(trigger).toBeEnabled());
    expect(trigger).toHaveTextContent('Xbox 360 • atual');
    fireEvent.pointerDown(trigger, { button: 0, ctrlKey: false });
    fireEvent.click(trigger);
    expect(
      await screen.findByRole('menuitemradio', { name: 'Xbox 360 • atual' }),
    ).toBeInTheDocument();
    expect(
      screen.queryByRole('menuitemradio', { name: 'Steam (PC) • atual' }),
    ).not.toBeInTheDocument();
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

    const trigger = screen.getByRole('button', { name: /^Plataforma:/ });
    await waitFor(() => expect(trigger).toBeEnabled());
    fireEvent.pointerDown(trigger, { button: 0, ctrlKey: false });
    fireEvent.click(trigger);
    fireEvent.click(await screen.findByRole('menuitemradio', { name: 'PlayStation 3' }));

    await waitFor(() => expect(SetPlatform).toHaveBeenCalledWith('ps3'));
  });

  it('trocar para Steam atualiza o seletor e move o marcador', async () => {
    vi.mocked(loadLocalConfig).mockResolvedValueOnce(platformSnapshot('x360'));
    ValidateGameRoot.mockResolvedValue({
      part: 'part1',
      root: '',
      configured: false,
      ok: true,
      errors: [],
    });

    render(<ConfigDialogContent />);

    const trigger = screen.getByRole('button', { name: /^Plataforma:/ });
    await waitFor(() => expect(trigger).toBeEnabled());
    expect(trigger).toHaveTextContent('Xbox 360 • atual');

    fireEvent.pointerDown(trigger, { button: 0, ctrlKey: false });
    fireEvent.click(trigger);
    fireEvent.click(await screen.findByRole('menuitemradio', { name: 'Steam (PC)' }));

    await waitFor(() => expect(trigger).toHaveTextContent('Steam (PC) • atual'));
    expect(SetPlatform).toHaveBeenCalledWith('win32');
    fireEvent.pointerDown(trigger, { button: 0, ctrlKey: false });
    fireEvent.click(trigger);
    expect(
      await screen.findByRole('menuitemradio', { name: 'Steam (PC) • atual' }),
    ).toBeInTheDocument();
    expect(
      screen.queryByRole('menuitemradio', { name: 'Xbox 360 • atual' }),
    ).not.toBeInTheDocument();
  });

  it('falha ao ler o config mantém o seletor utilizável com o fallback', async () => {
    applyPlatform('win32');
    vi.mocked(loadLocalConfig).mockRejectedValueOnce(new Error('config indisponível'));

    render(<ConfigDialogContent />);

    const trigger = screen.getByRole('button', { name: /^Plataforma:/ });
    await waitFor(() => expect(trigger).toBeEnabled());
    expect(trigger).toHaveTextContent('Steam (PC) • atual');
    fireEvent.pointerDown(trigger, { button: 0, ctrlKey: false });
    fireEvent.click(trigger);
    expect(
      await screen.findByRole('menuitemradio', { name: 'Steam (PC) • atual' }),
    ).toBeInTheDocument();
  });

  it('checkbox de pular linhas idênticas começa desmarcado e alterna', async () => {
    localStorage.removeItem('ff13.skipIdenticalText');
    render(<ConfigDialogContent />);
    // Espera a carga assíncrona da plataforma: sem isso o setState do efeito
    // cai fora do act do teste.
    await waitFor(() => expect(screen.getByRole('button', { name: /^Plataforma:/ })).toBeEnabled());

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
