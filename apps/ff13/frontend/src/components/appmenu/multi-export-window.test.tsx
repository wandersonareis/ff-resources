import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

const exportMultiText = vi.hoisted(() => vi.fn());
const platformAvailability = vi.hoisted(() => vi.fn());
const langsMock = vi.hoisted(() => ({
  available: [
    { code: 'us', name: 'English' },
    { code: 'fr', name: 'French' },
  ],
  checked: new Set(['fr']),
  defaultLang: 'us',
  toggle: vi.fn(),
  langsOf: vi.fn(() => ['us', 'fr']),
}));

vi.mock('@/adapters/ffxresources/textservice', () => ({
  ExportMultiText: exportMultiText,
  MultiExportPlatformAvailability: platformAvailability,
}));
vi.mock('@/lib/ffx/export-langs', () => ({
  useExportLangs: () => ({
    revision: 0,
    available: langsMock.available,
    checked: langsMock.checked,
    defaultLang: langsMock.defaultLang,
    loaded: true,
  }),
  exportLangs: {
    langsOf: langsMock.langsOf,
    toggle: langsMock.toggle,
    setDefaultLang: vi.fn(),
  },
}));

function openMenu(trigger: HTMLElement): void {
  fireEvent.pointerDown(trigger, { button: 0, ctrlKey: false });
  fireEvent.click(trigger);
}

// A janela filha carrega config/plataforma do backend no mount; nos testes os
// stores são a fonte (sem chamar bindings).
vi.mock('@/lib/ffx/config-store', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/lib/ffx/config-store')>();
  return { ...actual, loadConfigSnapshot: vi.fn(async () => {}) };
});
vi.mock('@/lib/parts/platform-store', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/lib/parts/platform-store')>();
  return {
    ...actual,
    ensurePlatformLoaded: vi.fn(async () => actual.platformStore.state.platform),
  };
});

import { clearProgressBatch, progressStarted } from '@ff-resources/ui/app/progress-store';
import type { MultiExportResult } from '@/adapters/ffxresources/backend/services/models';
import { applyConfigSnapshot } from '@/lib/ffx/config-store';
import { applyPlatform } from '@/lib/parts/platform-store';
import { MultiExportWindowContent } from './multi-export-window';

const RESULT: MultiExportResult = {
  files: ['text_parts1-2-3_steam.json', 'text_parts1-2-3_ps3.json'],
  scopes: [
    { part: 'part1', platform: 'steam', reason: 'sem unidades de texto na plataforma' },
    { part: 'part1', platform: 'x360', reason: 'sem unidades de texto na plataforma' },
  ],
  rows: 120,
  common: 7,
  specific: 13,
  content_only: 2,
  divergences: 1,
  skipped: 4,
  warnings: ['variante c ausente na part3'],
};

beforeEach(() => {
  exportMultiText.mockReset();
  platformAvailability.mockReset();
  platformAvailability.mockResolvedValue([]);
  langsMock.toggle.mockReset();
  langsMock.langsOf.mockClear();
  langsMock.langsOf.mockReturnValue(['us', 'fr']);
  clearProgressBatch();
  applyConfigSnapshot({ game_version: 'part1', enable_mods: true });
  applyPlatform('win32');
});

async function waitExportReady(): Promise<void> {
  await waitFor(() => expect(screen.getByRole('button', { name: 'Exportar' })).toBeEnabled());
}

