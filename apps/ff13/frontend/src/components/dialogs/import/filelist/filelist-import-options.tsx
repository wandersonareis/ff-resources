import type * as dto from '@ff-resources/ui/dto';
import { ImportDestinationOptions } from '@/components/dialogs/import-destination-options';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import type { ImportNodeTarget } from './filelist-import-model';

export function FilelistImportOptions({
  target,
  isImage,
  imageMode,
  onImageModeChange,
  options,
  onOptionsChange,
  nodeVariant,
  nodeVariants,
  onVariantChange,
  insertBlocked,
  insertReason,
  hasDestination,
  busy,
  path,
  onPick,
}: {
  target: ImportNodeTarget;
  isImage: boolean;
  imageMode: 'image' | 'binary';
  onImageModeChange: (mode: 'image' | 'binary') => void;
  options: dto.ImportDestination;
  onOptionsChange: (next: dto.ImportDestination) => void;
  nodeVariant: string;
  nodeVariants: Array<{ code: string; label: string }>;
  onVariantChange: (code: string) => void;
  insertBlocked: boolean;
  insertReason: string;
  hasDestination: boolean;
  busy: boolean;
  path: string;
  onPick: () => void;
}) {
  return (
    <>
      {isImage ? (
        <div className="flex flex-wrap items-center gap-2">
          <span className="text-xs text-muted-foreground">Arquivo:</span>
          <Button
            size="sm"
            variant={imageMode === 'image' ? 'default' : 'outline'}
            disabled={busy}
            onClick={() => onImageModeChange('image')}
          >
            Imagem (DDS)
          </Button>
          <Button
            size="sm"
            variant={imageMode === 'binary' ? 'default' : 'outline'}
            disabled={busy}
            onClick={() => onImageModeChange('binary')}
          >
            Binário pronto
          </Button>
        </div>
      ) : null}

      <ImportDestinationOptions
        options={options}
        onChange={onOptionsChange}
        disabled={busy}
        convertDisabled={isImage && imageMode === 'binary'}
      />

      {!isImage ? (
        <div className="flex flex-wrap items-center gap-2 text-xs">
          <span className="text-muted-foreground">Áudio:</span>
          {target.variant ? (
            <Badge variant="outline">Somente {target.variant}</Badge>
          ) : (
            <>
              {nodeVariants.map((variant) => (
                <Button
                  key={variant.code}
                  size="sm"
                  variant={nodeVariant === variant.code ? 'default' : 'outline'}
                  disabled={busy}
                  onClick={() => onVariantChange(variant.code)}
                >
                  {variant.label}
                </Button>
              ))}
              {!nodeVariant ? (
                <span className="text-muted-foreground">Automático (padrão da part)</span>
              ) : null}
            </>
          )}
        </div>
      ) : null}

      {insertBlocked ? (
        <p className="rounded-md border border-warning/50 bg-warning/10 p-2 text-xs text-warning">
          Inserir exige a instalação do jogo válida: {insertReason}
        </p>
      ) : null}

      <div className="flex items-center gap-2">
        <Button
          size="sm"
          variant="outline"
          disabled={busy || !hasDestination || insertBlocked}
          onClick={onPick}
        >
          Escolher arquivo…
        </Button>
        {path ? <span className="truncate text-xs text-muted-foreground">{path}</span> : null}
      </div>
    </>
  );
}
