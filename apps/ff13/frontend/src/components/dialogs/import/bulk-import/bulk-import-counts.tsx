import { importFormatLabel } from '@ff-resources/ui';
import type * as dto from '@ff-resources/ui/dto';
import { CircleHelp } from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import type { GameVersionId } from '@/lib/ffx/game-version';

/**
 * Contagens do que foi encontrado, em um bloco único, com a explicação do
 * sumário num help de HOVER — o texto longo não ocupa mais o topo do modal.
 */
export function BulkCounts({
  preview,
  version,
  selectedFormat,
}: {
  preview: dto.BulkImportPreview | null;
  version: GameVersionId;
  selectedFormat: string;
}) {
  return (
    <div className="flex flex-wrap items-center gap-2">
      <Badge variant="outline">{preview?.binaries ?? 0} binário(s)</Badge>
      <Badge variant="outline">{preview?.texts ?? 0} texto(s)</Badge>
      <Badge variant="outline">{preview?.images ?? 0} imagem(ns)</Badge>
      {preview?.source_lang && preview?.target_lang ? (
        <Badge variant="outline">
          {preview.source_lang.toUpperCase()} → {preview.target_lang.toUpperCase()}
        </Badge>
      ) : null}
      {(preview?.ignored_language_artifacts ?? 0) > 0 ? (
        <Badge variant="outline" className="border-warning/50 text-warning">
          {preview?.ignored_language_artifacts ?? 0} fora do par
        </Badge>
      ) : null}
      <Tooltip>
        <TooltipTrigger asChild>
          <button
            type="button"
            className="inline-flex size-4 shrink-0 items-center justify-center rounded-full text-muted-foreground hover:text-foreground"
            aria-label="Detalhes do import em lote"
          >
            <CircleHelp size={14} />
          </button>
        </TooltipTrigger>
        <TooltipContent
          side="bottom"
          align="start"
          sideOffset={6}
          className="flex w-lg max-w-[90vw] flex-col items-start gap-1.5 p-3 text-left text-xs leading-relaxed"
        >
          <p className="font-medium">Import em lote</p>
          <ul className="list-disc space-y-1 pl-4">
            <li>
              Fontes: binários de <code>mods/{version}</code>, textos de{' '}
              <code>mods/translated/text</code> e imagens de <code>mods/translated/images</code>.
            </li>
            <li>
              <code>mods/exports</code> e <code>mods/exports/images</code> só entram com{' '}
              <b>Incluir exportados</b> marcado.
            </li>
            <li>
              O formato do texto é uma escolha explícita: o lote lê só o formato selecionado
              {selectedFormat ? ` (${importFormatLabel(selectedFormat)})` : ''} e não faz fallback.
              Quando existe só um formato na pasta, ele é marcado automaticamente.
            </li>
            <li>
              Compatibilidade validada em memória contra o destino: Comprimir lê o filelist/white
              bin primeiro e cai para <code>data/{version}</code>; só Inserir exige jogo válido e lê
              o filelist.
            </li>
            <li>Binário válido vence texto e imagem no mesmo alvo.</li>
          </ul>
        </TooltipContent>
      </Tooltip>
    </div>
  );
}
