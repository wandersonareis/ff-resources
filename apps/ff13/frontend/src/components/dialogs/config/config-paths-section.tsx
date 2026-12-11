import { FolderOpen, Search } from 'lucide-react';
import type { GameRootValidation } from '@/adapters/ffxresources/configservice';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { isDesktop } from '@/lib/ffx/env';

export function ConfigPathsSection({
  part,
  platform,
  installedRoot,
  validation,
  hasValidationError,
  onPickExe,
  onDetect,
  onPlatformChange,
}: {
  part: string;
  platform: string;
  installedRoot: string;
  validation: GameRootValidation | null;
  hasValidationError: boolean;
  onPickExe: () => Promise<void>;
  onDetect: () => Promise<void>;
  onPlatformChange: (platform: string) => Promise<void>;
}) {
  return (
    <div className="flex flex-col gap-3 pt-2 min-w-0">
      <div className="grid gap-1.5">
        <Label htmlFor="Platform">Plataforma</Label>
        <select
          id="Platform"
          className="h-8 min-w-40 rounded-md border bg-background px-2"
          value={platform}
          onChange={(event) => void onPlatformChange(event.target.value)}
        >
          <option value="win32">Steam (PC)</option>
          <option value="ps3">PlayStation 3</option>
          <option value="x360">Xbox 360</option>
        </select>
        <p className="text-xs text-muted-foreground">
          Os dados originais e as traduções ficam separados por plataforma.
        </p>
      </div>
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
              aria-label={
                platform === 'win32'
                  ? 'Selecionar o executável do jogo'
                  : 'Selecionar a pasta do jogo'
              }
              title={platform === 'win32' ? 'Procurar executável' : 'Procurar pasta do jogo'}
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
            disabled={!part || platform !== 'win32'}
            aria-label="Detectar instalação automaticamente"
            title={
              platform === 'win32'
                ? 'Detectar automaticamente'
                : 'A detecção automática só vale para a Steam'
            }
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
