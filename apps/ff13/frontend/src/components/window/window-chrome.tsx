'use client';

import { Window } from '@wailsio/runtime';
import { cn } from 'cn';
import { Copy, Minus, Square, X } from 'lucide-react';
import { type ReactNode, useEffect, useRef, useState } from 'react';

/**
 * Chrome da janela filha (frameless): titlebar com região de arrasto
 * (`--wails-draggable: drag`) + botões min/max/fechar do sistema via runtime,
 * bordas de redimensionamento (`--wails-resize: all`) — os controles continuam
 * HTML, mas a janela se comporta como desktop: arrastável, focável, sobre o
 * app. Esc fecha, fechando o mesmo papel do Esc do modal (Radix).
 *
 * titleExtra: conteúdo OPCIONAL na própria titlebar (entre o título e os
 * botões de janela), com no-drag para continuar clicável — a janela de Logs
 * usa para o contador + Limpar morarem na MESMA barra (uma só, sem toolbar
 * extra embaixo).
 *
 * fitContent: a janela nasce com o tamanho do SPEC e, depois do primeiro
 * layout, encolhe/cresce em ALTURA até titlebar + conteúdo (a largura fica a
 * do spec: o formulário é w-full e não tem largura natural). O ResizeObserver
 * reaplica quando o conteúdo muda de altura (binding que chega depois, texto
 * que quebra ao redimensionar) — a janela de config não tem o espaço morto
 * embaixo que o dimensionamento fixo deixava. NÃO recentraliza: o Go ancora a
 * janela no topo-centro da principal e o redimensionamento mantém o topo
 * (crescer desce pela tela em vez de recentralizar e pular de lugar). O fit
 * espera o conteúdo real existir — o Suspense lazy do config renderiza null
 * no primeiro quadro e medir só o padding encolheria a janela a ~0px.
 */
export function WindowChrome({
  title,
  titleExtra,
  children,
  className,
  fitContent = false,
}: {
  title: string;
  titleExtra?: ReactNode;
  children: ReactNode;
  className?: string;
  fitContent?: boolean;
}) {
  const titlebarRef = useRef<HTMLDivElement>(null);
  const contentRef = useRef<HTMLDivElement>(null);
  const [maximised, setMaximised] = useState(false);

  // Tamanho da janela = titlebar + altura NATURAL do conteúdo. O filho do
  // contentRef é um bloco (não estica com o flex-1), então getBoundingClientRect
  // devolve a altura real do conteúdo, inclusive quando a janela ainda está
  // maior que ele.
  useEffect(() => {
    if (!fitContent) return;
    const area = contentRef.current;
    const bar = titlebarRef.current;
    const content = area?.firstElementChild;
    if (!area || !bar || !(content instanceof HTMLElement)) return;

    const applyFit = (): void => {
      // Conteúdo lazy ainda não montado (Suspense fallback null): medir só o
      // padding da casca encolheria a janela para quase zero. O observer
      // reaplica quando o conteúdo real aparece e muda a altura.
      if (content.childElementCount === 0) return;
      const barHeight = bar.getBoundingClientRect().height;
      const contentHeight = content.getBoundingClientRect().height;
      if (barHeight <= 0 || contentHeight <= 0) return;
      // Arredonda para cima: 1px de folga evita a barra de rolagem que
      // apareceria se a área cliente ficasse 1px menor que o conteúdo.
      void Window.SetSize(
        area.getBoundingClientRect().width,
        Math.ceil(barHeight + contentHeight),
      ).catch(() => undefined);
    };

    applyFit();
    const observer = new ResizeObserver(applyFit);
    observer.observe(content);
    return () => observer.disconnect();
  }, [fitContent]);

  useEffect(() => {
    void Window.IsMaximised()
      .then(setMaximised)
      .catch(() => undefined);
  }, []);

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        void Window.Close().catch(() => undefined);
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, []);

  const toggleMaximise = async (): Promise<void> => {
    try {
      if (await Window.IsMaximised()) {
        await Window.Restore();
        setMaximised(false);
      } else {
        await Window.Maximise();
        setMaximised(true);
      }
    } catch {
      // runtime indisponível (build web): janela filha não existe lá.
    }
  };

  return (
    <div className="flex h-screen w-screen flex-col overflow-hidden bg-popover text-popover-foreground [--wails-resize:all]">
      <div
        ref={titlebarRef}
        className="flex h-9 shrink-0 items-center justify-between border-b border-border/60 pr-1 pl-4 select-none [--wails-draggable:drag]"
      >
        <span className="truncate text-xs font-medium text-muted-foreground">{title}</span>
        {titleExtra ? (
          <div className="flex min-w-0 items-center gap-2 [--wails-draggable:no-drag]">
            {titleExtra}
          </div>
        ) : null}
        <div className="flex items-center gap-0.5">
          <button
            type="button"
            className="rounded-md p-1.5 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground [--wails-draggable:no-drag]"
            onClick={() => void Window.Minimise().catch(() => undefined)}
            aria-label="Minimizar"
            title="Minimizar"
          >
            <Minus size={14} />
          </button>
          <button
            type="button"
            className="rounded-md p-1.5 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground [--wails-draggable:no-drag]"
            onClick={() => void toggleMaximise()}
            aria-label={maximised ? 'Restaurar' : 'Maximizar'}
            title={maximised ? 'Restaurar' : 'Maximizar'}
          >
            {maximised ? <Copy size={14} /> : <Square size={14} />}
          </button>
          <button
            type="button"
            className="rounded-md p-1.5 text-muted-foreground transition-colors hover:bg-destructive hover:text-destructive-foreground [--wails-draggable:no-drag]"
            onClick={() => void Window.Close().catch(() => undefined)}
            aria-label="Fechar"
            title="Fechar"
          >
            <X size={14} />
          </button>
        </div>
      </div>
      <div ref={contentRef} className={cn('min-h-0 flex-1 overflow-auto', className)}>
        {children}
      </div>
    </div>
  );
}
