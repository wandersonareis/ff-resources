'use client';

import { Copy, Loader2, RotateCcw, Save } from 'lucide-react';
// Editor de retângulos vanm/veff de um .xfv. A textura vem do ImageEntry
// (data URL); os retângulos vêm do backend (ImageQuads). Arrastar altera UV
// e/ou pos; toda proposta passa por clamp nas bordas e checagem de colisão.
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { ImageQuads, ImageQuadsApply } from '@/adapters/ffxresources/imageservice';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  clampRect,
  conflicts,
  normalizeRect,
  type PosBox,
  quadsDirty,
  rescalePos,
  type UVRect,
} from '@/lib/ffx/image-quads';
import { loggedToast as toast } from '@/lib/ffx/toast-logged';

type QuadDTO = {
  index: number;
  vanm: string;
  quadOff: number;
  u0: number;
  v0: number;
  u1: number;
  v1: number;
  x0: number;
  y0: number;
  x1: number;
  y1: number;
  width: number;
  height: number;
  outside: boolean;
};

type TextureGroupDTO = {
  name: string;
  width: number;
  height: number;
  pngData: string;
  quads: QuadDTO[];
  indices: number[];
};

type Doc = {
  ref: string;
  records: Array<{ index: number; name: string; ext: string; offset: number; size: number }>;
  quads: QuadDTO[];
  textures?: TextureGroupDTO[];
  width: number;
  height: number;
  modded: boolean;
};

type Handle = 'move' | 'u0' | 'u1' | 'v0' | 'v1' | 'u0v0' | 'u1v0' | 'u0v1' | 'u1v1';
type Drag = {
  index: number;
  handle: Handle;
  start: UVRect;
  startPos: PosBox;
  origin: { u: number; v: number };
};

const COLORS = [
  '#ff5b5b',
  '#59c8ff',
  '#ffd257',
  '#7dff9b',
  '#d68aff',
  '#ff9d5c',
  '#5affd5',
  '#ff7ab8',
];

const rectOf = (q: QuadDTO): UVRect => ({ u0: q.u0, v0: q.v0, u1: q.u1, v1: q.v1 });
const posOf = (q: QuadDTO): PosBox => ({ x0: q.x0, y0: q.y0, x1: q.x1, y1: q.y1 });

const handlePoints = (x: number, y: number, w: number, h: number) =>
  [
    [x, y],
    [x + w / 2, y],
    [x + w, y],
    [x, y + h / 2],
    [x + w, y + h / 2],
    [x, y + h],
    [x + w / 2, y + h],
    [x + w, y + h],
  ] as Array<[number, number]>;

