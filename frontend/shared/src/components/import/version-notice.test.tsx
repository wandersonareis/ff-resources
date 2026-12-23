import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { ImportVersionNotice } from './version-notice';

afterEach(cleanup);

describe('ImportVersionNotice', () => {
  it('avisa o legado (<4) e explica o caminho SourceKey', () => {
    render(<ImportVersionNotice formatVersion={3} />);
    expect(screen.getByText('Artefato legado v3')).toBeTruthy();
    expect(screen.getByText(/SourceKey/)).toBeTruthy();
    expect(screen.getByText(/gtk1/)).toBeTruthy();
  });

  it('trata ausente/0 como legado sem inventar número', () => {
    render(<ImportVersionNotice formatVersion={undefined} />);
    expect(screen.getByText('Artefato legado')).toBeTruthy();
  });

  it('na v4 mostra a identidade gtk1 sem aviso', () => {
    render(<ImportVersionNotice formatVersion={4} />);
    expect(screen.getByText('v4 · gtk1')).toBeTruthy();
    expect(screen.getByText(/chave lógica da linha/)).toBeTruthy();
    expect(screen.queryByText(/Artefato legado/)).toBeNull();
  });
});
