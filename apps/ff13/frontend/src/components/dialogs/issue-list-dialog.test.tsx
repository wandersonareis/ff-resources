import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { IssueListDialog } from './issue-list-dialog';

/**
 * O botão de copiar dos modais de avisos/erros entrega o que está na tela:
 * uma linha por item, já deduplicado, sem marcadores de lista nem formatação.
 */

const mocks = vi.hoisted(() => ({
  copy: vi.fn(async (_text: string) => true),
  success: vi.fn(),
  error: vi.fn(),
}));

vi.mock('@/lib/ffx/clipboard', () => ({ copyTextToClipboard: mocks.copy }));

vi.mock('@/lib/ffx/toast-logged', () => ({
  loggedToast: Object.assign(vi.fn(), {
    success: mocks.success,
    error: mocks.error,
    info: vi.fn(),
    warning: vi.fn(),
    loading: vi.fn(),
    message: vi.fn(),
  }),
}));

function renderDialog(items: string[]) {
  return render(
    <IssueListDialog
      open
      onOpenChange={() => {}}
      title="Avisos do import (3)"
      description="Itens ignorados."
      items={items}
    />,
  );
}

describe('IssueListDialog — copiar', () => {
  beforeEach(() => {
    mocks.copy.mockClear();
    mocks.success.mockClear();
    mocks.error.mockClear();
  });

  it('copia as linhas exibidas, sem duplicatas e uma por linha', async () => {
    renderDialog([
      'mods/translated/text/a.json: alvo ausente',
      'id2: origem divergente',
      'id2: origem divergente',
    ]);
    fireEvent.click(screen.getByLabelText(/copiar .* como texto/i));

    await waitFor(() =>
      expect(mocks.copy).toHaveBeenCalledWith(
        'mods/translated/text/a.json: alvo ausente\nid2: origem divergente',
      ),
    );
    expect(mocks.success).toHaveBeenCalledTimes(1);
    expect(mocks.error).not.toHaveBeenCalled();
  });

  it('sem itens não mostra o botão', () => {
    renderDialog([]);
    expect(screen.getByText('Nada aqui.')).toBeTruthy();
    expect(screen.queryByLabelText(/copiar .* como texto/i)).toBeNull();
  });

  it('avisa quando o clipboard recusa', async () => {
    mocks.copy.mockResolvedValueOnce(false);
    renderDialog(['id1: alvo ausente']);
    fireEvent.click(screen.getByLabelText(/copiar .* como texto/i));

    await waitFor(() => expect(mocks.error).toHaveBeenCalledTimes(1));
    expect(mocks.success).not.toHaveBeenCalled();
  });
});
