import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { FilelistImportDialog } from './filelist-import-dialog';

/**
 * O import por nó do filelist SEMPRE exige o clique em Importar: o preview
 * roda ao escolher o arquivo, mas nada é aplicado automaticamente. O card de
 * resumo só aparece quando há aviso/erro (arquivo limpo fica silencioso).
 */

const mocks = vi.hoisted(() => ({
  selectImportNodeFile: vi.fn(),
  previewImportNode: vi.fn(),
  importNode: vi.fn(),
  selectImageFile: vi.fn(),
  selectImageNodeFile: vi.fn(),
  previewImportImageFile: vi.fn(),
  previewImportImageNodeBinary: vi.fn(),
  importImageFile: vi.fn(),
  importImageNodeBinary: vi.fn(),
  toastSuccess: vi.fn(),
  toastError: vi.fn(),
  toastWarning: vi.fn(),
}));

vi.mock('@/lib/ffx/tree-data', () => ({
  selectImportNodeFile: mocks.selectImportNodeFile,
  previewImportNode: mocks.previewImportNode,
  importNode: mocks.importNode,
  selectImageFile: mocks.selectImageFile,
  selectImageNodeFile: mocks.selectImageNodeFile,
  previewImportImageFile: mocks.previewImportImageFile,
  previewImportImageNodeBinary: mocks.previewImportImageNodeBinary,
  importImageFile: mocks.importImageFile,
  importImageNodeBinary: mocks.importImageNodeBinary,
}));

vi.mock('@/lib/ffx/use-insert-availability', () => ({
  useInsertAvailability: () => ({ available: true, reason: '' }),
}));

vi.mock('@/lib/ffx/toast-logged', () => ({
  loggedToast: Object.assign(vi.fn(), {
    error: mocks.toastError,
    info: vi.fn(),
    success: mocks.toastSuccess,
    warning: mocks.toastWarning,
    loading: vi.fn(),
    message: vi.fn(),
  }),
}));

const target = { id: 'txtres/resident/book/txtres', label: 'txtres/resident/book/txtres' };
const version = 'part1' as never;

function cleanSummary() {
  return {
    compatible: true,
    warnings: [],
    errors: [],
    keys_present: 2,
    keys_missing: 0,
    keys_extra: 0,
    unit_keys: 2,
  };
}

function renderDialog() {
  const onOpenChange = vi.fn();
  const onDone = vi.fn();
  render(
    <FilelistImportDialog
      open
      target={target}
      version={version}
      onOpenChange={onOpenChange}
      onDone={onDone}
    />,
  );
  return { onOpenChange, onDone };
}

beforeEach(() => {
  mocks.selectImportNodeFile.mockReset();
  mocks.previewImportNode.mockReset();
  mocks.importNode.mockReset();
  mocks.selectImageFile.mockReset();
  mocks.selectImageNodeFile.mockReset();
  mocks.previewImportImageFile.mockReset();
  mocks.previewImportImageNodeBinary.mockReset();
  mocks.importImageFile.mockReset();
  mocks.importImageNodeBinary.mockReset();
  mocks.toastSuccess.mockReset();
  mocks.toastError.mockReset();
  mocks.toastWarning.mockReset();
  localStorage.removeItem('ff13.skipIdenticalText');
  mocks.selectImportNodeFile.mockResolvedValue('C:\\in.json');
  mocks.importNode.mockResolvedValue({ changed_texts: 1, warnings: [] });
});

