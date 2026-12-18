import type { YkdItem, YkdTexture } from '@ff-resources/ui/dto';
import { Button } from '@/components/ui/button';
import type { YkdSourceRectDraft } from './ykd-model';

/**
 * Editor do retângulo de corte de um sprite .ykd: os campos SourceX/Y/W/H
 * definem o recorte que o jogo tira da textura atlas (o equivalente 2D dos
 * quads UV de XFV/vanm). Útil quando a imagem do sprite é reeditada/traduzida
 * e o texto (com cedilha/acentos) não cabe mais na célula original.
 */
export function YkdSpriteBox({
  item,
  texture,
  draft,
  setDraft,
  applying,
  applySourceRect,
}: {
  item: YkdItem | null;
  texture: YkdTexture | null;
  draft: YkdSourceRectDraft | null;
  setDraft: (value: YkdSourceRectDraft | null) => void;
  applying: boolean;
  applySourceRect: () => Promise<void>;
}) {
  if (!item || !draft) {
    return (
      <p className="text-muted-foreground text-[11px]">
        Clique num sprite para ajustar o retângulo de corte da textura.
      </p>
    );
  }

  const set = (field: keyof YkdSourceRectDraft, value: number): void =>
    setDraft({ ...draft, [field]: value });
  const maxWidth = texture ? texture.width - draft.sourceX : undefined;
  const maxHeight = texture ? texture.height - draft.sourceY : undefined;
  const unchanged =
    draft.sourceX === item.sourceX &&
    draft.sourceY === item.sourceY &&
    draft.sourceWidth === item.sourceWidth &&
    draft.sourceHeight === item.sourceHeight;

  const fields: Array<[keyof YkdSourceRectDraft, string, number | undefined]> = [
    ['sourceX', 'X', undefined],
    ['sourceY', 'Y', undefined],
    ['sourceWidth', 'Largura', maxWidth],
    ['sourceHeight', 'Altura', maxHeight],
  ];

  return (
    <section className="rounded-md border p-2">
      <h3 className="mb-1 font-medium">Recorte do sprite</h3>
      <p className="text-muted-foreground mb-2 leading-4">
        bloco #{item.blockIndex} · {item.texture ?? 'sem textura'} · atual {item.sourceWidth}×
        {item.sourceHeight}
        {texture ? ` · atlas ${texture.width}×${texture.height}` : ''}
      </p>
      <div className="grid grid-cols-2 gap-1">
        {fields.map(([field, label, max]) => (
          <label key={field} className="flex items-center gap-1">
            <span className="w-12">{label}</span>
            <input
              type="number"
              min={field === 'sourceWidth' || field === 'sourceHeight' ? 1 : 0}
              max={max}
              value={draft[field]}
              aria-label={`${label} do recorte`}
              onChange={(event) => set(field, Number(event.target.value))}
              className="w-16 rounded border bg-background px-1 py-0.5 text-xs tabular-nums"
            />
          </label>
        ))}
      </div>
      <div className="mt-1 flex items-center gap-2">
        <Button
          size="sm"
          className="h-7 px-2 text-xs"
          disabled={applying || unchanged}
          onClick={() => void applySourceRect()}
        >
          {applying ? 'Gravando…' : 'Aplicar'}
        </Button>
        <button
          type="button"
          className="text-[11px] underline opacity-70"
          onClick={() =>
            setDraft({
              sourceX: item.sourceX,
              sourceY: item.sourceY,
              sourceWidth: item.sourceWidth,
              sourceHeight: item.sourceHeight,
            })
          }
        >
          restaurar
        </button>
      </div>
      <p className="mt-1 text-[10px] leading-3 opacity-60">
        recorte que o jogo tira da atlas; o tamanho de exibição não muda
      </p>
    </section>
  );
}
