import type { YkdScreen } from '@ff-resources/ui/dto';
import { RotateCcw, Save } from 'lucide-react';
import { useEffect, useMemo, useState } from 'react';
import { toast } from 'sonner';
import type { EntryView } from '@/components/entry-view/entry-view-store';
import { Button } from '@/components/ui/button';

function layerStats(screen: YkdScreen) {
  const info = screen.nowLoading;
  if (!info) return [];
  const resourceByIndex = new Map((screen.resources ?? []).map((res) => [res.index, res]));
  return info.layers.map((layer) => {
    const usages = new Map<number, number>();
    for (const ordinal of layer.slotBlocks) {
      const refs = screen.blocks?.[ordinal]?.resourceIndexes ?? [];
      for (const ref of refs) usages.set(ref, (usages.get(ref) ?? 0) + 1);
    }
    const repeats = [...usages.entries()]
      .filter(([, count]) => count > 1)
      .sort((a, b) => a[0] - b[0])
      .map(([index, count]) => {
        const res = resourceByIndex.get(index);
        return `#${index}${res ? ` (${res.sourceWidth}×${res.sourceHeight})` : ''} ×${count}`;
      });
    return {
      layer,
      resourceCount: layer.resourceIndexes.length,
      slotCount: layer.slotBlocks.length,
      repeats,
    };
  });
}

export function YkdNowLoadingPanel({ view, screen }: { view: EntryView; screen: YkdScreen }) {
  const info = screen.nowLoading;
  const initialText = info?.currentText || 'NOW LOADING...';
  const [text, setText] = useState(initialText);
  const [hidePreRendered, setHidePreRendered] = useState(true);
  const [applying, setApplying] = useState(false);
  const stats = useMemo(() => layerStats(screen), [screen]);

  useEffect(() => {
    if (info?.currentText) setText(info.currentText);
  }, [info?.currentText, info]);

  if (!info) return null;

  const apply = async (textValue: string, hideValue: boolean, success: string): Promise<void> => {
    setApplying(true);
    try {
      await view.actions.applyYkdNowLoading({
        text: textValue,
        hidePreRendered: hideValue,
      });
      toast.success(success);
    } catch (error) {
      toast.error(error instanceof Error ? error.message : String(error));
    } finally {
      setApplying(false);
    }
  };

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-3 overflow-auto rounded-md border border-border p-4 text-xs">
      <div className="space-y-1">
        <h3 className="font-medium">Tradução direta do gr_now_loading</h3>
        <p className="leading-4 opacity-70">
          Layout conhecido (part1/part2): duas camadas de letras em <code>btl_number02</code> com{' '}
          <strong>9 recortes</strong> e <strong>13 posições</strong> cada. Criar recursos novos não
          é permitido no modo seguro; o texto é aplicado nas duas camadas e o espaçamento X/Y dos
          blocos é recalculado. Espaços não consomem bloco.
        </p>
        <p className="leading-4 opacity-70">
          Glifos disponíveis: <code>A-Z 0-9 . % ! ? +</code> e espaço. Texto maior que 13 glifos ou
          com mais de 9 glifos diferentes (mais 1 transparente quando sobram posições) é recusado.
        </p>
      </div>

      <section className="space-y-2 rounded-md border border-border p-3">
        <label className="flex flex-col gap-1">
          <span className="font-medium">Texto alvo</span>
          <input
            type="text"
            value={text}
            onChange={(event) => setText(event.target.value)}
            className="rounded border bg-background px-2 py-1 font-mono text-sm uppercase"
            placeholder="CARREGANDO..."
            aria-label="Texto da tela de loading"
          />
        </label>
        <label className="flex cursor-pointer items-center gap-1.5">
          <input
            type="checkbox"
            checked={hidePreRendered}
            onChange={(event) => setHidePreRendered(event.target.checked)}
          />
          Ocultar camadas pré-renderizadas em <code>nlfont</code> (NOW/LOADING fixos)
        </label>
        <div className="flex flex-wrap items-center gap-2">
          <Button
            size="sm"
            className="h-7 gap-1 px-2 text-xs"
            disabled={applying || !text.trim()}
            onClick={() => void apply(text, hidePreRendered, 'Now Loading atualizado em mods/.')}
          >
            <Save size={13} /> {applying ? 'Gravando…' : 'Aplicar nas duas camadas'}
          </Button>
          <Button
            size="sm"
            variant="ghost"
            className="h-7 gap-1 px-2 text-xs"
            disabled={applying}
            onClick={() => {
              setText('NOW LOADING...');
              setHidePreRendered(false);
              void apply('NOW LOADING...', false, 'Now Loading original restaurado em mods/.');
            }}
          >
            <RotateCcw size={13} /> Restaurar NOW LOADING...
          </Button>
        </div>
      </section>

      <section className="space-y-2">
        <h4 className="font-medium">Limites atuais por camada</h4>
        {stats.map(({ layer, resourceCount, slotCount, repeats }) => (
          <div key={layer.key} className="rounded-md border border-border p-2">
            <div className="flex flex-wrap items-baseline gap-1.5">
              <span className="font-medium">{layer.label}</span>
              <span className="opacity-70">
                {resourceCount} recortes · {slotCount} posições ·{' '}
                {repeats.length > 0 ? `repetidas: ${repeats.join(', ')}` : 'sem repetidas'}
              </span>
            </div>
            <div className="mt-1 flex flex-wrap gap-1 opacity-70">
              {layer.resourceIndexes.map((index) => (
                <span key={index} className="rounded border border-border px-1 py-0.5 font-mono">
                  #{index}
                </span>
              ))}
            </div>
          </div>
        ))}
      </section>

      <p className="leading-4 opacity-60">
        O arquivo original em <code>data/</code> não é alterado; o container é gravado em{' '}
        <code>mods/</code>. O espaçamento é redistribuído para o texto novo, eliminando o vão antigo
        do espaço.
      </p>
    </div>
  );
}