describe('FilelistImportDialog — confirmação manual', () => {
  it('arquivo correto: valida, não importa sozinho e não mostra card limpo', async () => {
    mocks.previewImportNode.mockResolvedValue(cleanSummary());
    renderDialog();

    fireEvent.click(screen.getByRole('button', { name: 'Escolher arquivo…' }));

    await waitFor(() => expect(mocks.previewImportNode).toHaveBeenCalledTimes(1));
    expect(mocks.importNode).not.toHaveBeenCalled();
    expect(screen.queryByText(/Chaves:/)).toBeNull();

    const importar = screen.getByRole('button', { name: 'Importar' });
    expect(importar).toBeEnabled();
    fireEvent.click(importar);

    await waitFor(() => expect(mocks.importNode).toHaveBeenCalledTimes(1));
    expect(mocks.previewImportNode).toHaveBeenCalledWith(version, target.id, 'C:\\in.json', {
      write_mods: true,
      insert_filelist: false,
      skip_identical: false,
    });
    expect(mocks.importNode).toHaveBeenCalledWith(version, target.id, 'C:\\in.json', {
      write_mods: true,
      insert_filelist: false,
      skip_identical: false,
    });
  });

  it('usa a preferência de pular linhas idênticas no preview e no import', async () => {
    localStorage.setItem('ff13.skipIdenticalText', '1');
    mocks.previewImportNode.mockResolvedValue(cleanSummary());
    renderDialog();

    fireEvent.click(screen.getByRole('button', { name: 'Escolher arquivo…' }));

    await waitFor(() => expect(mocks.previewImportNode).toHaveBeenCalledTimes(1));
    expect(mocks.previewImportNode).toHaveBeenCalledWith(version, target.id, 'C:\\in.json', {
      write_mods: true,
      insert_filelist: false,
      skip_identical: true,
    });

    fireEvent.click(screen.getByRole('button', { name: 'Importar' }));
    await waitFor(() => expect(mocks.importNode).toHaveBeenCalledTimes(1));
    expect(mocks.importNode).toHaveBeenCalledWith(version, target.id, 'C:\\in.json', {
      write_mods: true,
      insert_filelist: false,
      skip_identical: true,
    });
  });

  it('import sem mudanças: avisa "nada a importar" em vez de sucesso', async () => {
    mocks.previewImportNode.mockResolvedValue(cleanSummary());
    mocks.importNode.mockResolvedValue({ changed_texts: 0, warnings: ['nada a importar'] });
    renderDialog();

    fireEvent.click(screen.getByRole('button', { name: 'Escolher arquivo…' }));
    await waitFor(() => expect(mocks.previewImportNode).toHaveBeenCalledTimes(1));
    fireEvent.click(screen.getByRole('button', { name: 'Importar' }));

    await waitFor(() => expect(mocks.toastWarning).toHaveBeenCalled());
    expect(mocks.toastSuccess).not.toHaveBeenCalled();
  });

  it('arquivo com aviso: mostra o card e só importa no clique', async () => {
    mocks.previewImportNode.mockResolvedValue({
      ...cleanSummary(),
      warnings: ['linha X: Source divergente'],
    });
    renderDialog();

    fireEvent.click(screen.getByRole('button', { name: 'Escolher arquivo…' }));

    expect(await screen.findByText('Aviso(s) (1)')).toBeInTheDocument();
    expect(mocks.importNode).not.toHaveBeenCalled();

    fireEvent.click(screen.getByRole('button', { name: 'Importar mesmo assim' }));
    await waitFor(() => expect(mocks.importNode).toHaveBeenCalledTimes(1));
  });

  it('arquivo incompatível: mostra o erro e mantém Importar desabilitado', async () => {
    mocks.previewImportNode.mockResolvedValue({
      ...cleanSummary(),
      compatible: false,
      errors: ['nenhuma chave casou'],
    });
    renderDialog();

    fireEvent.click(screen.getByRole('button', { name: 'Escolher arquivo…' }));

    expect(await screen.findByText('Erro(s) (1)')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Incompatível' })).toBeDisabled();
    expect(mocks.importNode).not.toHaveBeenCalled();
  });
});

/**
 * O import de IMAGEM tem duas abas: "Imagem (DDS)" e "Binário pronto". A aba
 * binária não tem conversão (o arquivo já é o binário do jogo): o checkbox
 * Converter fica desmarcado e desabilitado e o destino é só Inserir.
 */
const imageTarget = {
  id: 'imgref-title0',
  label: 'title0.win32.xgr',
  image: true,
  variant: 'a',
};

function renderImageDialog() {
  const onOpenChange = vi.fn();
  const onDone = vi.fn();
  render(
    <FilelistImportDialog
      open
      target={imageTarget}
      version={version}
      onOpenChange={onOpenChange}
      onDone={onDone}
    />,
  );
  return { onOpenChange, onDone };
}

const converterCheckbox = () => screen.getByRole('checkbox', { name: /Converter/ });
const inserirCheckbox = () => screen.getByRole('checkbox', { name: /Inserir/ });

describe('FilelistImportDialog — destino do import de imagem', () => {
  it('aba DDS: Converter e Inserir disponíveis (Converter marcado por padrão)', () => {
    renderImageDialog();

    expect(converterCheckbox()).toBeEnabled();
    expect(converterCheckbox()).toBeChecked();
    expect(inserirCheckbox()).toBeEnabled();
    expect(inserirCheckbox()).not.toBeChecked();
  });

  it('aba binário: Converter desmarcado/desabilitado e Inserir marcado automaticamente', () => {
    renderImageDialog();

    fireEvent.click(screen.getByRole('button', { name: 'Binário pronto' }));

    expect(converterCheckbox()).toBeDisabled();
    expect(converterCheckbox()).not.toBeChecked();
    expect(inserirCheckbox()).toBeEnabled();
    expect(inserirCheckbox()).toBeChecked();
    expect(screen.queryByText('Marque Inserir.')).toBeNull();
    // Inserir já marcado -> há destino, o seletor fica habilitado.
    expect(screen.getByRole('button', { name: 'Escolher arquivo…' })).toBeEnabled();
  });

  it('aba binário: preview e import vão com write_mods=false', async () => {
    mocks.previewImportImageNodeBinary.mockResolvedValue({
      compatible: true,
      binary: true,
      warnings: [],
      errors: [],
    });
    mocks.importImageNodeBinary.mockResolvedValue({ compatible: true, binary: true });
    mocks.selectImageNodeFile.mockResolvedValue('C:\\par\\title0.win32.xgr');
    renderImageDialog();

    fireEvent.click(screen.getByRole('button', { name: 'Binário pronto' }));
    fireEvent.click(screen.getByRole('button', { name: 'Escolher arquivo…' }));

    await waitFor(() => expect(mocks.previewImportImageNodeBinary).toHaveBeenCalledTimes(1));
    expect(mocks.previewImportImageNodeBinary).toHaveBeenCalledWith(
      version,
      imageTarget.id,
      'C:\\par\\title0.win32.xgr',
      { write_mods: false, insert_filelist: true, variant: 'a' },
    );

    fireEvent.click(screen.getByRole('button', { name: 'Importar' }));
    await waitFor(() => expect(mocks.importImageNodeBinary).toHaveBeenCalledTimes(1));
    expect(mocks.importImageNodeBinary).toHaveBeenCalledWith(
      version,
      imageTarget.id,
      'C:\\par\\title0.win32.xgr',
      { write_mods: false, insert_filelist: true, variant: 'a' },
    );
  });

  it('aba DDS: seletor e import de DDS com write_mods=true', async () => {
    mocks.previewImportImageFile.mockResolvedValue({ compatible: true, warnings: [], errors: [] });
    mocks.importImageFile.mockResolvedValue({ compatible: true });
    mocks.selectImageFile.mockResolvedValue('C:\\img\\title0.dds');
    renderImageDialog();

    fireEvent.click(screen.getByRole('button', { name: 'Escolher arquivo…' }));

    await waitFor(() => expect(mocks.previewImportImageFile).toHaveBeenCalledTimes(1));
    expect(mocks.previewImportImageFile).toHaveBeenCalledWith(
      version,
      imageTarget.id,
      'C:\\img\\title0.dds',
      { write_mods: true, insert_filelist: false, variant: 'a' },
    );

    fireEvent.click(screen.getByRole('button', { name: 'Importar' }));
    await waitFor(() => expect(mocks.importImageFile).toHaveBeenCalledTimes(1));
    expect(mocks.importImageFile).toHaveBeenCalledWith(
      version,
      imageTarget.id,
      'C:\\img\\title0.dds',
      { write_mods: true, insert_filelist: false, variant: 'a' },
    );
  });
});
