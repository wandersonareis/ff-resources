'use client';

import {
  ChipToggleGroup,
  ExportLangsMenu,
  MultiExportProgressPanel,
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@ff-resources/ui';
import { getCurrentApi, hasCurrentApi } from '@ff-resources/ui/api/registry';
import { CircleHelp, Download } from 'lucide-react';
import { useCallback, useEffect, useRef, useState } from 'react';
import { ExportMultiText } from '@/bindings/ffresources/apps/ffx/backend/service/textservice';
import type {
  MultiExportRequest,
  MultiExportResult,
} from '@/bindings/ffresources/internal/families/ffx/service/models';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Label } from '@/components/ui/label';
import { configStore, loadConfigSnapshot } from '@/lib/ffx/config-store';
import { sendErrorNotification } from '@/lib/ffx/error-handler';
import { DEFAULT_LANG, exportLangs, useExportLangs } from '@/lib/ffx/export-langs';
import { GAME_VERSIONS } from '@/lib/ffx/game-version';

/** Plataformas do export multi (mesmos ids do backend). */
const PLATFORMS: Array<{ id: string; label: string }> = [
  { id: 'steam', label: 'Steam' },
  { id: 'ps3', label: 'PS3' },
  { id: 'ps4', label: 'PS4' },
  { id: 'nsw', label: 'NSW' },
];

/** Formatos aceitos pelo export de texto (JSON é o default do backend). */
const FORMATS: Array<{ id: string; label: string }> = [
  { id: 'json', label: 'JSON' },
  { id: 'strings', label: 'Strings' },
  { id: 'csv', label: 'CSV' },
  { id: 'xlsx', label: 'XLSX (Excel)' },
  { id: 'po', label: 'PO (gettext)' },
];

function toggleInSet(prev: ReadonlySet<string>, id: string): ReadonlySet<string> {
  const next = new Set(prev);
  if (next.has(id)) next.delete(id);
  else next.add(id);
  return next;
}

/** Versão ativa do app; fallback na primeira. */
function activeVersionId(raw: string): string {
  return GAME_VERSIONS.some((version) => version.id === raw) ? raw : GAME_VERSIONS[0].id;
}

/** Plataforma ativa (steam/ps3/ps4/nsw); win32 vira steam. */
function activePlatformId(raw: string): string {
  const normalized = raw.trim().toLowerCase();
  if (normalized === 'win32' || normalized === 'pc') return 'steam';
  return PLATFORMS.some((platform) => platform.id === normalized) ? normalized : 'steam';
}

/** Contagem do resumo: `rótulo: valor`. */
function CountChip({ label, value }: { label: string; value: number }) {
  return (
    <span className="rounded-md border px-1.5 py-0.5 text-xs">
      {label}: {value}
    </span>
  );
}

/**
 * Janela "Exportar multi-escopo" do appmenu (/w/#multi-export): lê a MESMA
 * árvore de texto em várias versões × plataformas e grava em mods/exports um
 * artefato por kind com todas as versões/plataformas selecionadas fundidas
 * (dedupe de plataforma sempre ativo; dedupe de conteúdo selecionável, marcado
 * por padrão).
 * A ação é assíncrona; a tela mostra o loading com os passos do progresso e o
 * resumo devolvido.
 */
