import { Copy, RotateCcw } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { COLORS, type Doc, type QuadDTO, type TextureGroupDTO } from './quads-model';

export function QuadsList({
  doc,
  activeGroup,
  draft,
  displayOrder,
  selected,
  q,
  warning,
  busy,
  displayLabel,
  onSelect,
  onReload,
  onClone,
}: {
  doc: Doc;
  activeGroup: TextureGroupDTO | undefined;
  draft: QuadDTO[];
  displayOrder: number[];
  selected: number;
  q: QuadDTO | undefined;
  warning: string;
  busy: boolean;
  displayLabel: (index: number) => string;
  onSelect: (index: number) => void;
  onReload: () => void;
  onClone: () => void;
}) {
  return (
    <div className="space-y-3">
      <div className="max-h-64 overflow-auto rounded border border-border">
        <table className="w-full text-xs">
          <thead className="sticky top-0 bg-background">
            <tr>
              <th className="px-2 py-1 text-left">#</th>
              <th className="px-2 py-1 text-left">vanm</th>
              <th className="px-2 py-1 text-left">UV px</th>
            </tr>
          </thead>
          <tbody>
            {displayOrder.map((idx, pos) => {
              const item = draft[idx];
              return (
                <tr
                  key={`${item.vanm}-${idx}`}
                  className={`cursor-pointer hover:bg-muted ${idx === selected ? 'bg-muted' : ''}`}
                  onClick={() => onSelect(idx)}
                >
                  <td className="px-2 py-1">
                    <span
                      className="mr-1 inline-block h-2 w-2 rounded-sm"
                      style={{ background: COLORS[pos % COLORS.length] }}
                    />
                    Q{pos + 1}
                  </td>
                  <td className="px-2 py-1 font-mono" title={item.vanm}>
                    {item.vanm.slice(0, 10)}
                  </td>
                  <td className="px-2 py-1 font-mono">
                    {Math.round(item.u0 * (activeGroup?.width ?? doc.width))}..
                    {Math.round(item.u1 * (activeGroup?.width ?? doc.width))} /{' '}
                    {Math.round(item.v0 * (activeGroup?.height ?? doc.height))}..
                    {Math.round(item.v1 * (activeGroup?.height ?? doc.height))}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>

      {q ? (
        <div className="rounded border border-border p-3 text-xs space-y-1">
          <p className="font-mono">
            {displayLabel(selected)} · {q.vanm} @ 0x{q.quadOff.toString(16)}
          </p>
          <p>
            largura: {q.width} px · altura: {q.height} px
          </p>
          <p>
            pos: {q.x0.toFixed(3)}..{q.x1.toFixed(3)} / {q.y0.toFixed(3)}..{q.y1.toFixed(3)}
          </p>
          {q.outside ? <p className="text-amber-400">UV degenerado/fora da textura.</p> : null}
        </div>
      ) : null}

      {warning ? (
        <p className="rounded bg-amber-950 p-2 text-xs text-amber-300">{warning}</p>
      ) : null}

      <div className="flex flex-wrap gap-1">
        <Button size="sm" variant="outline" onClick={onReload} title="Recarregar do arquivo">
          <RotateCcw size={14} /> Recarregar
        </Button>
        <Button size="sm" variant="outline" disabled={busy || draft.length < 2} onClick={onClone}>
          <Copy size={14} /> Reutilizar forma
        </Button>
      </div>
      <p className="text-[11px] opacity-60">
        “Reutilizar forma” reaponta outro quad existente — não cria geometria nova. Criar um 6º quad
        exige reconstruir a malha vmdl e não é feito aqui.
      </p>
    </div>
  );
}
