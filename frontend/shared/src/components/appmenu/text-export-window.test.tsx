import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { GameApi } from '../../api/GameApi';
import { setCurrentApi } from '../../api/registry';
import { TextExportWindowContent } from './text-export-window';

afterEach(cleanup);

function fakeApi(): GameApi {
  return {
    selectPointedTextFiles: vi.fn(async () => []),
  } as unknown as GameApi;
}

describe('TextExportWindowContent — versão', () => {
  it('mostra a saída v4 (gtk1) e a compatibilidade de legado', () => {
    setCurrentApi(fakeApi());
    render(<TextExportWindowContent />);

    expect(screen.getByText('v4 · gtk1')).toBeTruthy();
    expect(screen.getByText(/artefatos legados \(v1–v3\)/i)).toBeTruthy();
  });
});