export function MultiExportWindowContent() {
  // Padrão: só a versão ativa e a plataforma ativa selecionadas.
  const [versions, setVersions] = useState<ReadonlySet<string>>(
    () => new Set<string>([activeVersionId(configStore.state.gameVersion)]),
  );
  const [platforms, setPlatforms] = useState<ReadonlySet<string>>(
    () => new Set<string>([activePlatformId(configStore.state.platform)]),
  );
  const [dedupeContent, setDedupeContent] = useState(true);
  const [format, setFormat] = useState('json');
  const { available: availableLangs, checked: checkedLangs } = useExportLangs();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<MultiExportResult | null>(null);
  const touchedSelection = useRef(false);

  // A janela filha não passa pelo AppShell: carrega a config ativa do backend
  // e aplica como seleção inicial (se o usuário ainda não mexeu).
  useEffect(() => {
    let alive = true;
    void loadConfigSnapshot().then(() => {
      if (!alive || touchedSelection.current) return;
      const version = activeVersionId(configStore.state.gameVersion);
      const platform = activePlatformId(configStore.state.platform);
      setVersions((prev) => (prev.size === 1 && prev.has(version) ? prev : new Set([version])));
      setPlatforms((prev) => (prev.size === 1 && prev.has(platform) ? prev : new Set([platform])));
    });
    return () => {
      alive = false;
    };
  }, []);

  const close = () => {
    if (hasCurrentApi()) void getCurrentApi().closeWindow?.('multi-export');
  };

  const onExport = useCallback(async () => {
    if (busy) return;
    if (versions.size === 0 || platforms.size === 0) {
      setError('Marque ao menos uma versão e uma plataforma para exportar.');
      return;
    }
    setBusy(true);
    setError(null);
    setResult(null);
    try {
      const req: MultiExportRequest = {
        versions: [...versions],
        platforms: [...platforms],
        languages: exportLangs.langsOf(),
        disable_dedupe: !dedupeContent,
        format,
      };
      setResult(await ExportMultiText(req));
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      sendErrorNotification(e);
    } finally {
      setBusy(false);
    }
  }, [busy, versions, platforms, dedupeContent, format]);

  return (
    <div className="flex h-full min-h-0 flex-col gap-3 overflow-y-auto p-4 text-sm">
      <MultiExportProgressPanel active={busy} />
      {busy ? null : (
        <>
          <div className="relative grid grid-cols-2 gap-x-6 gap-y-4">
            <div className="absolute top-0 right-0 z-10">
              <Popover>
                <PopoverTrigger asChild>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    className="size-8"
                    aria-label="Ajuda sobre o export multi-escopo"
                  >
                    <CircleHelp size={18} aria-hidden />
                  </Button>
                </PopoverTrigger>
                <PopoverContent align="end" className="w-96 text-xs text-muted-foreground">
                  <p className="leading-relaxed">
                    Exporta o texto da mesma árvore em várias versões e plataformas de uma vez,
                    gravando um artefato por tipo de texto em <code>mods/exports</code>. Toda a
                    seleção sai no mesmo artefato por kind; as plataformas passam sempre pelo dedupe
                    de plataforma (<code>common</code> para o portável) e o conteúdo pelo dedupe de
                    conteúdo. O FFX não tem seleção de áudio.
                  </p>
                </PopoverContent>
              </Popover>
            </div>

            <div className="col-start-1 row-start-1">
              <ChipToggleGroup
                legend="Versões"
                items={GAME_VERSIONS}
                selected={versions}
                disabled={busy}
                onToggle={(id) => {
                  touchedSelection.current = true;
                  setVersions((prev) => toggleInSet(prev, id));
                }}
              />
            </div>
            <div className="col-start-2 row-start-1">
              <ChipToggleGroup
                legend="Plataformas"
                items={PLATFORMS}
                selected={platforms}
                disabled={busy}
                onToggle={(id) => {
                  touchedSelection.current = true;
                  setPlatforms((prev) => toggleInSet(prev, id));
                }}
              />
            </div>

            <div className="col-start-1 row-start-2 space-y-1.5">
              <Label htmlFor="multi-export-format">Formato</Label>
              <select
                id="multi-export-format"
                className="border-input bg-background h-8 w-full max-w-48 rounded-md border px-2 text-sm"
                value={format}
                disabled={busy}
                onChange={(e) => setFormat(e.target.value)}
              >
                {FORMATS.map((f) => (
                  <option key={f.id} value={f.id}>
                    {f.label}
                  </option>
                ))}
              </select>
            </div>

            <div className="col-start-2 row-start-2 space-y-1.5">
              <span className="block text-sm leading-none font-medium">Idiomas</span>
              <ExportLangsMenu
                available={availableLangs}
                checked={checkedLangs}
                defaultLang={DEFAULT_LANG}
                onToggle={(code) => exportLangs.toggle(code)}
                triggerVariant="outline"
                triggerClassName="h-8 w-full max-w-48 justify-between px-2 text-sm font-normal"
              />
            </div>

            <fieldset className="col-start-1 row-start-3 space-y-1.5">
              <legend className="text-xs font-semibold text-muted-foreground">Dedupe</legend>
              <div className="flex items-center gap-1.5">
                <Checkbox
                  id="multi-export-dedupe-content"
                  checked={dedupeContent}
                  disabled={busy}
                  aria-label="Dedupe de conteúdo"
                  onCheckedChange={(checked) => setDedupeContent(checked === true)}
                />
                <Label htmlFor="multi-export-dedupe-content" className="cursor-pointer font-normal">
                  Dedupe de conteúdo
                </Label>
              </div>
            </fieldset>
          </div>

          {error ? (
            <div
              className="rounded-md border border-destructive/50 bg-destructive/10 p-2 text-sm text-destructive"
              role="alert"
            >
              <p className="font-semibold">Aviso</p>
              <p className="mt-0.5 break-all">{error}</p>
            </div>
          ) : null}

          {result ? (
            <div className="space-y-2 rounded-md border p-2">
              <p className="text-sm font-semibold">Resultado</p>
              <div className="flex flex-wrap gap-1.5">
                <CountChip label="Arquivos" value={result.files.length} />
                <CountChip label="Rows" value={result.rows} />
                <CountChip label="Comuns" value={result.common} />
                <CountChip label="Específicas" value={result.specific} />
                <CountChip label="Content-only" value={result.content_only} />
                <CountChip label="Divergências" value={result.divergences} />
                <CountChip label="Pulados" value={result.skipped} />
              </div>
              {result.files.length > 0 ? (
                <ul className="space-y-0.5 font-mono text-[11px] break-all text-muted-foreground">
                  {result.files.map((file) => (
                    <li key={file}>{file}</li>
                  ))}
                </ul>
              ) : null}
              {result.warnings.length > 0 ? (
                <ul className="list-disc space-y-0.5 pl-5 text-xs text-warning">
                  {result.warnings.map((warning) => (
                    <li key={warning}>{warning}</li>
                  ))}
                </ul>
              ) : null}
              {result.scopes.some((scope) => scope.error || scope.reason) ? (
                <ul className="list-disc space-y-0.5 pl-5 text-xs text-muted-foreground">
                  {result.scopes
                    .filter((scope) => scope.error || scope.reason)
                    .map((scope) => (
                      <li key={`${scope.version}|${scope.platform}`}>
                        {scope.version}/{scope.platform}: {scope.error || scope.reason}
                      </li>
                    ))}
                </ul>
              ) : null}
            </div>
          ) : null}

          <div className="mt-auto flex shrink-0 items-center gap-2">
            <span className="mr-auto text-xs text-muted-foreground">
              {versions.size} versão(ões) × {platforms.size} plataforma(s)
            </span>
            <Button type="button" variant="ghost" onClick={close}>
              Fechar
            </Button>
            <Button type="button" onClick={() => void onExport()}>
              <Download size={14} aria-hidden />
              Exportar
            </Button>
          </div>
        </>
      )}
    </div>
  );
}
