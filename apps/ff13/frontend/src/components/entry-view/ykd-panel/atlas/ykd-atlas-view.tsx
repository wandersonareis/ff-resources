import type { YkdResource, YkdScreen } from '@ff-resources/ui/dto';
import { Maximize2, Minus, Plus, Save, Undo2 } from 'lucide-react';
import type { PointerEvent as ReactPointerEvent } from 'react';
import { useEffect, useMemo, useRef, useState } from 'react';
import { toast } from 'sonner';
import type { EntryView } from '@/components/entry-view/entry-view-store';
import { Button } from '@/components/ui/button';
import { drawAtlasCanvas } from './atlas-draw';
import {
  ATLAS_COLORS,
  type AtlasHandle,
  atlasGroups,
  clampSourceRect,
  hitHandle,
  hitTestRect,
  proposeSourceRect,
  resourceRect,
  type SourceRect,
  sameRect,
} from './ykd-atlas-model';

interface DragState {
  index: number;
  handle: AtlasHandle;
  start: SourceRect;
  originX: number;
  originY: number;
}

function rectOf(resource: YkdResource, drafts: Record<number, SourceRect>): SourceRect {
  return drafts[resource.index] ?? resourceRect(resource);
}

function texturePoint(
  event: ReactPointerEvent<HTMLCanvasElement>,
  texture: { width: number; height: number },
): { x: number; y: number; tol: number } {
  const box = event.currentTarget.getBoundingClientRect();
  const x = ((event.clientX - box.left) / box.width) * texture.width;
  const y = ((event.clientY - box.top) / box.height) * texture.height;
  return { x, y, tol: (7 * texture.width) / box.width };
}

const MAX_ZOOM = 5;

