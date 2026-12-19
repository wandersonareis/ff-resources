import type { YkdScreen } from '@ff-resources/ui/dto';
import { Maximize2, Minus, Plus } from 'lucide-react';
import { Button } from '@/components/ui/button';

export function YkdToolbar({
  entryLabel,
  entryId,
  screen,
  missingCount,
  wireframe,
  usePivot,
  showIds,
  onWireframeChange,
  onUsePivotChange,
  onShowIdsChange,
  zoom,
  onZoomBy,
  onFit,
  onSelectSibling,
  mode,
  onModeChange,
}: {
  mode: 'screen' | 'atlas' | 'animations' | 'nowloading';
  onModeChange: (mode: 'screen' | 'atlas' | 'animations' | 'nowloading') => void;
  entryLabel: string;
  entryId: string;
  screen: YkdScreen;
  missingCount: number;
  wireframe: boolean;
  usePivot: boolean;
  showIds: boolean;
  onWireframeChange: (value: boolean) => void;
  onUsePivotChange: (value: boolean) => void;
  onShowIdsChange: (value: boolean) => void;
  zoom: number;
  onZoomBy: (delta: number) => void;
  onFit: () => void;
  onSelectSibling: (ref: string) => void;
}) {
  return (
    <div className="flex flex-wrap items-center gap-2">
      <div className="mr-auto flex min-w-0 flex-col">
        <span className="truncate font-medium">{entryLabel}</span>
        <span className="text-muted-foreground text-xs">
          {screen.stats.blocks} blocos · {screen.stats.resources} recursos ·{' '}
          {screen.stats.texturedItems} sprites texturizados · {screen.stats.textNodes} textos
          {missingCount > 0 ? ` · ${missingCount} textura(s) ausente(s)` : ''}
        </span>
        <span className="text-muted-foreground text-[10px]">
          camada 2D do .ykd — selecione uma caixa de texto para ajustar a largura; o fundo 3D e o
          conteúdo dos textos não estão no arquivo
        </span>
      </div>

      <div className="flex items-center gap-1 rounded-md border border-border p-0.5">
        <Button
          size="sm"
          variant={mode === 'screen' ? 'default' : 'ghost'}
          className="h-7 px-2 text-xs"
          onClick={() => onModeChange('screen')}
        >
          Tela
        </Button>
        <Button
          size="sm"
          variant={mode === 'atlas' ? 'default' : 'ghost'}
          className="h-7 px-2 text-xs"
          onClick={() => onModeChange('atlas')}
        >
          Atlas
        </Button>
        <Button
          size="sm"
          variant={mode === 'animations' ? 'default' : 'ghost'}
          className="h-7 px-2 text-xs"
          onClick={() => onModeChange('animations')}
        >
          Animações
        </Button>
        {screen.nowLoading ? (
          <Button
            size="sm"
            variant={mode === 'nowloading' ? 'default' : 'ghost'}
            className="h-7 px-2 text-xs"
            onClick={() => onModeChange('nowloading')}
          >
            Now Loading
          </Button>
        ) : null}
      </div>

      {screen.siblings && screen.siblings.length > 1 ? (
        <select
          value={entryId}
          onChange={(event) => onSelectSibling(event.target.value)}
          className="max-w-[240px] rounded border bg-background px-1 py-0.5 text-xs"
          title="Trocar de tela .ykd do mesmo container"
        >
          {screen.siblings.map((sibling) => (
            <option key={sibling.ref} value={sibling.ref}>
              {sibling.name}
            </option>
          ))}
        </select>
      ) : null}

      {mode === 'screen' ? (
        <>
          <label className="flex cursor-pointer items-center gap-1 text-xs">
            <input
              type="checkbox"
              checked={wireframe}
              onChange={(event) => onWireframeChange(event.target.checked)}
            />
            wireframe
          </label>
          <label className="flex cursor-pointer items-center gap-1 text-xs">
            <input
              type="checkbox"
              checked={usePivot}
              onChange={(event) => onUsePivotChange(event.target.checked)}
            />
            pivô
          </label>
          <label className="flex cursor-pointer items-center gap-1 text-xs">
            <input
              type="checkbox"
              checked={showIds}
              onChange={(event) => onShowIdsChange(event.target.checked)}
            />
            IDs
          </label>

          <div className="flex items-center gap-1">
            <Button
              size="icon"
              variant="ghost"
              className="size-7"
              title="Diminuir zoom"
              onClick={() => onZoomBy(-0.1)}
            >
              <Minus size={16} />
            </Button>
            <span className="w-12 text-center text-xs tabular-nums">{Math.round(zoom * 100)}%</span>
            <Button
              size="icon"
              variant="ghost"
              className="size-7"
              title="Aumentar zoom"
              onClick={() => onZoomBy(0.1)}
            >
              <Plus size={16} />
            </Button>
            <Button
              size="sm"
              variant="ghost"
              className="h-7 gap-1 px-2 text-xs"
              title="Encaixar a tela no painel"
              onClick={onFit}
            >
              <Maximize2 size={14} />
              Encaixar
            </Button>
          </div>
        </>
      ) : null}
    </div>
  );
}
