'use client';

import type { BulkTextFormat } from '../../dto';
import {
  importFormatLabel,
  importFormatUpdated,
  importFormatUpdatedISO,
} from '../../lib/import-formats';

/**
 * Seletor de formatos do import de texto. É um componente PURO: não conhece
 * caminho, jogo, part ou versão; recebe a lista detectada pelo backend e
 * devolve a escolha. Quem marca sozinho o formato único é o chamador
 * (`soleFormatToSelect`): com 2+ formatos a escolha continua explícita.
 *
 * Cada linha mostra os arquivos do formato e a última modificação (data e
 * hora do sistema, no fuso da máquina que leu o arquivo).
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
            const updatedIso = importFormatUpdatedISO(format);
            return (
              <label
                key={format.format}
                className="flex cursor-pointer items-start gap-2 rounded-md border p-2 text-sm has-checked:border-primary"
              >
                <input
                  type="radio"
                  name="import-text-format"
                  className="mt-0.5 accent-primary"
                  checked={selected === format.format}
                  disabled={disabled}
                  onChange={() => onSelect(format.format)}
                />
                <span className="min-w-0 flex-1 font-medium">
                  {importFormatLabel(format.format)}
                </span>
                <span className="shrink-0 text-right text-xs leading-tight text-muted-foreground">
                  <span className="block">{format.files} arquivo(s)</span>
                  {updated ? (
                    <time dateTime={updatedIso} className="block whitespace-nowrap">
                      {updated}
                    </time>
                  ) : null}
                </span>
              </label>
            );
          })}
        </div>
      )}
      {formats.length > 0 && selected.trim() === '' ? (
        <p className="text-xs text-warning">
          Nenhum formato selecionado. Escolha o formato que está atualizado — com mais de um
          formato o import não escolhe por você.
        </p>
      ) : null}
    </fieldset>
  );
}
