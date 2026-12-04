import {
  type PointerEvent as ReactPointerEvent,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
} from 'react';
import { ImageQuads, ImageQuadsApply } from '@/adapters/ffxresources/imageservice';
import { clampRect, conflicts, normalizeRect, quadsDirty, rescalePos } from '@/lib/ffx/image-quads';
import { loggedToast as toast } from '@/lib/ffx/toast-logged';
import { drawQuadsCanvas, drawSceneCanvas } from './quads-draw';
import {
  type Doc,
  type Drag,
  hitHandle,
  labelFor,
  pointerUV,
  posOf,
  proposeUV,
  type QuadDTO,
  quadPatch,
  rectOf,
  textureGroups,
} from './quads-model';

export function useQuads({
  open,
  version,
  imageRef,
  pngData,
  label,
}: {
  open: boolean;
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

  // Um .xfv pode ter várias vtex (ex.: 512x256 e 512x512). Cada vanm aponta
  // para uma delas pelo hash; nunca misture os quads de texturas diferentes.
  const groups = textureGroups(doc, draft, pngData);
  const activeGroup = groups[Math.min(activeTex, groups.length - 1)];
  /**
   * Ordem de EXIBIÇÃO (de cima para baixo, esquerda para direita), independente
   * da ordem dos registros no WPD. O índice do backend continua em `q.index`;
   * só os rótulos Q1..Qn e as cores seguem esta ordem visual.
   */
  const displayOrder = useMemo(
    () =>
      (activeGroup?.indices ?? [])
        .slice()
        .sort((a, b) => draft[a].v0 - draft[b].v0 || draft[a].u0 - draft[b].u0),
    [activeGroup?.indices, draft],
  );
  const displayLabel = useCallback(
    (index: number) => labelFor(displayOrder, index),
    [displayOrder],
  );

  const dirty = quadsDirty(draft, baseline);
  const activePng = activeGroup?.pngData || pngData;

  const load = useCallback(async () => {
    setBusy(true);
    setError('');
    try {
      const result = (await ImageQuads(version, imageRef)) as Doc;
      const wanted = label.split('.')[0];
      const idx = result.textures?.findIndex((t) => t.name === wanted) ?? -1;
      const use = Math.max(idx, 0);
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

  /** Encaixa a textura no box disponível mantendo a proporção (sem stretch). */
  useEffect(() => {
    const box = boxRef.current;
    if (!box || !doc) return;
    const texW = activeGroup?.width ?? doc.width;
    const texH = activeGroup?.height ?? doc.height;
    const fitCanvas = () => {
      const pad = 24;
      const availW = Math.max(120, box.clientWidth - pad);
      const availH = Math.max(80, box.clientHeight - pad);
      const scale = Math.min(availW / texW, availH / texH);
      setDisplaySize({
        w: Math.max(120, Math.round(texW * scale)),
        h: Math.max(60, Math.round(texH * scale)),
      });
    };
    fitCanvas();
    const ro = new ResizeObserver(fitCanvas);
    ro.observe(box);
    return () => ro.disconnect();
  }, [doc, activeGroup?.width, activeGroup?.height]);

  /** Desenha textura + retângulos e a cena (caixas pos). */
  const draw = useCallback(() => {
    const canvas = canvasRef.current;
    if (!canvas || !doc) return;
    const ctx = canvas.getContext('2d');
    if (!ctx) return;
    drawQuadsCanvas(ctx, {
      width: activeGroup?.width ?? doc.width,
      height: activeGroup?.height ?? doc.height,
      image: imageRefDom.current,
      displayOrder,
      draft,
      selected,
    });

    const scene = sceneRef.current;
    if (!scene) return;
    const sctx = scene.getContext('2d');
    if (!sctx) return;
    drawSceneCanvas(sctx, {
      width: scene.width,
      height: scene.height,
      displayOrder,
      draft,
      selected,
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

  function onPointerDown(e: ReactPointerEvent<HTMLCanvasElement>) {
    if (!doc || !draft.length) return;
    const { u, v, tol } = pointerUV(e, doc);
    const q = draft[selected];
    const handle = hitHandle(u, v, tol, q, doc);
    try {
      e.currentTarget.setPointerCapture(e.pointerId);
    } catch {
      // ponteiros sintéticos (testes) não têm captura ativa
    }
    setDrag({ index: selected, handle, start: rectOf(q), startPos: posOf(q), origin: { u, v } });
  }

  function onPointerMove(e: ReactPointerEvent<HTMLCanvasElement>) {
    if (!drag || !doc) return;
    const { u, v } = pointerUV(e, doc);
    const clamped = clampRect(normalizeRect(proposeUV(drag, u, v)));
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
    const pos =
      drag.handle === 'move' ? drag.startPos : rescalePos(drag.start, clamped, drag.startPos);
    setDraft((prev) =>
      prev.map((q, i) => (i === drag.index ? quadPatch(q, clamped, pos, doc, activeGroup) : q)),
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
      prev.map((q, i) => (i === target ? quadPatch(q, rect, pos, doc, activeGroup) : q)),
    );
    setSelected(target);
    setWarning('');
    toast.info('Forma copiada para o quad de destino. Arraste-o para o espaço livre.');
  }

  const selectTexture = (index: number): void => {
    setActiveTex(index);
    setSelected(groups[index]?.indices[0] ?? 0);
  };

  return {
    doc,
    draft,
    selected,
    setSelected,
    busy,
    error,
    warning,
    activeTex,
    setActiveTex,
    selectTexture,
    showScene,
    setShowScene,
    canvasRef,
    sceneRef,
    boxRef,
    displaySize,
    groups,
    activeGroup,
    displayOrder,
    displayLabel,
    dirty,
    activePng,
    q: draft[selected],
    load,
    save,
    cloneTo,
    onPointerDown,
    onPointerMove,
    onPointerUp,
  };
}
