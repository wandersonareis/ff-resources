import { render } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

const captured = vi.hoisted(() => ({ props: {} as Record<string, unknown> }));

vi.mock('@ff-resources/ui/components/dialogs/translation/translation-cell-dialog', () => ({
  TranslationCellDialog: (props: Record<string, unknown>) => {
    captured.props = props;
    return null;
  },
}));

vi.mock('@/lib/ffx/save-all', () => ({ SOURCE_LANG: 'us' }));

import { TranslationCellDialog } from './translation-cell-dialog';

/**
 * O diálogo de tradução do FFX edita um único slot (`us`): a fonte do par
 * nunca é uma célula editável, então a promoção fica desabilitada mesmo com o
 * callback ligado ao rascunho.
 */
describe('TranslationCellDialog do FFX', () => {
  it('desabilita a promoção e repassa o onPromote do rascunho', () => {
    const onPromote = vi.fn();
    render(
      <TranslationCellDialog
        open
        row={null}
        version="ffx"
        languages={[]}
        hasPrevious={false}
        hasNext={false}
        allowDivergence={false}
        initialDivergent={false}
        onNavigate={() => {}}
        onClosed={() => {}}
        onPromote={onPromote}
      />,
    );

    expect(captured.props.sourceLang).toBe('us');
    expect(captured.props.sourceEditable).toBe(false);
    expect(captured.props.onPromote).toBe(onPromote);
  });
});
