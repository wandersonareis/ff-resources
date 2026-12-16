'use client';

import {
  IMAGE_EXPORT_FORMAT_LABELS,
  type ImageExportFormat,
  imageExportFormatSelection,
  useImageExportFormat,
} from '../../app/image-export-selection';
import { Button } from '../ui/button';
import { Label } from '../ui/label';

const FORMATS = Object.keys(IMAGE_EXPORT_FORMAT_LABELS) as ImageExportFormat[];

/**
 * Seletor de formato da tela de extração (DDS | PNG | DDS + PNG) sobre a
 * MESMA store do seletor dos painéis de imagem — a escolha é uma preferência
 * persistida do usuário, não estado de aba nem de seleção do app.
 */
export function ImageExtractFormatSelector({ disabled }: { disabled: boolean }) {
  const { format } = useImageExportFormat();

  return (
    <div className="flex items-center gap-2">
      <Label htmlFor="image-extract-format-dds">Formato</Label>
      <fieldset className="m-0 flex items-center gap-1 border-0 p-0">
        <legend className="sr-only">Formato de exportação</legend>
        {FORMATS.map((f) => (
          <Button
            key={f}
            id={f === 'dds' ? 'image-extract-format-dds' : undefined}
            type="button"
            size="sm"
            variant={f === format ? 'default' : 'outline'}
            aria-pressed={f === format}
            disabled={disabled}
            onClick={() => imageExportFormatSelection.setFormat(f)}
          >
            {IMAGE_EXPORT_FORMAT_LABELS[f]}
          </Button>
        ))}
      </fieldset>
    </div>
  );
}
