import { FolderOpen, Search } from 'lucide-react';
import type { GameRootValidation } from '@/adapters/ffxresources/configservice';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { isDesktop } from '@/lib/ffx/env';

/** Opções do select: o valor é o mesmo da plataforma do backend. */
const PLATFORM_OPTIONS = [
  { value: 'win32', label: 'Steam (PC)' },
  { value: 'ps3', label: 'PlayStation 3' },
  { value: 'x360', label: 'Xbox 360' },
] as const;

export function ConfigPathsSection({
  part,
  platform,
  platformReady,
  installedRoot,
  validation,
  hasValidationError,
  onPickExe,
  onDetect,
  onPlatformChange,
}: {
  part: string;
  platform: string;
  /** Plataforma persistida já carregada no store (senão o select espera). */
  platformReady: boolean;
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
        {/* Enquanto a plataforma persistida não chega, o select fica
            desabilitado com placeholder: nunca exibe o default do store
            (Steam) no lugar do valor real do ff13.config.json. */}
        <select
          id="Platform"
          className="h-8 min-w-40 rounded-md border bg-background px-2"
          value={platformReady ? platform : ''}
          disabled={!platformReady}
          aria-busy={!platformReady}
          onChange={(event) => void onPlatformChange(event.target.value)}
        >
          {platformReady ? (
            PLATFORM_OPTIONS.map((option) => (
              <option key={option.value} value={option.value}>
                {option.value === platform ? `${option.label} • atual` : option.label}
              </option>
            ))
          ) : (
            <option value="">Carregando…</option>
          )}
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
