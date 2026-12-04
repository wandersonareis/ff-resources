import type * as dto from '@ff-resources/ui/dto';
import { cn } from 'cn';
import { AlertTriangle, ChevronRight, Copy } from 'lucide-react';
import { useState } from 'react';
import { Badge } from '@/components/ui/badge';
import { Checkbox } from '@/components/ui/checkbox';
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible';
import { Label } from '@/components/ui/label';
import { rowCheckboxState } from './import-images-model';

/**
 * Linha do modal: caminho relativo à raiz da part em translated/images
 * (<container-rel>/<registro>.dds), checkbox da imagem e o collapse com as
 * cópias ausentes (vazio no FF13 até existir índice de duplicatas).
 */
export function ImportImagesEntryRow({
  entry,
  busy,
  onToggleEntry,
  onToggleCopy,
}: {
  entry: dto.ImageImportPreviewEntry;
  busy: boolean;
  onToggleEntry: (entryId: string) => void;
  onToggleCopy: (entryId: string, copyId: string) => void;
}) {
  const [copyOpen, setCopyOpen] = useState(false);
  const copies = entry.copies ?? [];
  const hasError = Boolean(entry.validation_error);
  const identical = !entry.differs;

  return (
    <div className="space-y-1">
      <div
        data-identical={identical ? 'true' : 'false'}
        className={cn(
          'flex items-center gap-2 rounded-md px-2 py-1.5 transition-colors',
          hasError && 'bg-destructive/5 text-destructive',
          identical && !hasError && 'bg-muted/40 text-muted-foreground',
          entry.selected && !identical && !hasError && 'bg-primary/5',
        )}
      >
        <Checkbox
          id={`img-${entry.id}`}
          checked={rowCheckboxState(entry)}
          disabled={hasError || busy}
          onCheckedChange={() => onToggleEntry(entry.id)}
          aria-label={`Importar ${entry.display_path}`}
        />
        <Label
          htmlFor={`img-${entry.id}`}
          className="flex min-w-0 flex-1 cursor-pointer items-center gap-2 text-sm font-normal"
        >
          <span className="truncate font-mono">{entry.display_path}</span>
          {entry.copy_count > 0 ? (
            <Badge variant="outline" className="shrink-0 gap-1">
              <Copy size={10} />
              {entry.copy_count} cópia{entry.copy_count > 1 ? 's' : ''}
            </Badge>
          ) : null}
          {entry.copy_missing_count > 0 ? (
            <Badge variant="outline" className="shrink-0 border-warning/50 text-warning">
              {entry.copy_missing_count} ausente
              {entry.copy_missing_count > 1 ? 's' : ''}
            </Badge>
          ) : null}
          {hasError ? (
            <Badge variant="destructive" className="shrink-0 gap-1">
              <AlertTriangle size={10} />
              Erro
            </Badge>
          ) : null}
        </Label>
      </div>

      {hasError ? (
        <p className="ml-7 break-all pl-1 text-xs text-destructive">{entry.validation_error}</p>
      ) : null}

      {copies.length > 0 ? (
        <Collapsible open={copyOpen} onOpenChange={setCopyOpen}>
          <CollapsibleTrigger
            className="ml-7 flex items-center gap-1 text-xs text-muted-foreground hover:text-foreground data-[state=open]:text-foreground"
            aria-label={`Cópias ausentes de ${entry.display_path}`}
          >
            <ChevronRight
              size={12}
              className={cn('transition-transform', copyOpen && 'rotate-90')}
            />
            Cópias ausentes na pasta traduzida ({copies.length})
          </CollapsibleTrigger>
          <CollapsibleContent className="ml-7 mt-1 space-y-1 border-l pl-3">
            {copies.map((copy) => (
              <div key={copy.id} className="flex items-center gap-2 text-sm">
                <Checkbox
                  id={`copy-${entry.id}-${copy.id}`}
                  checked={copy.selected}
                  disabled={busy}
                  onCheckedChange={() => onToggleCopy(entry.id, copy.id)}
                  aria-label={`Importar cópia ${copy.display_path}`}
                />
                <Label
                  htmlFor={`copy-${entry.id}-${copy.id}`}
                  className="flex min-w-0 flex-1 cursor-pointer items-center gap-2 font-normal text-muted-foreground"
                >
                  <span className="truncate font-mono">{copy.display_path}</span>
                  {copy.in_mods ? (
                    <Badge variant="outline" className="shrink-0">
                      em mods/
                    </Badge>
                  ) : null}
                  {copy.identical ? (
                    <Badge variant="outline" className="shrink-0 border-success/50 text-success">
                      sincronizada
                    </Badge>
                  ) : null}
                </Label>
              </div>
            ))}
          </CollapsibleContent>
        </Collapsible>
      ) : null}
    </div>
  );
}
