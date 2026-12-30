'use client';

import {
  ChipToggleGroup,
  type ChipToggleOption,
  ExportLangsMenu,
  MultiExportProgressPanel,
  Popover,
  PopoverContent,
  PopoverTrigger,
  SelectMenu,
} from '@ff-resources/ui';
import { getCurrentApi, hasCurrentApi } from '@ff-resources/ui/api/registry';
import { CircleHelp, Download } from 'lucide-react';
import { useCallback, useEffect, useRef, useState } from 'react';
import {
  ExportMultiText,
  MultiExportPlatformAvailability,
} from '@/bindings/ffresources/apps/ffx/backend/service/textservice';
import type {
  MultiExportPlatformStatus,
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
  const [platformAvailability, setPlatformAvailability] = useState<
    Readonly<Record<string, { available: boolean; reason?: string }>>
  >({});
  const [dedupeContent, setDedupeContent] = useState(true);
  const [format, setFormat] = useState('json');
  const { available: availableLangs, checked: checkedLangs } = useExportLangs();
  const [busy, setBusy] = useState(false);
  const [availabilityReady, setAvailabilityReady] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<MultiExportResult | null>(null);
  const touchedSelection = useRef(false);

  // A janela filha não passa pelo AppShell: carrega a config ativa e a
  // disponibilidade das plataformas do backend, e aplica como seleção
  // inicial (se o usuário ainda não mexeu). Plataforma sem jogo/dados
  // válidos fica desativada e nunca é escolhida por padrão.
  useEffect(() => {
    let alive = true;
    void Promise.all([
      loadConfigSnapshot(),
      MultiExportPlatformAvailability().catch(() => [] as MultiExportPlatformStatus[]),
    ])
      .then(([, statuses]) => {
        if (!alive) return;
        const byId: Record<string, { available: boolean; reason?: string }> = {};
        for (const status of statuses ?? []) {
          byId[status.platform] = { available: status.available, reason: status.reason };
        }
        setPlatformAvailability(byId);
        const version = activeVersionId(configStore.state.gameVersion);
        const activePlatform = activePlatformId(configStore.state.platform);
        setVersions((prev) =>
          touchedSelection.current || (prev.size === 1 && prev.has(version))
            ? prev
            : new Set([version]),
        );
        setPlatforms((prev) => {
          if (!touchedSelection.current) {
            const availableIds = PLATFORMS.filter((p) => byId[p.id]?.available !== false).map(
              (p) => p.id,
            );
            const chosen = availableIds.includes(activePlatform) ? activePlatform : availableIds[0];
            return chosen ? new Set([chosen]) : new Set<string>();
          }
          const allowed = new Set([...prev].filter((id) => byId[id]?.available !== false));
          return allowed.size === prev.size ? prev : allowed;
        });
      })
      .finally(() => {
        if (alive) setAvailabilityReady(true);
      });
    return () => {
      alive = false;
    };
  }, []);

  const platformItems: ChipToggleOption[] = PLATFORMS.map((platform) => {
    const status = platformAvailability[platform.id];
    if (status && !status.available) {
      return {
        ...platform,
        disabled: true,
        title: status.reason || 'Sem jogo ou dados válidos.',
      };
    }
    return platform;
  });
  const hasUnavailablePlatform = platformItems.some((platform) => platform.disabled);
  const validation =
    versions.size === 0 || platforms.size === 0
      ? 'Marque ao menos uma versão e uma plataforma para exportar.'
      : null;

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
                items={platformItems}
                selected={platforms}
                disabled={busy}
                hint={
                  hasUnavailablePlatform
                    ? 'Plataformas sem jogo ou dados válidos ficam desativadas.'
                    : undefined
                }
                onToggle={(id) => {
                  touchedSelection.current = true;
                  setPlatforms((prev) => toggleInSet(prev, id));
                }}
              />
            </div>

            <div className="col-start-1 row-start-2 space-y-1.5">
              <Label htmlFor="multi-export-format">Formato</Label>
              <SelectMenu
                id="multi-export-format"
                label="Formato"
                value={format}
                options={FORMATS}
                disabled={busy}
                onChange={setFormat}
                triggerClassName="max-w-48"
              />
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
            <Button
              type="button"
              disabled={busy || !availabilityReady || validation !== null}
              onClick={() => void onExport()}
            >
              <Download size={14} aria-hidden />
              Exportar
            </Button>
          </div>
        </>
      )}
    </div>
  );
}
