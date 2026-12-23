import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

const exportMultiText = vi.hoisted(() => vi.fn());

vi.mock('@/adapters/ffxresources/textservice', () => ({
  ExportMultiText: exportMultiText,
}));

import type { MultiExportResult } from '@/adapters/ffxresources/backend/services/models';
import { ExportMultiDialog } from './export-multi-dialog';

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

function renderDialog() {
  return render(<ExportMultiDialog open onOpenChange={() => {}} />);
}

beforeEach(() => {
  exportMultiText.mockReset();
});

describe('ExportMultiDialog', () => {
  it('renderiza a seleção de partes, plataformas, variantes e formato', () => {
    renderDialog();
    expect(screen.getByText('Exportar textos multi-escopo')).toBeInTheDocument();
    expect(screen.getByLabelText('Parte 1')).toBeInTheDocument();
    expect(screen.getByLabelText('Parte 3')).toBeInTheDocument();
    expect(screen.getByLabelText('Steam')).toBeInTheDocument();
    expect(screen.getByLabelText('Xbox 360')).toBeInTheDocument();
    expect(screen.getByLabelText('Formato')).toHaveValue('json');
    // Dedupe só existe com “Unir em um arquivo”.
    expect(screen.queryByLabelText('Deduplicar plataformas (common)')).toBeNull();
    fireEvent.click(screen.getByLabelText('Unir em um arquivo'));
    expect(screen.getByLabelText('Deduplicar plataformas (common)')).toBeInTheDocument();
  });

  it('valida seleção vazia sem chamar o backend', () => {
    renderDialog();
    for (const part of ['Parte 1', 'Parte 2', 'Parte 3']) {
      fireEvent.click(screen.getByLabelText(part));
    }
    fireEvent.click(screen.getByRole('button', { name: 'Exportar' }));
    expect(screen.getByRole('alert')).toHaveTextContent('Marque ao menos uma parte.');
    expect(exportMultiText).not.toHaveBeenCalled();
  });

  it('envia a requisição com formato, merge e dedupe da seleção', async () => {
    exportMultiText.mockResolvedValue(RESULT);
    renderDialog();

    // Desmarca parte 3 e PS3, marca a variante c, troca o formato.
    fireEvent.click(screen.getByLabelText('Parte 3'));
    fireEvent.click(screen.getByLabelText('PS3'));
    fireEvent.click(screen.getByLabelText('c'));
    fireEvent.change(screen.getByLabelText('Formato'), { target: { value: 'csv' } });
    fireEvent.click(screen.getByLabelText('Unir em um arquivo'));
    fireEvent.click(screen.getByLabelText('Deduplicar plataformas (common)'));
    fireEvent.click(screen.getByRole('button', { name: 'Exportar' }));

    await waitFor(() =>
      expect(exportMultiText).toHaveBeenCalledWith({
        parts: ['part1', 'part2'],
        platforms: ['steam', 'x360'],
        variants: ['c'],
        format: 'csv',
        merge: true,
        dedupe_platforms: true,
      }),
    );
  });

  it('mostra o resumo do resultado (arquivos, rows, comuns, específicas, …)', async () => {
    exportMultiText.mockResolvedValue(RESULT);
    renderDialog();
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
    renderDialog();
    fireEvent.click(screen.getByRole('button', { name: 'Exportar' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'nenhuma combinação válida na seleção',
    );
    expect(screen.queryByTestId('export-multi-result')).toBeNull();
  });
});
