'use client';

import { Loader2, Save } from 'lucide-react';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { QuadsCanvas } from './quads-canvas';
import { QuadsList } from './quads-list';
import { QuadsToolbar } from './quads-toolbar';
import { useQuads } from './use-quads';

/**
 * Editor de retângulos vanm/veff de um .xfv. A textura vem do ImageEntry
 * (data URL); os retângulos vêm do backend (ImageQuads). Arrastar altera UV
 * e/ou pos; toda proposta passa por clamp nas bordas e checagem de colisão.
 */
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
  const quads = useQuads({ open, version, imageRef, pngData, label });
  const doc = quads.doc;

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
          {quads.busy && !doc ? (
            <p className="flex items-center gap-2 opacity-70">
              <Loader2 className="animate-spin" size={16} /> Lendo quads…
            </p>
          ) : null}
          {quads.error ? <p className="text-sm text-red-400">{quads.error}</p> : null}

          {doc ? (
            <div className="grid h-full grid-cols-1 gap-4 lg:grid-cols-[minmax(0,1fr)_320px]">
              <div className="flex min-h-0 flex-1 flex-col gap-3">
                <QuadsToolbar
                  groups={quads.groups}
                  activeTex={quads.activeTex}
                  showScene={quads.showScene}
                  onSelectTex={quads.selectTexture}
                  onToggleScene={() => quads.setShowScene((value) => !value)}
                />
                <QuadsCanvas
                  doc={doc}
                  activeGroup={quads.activeGroup}
                  displaySize={quads.displaySize}
                  boxRef={quads.boxRef}
                  canvasRef={quads.canvasRef}
                  sceneRef={quads.sceneRef}
                  showScene={quads.showScene}
                  onPointerDown={quads.onPointerDown}
                  onPointerMove={quads.onPointerMove}
                  onPointerUp={quads.onPointerUp}
                />
              </div>

              <QuadsList
                doc={doc}
                activeGroup={quads.activeGroup}
                draft={quads.draft}
                displayOrder={quads.displayOrder}
                selected={quads.selected}
                q={quads.q}
                warning={quads.warning}
                busy={quads.busy}
                displayLabel={quads.displayLabel}
                onSelect={quads.setSelected}
                onReload={() => void quads.load()}
                onClone={() => {
                  const next =
                    quads.displayOrder[
                      (quads.displayOrder.indexOf(quads.selected) + 1) % quads.displayOrder.length
                    ];
                  quads.cloneTo(next);
                }}
              />
            </div>
          ) : null}
        </div>

        <DialogFooter className="shrink-0">
          <span className={`mr-auto text-xs ${quads.dirty ? 'text-amber-400' : 'opacity-50'}`}>
            {quads.dirty ? 'alterações não salvas' : 'sem alterações'}
          </span>
          <Button variant="ghost" onClick={() => onOpenChange(false)}>
            Fechar
          </Button>
          <Button
            disabled={!doc || !quads.dirty || quads.busy || Boolean(quads.warning)}
            title={
              quads.dirty
                ? 'Grava os retângulos alterados em mods/'
                : 'Nenhum retângulo foi alterado'
            }
            onClick={() => void quads.save()}
          >
            <Save size={14} /> {quads.busy ? 'Gravando…' : 'Aplicar em mods/'}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
