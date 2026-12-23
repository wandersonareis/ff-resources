import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const exportMulti = vi.hoisted(() => vi.fn());
const notifyError = vi.hoisted(() => vi.fn());

vi.mock('@/bindings/ffresources/apps/ffx/backend/service/textservice', () => ({
  ExportMultiText: exportMulti,
}));

vi.mock('@/lib/ffx/error-handler', () => ({ sendErrorNotification: notifyError }));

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
  notifyError.mockReset();
});

describe('MultiExportWindowContent', () => {
  it('renderiza versões, plataformas, formato e o dedupe só com merge ligado', () => {
    render(<MultiExportWindowContent />);

    expect(screen.getByText('Versões')).toBeInTheDocument();
    expect(screen.getByText('Plataformas')).toBeInTheDocument();
    expect(screen.getByLabelText('FFX')).toBeInTheDocument();
    expect(screen.getByLabelText('FFX Eternal Calm')).toBeInTheDocument();
    expect(screen.getByLabelText('Steam')).toBeInTheDocument();
    expect(screen.getByLabelText('NSW')).toBeInTheDocument();
    expect(screen.getByLabelText('Formato')).toHaveValue('json');

    expect(screen.queryByLabelText('Deduplicar plataformas (common)')).toBeNull();
    fireEvent.click(screen.getByLabelText('Unir em um arquivo'));
    expect(screen.getByLabelText('Deduplicar plataformas (common)')).toBeInTheDocument();
  });

  it('valida a seleção vazia sem chamar o backend', () => {
    render(<MultiExportWindowContent />);

    fireEvent.click(screen.getByRole('button', { name: 'Exportar' }));

    expect(screen.getByRole('alert')).toHaveTextContent(
      'Marque ao menos uma versão e uma plataforma',
    );
    expect(exportMulti).not.toHaveBeenCalled();
  });

  it('envia versões/plataformas/formato/merge/dedupe e mostra o resumo', async () => {
    render(<MultiExportWindowContent />);

    fireEvent.click(screen.getByLabelText('FFX'));
    fireEvent.click(screen.getByLabelText('PS3'));
    fireEvent.change(screen.getByLabelText('Formato'), { target: { value: 'csv' } });
    fireEvent.click(screen.getByLabelText('Unir em um arquivo'));
    fireEvent.click(screen.getByLabelText('Deduplicar plataformas (common)'));
    fireEvent.click(screen.getByRole('button', { name: 'Exportar' }));

    await waitFor(() => expect(exportMulti).toHaveBeenCalledTimes(1));
    expect(exportMulti).toHaveBeenCalledWith({
      versions: ['ffx'],
      platforms: ['ps3'],
      format: 'csv',
      merge: true,
      dedupe_platforms: true,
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

  it('erro do backend aparece no alerta e dispara a notificação', async () => {
    exportMulti.mockRejectedValueOnce(new Error('fonte não configurada'));
    render(<MultiExportWindowContent />);

    fireEvent.click(screen.getByLabelText('FFX'));
    fireEvent.click(screen.getByLabelText('Steam'));
    fireEvent.click(screen.getByRole('button', { name: 'Exportar' }));

    expect(await screen.findByRole('alert')).toHaveTextContent('fonte não configurada');
    expect(notifyError).toHaveBeenCalledTimes(1);
  });
});
