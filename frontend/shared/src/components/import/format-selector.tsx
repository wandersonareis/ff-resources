'use client';

import type { BulkTextFormat } from '../../dto';
import { importFormatLabel, importFormatUpdated } from '../../lib/import-formats';

/**
 * Seletor de formatos do import de texto. É um componente PURO: não conhece
 * caminho, jogo, part ou versão; recebe a lista detectada pelo backend e
 * devolve a escolha. Sem seleção padrão — o usuário precisa escolher.
 */
export function ImportFormatSelector({
  formats,
  selected,
  onSelect,
  disabled = false,
  emptyText = 'Nenhum artefato de texto detectado nas fontes atuais.',
}: {
  formats: BulkTextFormat[];
  selected: string;
  onSelect: (format: string) => void;
  disabled?: boolean;
  emptyText?: string;
}) {
  return (
    <fieldset className="space-y-1.5">
      <legend className="text-xs font-medium text-muted-foreground">Formato do texto</legend>
      {formats.length === 0 ? (
        <p className="text-xs text-muted-foreground">{emptyText}</p>
      ) : (
        <div className="space-y-1">
          {formats.map((format) => {
            const updated = importFormatUpdated(format);
            return (
              <label
                key={format.format}
                className="flex cursor-pointer items-center gap-2 rounded-md border p-2 text-sm has-checked:border-primary"
              >
                <input
                  type="radio"
                  name="import-text-format"
                  checked={selected === format.format}
                  disabled={disabled}
                  onChange={() => onSelect(format.format)}
                />
                <span className="font-medium">{importFormatLabel(format.format)}</span>
                <span className="ml-auto text-xs text-muted-foreground">
                  {format.files} arquivo(s){updated ? ` · ${updated}` : ''}
                </span>
              </label>
            );
          })}
        </div>
      )}
      {formats.length > 0 && selected.trim() === '' ? (
        <p className="text-xs text-warning">
          Nenhum formato selecionado. Escolha o formato que está atualizado — o import não faz
          escolha automática.
        </p>
      ) : null}
    </fieldset>
  );
}
