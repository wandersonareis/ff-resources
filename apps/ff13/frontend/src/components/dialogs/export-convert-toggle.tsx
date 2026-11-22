'use client';

import { CircleHelp } from 'lucide-react';
import { Checkbox } from '@/components/ui/checkbox';
import { Label } from '@/components/ui/label';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { exportOutput, useExportOutput } from '@/lib/ffx/export-output';

/**
 * O ÚNICO controle de saída do export do filelist.
 *
 * Marcado = Converter: texto/imagem no formato selecionado → mods/.
 * Desmarcado = Extrair: binário real do filelist/white bin → data/.
 *
 * A escolha é binária (não existem Converter e Extrair independentes aqui):
 * o binário do filelist nunca está em data/, então extrair é a outra saída.
 * O help abre em HOVER (popover rich) e explica os dois estados.
 */
export function ExportConvertToggle({
  compact = false,
  disabled = false,
  idPrefix = 'export-out',
}: {
  /** Versão curta para menus. */
  compact?: boolean;
  disabled?: boolean;
  /** Prefixo do id do checkbox (diálogo e menu podem coexistir). */
  idPrefix?: string;
}) {
  const { convert } = useExportOutput();
  const id = `${idPrefix}-convert`;
  const help = (
    <>
      <p className="font-medium">Saída do export</p>
      <p className="mt-1 text-muted-foreground">
        <b>Converter marcado</b>: texto ou imagem no formato do seletor global, gravado em{' '}
        <code>mods/</code>.
      </p>
      <p className="mt-1 text-muted-foreground">
        <b>Converter desmarcado</b>: extrai o binário REAL do filelist/white bin para{' '}
        <code>data/</code> (descomprime quando necessário). Arquivos existentes são sobrescritos — é
        a escolha explícita de extrair.
      </p>
    </>
  );

  return (
    <div className={compact ? 'space-y-1.5 px-2 py-1' : 'space-y-1.5 rounded-md border p-2'}>
      <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
        <div className="flex items-center gap-1.5">
          <Checkbox
            id={id}
            checked={convert}
            disabled={disabled}
            onCheckedChange={(checked) => exportOutput.setConvert(checked === true)}
            aria-label="Converter: texto/imagem para mods ou binário para data"
          />
          <Label htmlFor={id} className="cursor-pointer text-sm font-medium">
            Converter
          </Label>
        </div>
        <Tooltip>
          <TooltipTrigger asChild>
            <button
              type="button"
              className="inline-flex size-4 shrink-0 items-center justify-center rounded-full text-muted-foreground hover:text-foreground"
              aria-label="O que faz o Converter no export do filelist?"
            >
              <CircleHelp size={13} />
            </button>
          </TooltipTrigger>
          <TooltipContent
            side="bottom"
            align="start"
            sideOffset={6}
            className="flex w-80 max-w-[90vw] flex-col items-start gap-1.5 p-3 text-left text-xs leading-relaxed"
          >
            {help}
          </TooltipContent>
        </Tooltip>
        <span className="text-xs text-muted-foreground">
          {convert ? '→ mods/ (texto/imagem)' : '→ data/ (binário, sobrescreve)'}
        </span>
      </div>
    </div>
  );
}
