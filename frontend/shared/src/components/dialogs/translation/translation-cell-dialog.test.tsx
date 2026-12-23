import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import * as dto from '../../../dto';
import { TranslationCellDialog, type TranslationCellDialogProps } from './translation-cell-dialog';

// O editor Tiptap não é o alvo do teste: um textarea simples expõe o valor do
// rascunho e o onValueChange do diálogo.
vi.mock('../../../editor/lazy-game-text-editor', () => ({
  LazyGameTextEditor: ({
    value,
    onValueChange,
  }: {
    value: string;
    onValueChange: (next: string) => void;
  }) => (
    <textarea
      aria-label="editor"
      value={value}
      onChange={(event) => onValueChange(event.currentTarget.value)}
    />
  ),
}));

afterEach(cleanup);

function renderDialog(props: Partial<TranslationCellDialogProps> = {}) {
  const onNavigate = vi.fn();
  const onClosed = vi.fn();
  render(
    <TranslationCellDialog
      open
      row={dto.textRow({ index: 1, text: { us: 'Olá' }, source: 'Hello' })}
      version="ff13"
      languages={[]}
      hasPrevious={false}
      hasNext={false}
      allowDivergence={false}
      initialDivergent={false}
      onNavigate={onNavigate}
      onClosed={onClosed}
      {...props}
    />,
  );
  return { onNavigate, onClosed };
}

const promoteButton = () => screen.getByRole('button', { name: /Promover tradução/ });
const editorValue = () => (screen.getByLabelText('editor') as HTMLTextAreaElement).value;

describe('TranslationCellDialog · promover tradução', () => {
  it('promove source+target via callback e limpa o target do rascunho sem salvar', () => {
    const onPromote = vi.fn();
    const { onClosed } = renderDialog({ onPromote });

    expect(promoteButton()).toBeEnabled();
    fireEvent.click(promoteButton());

    expect(onPromote).toHaveBeenCalledWith('Hello', 'Olá');
    // O target promovido sai da célula editável; nada é salvo sozinho.
    expect(editorValue()).toBe('');
    expect(onClosed).not.toHaveBeenCalled();
  });

  it('desabilita sem target, com o motivo no title', () => {
    renderDialog({
      onPromote: vi.fn(),
      row: dto.textRow({ index: 1, text: { us: '' }, source: 'Hello' }),
    });

    expect(promoteButton()).toBeDisabled();
    expect(promoteButton().getAttribute('title')).toBe(
      'Sem tradução target nesta linha para promover',
    );
  });

  it('desabilita quando a fonte não é editável neste contexto', () => {
    renderDialog({ onPromote: vi.fn(), sourceEditable: false });

    expect(promoteButton()).toBeDisabled();
    expect(promoteButton().getAttribute('title')).toBe('A fonte não é editável neste contexto');
  });

  it('desabilita sem o callback do app (promoção indisponível)', () => {
    renderDialog();

    expect(promoteButton()).toBeDisabled();
    expect(promoteButton().getAttribute('title')).toBe('Promoção indisponível neste contexto');
  });
});
