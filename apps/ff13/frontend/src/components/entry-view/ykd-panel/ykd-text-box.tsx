import type { YkdText } from '@ff-resources/ui/dto';
import type { ChangeEvent } from 'react';
import { Button } from '@/components/ui/button';
import type { YkdTextDraft } from './ykd-model';

export function YkdTextBox({
  selectedBlock,
  selectedText,
  editableFontSize,
  draft,
  setDraft,
  dirty,
  applying,
  applyText,
  discardText,
  restoreOriginal,
}: {
  selectedBlock: number | null;
  selectedText: YkdText | null;
  editableFontSize: boolean;
  draft: YkdTextDraft | null;
  setDraft: (draft: YkdTextDraft) => void;
  dirty: boolean;
  applying: boolean;
  applyText: () => Promise<void>;
  discardText: () => void;
  restoreOriginal: () => void;
}) {
  if (!selectedText || !draft) {
    return (
      <p className="text-muted-foreground text-[11px]">
        Clique numa caixa de texto (tracejada) para ajustar largura, altura e fonte.
      </p>
    );
  }

  const field = (key: keyof YkdTextDraft) => ({
    value: draft[key],
    onChange: (event: ChangeEvent<HTMLInputElement>) =>
      setDraft({ ...draft, [key]: Number(event.target.value) }),
  });

  return (
    <section className="rounded-md border p-2">
      <h3 className="mb-1 font-medium">Caixa de texto — exibição</h3>
      <p className="text-muted-foreground mb-2 leading-4">
        bloco #{selectedBlock} · flags {selectedText.flags} ·{' '}
        {editableFontSize ? `${selectedText.fontSize}px` : `estilo ${selectedText.fontSize}`}
      </p>
      <div className="grid grid-cols-3 gap-1">
        <label className="flex flex-col gap-0.5">
          <span>Largura</span>
          <input
            type="number"
            min={1}
            max={selectedText.maxWidth}
            aria-label="Largura da caixa de texto"
            {...field('width')}
            className="w-full rounded border bg-background px-1 py-0.5 text-xs tabular-nums"
          />
        </label>
        <label className="flex flex-col gap-0.5">
          <span>Altura (0=auto)</span>
          <input
            type="number"
            min={0}
            max={720}
            aria-label="Altura da caixa de texto"
            {...field('height')}
            className="w-full rounded border bg-background px-1 py-0.5 text-xs tabular-nums"
          />
        </label>
        {editableFontSize ? (
          <label className="flex flex-col gap-0.5">
            <span>Fonte px</span>
            <input
              type="number"
              min={4}
              max={128}
              aria-label="Tamanho da fonte"
              {...field('fontSize')}
              className="w-full rounded border bg-background px-1 py-0.5 text-xs tabular-nums"
            />
          </label>
        ) : (
          <label className="flex flex-col gap-0.5">
            <span>Estilo</span>
            <input
              type="text"
              readOnly
              value={selectedText.fontSize}
              aria-label="Estilo da fonte (fixo)"
              className="w-full rounded border bg-muted px-1 py-0.5 text-xs opacity-70"
            />
          </label>
        )}
      </div>
      <div className="mt-2 flex flex-wrap items-center gap-2">
        <Button
          size="sm"
          className="h-7 px-2 text-xs"
          disabled={applying || !dirty}
          onClick={() => void applyText()}
        >
          {applying ? 'Gravando…' : 'Aplicar'}
        </Button>
        <button type="button" className="text-[11px] underline opacity-70" onClick={discardText}>
          descartar
        </button>
        <button
          type="button"
          className="text-[11px] underline opacity-70"
          onClick={restoreOriginal}
        >
          restaurar original
        </button>
      </div>
      <p className="mt-1 text-[10px] leading-3 opacity-60">
        Largura/altura mudam a caixa exibida; fonte (tipo 5) muda os glifos. O recorte de imagem é
        na aba Atlas. Original {selectedText.originalWidth}×
        {selectedText.originalHeight > 0 ? selectedText.originalHeight : 'auto'} ·{' '}
        {selectedText.originalFontSize}
        {editableFontSize ? 'px' : ' (estilo)'} · largura máx. {selectedText.maxWidth}px.
      </p>
    </section>
  );
}
