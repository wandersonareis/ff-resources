import type { PointerEvent as ReactPointerEvent, RefObject } from 'react';
import type { Doc, TextureGroupDTO } from './quads-model';

export function QuadsCanvas({
  doc,
  activeGroup,
  displaySize,
  boxRef,
  canvasRef,
  sceneRef,
  showScene,
  onPointerDown,
  onPointerMove,
  onPointerUp,
}: {
  doc: Doc;
  activeGroup: TextureGroupDTO | undefined;
  displaySize: { w: number; h: number };
  boxRef: RefObject<HTMLDivElement | null>;
  canvasRef: RefObject<HTMLCanvasElement | null>;
  sceneRef: RefObject<HTMLCanvasElement | null>;
  showScene: boolean;
  onPointerDown: (e: ReactPointerEvent<HTMLCanvasElement>) => void;
  onPointerMove: (e: ReactPointerEvent<HTMLCanvasElement>) => void;
  onPointerUp: () => void;
}) {
  return (
    <div className="flex min-h-0 flex-1 flex-col gap-3">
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
          área da imagem {activeGroup?.width ?? doc.width}×{activeGroup?.height ?? doc.height}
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
  );
}
