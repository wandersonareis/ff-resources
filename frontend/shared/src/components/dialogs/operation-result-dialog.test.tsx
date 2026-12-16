import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { OperationResultDialog } from './operation-result-dialog';

describe('OperationResultDialog', () => {
  it('mostra o caminho de destino como link clicável que revela no Explorer', () => {
    const reveal = vi.fn();
    render(
      <OperationResultDialog
        open
        result={{
          kind: 'export',
          tone: 'success',
          title: 'Exportar textos',
          summary: '12 arquivo(s) gerado(s)',
          destination: 'D:\\exports',
        }}
        onOpenChange={() => {}}
        onReveal={reveal}
      />,
    );

    const link = screen.getByRole('button', { name: /D:\\exports/ });
    expect(link.getAttribute('title')).toBe('Abrir no Explorer');
    fireEvent.click(link);
    expect(reveal).toHaveBeenCalledWith('D:\\exports');
  });

  it('não mostra botão separado de abrir e renderiza avisos/seções', () => {
    render(
      <OperationResultDialog
        open
        result={{
          kind: 'import',
          tone: 'warning',
          title: 'Importar textos',
          summary: '2 de 4 arquivo(s) importado(s)',
          sections: [{ title: 'Avisos', items: ['x: incompatível'], tone: 'warning' }],
        }}
        onOpenChange={() => {}}
      />,
    );

    expect(screen.queryByRole('button', { name: /Abrir no Explorer/ })).toBeNull();
    // Sem botão Fechar no rodapé: só o X natural do Dialog fecha.
    expect(screen.queryByRole('button', { name: 'Fechar' })).toBeNull();
    expect(screen.getByText('Importar textos')).toBeTruthy();
    expect(screen.getByText('x: incompatível')).toBeTruthy();
  });

  it('limita a seção a 5 linhas e indica quantas faltam', () => {
    const items = ['a1', 'a2', 'a3', 'a4', 'a5', 'a6', 'a7'];
    render(
      <OperationResultDialog
        open
        result={{
          kind: 'export',
          tone: 'success',
          title: 'Exportar textos',
          summary: '7 arquivo(s) gerado(s)',
          sections: [{ title: 'Arquivos gerados', items }],
        }}
        onOpenChange={() => {}}
      />,
    );

    expect(screen.getByText('a5')).toBeTruthy();
    expect(screen.queryByText('a6')).toBeNull();
    expect(screen.queryByText('a7')).toBeNull();
    expect(screen.getByText('… e mais 2')).toBeTruthy();
  });
});
