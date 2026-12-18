import type { YkdResource, YkdScreen } from '@ff-resources/ui/dto';
import { type ReactNode, useMemo, useState } from 'react';
import { type YkdBlockNode, ykdBlockLabel, ykdBlockTree } from './ykd-model';

/**
 * Lista de blocos AGRUPADA pela cadeia parent (a sidebar antiga era uma lista
 * plana de ~1100 linhas sem como identificar cada uma). Cada linha traz o
 * rótulo derivado dos dados (recorte/texto), o checkbox de visibilidade e o
 * colapso por grupo; o botão "Isolar" esconde tudo fora da subárvore
 * selecionada — o preview desenha TODOS os estados do mesmo elemento
 * (selecionado/não/selecionado/sombra) ao mesmo tempo, então isolar é a
 * forma de enxergar um só.
 */
export function YkdBlocksList({
  blocks,
  resources,
  selectedBlock,
  hiddenBlocks,
  isolated,
  onToggleSelect,
  onToggleHidden,
  onShowAll,
  onIsolate,
}: {
  blocks: NonNullable<YkdScreen['blocks']>;
  resources: Map<number, YkdResource>;
  selectedBlock: number | null;
  hiddenBlocks: Set<number>;
  isolated: number | null;
  onToggleSelect: (index: number) => void;
  onToggleHidden: (index: number) => void;
  onShowAll: () => void;
  onIsolate: () => void;
}) {
  const roots = useMemo(() => ykdBlockTree(blocks), [blocks]);
  const [collapsed, setCollapsed] = useState<Set<number>>(() => new Set());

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
            aria-label={`Mostrar camada ${ordinal} (${ykdBlockLabel(block, resources)})`}
            title="Mostrar/ocultar esta camada no preview"
            onChange={() => onToggleHidden(ordinal)}
          />
          <button
            type="button"
            onClick={() => onToggleSelect(ordinal)}
            className={`min-w-0 flex-1 rounded px-1.5 py-0.5 text-left transition-colors hover:bg-primary/10 ${
              active ? 'bg-primary/15 text-primary' : ''
            } ${visible ? '' : 'opacity-40'}`}
            title={ykdBlockLabel(block, resources)}
          >
            <span className="tabular-nums opacity-60">#{ordinal}</span>{' '}
            <span className="opacity-80">{ykdBlockLabel(block, resources)}</span>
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
          {selectedBlock !== null ? (
            <button
              type="button"
              className={`text-[11px] hover:underline ${
                isolated === selectedBlock ? 'text-primary' : 'text-muted-foreground'
              }`}
              title="Mostra apenas a subárvore da seleção (esconde os outros estados empilhados)"
              onClick={onIsolate}
            >
              {isolated === selectedBlock ? 'de-isolar' : 'isolar'}
            </button>
          ) : null}
          {hiddenBlocks.size > 0 || isolated !== null ? (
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
