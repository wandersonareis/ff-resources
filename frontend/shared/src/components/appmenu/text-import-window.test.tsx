import { act, cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { GameApi } from '../../api/GameApi';
import { setCurrentApi } from '../../api/registry';
import type {
  PointedTextGtkInfo,
  PointedTextImportProbe,
  PointedTextImportScan,
} from '../../api/textImport';
import { TextImportWindowContent } from './text-import-window';

afterEach(cleanup);

const gtkInfo: PointedTextGtkInfo[] = [
  {
    label: 'ff13 · hd · steam · part1 · us→br',
    title: 'ff13',
    version: 'hd',
    platform: 'steam',
    part: 'part1',
    src: 'us',
    dst: 'br',
  },
];

function probePair(overrides: Partial<PointedTextImportProbe> = {}): PointedTextImportProbe {
  const binary = { path: '/mods/bin/txtres_us.ztr', name: 'txtres_us.ztr', valid: true };
  const text = {
    path: '/mods/bin/txtres_us.json',
    name: 'txtres_us.json',
    format: 'json',
    format_version: 4,
    compatible: true,
    matched_rows: 1,
  };
  return {
    binary,
    text,
    auto_text: text.path,
    needs_text: false,
    pair: { binary: binary.path, text: text.path },
    compatible_binaries: 1,
    compatible_texts: 1,
    gtk: gtkInfo,
    warnings: [],
    errors: [],
    ...overrides,
  };
}

function probeNeedsText(binaryPath = '/mods/bin/other.ztr'): PointedTextImportProbe {
  return {
    binary: { path: binaryPath, name: binaryPath.split('/').pop() ?? binaryPath, valid: true },
    needs_text: true,
    compatible_binaries: 1,
    compatible_texts: 0,
    warnings: [],
    errors: [],
  };
}

function fakeApi(overrides: Partial<Record<string, unknown>> = {}) {
  const api = {
    selectImportTextBinary: vi.fn(async () => ''),
    selectImportTextArtifact: vi.fn(async () => ''),
    selectImportTextBinaryFolder: vi.fn(async () => ''),
    selectImportTextTextFolder: vi.fn(async () => ''),
    previewPointedTextImport: vi.fn(async () => probePair()),
    scanPointedTextImportFolder: vi.fn(async () => ({
      directory: '/mods',
      binaries: [],
      texts: [],
      compatible_binaries: 0,
      compatible_texts: 0,
      paired_binaries: 0,
      needs_text_folder: false,
      text_found_locally: false,
      warnings: [],
      errors: [],
    })),
    importPointedText: vi.fn(async () => ({
      done: ['/mods/bin/imported/txtres_us.ztr'],
      failed: [],
      skipped: [],
      total: 1,
    })),
    closeWindow: vi.fn(async () => {}),
    ...overrides,
  };
  setCurrentApi(api as unknown as GameApi);
  return api;
}

async function openFolderTab() {
  const tab = screen.getByRole('tab', { name: 'Pasta' });
  await act(async () => {
    fireEvent.mouseDown(tab, { button: 0 });
    fireEvent.click(tab);
  });
  return tab;
}

describe('TextImportWindowContent · aba Arquivo', () => {
  it('botão inicial aponta o binário, carrega o sidecar e tem ícones de pasta nos dois campos', async () => {
    const api = fakeApi({
      selectImportTextBinary: vi.fn(async () => '/mods/bin/txtres_us.ztr'),
      previewPointedTextImport: vi.fn(async () => probePair()),
    });
    render(<TextImportWindowContent />);

    // campos com ícone de pasta (aria-label próprio)
    expect(screen.getByRole('button', { name: 'Escolher binário' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Escolher arquivo de texto' })).toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: /Selecionar binário/ }));
    await waitFor(() => expect(api.selectImportTextBinary).toHaveBeenCalledTimes(1));
    await waitFor(() =>
      expect(screen.getByRole('textbox', { name: 'Binário' })).toHaveValue(
        '/mods/bin/txtres_us.ztr',
      ),
    );
    expect(screen.getByRole('textbox', { name: 'Arquivo de texto' })).toHaveValue(
      '/mods/bin/txtres_us.json',
    );
    expect(api.selectImportTextArtifact).not.toHaveBeenCalled();
    await waitFor(() => expect(screen.getByTestId('text-import-probe')).toBeInTheDocument());
    expect(
      within(screen.getByTestId('text-import-probe')).getByText('texto compatível'),
    ).toBeInTheDocument();
    expect(screen.getByText(/GTK:/)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Importar' })).toBeEnabled();

    fireEvent.click(screen.getByRole('button', { name: 'Importar' }));
    await waitFor(() =>
      expect(api.importPointedText).toHaveBeenCalledWith({
        binary: '/mods/bin/txtres_us.ztr',
        text: '/mods/bin/txtres_us.json',
      }),
    );
  });

  it('sem texto ao lado abre o diálogo de texto; reusar o botão inicial reseta a seleção anterior', async () => {
    const selectBinary = vi
      .fn()
      .mockResolvedValueOnce('/mods/bin/txtres_us.ztr')
      .mockResolvedValueOnce('/mods/bin/other.ztr');
    const selectText = vi.fn(async () => '');
    const preview = vi.fn(async (req: { binary: string; text?: string }) => {
      if (req.binary.endsWith('txtres_us.ztr') && !req.text) return probePair();
      return probeNeedsText(req.binary);
    });
    const api = fakeApi({
      selectImportTextBinary: selectBinary,
      selectImportTextArtifact: selectText,
      previewPointedTextImport: preview,
    });
    render(<TextImportWindowContent />);

    const initial = screen.getByRole('button', { name: /Selecionar binário/ });
    fireEvent.click(initial);
    await waitFor(() =>
      expect(screen.getByRole('textbox', { name: 'Arquivo de texto' })).toHaveValue(
        '/mods/bin/txtres_us.json',
      ),
    );

    // reusa o botão inicial: binário novo sem sidecar → limpa o texto e pede o diálogo
    fireEvent.click(initial);
    await waitFor(() => expect(selectText).toHaveBeenCalledTimes(1));
    await waitFor(() =>
      expect(screen.getByRole('textbox', { name: 'Arquivo de texto' })).toHaveValue(''),
    );
    expect(screen.getByRole('textbox', { name: 'Binário' })).toHaveValue('/mods/bin/other.ztr');
    expect(screen.getByText(/Nenhum texto compatível ao lado/i)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Importar' })).toBeDisabled();
    expect(api.selectImportTextBinary).toHaveBeenCalledTimes(2);
  });

  it('ícone de pasta do texto troca o arquivo e ativa o par incompatível→compatível', async () => {
    const selectText = vi.fn(async () => '/mods/textos/x.json');
    const preview = vi.fn(async (req: { binary: string; text?: string }) => {
      if (!req.text) return probeNeedsText('/mods/bin/txtres_us.ztr');
      return probePair({
        binary: { path: '/mods/bin/txtres_us.ztr', name: 'txtres_us.ztr', valid: true },
        text: {
          path: req.text,
          name: 'x.json',
          format: 'json',
          format_version: 4,
          compatible: true,
          matched_rows: 2,
        },
        auto_text: '',
        pair: { binary: '/mods/bin/txtres_us.ztr', text: req.text },
      });
    });
    const api = fakeApi({
      selectImportTextBinary: vi.fn(async () => '/mods/bin/txtres_us.ztr'),
      selectImportTextArtifact: selectText,
      previewPointedTextImport: preview,
    });
    render(<TextImportWindowContent />);

    fireEvent.click(screen.getByRole('button', { name: /Selecionar binário/ }));
    await waitFor(() => expect(selectText).toHaveBeenCalledTimes(1));
    await waitFor(() =>
      expect(screen.getByRole('textbox', { name: 'Arquivo de texto' })).toHaveValue(
        '/mods/textos/x.json',
      ),
    );
    await waitFor(() => expect(screen.getByRole('button', { name: 'Importar' })).toBeEnabled());
    fireEvent.click(screen.getByRole('button', { name: 'Importar' }));
    await waitFor(() =>
      expect(api.importPointedText).toHaveBeenCalledWith({
        binary: '/mods/bin/txtres_us.ztr',
        text: '/mods/textos/x.json',
      }),
    );
  });
});

describe('TextImportWindowContent · aba Pasta', () => {
  function scanBase(overrides: Partial<PointedTextImportScan> = {}): PointedTextImportScan {
    return {
      directory: '/mods',
      binaries: [
        {
          path: '/mods/a/txtres_us.ztr',
          name: 'txtres_us.ztr',
          valid: true,
          text_path: '/textos/a.json',
          text_name: 'a.json',
        },
        {
          path: '/mods/b/txtres_us.ztr',
          name: 'txtres_us.ztr',
          valid: true,
          text_path: '/textos/a.json',
          text_name: 'a.json',
        },
      ],
      texts: [
        {
          path: '/textos/a.json',
          name: 'a.json',
          format: 'json',
          format_version: 4,
          compatible: true,
          matched_units: 2,
          matched_binaries: 2,
        },
      ],
      compatible_binaries: 2,
      compatible_texts: 2,
      paired_binaries: 2,
      needs_text_folder: false,
      text_found_locally: false,
      gtk: gtkInfo,
      versions: ['part1', 'part2'],
      platforms: ['steam', 'ps3'],
      warnings: [],
      errors: [],
      ...overrides,
    };
  }

  it('pede a pasta de textos quando não acha texto ao lado; resumo com contagens iguais em verde e info', async () => {
    const scan = vi
      .fn()
      .mockResolvedValueOnce(
        scanBase({
          compatible_texts: 0,
          paired_binaries: 0,
          needs_text_folder: true,
          binaries: [
            { path: '/mods/a/txtres_us.ztr', name: 'txtres_us.ztr', valid: true },
            { path: '/mods/b/txtres_us.ztr', name: 'txtres_us.ztr', valid: true },
          ],
          texts: [],
          gtk: [],
          versions: [],
          platforms: [],
          warnings: [
            'Nenhum texto compatível ao lado dos binários — aponte a pasta que contém os textos.',
          ],
        }),
      )
      .mockResolvedValueOnce(scanBase({ text_directory: '/mods/translated/text' }));
    const selectTextFolder = vi.fn(async () => '/mods/translated/text');
    const api = fakeApi({
      scanPointedTextImportFolder: scan,
      selectImportTextTextFolder: selectTextFolder,
    });
    render(<TextImportWindowContent />);
    await openFolderTab();

    fireEvent.change(screen.getByRole('textbox', { name: 'Pasta dos binários' }), {
      target: { value: '/mods' },
    });
    fireEvent.click(screen.getByRole('button', { name: 'Escanear' }));

    await waitFor(() => expect(selectTextFolder).toHaveBeenCalledTimes(1));
    await waitFor(() => expect(scan).toHaveBeenCalledTimes(2));
    expect(scan).toHaveBeenLastCalledWith({
      directory: '/mods',
      text_directory: '/mods/translated/text',
    });
    await waitFor(() => expect(screen.getByTestId('text-import-scan')).toBeInTheDocument());
    expect(screen.getByRole('textbox', { name: 'Pasta dos textos' })).toHaveValue(
      '/mods/translated/text',
    );
    expect(screen.getByTestId('text-import-binaries')).toHaveTextContent('2 binário(s)');
    expect(screen.getByTestId('text-import-texts')).toHaveTextContent('2 texto(s)');
    expect(screen.getByTestId('text-import-binaries')).toHaveClass('text-success');
    expect(screen.getByTestId('text-import-texts')).toHaveClass('text-success');
    expect(screen.getByText(/Versões:/)).toHaveTextContent('FFXIII, FFXIII-2');
    expect(screen.getByText(/Plataformas:/)).toHaveTextContent('Steam, PS3');
    expect(screen.getByTestId('text-import-gtk')).toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: 'Importar' }));
    await waitFor(() =>
      expect(api.importPointedText).toHaveBeenCalledWith({
        binary_folder: '/mods',
        text_folder: '/mods/translated/text',
      }),
    );
  });

  it('com texto local não pede pasta de textos e destaca a diferença sem verde', async () => {
    const scan = vi
      .fn()
      .mockResolvedValueOnce(
        scanBase({
          compatible_binaries: 3,
          compatible_texts: 1,
          paired_binaries: 1,
          text_found_locally: true,
          needs_text_folder: false,
          versions: ['part1'],
          platforms: ['steam'],
        }),
      )
      .mockResolvedValueOnce(
        scanBase({
          compatible_binaries: 3,
          compatible_texts: 1,
          paired_binaries: 1,
          text_found_locally: true,
          needs_text_folder: false,
          versions: ['part1'],
          platforms: ['steam'],
        }),
      );
    const selectTextFolder = vi.fn(async () => '/nao/deve/abrir');
    const api = fakeApi({
      scanPointedTextImportFolder: scan,
      selectImportTextTextFolder: selectTextFolder,
    });
    render(<TextImportWindowContent />);
    await openFolderTab();

    fireEvent.change(screen.getByRole('textbox', { name: 'Pasta dos binários' }), {
      target: { value: '/mods' },
    });
    fireEvent.click(screen.getByRole('button', { name: 'Escanear' }));

    await waitFor(() => expect(screen.getByTestId('text-import-scan')).toBeInTheDocument());
    expect(selectTextFolder).not.toHaveBeenCalled();
    expect(scan).toHaveBeenCalledTimes(1);
    expect(screen.queryByRole('textbox', { name: 'Pasta dos textos' })).not.toBeInTheDocument();
    expect(screen.getByTestId('text-import-binaries')).toHaveTextContent('3 binário(s)');
    expect(screen.getByTestId('text-import-binaries')).not.toHaveClass('text-success');
    expect(screen.getByTestId('text-import-texts')).not.toHaveClass('text-success');
    expect(screen.getByText(/sem texto/)).toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: 'Importar' }));
    await waitFor(() =>
      expect(api.importPointedText).toHaveBeenCalledWith({ binary_folder: '/mods' }),
    );
  });
});
