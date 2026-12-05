import { FolderOpen, Search } from 'lucide-react';
import type { GameRootValidation } from '@/adapters/ffxresources/configservice';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { isDesktop } from '@/lib/ffx/env';

export function ConfigPathsSection({
  part,
  installedRoot,
  validation,
  hasValidationError,
  onPickExe,
  onDetect,
}: {
  part: string;
  installedRoot: string;
  validation: GameRootValidation | null;
  hasValidationError: boolean;
  onPickExe: () => Promise<void>;
  onDetect: () => Promise<void>;
}) {
  return (
    <div className="flex flex-col gap-3 pt-2 min-w-0">
      <div className="grid gap-1.5">
        <Label htmlFor="InstalledGameRoot">Instalação do jogo (config local)</Label>
        <div className="flex items-center gap-2">
          <Input
            id="InstalledGameRoot"
            readOnly
            value={installedRoot}
            placeholder="Não configurada"
            aria-invalid={hasValidationError}
          />
          {isDesktop() ? (
            <Button
              type="button"
              variant="ghost"
              size="icon"
              className="shrink-0"
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => void onPickExe()}
              disabled={!part}
              aria-label="Selecionar o executável do jogo"
              title="Procurar executável"
            >
              <FolderOpen size={20} />
            </Button>
          ) : null}
          <Button
            type="button"
            variant="ghost"
            size="icon"
            className="shrink-0"
            onMouseDown={(e) => e.preventDefault()}
            onClick={() => void onDetect()}
            disabled={!part}
            aria-label="Detectar instalação automaticamente"
            title="Detectar automaticamente"
          >
            <Search size={20} />
          </Button>
        </div>
        {hasValidationError ? (
          <ul className="grid gap-0.5 text-xs text-destructive" aria-live="polite">
            {(validation?.errors ?? []).map((error) => (
              <li key={error}>{error}</li>
            ))}
          </ul>
        ) : null}
      </div>
    </div>
  );
}
