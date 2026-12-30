import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const exportMulti = vi.hoisted(() => vi.fn());
const platformAvailability = vi.hoisted(() => vi.fn());
const notifyError = vi.hoisted(() => vi.fn());
const langsMock = vi.hoisted(() => ({
  available: [
    { code: 'us', name: 'English' },
    { code: 'fr', name: 'French' },
  ],
  checked: new Set(['fr']),
  toggle: vi.fn(),
  langsOf: vi.fn(() => ['us', 'fr']),
}));

vi.mock('@/bindings/ffresources/apps/ffx/backend/service/textservice', () => ({
  ExportMultiText: exportMulti,
  MultiExportPlatformAvailability: platformAvailability,
}));

vi.mock('@/lib/ffx/error-handler', () => ({ sendErrorNotification: notifyError }));
vi.mock('@/lib/ffx/export-langs', () => ({
  DEFAULT_LANG: 'us',
  useExportLangs: () => ({
    revision: 0,
    available: langsMock.available,
    checked: langsMock.checked,
    loaded: true,
  }),
  exportLangs: {
    langsOf: langsMock.langsOf,
    toggle: langsMock.toggle,
  },
}));

// A janela filha carrega a config ativa no mount; nos testes o store é a
// fonte (sem chamar bindings).
vi.mock('@/lib/ffx/config-store', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/lib/ffx/config-store')>();
  return { ...actual, loadConfigSnapshot: vi.fn(async () => {}) };
});

import { applyConfigSnapshot } from '@/lib/ffx/config-store';
import { MultiExportWindowContent } from './multi-export-window';

afterEach(cleanup);

const exportResult = (overrides: Record<string, unknown> = {}) => ({
  files: ['F:\\mods\\exports\\text_us-br_ffx_steam.json'],
  scopes: [],
  rows: 10,
  common: 4,
  specific: 6,
  content_only: 1,
  divergences: 2,
  skipped: 1,
  warnings: [],
  ...overrides,
});

beforeEach(() => {
  exportMulti.mockReset();
  exportMulti.mockResolvedValue(exportResult());
  platformAvailability.mockReset();
  platformAvailability.mockResolvedValue([]);
  notifyError.mockReset();
  langsMock.toggle.mockReset();
  langsMock.langsOf.mockClear();
  langsMock.langsOf.mockReturnValue(['us', 'fr']);
  applyConfigSnapshot({ game_version: 'ffx', platform: 'steam', enable_mods: true });
});

async function waitExportReady(): Promise<void> {
  await waitFor(() => expect(screen.getByRole('button', { name: 'Exportar' })).toBeEnabled());
}

