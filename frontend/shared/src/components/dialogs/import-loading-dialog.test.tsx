import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { ImportLoadingDialog } from './import-loading-dialog';

afterEach(cleanup);

describe('ImportLoadingDialog', () => {
  it('mostra título, detalhe e estado ocupado quando aberto', () => {
    render(
      <ImportLoadingDialog open title="Lendo mods/translated…" detail="Detectando os formatos." />,
    );

    expect(screen.getByText('Lendo mods/translated…')).toBeTruthy();
    expect(screen.getByText('Detectando os formatos.')).toBeTruthy();
    expect(screen.getByRole('status').getAttribute('aria-busy')).toBe('true');
  });

  it('não renderiza nada quando fechado', () => {
    render(<ImportLoadingDialog open={false} title="Lendo mods/translated…" />);
    expect(screen.queryByText('Lendo mods/translated…')).toBeNull();
  });
});
