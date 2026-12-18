import type { YkdResource, YkdScreen } from '@ff-resources/ui/dto';
import { type ReactNode, useEffect, useMemo, useRef, useState } from 'react';
import { type YkdBlockNode, type YkdIsolateMode, ykdBlockLabel, ykdBlockTree } from './ykd-model';

/**
 * Lista de blocos AGRUPADA pela cadeia parent (a sidebar antiga era uma lista
 * plana de ~1100 linhas sem como identificar cada uma). Cada linha traz o
 * rótulo derivado dos dados (recorte/texto + posição na tela), o checkbox de
 * visibilidade (marcado exibe, desmarcado some) e o colapso por grupo.
 *
 * O "isolar" é um checkbox de 3 estados: desmarcado (nada), indeterminado
 * (esconde tudo fora da subárvore da seleção) e marcado (esconde tudo menos a
 * própria seleção). O preview estático desenha TODOS os estados do mesmo
 * elemento (ativo/inativo/sombra) ao mesmo tempo; isolar é a forma de enxergar
 * um só. Mexer num checkbox de item derruba o modo: os checkboxes voltam a ser
 * a fonte da verdade.
 */
export function YkdBlocksList({
  blocks,
  resources,
  positions,
  selectedBlock,
  hiddenBlocks,
  isolateMode,
  onToggleSelect,
  onToggleHidden,
  onShowAll,
  onIsolate,
}: {
  blocks: NonNullable<YkdScreen['blocks']>;
  resources: Map<number, YkdResource>;
  positions: Map<number, { x: number; y: number }>;
  selectedBlock: number | null;
  hiddenBlocks: Set<number>;
  isolateMode: YkdIsolateMode;
  onToggleSelect: (index: number) => void;
  onToggleHidden: (index: number) => void;
  onShowAll: () => void;
  onIsolate: () => void;
}) {
  const roots = useMemo(() => ykdBlockTree(blocks), [blocks]);
  const [collapsed, setCollapsed] = useState<Set<number>>(() => new Set());
  const isolateRef = useRef<HTMLInputElement>(null);

  // Checkbox nativo de 3 estados: marcado = only, indeterminado = subtree.
  useEffect(() => {
    if (isolateRef.current) isolateRef.current.indeterminate = isolateMode === 'subtree';
  }, [isolateMode]);

  const labelOf = (ordinal: number, block: (typeof blocks)[number]): string =>
    ykdBlockLabel(block, resources, positions.get(ordinal));

  const toggleCollapsed = (ordinal: number): void =>
    setCollapsed((current) => {
      const next = new Set(current);
      if (next.has(ordinal)) next.delete(ordinal);
      else next.add(ordinal);
      return next;
    });

  const renderNode = (node: YkdBlockNode, depth: number): ReactNode => {
    const { ordinal, block } = node;
    const active = selectedBlock === ordinal;
    const visible = !hiddenBlocks.has(ordinal);
    const isCollapsed = collapsed.has(ordinal);
    const label = labelOf(ordinal, block);
    return (
      <div key={`${block.type}:${block.index}`}>
        <div className="flex items-start gap-1" style={{ marginLeft: depth * 10 }}>
          {node.children.length > 0 ? (
            <button
              type="button"
              className="w-3 shrink-0 text-[9px] opacity-60"
              aria-label={isCollapsed ? 'Expandir grupo' : 'Colapsar grupo'}
              onClick={() => toggleCollapsed(ordinal)}
            >
              {isCollapsed ? '▸' : '▾'}
            </button>
          ) : (
            <span className="w-3 shrink-0" />
          )}
          <input
            type="checkbox"
            className="mt-1 shrink-0"
            checked={visible}
            aria-label={`Mostrar camada ${ordinal} (${label})`}
            title="Marcado exibe, desmarcado some"
            onChange={() => onToggleHidden(ordinal)}
          />
          <button
            type="button"
            onClick={() => onToggleSelect(ordinal)}
            className={`min-w-0 flex-1 rounded px-1.5 py-0.5 text-left transition-colors hover:bg-primary/10 ${
              active ? 'bg-primary/15 text-primary' : ''
            } ${visible ? '' : 'opacity-40'}`}
            title={label}
          >
            <span className="tabular-nums opacity-60">#{ordinal}</span>{' '}
            <span className="opacity-80">{label}</span>
          </button>
        </div>
        {!isCollapsed && node.children.map((child) => renderNode(child, depth + 1))}
      </div>
    );
  };

  return (
    <section className="min-h-0">
      <div className="mb-1 flex items-center justify-between gap-2">
        <h3 className="font-medium">Blocos</h3>
        <div className="flex items-center gap-2">
          <label
            className={`flex items-center gap-1 text-[11px] ${
              selectedBlock === null ? 'opacity-40' : 'cursor-pointer'
            }`}
            title={
              selectedBlock === null
                ? 'Selecione um bloco para isolar'
                : 'Isolar a seleção: 1º estado esconde fora da subárvore; 2º estado esconde tudo menos o bloco; 3º estado desmarca e mostra tudo'
            }
          >
            <input
              ref={isolateRef}
              type="checkbox"
              checked={isolateMode === 'only'}
              disabled={selectedBlock === null}
              onChange={onIsolate}
            />
            isolar
          </label>
          {hiddenBlocks.size > 0 ? (
            <button
              type="button"
              className="text-primary text-[11px] hover:underline"
              onClick={onShowAll}
            >
              Mostrar tudo
            </button>
          ) : (
            <span className="text-muted-foreground text-[11px]">checkbox oculta</span>
          )}
        </div>
      </div>
      <div className="flex flex-col gap-0.5">{roots.map((node) => renderNode(node, 0))}</div>
    </section>
  );
}
