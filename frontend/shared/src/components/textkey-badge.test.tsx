import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { TextKeyBadge } from './textkey-badge';

afterEach(cleanup);

const KEY =
  'gtk1|ff13|hd|ps3|part1|us|txtres/ev001||000000000042|0123456789abcdef|42|src=us|dst=br';

describe('TextKeyBadge', () => {
  it('mostra a forma curta e guarda a chave completa no title', () => {
    render(<TextKeyBadge value={KEY} />);
    const badge = screen.getByTitle(KEY);
    expect(badge.textContent).toBe('ff13 · ps3 · part1 · us · src');
  });

  it('não renderiza nada para chave ausente, vazia ou não-gtk1', () => {
    const { container } = render(
      <>
        <TextKeyBadge value={undefined} />
        <TextKeyBadge value="" />
        <TextKeyBadge value="0a75a91375b27d44#1|ev001" />
      </>,
    );
    expect(container.innerHTML).toBe('');
  });
});