describe('MultiExportWindowContent', () => {
  it('seleciona só a versão e a plataforma ativas por padrão', () => {
    render(<MultiExportWindowContent />);

    expect(screen.getByText('Versões')).toBeInTheDocument();
    expect(screen.getByText('Plataformas')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'FFX' })).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByRole('button', { name: 'Steam' })).toHaveAttribute('aria-pressed', 'true');
    for (const label of ['FFX Eternal Calm', 'FFX-2', 'FFX-2 Last Mission', 'PS3', 'PS4', 'NSW']) {
      expect(screen.getByRole('button', { name: label })).toHaveAttribute('aria-pressed', 'false');
    }
    expect(screen.getByRole('button', { name: 'Formato: JSON' })).toHaveTextContent('JSON');
    expect(screen.queryByLabelText('Unir em um arquivo')).toBeNull();
    expect(screen.queryByLabelText('Deduplicar plataformas (common)')).toBeNull();
    expect(screen.getByLabelText('Dedupe de conteúdo')).toBeChecked();
    expect(screen.getByLabelText('Dedupe de conteúdo')).toBeEnabled();
    expect(screen.getByRole('button', { name: 'Idiomas: Todos' })).toBeInTheDocument();
    expect(
      screen.getByRole('button', { name: 'Ajuda sobre o export multi-escopo' }),
    ).toBeInTheDocument();
    expect(screen.queryByText(/Exporta o texto da mesma árvore/)).toBeNull();
    // FFX não tem seleção de áudio.
    expect(screen.queryByLabelText('Inglês')).toBeNull();
    expect(screen.queryByLabelText('Japonês')).toBeNull();
  });

  it('usa a versão e a plataforma ativas persistidas como seleção inicial', () => {
    applyConfigSnapshot({ game_version: 'ffx2', platform: 'ps3', enable_mods: true });
    render(<MultiExportWindowContent />);

    expect(screen.getByRole('button', { name: 'FFX-2' })).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByRole('button', { name: 'PS3' })).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByRole('button', { name: 'FFX' })).toHaveAttribute('aria-pressed', 'false');
    expect(screen.getByRole('button', { name: 'Steam' })).toHaveAttribute('aria-pressed', 'false');
  });

  it('desabilita plataformas sem jogo/dados válidos e escolhe a primeira disponível', async () => {
    platformAvailability.mockResolvedValue([
      {
        platform: 'steam',
        available: false,
        reason: 'sem jogo ou dados válidos na pasta apontada',
      },
      { platform: 'ps3', available: false, reason: 'fonte não configurada' },
      { platform: 'ps4', available: true },
      { platform: 'nsw', available: false, reason: 'fonte não configurada' },
    ]);
    render(<MultiExportWindowContent />);

    await waitFor(() =>
      expect(screen.getByRole('button', { name: 'PS4' })).toHaveAttribute('aria-pressed', 'true'),
    );
    expect(screen.getByRole('button', { name: 'Steam' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Steam' })).toHaveAttribute(
      'title',
      'sem jogo ou dados válidos na pasta apontada',
    );
    expect(screen.getByRole('button', { name: 'PS3' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'NSW' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'PS4' })).toBeEnabled();
    expect(
      screen.getByText('Plataformas sem jogo ou dados válidos ficam desativadas.'),
    ).toBeInTheDocument();
  });

  it('sem nenhuma plataforma disponível, Exportar fica desabilitado', async () => {
    platformAvailability.mockResolvedValue(
      ['steam', 'ps3', 'ps4', 'nsw'].map((platform) => ({
        platform,
        available: false,
        reason: 'fonte não configurada',
      })),
    );
    render(<MultiExportWindowContent />);

    await waitFor(() => expect(screen.getByRole('button', { name: 'Steam' })).toBeDisabled());
    for (const label of ['PS3', 'PS4', 'NSW']) {
      expect(screen.getByRole('button', { name: label })).toBeDisabled();
    }
    const exportBtn = screen.getByRole('button', { name: 'Exportar' });
    expect(exportBtn).toBeDisabled();
    fireEvent.click(exportBtn);
    expect(exportMulti).not.toHaveBeenCalled();
  });

  it('desabilita Exportar com a seleção vazia sem chamar o backend', async () => {
    render(<MultiExportWindowContent />);
    await waitExportReady();

    fireEvent.click(screen.getByRole('button', { name: 'FFX' }));
    fireEvent.click(screen.getByRole('button', { name: 'Steam' }));
    const exportBtn = screen.getByRole('button', { name: 'Exportar' });
    expect(exportBtn).toBeDisabled();
    fireEvent.click(exportBtn);
    expect(exportMulti).not.toHaveBeenCalled();
  });

  it('envia a combinação selecionada e mostra o resumo', async () => {
    render(<MultiExportWindowContent />);
    await waitExportReady();

    // Padrão: ffx × steam. Soma FFX-2 e PS3 e troca o formato.
    fireEvent.click(screen.getByRole('button', { name: 'FFX-2' }));
    fireEvent.click(screen.getByRole('button', { name: 'PS3' }));
    const formatTrigger = screen.getByRole('button', { name: 'Formato: JSON' });
    fireEvent.pointerDown(formatTrigger, { button: 0, ctrlKey: false });
    fireEvent.click(formatTrigger);
    fireEvent.click(await screen.findByRole('menuitemradio', { name: 'CSV' }));
    fireEvent.click(screen.getByRole('button', { name: 'Exportar' }));

    await waitFor(() => expect(exportMulti).toHaveBeenCalledTimes(1));
    expect(exportMulti).toHaveBeenCalledWith({
      versions: ['ffx', 'ffx2'],
      platforms: ['steam', 'ps3'],
      languages: ['us', 'fr'],
      disable_dedupe: false,
      format: 'csv',
    });

    expect(await screen.findByText('Arquivos: 1')).toBeInTheDocument();
    expect(screen.getByText('Rows: 10')).toBeInTheDocument();
    expect(screen.getByText('Comuns: 4')).toBeInTheDocument();
    expect(screen.getByText('Específicas: 6')).toBeInTheDocument();
    expect(screen.getByText('Content-only: 1')).toBeInTheDocument();
    expect(screen.getByText('Divergências: 2')).toBeInTheDocument();
    expect(screen.getByText('Pulados: 1')).toBeInTheDocument();
    expect(screen.getByText('F:\\mods\\exports\\text_us-br_ffx_steam.json')).toBeInTheDocument();
  });

  it('permite desmarcar o dedupe de conteúdo e escolher idiomas', async () => {
    render(<MultiExportWindowContent />);
    await waitExportReady();

    fireEvent.click(screen.getByLabelText('Dedupe de conteúdo'));
    expect(screen.getByLabelText('Dedupe de conteúdo')).not.toBeChecked();

    const langsTrigger = screen.getByRole('button', { name: 'Idiomas: Todos' });
    fireEvent.pointerDown(langsTrigger, { button: 0, ctrlKey: false });
    fireEvent.click(langsTrigger);
    fireEvent.click(await screen.findByRole('menuitemcheckbox', { name: /French/ }));
    expect(langsMock.toggle).toHaveBeenCalledWith('fr');
    fireEvent.keyDown(screen.getByRole('menu'), { key: 'Escape' });
    await waitFor(() => expect(screen.queryByRole('menu')).toBeNull());

    fireEvent.click(screen.getByRole('button', { name: 'Exportar' }));
    await waitFor(() =>
      expect(exportMulti).toHaveBeenCalledWith(
        expect.objectContaining({
          languages: ['us', 'fr'],
          disable_dedupe: true,
        }),
      ),
    );
  });

  it('mostra o texto de ajuda no popover do ícone', async () => {
    render(<MultiExportWindowContent />);
    fireEvent.click(screen.getByRole('button', { name: 'Ajuda sobre o export multi-escopo' }));
    expect(await screen.findByText(/Exporta o texto da mesma árvore/)).toBeInTheDocument();
  });

  it('erro do backend aparece no alerta e dispara a notificação', async () => {
    exportMulti.mockRejectedValueOnce(new Error('fonte não configurada'));
    render(<MultiExportWindowContent />);
    await waitExportReady();

    fireEvent.click(screen.getByRole('button', { name: 'Exportar' }));

    expect(await screen.findByRole('alert')).toHaveTextContent('fonte não configurada');
    expect(notifyError).toHaveBeenCalledTimes(1);
  });
});
