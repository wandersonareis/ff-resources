import type { YkdText } from '@ff-resources/ui/dto';
import { Button } from '@/components/ui/button';

export function YkdTextBox({
  selectedBlock,
  selectedText,
  draftWidth,
  setDraftWidth,
  applying,
  applyWidth,
}: {
  selectedBlock: number | null;
  selectedText: YkdText | null;
  draftWidth: number;
  setDraftWidth: (value: number) => void;
  applying: boolean;
  applyWidth: () => Promise<void>;
}) {
  if (!selectedText) {
    return (
      <p className="text-muted-foreground text-[11px]">
        Clique numa caixa de texto (tracejada) para ajustar a largura.
      </p>
    );
  }

  return (
    <section className="rounded-md border p-2">
      <h3 className="mb-1 font-medium">Caixa de texto</h3>
      <p className="text-muted-foreground mb-2 leading-4">
        bloco #{selectedBlock} · {selectedText.fontSize}px · altura{' '}
        {selectedText.height > 0 ? `${selectedText.height}px` : 'auto'} · flags {selectedText.flags}
      </p>
      <label className="flex items-center gap-2">
        <span className="w-14">Largura</span>
        <input
          type="number"
          min={1}
          max={selectedText.maxWidth}
          value={draftWidth}
          aria-label="Largura da caixa de texto"
          onChange={(event) => setDraftWidth(Number(event.target.value))}
          className="w-20 rounded border bg-background px-1 py-0.5 text-xs tabular-nums"
        />
        <span className="opacity-60">máx. {selectedText.maxWidth}</span>
      </label>
      <input
        type="range"
        min={1}
        max={selectedText.maxWidth}
        value={Math.min(Math.max(draftWidth, 1), selectedText.maxWidth)}
        onChange={(event) => setDraftWidth(Number(event.target.value))}
        className="mt-1 w-full"
      />
      <div className="mt-1 flex items-center gap-2">
        <Button
          size="sm"
          className="h-7 px-2 text-xs"
          disabled={applying || Math.round(draftWidth) === selectedText.width}
          onClick={() => void applyWidth()}
        >
          {applying ? 'Gravando…' : 'Aplicar'}
        </Button>
        <button
          type="button"
          className="text-[11px] underline opacity-70"
          onClick={() => setDraftWidth(selectedText.originalWidth)}
        >
          restaurar
        </button>
      </div>
      <p className="mt-1 text-[10px] leading-3 opacity-60">
        original {selectedText.originalWidth}px · atual {selectedText.width}px · teto 2× (ou +64 px)
        e borda direita da tela
      </p>
    </section>
  );
}
