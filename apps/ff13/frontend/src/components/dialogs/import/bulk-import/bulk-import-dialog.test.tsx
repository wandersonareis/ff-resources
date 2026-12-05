import type * as dto from '@ff-resources/ui/dto';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { TooltipProvider } from '@/components/ui/tooltip';
import { BulkImportDialog } from './bulk-import-dialog';

/**
 * Seleção do formato no import em lote: com UM formato detectado em
 * translated/text/<part> ele é marcado sozinho; com 2+ continua sem marcar
 * (o lote lê um formato só e não adivinha qual está atualizado).
 */

const mocks = vi.hoisted(() => ({
  previewBulkImport: vi.fn(),
  importBulk: vi.fn(),
  listImportSources: vi.fn(),
  toastError: vi.fn(),
}));

vi.mock('@/lib/ffx/tree-data', () => ({
  previewBulkImport: mocks.previewBulkImport,
  importBulk: mocks.importBulk,
  listImportSources: mocks.listImportSources,
}));

vi.mock('@/lib/ffx/use-insert-availability', () => ({
  useInsertAvailability: () => ({ available: true, reason: '' }),
}));

vi.mock('@/lib/ffx/error-handler', () => ({
  parseError: (error: unknown) => String(error),
}));

vi.mock('@/lib/ffx/toast-logged', () => ({
  loggedToast: Object.assign(vi.fn(), {
    error: mocks.toastError,
    info: vi.fn(),
    success: vi.fn(),
    warning: vi.fn(),
    loading: vi.fn(),
    message: vi.fn(),
  }),
}));

const JSON_FORMAT: dto.BulkTextFormat = { format: 'json', files: 2, newest_unix: 1_800_000_000 };
const PO_FORMAT: dto.BulkTextFormat = { format: 'po', files: 1, newest_unix: 1_700_000_000 };

function previewOf(formats: dto.BulkTextFormat[], format = ''): dto.BulkImportPreview {
  return {
    mode: 'default',
    format,
    root: 'mods/part1',
    available_formats: formats,
    source_lang: 'us',
    target_lang: 'us',
    binaries: 0,
    texts: 2,
    images: 0,
    selected_binaries: 0,
    selected_texts: format ? 2 : 0,
    selected_images: 0,
    ignored_language_artifacts: 0,
    ignored_texts: 0,
    ignored_images: 0,
    unchanged_texts: 0,
    changed_texts: 0,
    artifacts: [],
    warnings: [],
    errors: [],
    issues: [],
  } as unknown as dto.BulkImportPreview;
}

function emptyPreview(): dto.BulkImportPreview {
  return {
    ...previewOf([]),
    texts: 0,
    selected_texts: 0,
  } as dto.BulkImportPreview;
}

function renderDialog() {
  return render(
    <TooltipProvider>
      <BulkImportDialog open version={'part1' as never} onOpenChange={() => {}} onDone={() => {}} />
    </TooltipProvider>,
  );
}

beforeEach(() => {
  mocks.previewBulkImport.mockReset();
  mocks.importBulk.mockReset();
  mocks.listImportSources.mockReset();
  mocks.listImportSources.mockResolvedValue(null);
  mocks.toastError.mockReset();
  localStorage.removeItem('ff13.skipIdenticalText');
});

describe('BulkImportDialog — formato do texto', () => {
  it('marca sozinho quando existe um único formato', async () => {
    mocks.previewBulkImport.mockImplementation(async (_v, _m, format: string) =>
      previewOf([JSON_FORMAT], format),
    );

    renderDialog();

    await waitFor(() => expect(screen.getByRole('radio', { name: /JSON/ })).toBeChecked());
    // A marcação dispara um novo preview já com o formato escolhido.
    expect(mocks.previewBulkImport).toHaveBeenCalledWith(
      'part1',
      'default',
      'json',
      expect.anything(),
    );
  });

  it('com mais de um formato continua sem marcar e pede a escolha', async () => {
    mocks.previewBulkImport.mockImplementation(async (_v, _m, format: string) =>
      previewOf([JSON_FORMAT, PO_FORMAT], format),
    );

    renderDialog();

    await waitFor(() => expect(screen.getByRole('radio', { name: /JSON/ })).not.toBeChecked());
    expect(screen.getByRole('radio', { name: /PO/ })).not.toBeChecked();
    expect(screen.getByText(/Nenhum formato selecionado/)).toBeTruthy();
  });

  it('lista fontes detectadas, não pré-marca 2+ e recalcula o neutro', async () => {
    mocks.listImportSources.mockResolvedValue([
      { variant: 'neutral', root: 'translated/text/part1', count: 2, targets: ['u', 'c'] },
      { variant: 'u', root: 'translated/text/part1_u', count: 1, targets: ['u'] },
    ]);
    mocks.previewBulkImport.mockResolvedValue(previewOf([JSON_FORMAT]));

    renderDialog();

    expect(await screen.findByText('Fontes detectadas')).toBeTruthy();
    const neutral = await screen.findByLabelText(/Neutro/);
    const english = await screen.findByLabelText(/Inglês \(u\)/);
    expect(neutral).not.toBeChecked();
    expect(english).not.toBeChecked();

    fireEvent.click(english);
    await waitFor(() => expect(screen.getByText('Japonês')).toBeTruthy());
  });

  it('sincroniza Pular linhas com a preferência do Config', async () => {
    mocks.previewBulkImport.mockImplementation(async (_v, _m, format: string) =>
      previewOf([JSON_FORMAT], format),
    );

    renderDialog();

    const checkbox = await screen.findByRole('checkbox', { name: /Pular linhas idênticas/ });
    expect(checkbox).not.toBeChecked();

    fireEvent.click(checkbox);

    expect(localStorage.getItem('ff13.skipIdenticalText')).toBe('1');
    await waitFor(() =>
      expect(mocks.previewBulkImport).toHaveBeenLastCalledWith(
        'part1',
        'default',
        'json',
        expect.objectContaining({ skip_identical: true }),
      ),
    );
  });
});

describe('BulkImportDialog — fontes vazias', () => {
  it('explica o vazio e não pede para selecionar fonte inexistente', async () => {
    mocks.listImportSources.mockResolvedValue([]);
    mocks.previewBulkImport.mockResolvedValue(emptyPreview());

    renderDialog();

    expect(await screen.findByText('Nada para importar')).toBeTruthy();
    expect(screen.getByText('mods/part1/')).toBeTruthy();
    expect(screen.getByText('mods/translated/text/part1/')).toBeTruthy();
    expect(screen.getByText('mods/translated/images/part1/')).toBeTruthy();
    expect(screen.getByText(/não são fontes do lote/)).toBeTruthy();
    expect(screen.getByText('Incluir exportados')).toBeTruthy();
    expect(screen.queryByText(/Selecione uma fonte acima/)).toBeNull();
    expect(screen.queryByText(/Selecione ao menos uma fonte detectada/)).toBeNull();
    expect(screen.queryByText('Fontes detectadas')).toBeNull();
    expect(screen.getByRole('button', { name: 'Importar' })).toBeDisabled();
  });

  it('no modo Binário aponta só os binários de mods/<part>', async () => {
    mocks.listImportSources.mockResolvedValue([]);
    mocks.previewBulkImport.mockResolvedValue(emptyPreview());

    renderDialog();

    fireEvent.click(await screen.findByRole('radio', { name: 'Binário' }));

    expect(await screen.findByText(/Nenhum binário pronto em/)).toBeTruthy();
    await waitFor(() => expect(screen.queryByText('mods/translated/text/part1/')).toBeNull());
  });
});