describe('MultiExportWindowContent', () => {
  it('seleciona só a versão e a plataforma ativas por padrão', () => {
    render(<MultiExportWindowContent />);

    expect(screen.getByRole('button', { name: 'FFXIII' })).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByRole('button', { name: 'Steam' })).toHaveAttribute('aria-pressed', 'true');
    for (const label of ['FFXIII-2', 'LRFFXIII', 'PS3', 'Xbox 360']) {
      expect(screen.getByRole('button', { name: label })).toHaveAttribute('aria-pressed', 'false');
    }
    for (const audio of ['Inglês', 'Japonês']) {
      expect(screen.getByLabelText(audio)).not.toBeChecked();
    }
    expect(screen.queryByLabelText('Unir em um arquivo')).toBeNull();
    expect(screen.getByLabelText('Dedupe de conteúdo')).toBeChecked();
    expect(screen.getByLabelText('Dedupe de conteúdo')).toBeEnabled();
    expect(screen.getByRole('button', { name: 'Formato: JSON' })).toHaveTextContent('JSON');
    expect(screen.getByRole('button', { name: 'Idiomas: Todos' })).toBeInTheDocument();
    expect(
      screen.getByRole('button', { name: 'Ajuda sobre o export multi-escopo' }),
    ).toBeInTheDocument();
    // O texto de ajuda agora vive no popover, não como parágrafo fixo.
    expect(screen.queryByText(/Exporta as mesmas unidades de texto/)).toBeNull();
    expect(screen.queryByText(/Sempre ativo no export multi/)).toBeNull();
  });

  it('usa a versão e a plataforma ativas persistidas como seleção inicial', () => {
    applyConfigSnapshot({ game_version: 'part2', enable_mods: true });
    applyPlatform('ps3');
    render(<MultiExportWindowContent />);

    expect(screen.getByRole('button', { name: 'FFXIII-2' })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
    expect(screen.getByRole('button', { name: 'PS3' })).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByRole('button', { name: 'FFXIII' })).toHaveAttribute('aria-pressed', 'false');
    expect(screen.getByRole('button', { name: 'Steam' })).toHaveAttribute('aria-pressed', 'false');
  });

  it('desativa plataformas sem dados e escolhe a primeira disponível', async () => {
    platformAvailability.mockResolvedValue([
      { platform: 'steam', available: false, reason: 'sem dados do jogo nesta plataforma' },
      { platform: 'ps3', available: true },
      { platform: 'x360', available: false, reason: 'sem dados do jogo nesta plataforma' },
    ]);
    render(<MultiExportWindowContent />);

    await waitFor(() =>
      expect(screen.getByRole('button', { name: 'PS3' })).toHaveAttribute('aria-pressed', 'true'),
    );
    expect(screen.getByRole('button', { name: 'Steam' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Steam' })).toHaveAttribute(
      'title',
      'sem dados do jogo nesta plataforma',
    );
    expect(screen.getByRole('button', { name: 'Xbox 360' })).toBeDisabled();
    expect(
      screen.getByText('Plataformas sem dados do jogo ficam desativadas.'),
    ).toBeInTheDocument();
  });

  it('desabilita Exportar sem versão sem chamar o backend', async () => {
    render(<MultiExportWindowContent />);
    await waitExportReady();
    fireEvent.click(screen.getByRole('button', { name: 'FFXIII' }));
    const exportBtn = screen.getByRole('button', { name: 'Exportar' });
    expect(exportBtn).toBeDisabled();
    fireEvent.click(exportBtn);
    expect(exportMultiText).not.toHaveBeenCalled();
  });

  it('desabilita Exportar sem plataforma sem chamar o backend', async () => {
    render(<MultiExportWindowContent />);
    await waitExportReady();
    fireEvent.click(screen.getByRole('button', { name: 'Steam' }));
    const exportBtn = screen.getByRole('button', { name: 'Exportar' });
    expect(exportBtn).toBeDisabled();
    fireEvent.click(exportBtn);
    expect(exportMultiText).not.toHaveBeenCalled();
  });

  it('envia a combinação selecionada (versão/plataformas/áudio/formato)', async () => {
    exportMultiText.mockResolvedValue(RESULT);
    render(<MultiExportWindowContent />);
    await waitExportReady();

    // Padrão: part1 × steam. Soma FFXIII-2, PS3, Inglês/Japonês e troca o formato.
    const ps3 = screen.getByRole('button', { name: 'PS3' });
    fireEvent.click(screen.getByRole('button', { name: 'FFXIII-2' }));
    fireEvent.click(ps3);
    expect(ps3).toHaveAttribute('aria-pressed', 'true');
    fireEvent.click(screen.getByLabelText('Inglês'));
    fireEvent.click(screen.getByLabelText('Japonês'));
    const formatTrigger = screen.getByRole('button', { name: 'Formato: JSON' });
    fireEvent.pointerDown(formatTrigger, { button: 0, ctrlKey: false });
    fireEvent.click(formatTrigger);
    fireEvent.click(await screen.findByRole('menuitemradio', { name: 'CSV' }));
    fireEvent.click(screen.getByRole('button', { name: 'Exportar' }));

    await waitFor(() =>
      expect(exportMultiText).toHaveBeenCalledWith({
        parts: ['part1', 'part2'],
        platforms: ['steam', 'ps3'],
        audio_langs: ['en', 'ja'],
        languages: ['us', 'fr'],
        disable_dedupe: false,
        format: 'csv',
      }),
    );
  });

  it('permite desmarcar o dedupe de conteúdo e escolher idiomas', async () => {
    exportMultiText.mockResolvedValue(RESULT);
    render(<MultiExportWindowContent />);
    await waitExportReady();

    fireEvent.click(screen.getByLabelText('Dedupe de conteúdo'));
    expect(screen.getByLabelText('Dedupe de conteúdo')).not.toBeChecked();

    openMenu(screen.getByRole('button', { name: 'Idiomas: Todos' }));
    fireEvent.click(await screen.findByRole('menuitemcheckbox', { name: /French/ }));
    expect(langsMock.toggle).toHaveBeenCalledWith('fr');
    fireEvent.keyDown(screen.getByRole('menu'), { key: 'Escape' });
    await waitFor(() => expect(screen.queryByRole('menu')).toBeNull());

    fireEvent.click(screen.getByRole('button', { name: 'Exportar' }));
    await waitFor(() =>
      expect(exportMultiText).toHaveBeenCalledWith(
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
    expect(await screen.findByText(/Exporta as mesmas unidades de texto/)).toBeInTheDocument();
  });

  it('mostra a tela de loading com os passos do progresso durante o export', async () => {
    let resolveExport: (value: MultiExportResult) => void = () => {};
    exportMultiText.mockImplementation(
      () =>
        new Promise<MultiExportResult>((resolve) => {
          resolveExport = resolve;
        }),
    );
    render(<MultiExportWindowContent />);
    await waitExportReady();
    fireEvent.click(screen.getByRole('button', { name: 'Exportar' }));

    expect(await screen.findByRole('status', { name: /Exportando textos/ })).toBeInTheDocument();
    act(() =>
      progressStarted({
        title: 'Exportando multi-escopo (JSON)…',
        window: 'multi-export',
        steps: [
          {
            label: 'Lendo FFXIII · Steam',
            total: 2,
            processed: 0,
            issueCount: 0,
            state: 'running',
          },
          {
            label: 'Dedupe de plataforma (gtk1)',
            total: 0,
            processed: 0,
            issueCount: 0,
            state: 'pending',
          },
        ],
        current: 0,
        done: false,
        issueCount: 0,
      }),
    );
    expect(await screen.findByText('Lendo FFXIII · Steam')).toBeInTheDocument();
    expect(screen.getByText('Dedupe de plataforma (gtk1)')).toBeInTheDocument();

    act(() => resolveExport(RESULT));
    expect(await screen.findByTestId('export-multi-result')).toBeInTheDocument();
  });

  it('mostra o resumo do resultado (arquivos, rows, comuns, específicas, …)', async () => {
    exportMultiText.mockResolvedValue(RESULT);
    render(<MultiExportWindowContent />);
    await waitExportReady();
    fireEvent.click(screen.getByRole('button', { name: 'Exportar' }));

    expect(await screen.findByTestId('export-multi-result')).toBeInTheDocument();
    expect(screen.getByText('arquivos: 2')).toBeInTheDocument();
    expect(screen.getByText('rows: 120')).toBeInTheDocument();
    expect(screen.getByText('comuns: 7')).toBeInTheDocument();
    expect(screen.getByText('específicas: 13')).toBeInTheDocument();
    expect(screen.getByText('content-only: 2')).toBeInTheDocument();
    expect(screen.getByText('divergências: 1')).toBeInTheDocument();
    expect(screen.getByText('pulados: 4')).toBeInTheDocument();
    expect(screen.getByText('variante c ausente na part3')).toBeInTheDocument();
    // Plataformas do artefato aparecem com rótulo humano, nunca o token cru.
    expect(screen.getByText(/part1\/Steam:/)).toBeInTheDocument();
    expect(screen.getByText(/part1\/Xbox 360:/)).toBeInTheDocument();
    expect(screen.queryByText(/part1\/steam:/)).toBeNull();
    expect(screen.queryByText(/part1\/x360:/)).toBeNull();
  });

  it('mostra o erro do backend e não deixa o resumo antigo na tela', async () => {
    exportMultiText.mockRejectedValue(new Error('nenhuma combinação válida na seleção'));
    render(<MultiExportWindowContent />);
    await waitExportReady();
    fireEvent.click(screen.getByRole('button', { name: 'Exportar' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'nenhuma combinação válida na seleção',
    );
    expect(screen.queryByTestId('export-multi-result')).toBeNull();
  });
});