export function YkdAtlasView({ view, screen }: { view: EntryView; screen: YkdScreen }) {
  const groups = useMemo(
    () => atlasGroups(screen.resources ?? [], screen.textures ?? {}),
    [screen.resources, screen.textures],
  );
  const [activeName, setActiveName] = useState('');
  const group = groups.find((item) => item.name === activeName) ?? groups[0];
  const [selected, setSelected] = useState<number | null>(null);
  const [hovered, setHovered] = useState<number | null>(null);
  const [drafts, setDrafts] = useState<Record<number, SourceRect>>({});
  const [drag, setDrag] = useState<DragState | null>(null);
  const [applying, setApplying] = useState(false);
  const [zoom, setZoom] = useState(1);
  const [fitScale, setFitScale] = useState(1);
  const [image, setImage] = useState<HTMLImageElement | null>(null);
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const boxRef = useRef<HTMLDivElement>(null);

  const resources = group?.resources ?? [];
  const entries = useMemo(
    () => resources.map((resource) => ({ index: resource.index, rect: rectOf(resource, drafts) })),
    [resources, drafts],
  );
  const dirty = resources.filter(
    (resource) => !sameRect(rectOf(resource, drafts), resourceRect(resource)),
  );
  const selectedResource = resources.find((resource) => resource.index === selected) ?? null;
  const selectedRect = selectedResource ? rectOf(selectedResource, drafts) : null;

  useEffect(() => {
    const png = group?.texture.pngData;
    if (!png) return;
    setImage(null);
    const img = new Image();
    img.onload = () => setImage(img);
    img.src = png;
    return () => {
      img.onload = null;
    };
  }, [group?.texture.pngData]);

  const texW = group?.texture.width ?? 1;
  const texH = group?.texture.height ?? 1;
  // O fit mede o quadro EXTERNO (overflow-hidden): a barra de rolagem que
  // aparece no zoom alto vive no filho e não altera clientWidth/Height aqui,
  // senão o fit oscilaria (some barra → cresce → volta barra → encolhe).
  useEffect(() => {
    const box = boxRef.current;
    if (!box) return;
    const computeFit = () => {
      const scale = Math.min(
        Math.max(96, box.clientWidth - 32) / texW,
        Math.max(96, box.clientHeight - 32) / texH,
      );
      setFitScale(Math.max(0.1, Math.min(4, scale)));
    };
    computeFit();
    const ro = new ResizeObserver(computeFit);
    ro.observe(box);
    return () => ro.disconnect();
  }, [texW, texH]);
  const pixelScale = fitScale * zoom;

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext('2d');
    if (!ctx) return;
    drawAtlasCanvas(ctx, {
      width: texW,
      height: texH,
      image,
      entries,
      selected,
      hovered,
      pixelScale,
    });
  }, [entries, selected, hovered, texW, texH, image, pixelScale]);

  const setRect = (index: number, rect: SourceRect): void => {
    setDrafts((current) => ({ ...current, [index]: rect }));
  };

  const pickAtlas = (name: string): void => {
    setActiveName(name);
    setSelected(null);
    setHovered(null);
    setZoom(1);
  };

  const onPointerDown = (event: ReactPointerEvent<HTMLCanvasElement>): void => {
    if (!group || !selectedRect) return;
    const point = texturePoint(event, group.texture);
    let index = selected;
    let handle: AtlasHandle | null = null;
    if (selected !== null) handle = hitHandle(point.x, point.y, selectedRect, point.tol);
    if (selected === null || !handle) {
      const hit = hitTestRect(entries, point.x, point.y);
      if (hit === null) {
        setSelected(null);
        return;
      }
      index = hit;
      handle = 'move';
      setSelected(hit);
    }
    if (index === null || !handle) return;
    const target = entries.find((entry) => entry.index === index);
    if (!target) return;
    try {
      event.currentTarget.setPointerCapture(event.pointerId);
    } catch {
      // ponteiros sintéticos não têm captura ativa
    }
    setDrag({ index, handle, start: target.rect, originX: point.x, originY: point.y });
  };

  const onPointerMove = (event: ReactPointerEvent<HTMLCanvasElement>): void => {
    if (!drag || !group) return;
    const point = texturePoint(event, group.texture);
    const raw = proposeSourceRect(
      drag.start,
      drag.handle,
      point.x - drag.originX,
      point.y - drag.originY,
    );
    setRect(drag.index, clampSourceRect(raw, texW, texH));
  };

  const onPointerUp = (): void => setDrag(null);

  const updateField = (field: keyof SourceRect, value: number): void => {
    if (!selectedResource || !selectedRect || !Number.isFinite(value)) return;
    setRect(
      selectedResource.index,
      clampSourceRect({ ...selectedRect, [field]: value }, texW, texH),
    );
  };

  const resetSelected = (): void => {
    if (selected === null) return;
    setDrafts((current) => {
      const next = { ...current };
      delete next[selected];
      return next;
    });
  };

  const applyAll = async (): Promise<void> => {
    if (!dirty.length) return;
    setApplying(true);
    const saved: number[] = [];
    try {
      for (const resource of dirty) {
        const rect = rectOf(resource, drafts);
        await view.actions.applyYkdResourceSource(resource.index, {
          sourceX: rect.x,
          sourceY: rect.y,
          sourceWidth: rect.w,
          sourceHeight: rect.h,
        });
        saved.push(resource.index);
      }
      setDrafts((current) => {
        const next = { ...current };
        for (const index of saved) delete next[index];
        return next;
      });
      toast.success(`${saved.length} recorte(s) gravado(s) em mods/.`);
    } catch (error) {
      setDrafts((current) => {
        const next = { ...current };
        for (const index of saved) delete next[index];
        return next;
      });
      toast.error(error instanceof Error ? error.message : String(error));
    } finally {
      setApplying(false);
    }
  };

  if (!group) {
    return (
      <p className="mt-8 text-sm opacity-70">
        Nenhum atlas com recorte editável (Fragment/Extra) resolvido nesta tela.
      </p>
    );
  }
  const displayW = Math.max(1, Math.round(texW * pixelScale));
  const displayH = Math.max(1, Math.round(texH * pixelScale));
  const ordinal = (index: number) => entries.findIndex((entry) => entry.index === index) + 1;

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-2">
      <div className="flex flex-wrap items-center gap-2">
        <select
          value={group.name}
          onChange={(event) => pickAtlas(event.target.value)}
          className="max-w-[260px] rounded border bg-background px-2 py-1 text-xs"
          title="Atlas do .ykd"
        >
          {groups.map((item) => (
            <option key={item.name} value={item.name}>
              {item.name} · {item.texture.width}×{item.texture.height} · {item.resources.length}{' '}
              recortes
            </option>
          ))}
        </select>
        <Button
          size="icon"
          variant="ghost"
          className="size-7"
          title="Diminuir zoom"
          onClick={() => setZoom((z) => Math.max(0.5, z / 1.25))}
        >
          <Minus size={14} />
        </Button>
        <span className="w-12 text-center text-xs tabular-nums">{Math.round(zoom * 100)}%</span>
        <Button
          size="icon"
          variant="ghost"
          className="size-7"
          title="Aumentar zoom"
          onClick={() => setZoom((z) => Math.min(MAX_ZOOM, z * 1.25))}
        >
          <Plus size={14} />
        </Button>
        <Button
          size="sm"
          variant="ghost"
          className="h-7 gap-1 px-2 text-xs"
          onClick={() => setZoom(1)}
        >
          <Maximize2 size={13} /> Encaixar
        </Button>
        <span className="ml-auto text-xs opacity-70">
          {dirty.length ? `${dirty.length} alterado(s)` : 'sem alterações'}
        </span>
        <Button
          size="sm"
          variant="ghost"
          className="h-7 px-2 text-xs"
          disabled={!dirty.length || applying}
          onClick={() => setDrafts({})}
        >
          <Undo2 size={13} /> Descartar
        </Button>
        <Button
          size="sm"
          className="h-7 gap-1 px-2 text-xs"
          disabled={!dirty.length || applying}
          onClick={() => void applyAll()}
        >
          <Save size={13} /> {applying ? 'Gravando…' : 'Aplicar em mods/'}
        </Button>
      </div>

      <div className="flex min-h-0 flex-1 gap-3">
        <div
          ref={boxRef}
          className="min-w-0 flex-1 overflow-hidden rounded-md border border-border bg-[#0a0e14]"
        >
          <div className="h-full w-full overflow-auto p-4">
            <div
              style={{ width: displayW, height: displayH, position: 'relative' }}
              className="mx-auto"
            >
              <canvas
                ref={canvasRef}
                width={texW}
                height={texH}
                style={{
                  width: displayW,
                  height: displayH,
                  imageRendering: 'pixelated',
                  touchAction: 'none',
                }}
                className="block cursor-crosshair rounded-sm shadow-lg"
                onPointerDown={onPointerDown}
                onPointerMove={onPointerMove}
                onPointerUp={onPointerUp}
                onPointerCancel={onPointerUp}
              />
            </div>
          </div>
        </div>

        <aside className="flex w-80 shrink-0 flex-col gap-3 overflow-auto border-l border-border pl-3 text-xs">
          <p className="leading-4 opacity-70">
            A área do retângulo é o recorte da área útil do fragmento na textura (editável em
            X/Y/L/A).
          </p>

          {selectedResource && selectedRect ? (
            <section className="space-y-2 rounded-md border border-border p-2">
              <div className="flex items-center justify-between gap-2">
                <h3 className="font-medium">
                  R{ordinal(selectedResource.index)} · recurso #{selectedResource.index} ·{' '}
                  {selectedResource.typeName}
                </h3>
                <button
                  type="button"
                  className="text-[11px] underline opacity-70"
                  onClick={resetSelected}
                >
                  restaurar
                </button>
              </div>
              <div className="grid grid-cols-4 gap-1">
                {(['x', 'y', 'w', 'h'] as const).map((field) => (
                  <label key={field} className="flex flex-col gap-0.5">
                    <span className="opacity-70">
                      {field === 'x'
                        ? 'X'
                        : field === 'y'
                          ? 'Y'
                          : field === 'w'
                            ? 'Largura'
                            : 'Altura'}
                    </span>
                    <input
                      type="number"
                      value={selectedRect[field]}
                      aria-label={`${field} do recorte`}
                      onChange={(event) => updateField(field, Number(event.target.value))}
                      className="w-full rounded border bg-background px-1 py-0.5 text-xs tabular-nums"
                    />
                  </label>
                ))}
              </div>
            </section>
          ) : (
            <p className="opacity-60">
              Clique num retângulo no canvas ou na lista para ajustar o recorte.
            </p>
          )}

          <section className="min-h-0">
            <h3 className="mb-1 font-medium">Retângulos ({resources.length}) — ordem Y→X</h3>
            <div className="max-h-72 overflow-auto rounded border border-border">
              <table className="w-full text-xs">
                <thead className="sticky top-0 bg-background">
                  <tr className="text-left">
                    <th className="px-1.5 py-1">#</th>
                    <th className="px-1.5 py-1">X,Y</th>
                    <th className="px-1.5 py-1">L×A</th>
                    <th className="px-1.5 py-1">view</th>
                  </tr>
                </thead>
                <tbody>
                  {group.resources.map((resource, pos) => {
                    const rect = rectOf(resource, drafts);
                    const active = resource.index === selected;
                    const hot = resource.index === hovered;
                    const color = ATLAS_COLORS[pos % ATLAS_COLORS.length];
                    return (
                      <tr
                        key={resource.index}
                        className={`cursor-pointer ${active ? 'bg-primary/15' : hot ? 'bg-muted' : 'hover:bg-muted/60'}`}
                        onMouseEnter={() => setHovered(resource.index)}
                        onMouseLeave={() =>
                          setHovered((value) => (value === resource.index ? null : value))
                        }
                        onClick={() => setSelected(resource.index)}
                      >
                        <td className="px-1.5 py-1">
                          <span
                            className="mr-1 inline-block size-2 rounded-sm"
                            style={{ background: color }}
                          />
                          R{pos + 1} <span className="opacity-50">#{resource.index}</span>
                        </td>
                        <td className="px-1.5 py-1 font-mono tabular-nums">
                          {rect.x},{rect.y}
                        </td>
                        <td className="px-1.5 py-1 font-mono tabular-nums">
                          {rect.w}×{rect.h}
                        </td>
                        <td className="px-1.5 py-1 font-mono tabular-nums opacity-70">
                          {resource.viewWidth}×{resource.viewHeight}
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
          </section>
        </aside>
      </div>
    </div>
  );
}
