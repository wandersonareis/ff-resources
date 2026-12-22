import { render } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

// Captura os props entregues ao diálogo compartilhado sem montar o editor.
const shared = vi.hoisted(() => vi.fn((_props: Record<string, unknown>) => null));

vi.mock('@ff-resources/ui/components/dialogs/translation/translation-cell-dialog', () => ({
  TranslationCellDialog: (props: Record<string, unknown>) => shared(props),
}));

import { TranslationCellDialog } from './translation-cell-dialog';

function renderDialog() {
  render(
    <TranslationCellDialog
      open
      row={null}
      version="part1"
      languages={[]}
      hasPrevious={false}
      hasNext={false}
      allowDivergence={false}
      initialDivergent={false}
      onNavigate={() => {}}
      onClosed={() => {}}
    />,
  );
}

describe('TranslationCellDialog (FF13)', () => {
  it('fixa o slot us e desliga a promoção de tradução', () => {
    renderDialog();
    expect(shared).toHaveBeenCalledTimes(1);
    const props = shared.mock.calls[0][0];
    expect(props).toMatchObject({
      sourceLang: 'us',
      editorLang: 'us',
      filterReferenceLangs: true,
      showReferencesLabel: true,
      // Fonte = pristine em inglês (coluna Original, read-only).
      sourceEditable: false,
    });
    expect(props).not.toHaveProperty('onPromote');
  });
});
