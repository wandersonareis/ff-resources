import { fireEvent, render, screen } from '@testing-library/react';
import type { ReactNode } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';

// O Radix exige pointer events que o jsdom não tem: o item vira um botão
// simples que preserva o contrato (onSelect ao clicar).
vi.mock('@/components/ui/dropdown-menu', () => ({
  DropdownMenuItem: ({ children, onSelect }: { children: ReactNode; onSelect?: () => void }) => (
    <button type="button" onClick={() => onSelect?.()}>
      {children}
    </button>
  ),
}));

import { exportMultiStore } from '@/lib/ffx/export-multi-store';
import { ExportMultiMenuItem } from './export-multi-menu-item';

afterEach(() => {
  exportMultiStore.setState(() => ({ open: false }));
});

describe('ExportMultiMenuItem', () => {
  it('a entrada do menu abre o diálogo multi-escopo pelo store', () => {
    expect(exportMultiStore.state.open).toBe(false);
    render(<ExportMultiMenuItem />);
    fireEvent.click(screen.getByRole('button', { name: /Exportar multi-escopo/ }));
    expect(exportMultiStore.state.open).toBe(true);
  });
});
