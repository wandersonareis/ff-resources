'use client';

import { ChevronDown, FolderOpen, Save } from 'lucide-react';
import { useState } from 'react';
import { ExportConvertToggle } from '@/components/dialogs/export-convert-toggle';
import { Button } from '@/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { exportOutput, useExportOutput } from '@/lib/ffx/export-output';
import {
  IMAGE_EXPORT_FORMAT_LABELS,
  type ImageExportFormat,
  useImageExportFormat,
} from '@/lib/ffx/image-export-selection';

/**
 * "Exportar como" do painel: usa o formato selecionado no seletor de formato.
 *
 *  - `Exportar` → filelist: Converter marcado grava DDS/PNG em mods/;
 *    desmarcado extrai o binário real para data/. Em data/VBF não há
 *    binário, então sempre converte.
 *  - `Exportar para…` → abre seletor de pasta nativo e extrai no formato
 *    selecionado para destino customizado (sempre formatos, nunca binário).
 *
 * O .dds é o padrão sem perda (volta no repack); o .png é só para
 * visualizar/distribuir. DDS+PNG gera os dois formatos.
 */
export function ImageExportMenu({
  disabled,
  extractDisabled,
  onExport,
  onExtractTo,
}: {
  disabled: boolean;
  /** Sem escolha de saída: data/VBF não têm binário de filelist. */
  extractDisabled?: boolean;
  /** Exporta no formato selecionado para mods/images (ou extrai para data). */
  onExport: (format: ImageExportFormat) => void;
  /** Exporta no formato selecionado para pasta customizada (com diálogo). */
  onExtractTo: (format: ImageExportFormat) => void;
}) {
  const { format } = useImageExportFormat();
  const { convert } = useExportOutput();
  const [open, setOpen] = useState(false);
  // Com o filelist desmarcado a saída é o binário em data/ — "Exportar para…"
  // (pasta dos formatos) não se aplica.
  const rawExtract = !extractDisabled && !convert;

  return (
    <DropdownMenu
      open={open}
      onOpenChange={(next) => {
        setOpen(next);
        // Extrair sobrescreve data/: cada abertura volta a Converter.
        if (next) exportOutput.setConvert(true);
      }}
    >
      <DropdownMenuTrigger asChild>
        <Button
          size="sm"
          variant="outline"
          disabled={disabled}
          title="Exportar — salva no formato selecionado em mods/images, ou escolha pasta customizada"
        >
          <Save size={16} />
          Exportar
          <ChevronDown size={12} />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start" className="min-w-60">
        {extractDisabled ? null : (
          <>
            <ExportConvertToggle compact idPrefix="image-export-out" />
            <DropdownMenuSeparator />
          </>
        )}
        <DropdownMenuItem
          onClick={() => onExport(format)}
          title={
            extractDisabled
              ? `Exporta como ${IMAGE_EXPORT_FORMAT_LABELS[format]} para mods/images`
              : `Marcado: ${IMAGE_EXPORT_FORMAT_LABELS[format]} em mods/. Desmarcado: binário real para data/.`
          }
        >
          <Save size={14} />
          Exportar
          <span className="ml-auto pl-3 text-xs opacity-60">
            {extractDisabled ? 'mods/' : 'mods/ · data/'}
          </span>
        </DropdownMenuItem>
        <DropdownMenuSeparator />
        <DropdownMenuItem
          disabled={rawExtract}
          onClick={() => onExtractTo(format)}
          title={
            rawExtract
              ? 'Converter desmarcado extrai o binário para data/; marque Converter para escolher uma pasta de formatos.'
              : 'Escolhe a pasta de destino e exporta os formatos preservando o caminho interno'
          }
        >
          <FolderOpen size={14} />
          Exportar para…
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