export function QuadsDialog({
  open,
  onOpenChange,
  version,
  imageRef,
  pngData,
  label,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  version: string;
  imageRef: string;
  pngData: string;
  label: string;
}) {
  const [doc, setDoc] = useState<Doc | null>(null);
  const [draft, setDraft] = useState<QuadDTO[]>([]);
  /** Cópia do estado carregado/gravado — só habilita salvar se divergir. */
  const [baseline, setBaseline] = useState<QuadDTO[]>([]);
  const [selected, setSelected] = useState(0);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [warning, setWarning] = useState('');
  const [drag, setDrag] = useState<Drag | null>(null);
  /** Índice da textura ativa quando o .xfv tem mais de um vtex. */
  const [activeTex, setActiveTex] = useState(0);
  /** A cena é informativa; escondida por padrão para não gerar rolagem. */
  const [showScene, setShowScene] = useState(false);
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const sceneRef = useRef<HTMLCanvasElement>(null);
  const boxRef = useRef<HTMLDivElement>(null);
  const imageRefDom = useRef<HTMLImageElement | null>(null);
  /** Tamanho de exibição do canvas: cabe no box SEM distorcer a proporção. */
  const [displaySize, setDisplaySize] = useState({ w: 512, h: 256 });

  /**
   * Ordem de EXIBIÇÃO (de cima para baixo, esquerda para direita), independente
   * da ordem dos registros no WPD. O índice do backend continua em `q.index`;
   * só os rótulos Q1..Qn e as cores seguem esta ordem visual.
   */
  // Um .xfv pode ter várias vtex (ex.: 512x256 e 512x512). Cada vanm aponta
  // para uma delas pelo hash; nunca misture os quads de texturas diferentes.
  const groups: TextureGroupDTO[] = doc?.textures?.length
    ? doc.textures
    : [
        {
          name: 'vtex',
          width: doc?.width ?? 512,
          height: doc?.height ?? 256,
          pngData,
          quads: draft,
          indices: draft.map((q) => q.index),
        },
      ];
  const activeGroup = groups[Math.min(activeTex, groups.length - 1)];
  const displayOrder = useMemo(
    () =>
      (activeGroup?.indices ?? [])
        .slice()
        .sort((a, b) => draft[a].v0 - draft[b].v0 || draft[a].u0 - draft[b].u0),
    [activeGroup?.indices, draft],
  );
  const displayLabel = (i: number) => `Q${displayOrder.indexOf(i) + 1}`;

  const dirty = quadsDirty(draft, baseline);

  const load = useCallback(async () => {
    setBusy(true);
    setError('');
    try {
      const result = (await ImageQuads(version, imageRef)) as Doc;
      const wanted = label.split('.')[0];
      const idx = result.textures?.findIndex((t) => t.name === wanted) ?? -1;
      const use = idx >= 0 ? idx : 0;
      setDoc(result);
      setDraft(result.quads);
      setBaseline(result.quads.map((q) => ({ ...q })));
      setActiveTex(use);
      setSelected(result.textures?.[use]?.indices?.[0] ?? 0);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  }, [version, imageRef, label]);

  useEffect(() => {
    if (open) void load();
  }, [open, load]);

  const activePng = activeGroup?.pngData || pngData;

  /** Encaixa a textura no box disponível mantendo a proporção (sem stretch). */
  useEffect(() => {
    const box = boxRef.current;
    if (!box || !doc) return;
    const texW = activeGroup?.width ?? doc.width;
    const texH = activeGroup?.height ?? doc.height;
    const fit = () => {
      const pad = 24;
      const availW = Math.max(120, box.clientWidth - pad);
      const availH = Math.max(80, box.clientHeight - pad);
      const scale = Math.min(availW / texW, availH / texH);
      setDisplaySize({
        w: Math.max(120, Math.round(texW * scale)),
        h: Math.max(60, Math.round(texH * scale)),
      });
    };
    fit();
    const ro = new ResizeObserver(fit);
    ro.observe(box);
    return () => ro.disconnect();
  }, [doc, activeGroup?.width, activeGroup?.height]);

  /** Desenha textura + retângulos e a cena (caixas pos). */
  const draw = useCallback(() => {
    const canvas = canvasRef.current;
    if (!canvas || !doc) return;
    const g = canvas.getContext('2d');
    if (!g) return;
    const W = activeGroup?.width ?? doc.width;
    const H = activeGroup?.height ?? doc.height;
    g.clearRect(0, 0, W, H);
    // Área da IMAGEM: cor própria + xadrez fraco mostra onde a textura
    // existe (transparência) e onde é só fundo — fora dela não se pode ir.
    g.fillStyle = '#1b2634';
    g.fillRect(0, 0, W, H);
    const cell = 16;
    g.fillStyle = '#212e3f';
    for (let cy = 0; cy < H; cy += cell) {
      for (let cx = 0; cx < W; cx += cell) {
        if ((cx / cell + cy / cell) % 2 === 0) g.fillRect(cx, cy, cell, cell);
      }
    }
    const img = imageRefDom.current;
    if (img?.complete && img.naturalWidth) g.drawImage(img, 0, 0, W, H);
    // moldura delimitando exatamente a textura
    g.strokeStyle = '#6b83a6';
    g.lineWidth = 1;
    g.strokeRect(0.5, 0.5, W - 1, H - 1);

    displayOrder.forEach((idx, pos) => {
      const q = draft[idx];
      const x = q.u0 * W;
      const y = q.v0 * H;
      const w = (q.u1 - q.u0) * W;
      const h = (q.v1 - q.v0) * H;
      const col = COLORS[pos % COLORS.length];
      g.strokeStyle = col;
      g.lineWidth = idx === selected ? 2 : 1;
      g.setLineDash(q.outside ? [5, 3] : []);
      g.strokeRect(x + 0.5, y + 0.5, Math.max(1, w), Math.max(1, h));
      g.setLineDash([]);
      g.fillStyle = col;
      g.font = 'bold 12px ui-monospace,monospace';
      g.fillText(`Q${pos + 1}`, x + 3, Math.max(11, y + 12));
      if (idx === selected) {
        g.fillStyle = `${col}22`;
        g.fillRect(x, y, Math.max(1, w), Math.max(1, h));
        for (const [hx, hy] of handlePoints(x, y, w, h)) {
          g.fillStyle = '#fff';
          g.fillRect(hx - 3, hy - 3, 6, 6);
          g.strokeStyle = col;
          g.strokeRect(hx - 3, hy - 3, 6, 6);
        }
      }
    });

    const sc = sceneRef.current;
    if (!sc) return;
    const sg = sc.getContext('2d');
    if (!sg) return;
    const SW = sc.width;
    const SH = sc.height;
    sg.fillStyle = '#0a0d12';
    sg.fillRect(0, 0, SW, SH);
    if (!draft.length) return;
    const pad = 22;
    const minX = Math.min(...draft.map((q) => Math.min(q.x0, q.x1)));
    const maxX = Math.max(...draft.map((q) => Math.max(q.x0, q.x1)));
    const minY = Math.min(...draft.map((q) => Math.min(q.y0, q.y1)));
    const maxY = Math.max(...draft.map((q) => Math.max(q.y0, q.y1)));
    const s = Math.min(
      (SW - 2 * pad) / Math.max(0.001, maxX - minX),
      (SH - 2 * pad) / Math.max(0.001, maxY - minY),
    );
    const ox = pad + (SW - 2 * pad - (maxX - minX) * s) / 2;
    const oy = pad + (SH - 2 * pad - (maxY - minY) * s) / 2;
    const px = (x: number) => ox + (x - minX) * s;
    const py = (y: number) => oy + (y - minY) * s;
    displayOrder.forEach((idx, pos) => {
      const q = draft[idx];
      const col = COLORS[pos % COLORS.length];
      const x = px(Math.min(q.x0, q.x1));
      const y = py(Math.max(q.y0, q.y1));
      const w = Math.max(1, Math.abs(q.x1 - q.x0) * s);
      const h = Math.max(1, Math.abs(q.y1 - q.y0) * s);
      sg.strokeStyle = col;
      sg.lineWidth = idx === selected ? 3 : 1;
      sg.strokeRect(x, y, w, h);
      sg.fillStyle = `${col}22`;
      sg.fillRect(x, y, w, h);
      sg.fillStyle = col;
      sg.font = 'bold 11px ui-monospace,monospace';
      sg.fillText(`Q${pos + 1}`, x + 4, y + 13);
    });
  }, [doc, activeGroup?.width, activeGroup?.height, draft, selected, displayOrder]);

  useEffect(() => {
    draw();
  }, [draw]);

  // O canvas da cena só existe quando showScene=true: redesenha ao montar.
  useEffect(() => {
    if (showScene) draw();
  }, [draw, showScene]);

  useEffect(() => {
    if (!activePng) return;
    const img = new Image();
    img.onload = () => {
      imageRefDom.current = img;
      draw();
    };
    img.src = activePng;
  }, [activePng, draw]);

  function pointerUV(e: React.PointerEvent<HTMLCanvasElement>) {
    const c = e.currentTarget;
    const r = c.getBoundingClientRect();
    if (!doc) return { u: 0, v: 0, tol: 0 };
    // u/v já são normalizados 0..1: o retângulo CSS do canvas representa
    // a textura inteira. Multiplicar por doc.width aqui travava tudo em 1.
    return {
      u: Math.max(0, Math.min(1, (e.clientX - r.left) / r.width)),
      v: Math.max(0, Math.min(1, (e.clientY - r.top) / r.height)),
      tol: (8 * doc.width) / r.width, // 8 px de tela em pixels da textura
    };
  }

  function hitHandle(u: number, v: number, tol: number, q: QuadDTO): Handle {
    const W = doc?.width ?? 512;
    const H = doc?.height ?? 256;
    const x0 = q.u0 * W;
    const x1 = q.u1 * W;
    const y0 = q.v0 * H;
    const y1 = q.v1 * H;
    const px = u * W;
    const py = v * H;
    const near = (a: number, b: number) => Math.abs(a - b) <= tol;
    const left = near(px, x0),
      right = near(px, x1),
      top = near(py, y0),
      bottom = near(py, y1);
    if (left && top) return 'u0v0';
    if (right && top) return 'u1v0';
    if (left && bottom) return 'u0v1';
    if (right && bottom) return 'u1v1';
    if (left) return 'u0';
    if (right) return 'u1';
    if (top) return 'v0';
    if (bottom) return 'v1';
    if (px >= x0 && px <= x1 && py >= y0 && py <= y1) return 'move';
    return 'move';
  }

  function onPointerDown(e: React.PointerEvent<HTMLCanvasElement>) {
    if (!doc || !draft.length) return;
    const { u, v, tol } = pointerUV(e);
    const q = draft[selected];
    const handle = hitHandle(u, v, tol, q);
    try {
      e.currentTarget.setPointerCapture(e.pointerId);
    } catch {
      // ponteiros sintéticos (testes) não têm captura ativa
    }
    setDrag({ index: selected, handle, start: rectOf(q), startPos: posOf(q), origin: { u, v } });
  }

  function onPointerMove(e: React.PointerEvent<HTMLCanvasElement>) {
    if (!drag || !doc) return;
    const { u, v } = pointerUV(e);
    const du = u - drag.origin.u;
    const dv = v - drag.origin.v;
    const s = drag.start;
    let proposed: UVRect;
    switch (drag.handle) {
      case 'move':
        proposed = { u0: s.u0 + du, v0: s.v0 + dv, u1: s.u1 + du, v1: s.v1 + dv };
        break;
      case 'u0':
        proposed = { ...s, u0: s.u0 + du };
        break;
      case 'u1':
        proposed = { ...s, u1: s.u1 + du };
        break;
      case 'v0':
        proposed = { ...s, v0: s.v0 + dv };
        break;
      case 'v1':
        proposed = { ...s, v1: s.v1 + dv };
        break;
      case 'u0v0':
        proposed = { u0: s.u0 + du, v0: s.v0 + dv, u1: s.u1, v1: s.v1 };
        break;
      case 'u1v0':
        proposed = { u0: s.u0, v0: s.v0 + dv, u1: s.u1 + du, v1: s.v1 };
        break;
      case 'u0v1':
        proposed = { u0: s.u0 + du, v0: s.v0, u1: s.u1, v1: s.v1 + dv };
        break;
      default:
        proposed = { u0: s.u0, v0: s.v0, u1: s.u1 + du, v1: s.v1 + dv };
    }
    const clamped = clampRect(normalizeRect(proposed));
    const localRects = displayOrder.map((i) => rectOf(draft[i]));
    const hits = conflicts(localRects, displayOrder.indexOf(drag.index), clamped).map(
      (j) => displayOrder[j],
    );
    if (hits.length) {
      setWarning(
        `Colide com ${hits.map((i) => displayLabel(i)).join(', ')} — solte em espaço livre.`,
      );
      return;
    }
    setWarning('');
    const pos = drag.handle === 'move' ? drag.startPos : rescalePos(s, clamped, drag.startPos);
    setDraft((prev) =>
      prev.map((q, i) =>
        i === drag.index
          ? {
              ...q,
              u0: clamped.u0,
              v0: clamped.v0,
              u1: clamped.u1,
              v1: clamped.v1,
              x0: pos.x0,
              y0: pos.y0,
              x1: pos.x1,
              y1: pos.y1,
              width: Math.round((clamped.u1 - clamped.u0) * (doc?.width ?? 512)),
              height: Math.round((clamped.v1 - clamped.v0) * (doc?.height ?? 256)),
              outside: false,
            }
          : q,
      ),
    );
  }

  function onPointerUp() {
    setDrag(null);
  }

  async function save() {
    if (!doc) return;
    setBusy(true);
    setError('');
    try {
      const result = (await ImageQuadsApply(
        version,
        imageRef,
        draft.map((q) => ({
          index: q.index,
          u0: q.u0,
          v0: q.v0,
          u1: q.u1,
          v1: q.v1,
          x0: q.x0,
          y0: q.y0,
          x1: q.x1,
          y1: q.y1,
        })),
      )) as Doc;
      setDoc(result);
      setDraft(result.quads);
      setBaseline(result.quads.map((q) => ({ ...q })));
      toast.success('Quads gravados em mods/. Recarregue a textura para ver o resultado.');
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  }

  /** Reaponta OUTRO quad existente com a forma do selecionado — sem criar geometria. */
  function cloneTo(target: number) {
    if (target === selected) return;
    const src = draft[selected];
    const dst = draft[target];
    const w = src.u1 - src.u0;
    const h = src.v1 - src.v0;
    const rect = clampRect({ u0: dst.u0, v0: dst.v0, u1: dst.u0 + w, v1: dst.v0 + h });
    if (conflicts(draft.map(rectOf), target, rect).length) {
      setWarning('Não há espaço livre abaixo/à direita do quad de destino.');
      return;
    }
    const pos = rescalePos(rectOf(dst), rect, posOf(dst));
    setDraft((prev) =>
      prev.map((q, i) =>
        i === target
          ? {
              ...q,
              ...rect,
              x0: pos.x0,
              y0: pos.y0,
              x1: pos.x1,
              y1: pos.y1,
              width: Math.round(w * (activeGroup?.width ?? doc?.width ?? 512)),
              height: Math.round(h * (activeGroup?.height ?? doc?.height ?? 256)),
              outside: false,
            }
          : q,
      ),
    );
    setSelected(target);
    setWarning('');
    toast.info('Forma copiada para o quad de destino. Arraste-o para o espaço livre.');
  }

  const q = draft[selected];

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="flex max-h-[calc(100vh-2rem)] max-w-6xl flex-col overflow-hidden">
        <DialogHeader className="shrink-0">
          <DialogTitle>Quads vanm/veff — {label}</DialogTitle>
          <DialogDescription>
            Arraste o retângulo para mover; arraste as alças brancas para mudar largura/altura. A
            caixa <code>pos</code> acompanha a proporção para não distorcer o texto.
          </DialogDescription>
        </DialogHeader>

        <div className="min-h-0 flex-1 space-y-3 overflow-y-auto pr-1">
          {busy && !doc ? (
            <p className="flex items-center gap-2 opacity-70">
              <Loader2 className="animate-spin" size={16} /> Lendo quads…
            </p>
          ) : null}
          {error ? <p className="text-sm text-red-400">{error}</p> : null}

          {doc ? (
            <div className="grid h-full grid-cols-1 gap-4 lg:grid-cols-[minmax(0,1fr)_320px]">
              <div className="flex min-h-0 flex-1 flex-col gap-3">
                {groups.length > 1 ? (
                  <div className="flex flex-wrap items-center gap-1">
                    {groups.map((g, gi) => (
                      <Button
                        key={g.name}
                        size="sm"
                        variant={gi === activeTex ? 'default' : 'outline'}
                        title={`Quads que usam a textura ${g.name}`}
                        onClick={() => {
                          setActiveTex(gi);
                          setSelected(g.indices[0] ?? 0);
                        }}
                      >
                        {g.name.slice(0, 12)} · {g.width}×{g.height} · {g.quads.length}q
                      </Button>
                    ))}
                    <Button
                      size="sm"
                      variant={showScene ? 'default' : 'outline'}
                      title="Mostra/oculta a caixa de posições (cena)"
                      onClick={() => setShowScene((v) => !v)}
                    >
                      Cena {showScene ? 'on' : 'off'}
                    </Button>
                  </div>
                ) : null}
                <div
                  ref={boxRef}
                  className="flex min-h-[110px] flex-1 items-center justify-center rounded-md border border-border bg-[#0a0e14] p-3"
                >
                  <canvas
                    ref={canvasRef}
                    width={activeGroup?.width ?? doc.width}
                    height={activeGroup?.height ?? doc.height}
                    style={{ width: displaySize.w, height: displaySize.h }}
                    className="cursor-crosshair image-pixelated touch-none rounded-sm shadow-lg"
                    onPointerDown={onPointerDown}
                    onPointerMove={onPointerMove}
                    onPointerUp={onPointerUp}
                    onPointerCancel={onPointerUp}
                  />
                </div>
                <div className="flex flex-wrap items-center gap-3 text-[11px] opacity-70">
                  <span className="flex items-center gap-1">
                    <span className="inline-block h-3 w-3 border border-[#6b83a6] bg-[#1b2634]" />
                    área da imagem {activeGroup?.width ?? doc.width}×
                    {activeGroup?.height ?? doc.height}
                  </span>
                  <span className="flex items-center gap-1">
                    <span className="inline-block h-3 w-3 bg-[#0a0e14]" />
                    fundo do box
                  </span>
                  <span>Os retângulos ficam travados dentro da área da imagem (UV 0..1).</span>
                </div>
                {showScene ? (
                  <>
                    <p className="text-xs opacity-60">Cena (pos.xy):</p>
                    <canvas
                      ref={sceneRef}
                      width={640}
                      height={240}
                      className="h-[80px] w-full border border-border object-contain"
                    />
                  </>
                ) : null}
              </div>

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
                            onClick={() => setSelected(idx)}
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
                      pos: {q.x0.toFixed(3)}..{q.x1.toFixed(3)} / {q.y0.toFixed(3)}..
                      {q.y1.toFixed(3)}
                    </p>
                    {q.outside ? (
                      <p className="text-amber-400">UV degenerado/fora da textura.</p>
                    ) : null}
                  </div>
                ) : null}

                {warning ? (
                  <p className="rounded bg-amber-950 p-2 text-xs text-amber-300">{warning}</p>
                ) : null}

                <div className="flex flex-wrap gap-1">
                  <Button
                    size="sm"
                    variant="outline"
                    onClick={() => void load()}
                    title="Recarregar do arquivo"
                  >
                    <RotateCcw size={14} /> Recarregar
                  </Button>
                  <Button
                    size="sm"
                    variant="outline"
                    disabled={busy || draft.length < 2}
                    onClick={() =>
                      cloneTo(
                        displayOrder[(displayOrder.indexOf(selected) + 1) % displayOrder.length],
                      )
                    }
                  >
                    <Copy size={14} /> Reutilizar forma
                  </Button>
                </div>
                <p className="text-[11px] opacity-60">
                  “Reutilizar forma” reaponta outro quad existente — não cria geometria nova. Criar
                  um 6º quad exige reconstruir a malha vmdl e não é feito aqui.
                </p>
              </div>
            </div>
          ) : null}
        </div>

        <DialogFooter className="shrink-0">
          <span className={`mr-auto text-xs ${dirty ? 'text-amber-400' : 'opacity-50'}`}>
            {dirty ? 'alterações não salvas' : 'sem alterações'}
          </span>
          <Button variant="ghost" onClick={() => onOpenChange(false)}>
            Fechar
          </Button>
          <Button
            disabled={!doc || !dirty || busy || Boolean(warning)}
            title={
              dirty ? 'Grava os retângulos alterados em mods/' : 'Nenhum retângulo foi alterado'
            }
            onClick={() => void save()}
          >
            <Save size={14} /> {busy ? 'Gravando…' : 'Aplicar em mods/'}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
