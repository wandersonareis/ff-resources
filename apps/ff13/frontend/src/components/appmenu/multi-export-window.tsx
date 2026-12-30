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
import type {
  MultiExportPlatformStatus,
  MultiExportRequest,
  MultiExportResult,
} from '@/adapters/ffxresources/backend/services/models';
import {
  ExportMultiText,
  MultiExportPlatformAvailability,
} from '@/adapters/ffxresources/textservice';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Label } from '@/components/ui/label';
import { configStore, loadConfigSnapshot } from '@/lib/ffx/config-store';
import { parseError } from '@/lib/ffx/error-handler';
import { exportLangs, useExportLangs } from '@/lib/ffx/export-langs';
import { GAME_VERSIONS } from '@/lib/ffx/game-version';
import { loggedToast as toast } from '@/lib/ffx/toast-logged';
import {
  artifactPlatformLabel,
  ensurePlatformLoaded,
  platformStore,
} from '@/lib/parts/platform-store';

/** Plataformas do export multi (os mesmos ids do backend). */
const PLATFORMS: ReadonlyArray<{ id: string; label: string }> = [
  { id: 'steam', label: 'Steam' },
  { id: 'ps3', label: 'PS3' },
  { id: 'x360', label: 'Xbox 360' },
];

/** Idiomas de áudio: a sigla real (u/c/a/v) é resolvida pelo backend por part. */
const AUDIO_LANGS: ReadonlyArray<{ id: string; label: string }> = [
  { id: 'en', label: 'Inglês' },
  { id: 'ja', label: 'Japonês' },
];

const FORMATS: ReadonlyArray<{ id: string; label: string }> = [
  { id: 'json', label: 'JSON' },
  { id: 'strings', label: '.strings' },
  { id: 'csv', label: 'CSV' },
  { id: 'xlsx', label: 'XLSX' },
  { id: 'po', label: 'PO' },
];

function toggleInSet(prev: ReadonlySet<string>, id: string): ReadonlySet<string> {
  const next = new Set(prev);
  if (next.has(id)) next.delete(id);
  else next.add(id);
  return next;
}

function toggle(list: string[], value: string): string[] {
  return list.includes(value) ? list.filter((item) => item !== value) : [...list, value];
}

/** Versão ativa do app (part1..part3); fallback na primeira. */
function activeVersionId(raw: string): string {
  return GAME_VERSIONS.some((version) => version.id === raw) ? raw : GAME_VERSIONS[0].id;
}

/** Plataforma ativa → id do chip/artefato (win32 é Steam). */
function activePlatformId(raw: string): string {
  switch (raw.trim().toLowerCase()) {
    case 'ps3':
      return 'ps3';
    case 'x360':
      return 'x360';
    default:
      return 'steam';
  }
}

/** Resumo do MultiExportResult: totais, arquivos, avisos e escopos pulados. */
function ExportMultiResultView({ result }: { result: MultiExportResult }) {
  const totals: Array<{ label: string; value: number }> = [
    { label: 'arquivos', value: result.files.length },
    { label: 'rows', value: result.rows },
    { label: 'comuns', value: result.common },
    { label: 'específicas', value: result.specific },
    { label: 'content-only', value: result.content_only },
    { label: 'divergências', value: result.divergences },
    { label: 'pulados', value: result.skipped },
  ];
  const problemScopes = result.scopes.filter((scope) => scope.error || scope.reason);
  return (
    <div className="space-y-2 rounded-md border p-2 text-sm" data-testid="export-multi-result">
      <div className="flex flex-wrap gap-1.5">
        {totals.map((total) => (
          <Badge key={total.label} variant="outline">
            {total.label}: {total.value}
          </Badge>
        ))}
      </div>
      {result.files.length > 0 ? (
        <details>
          <summary className="cursor-pointer text-xs font-semibold">
            Arquivos gerados ({result.files.length})
          </summary>
          <ul className="mt-1 list-disc space-y-0.5 pl-5 font-mono text-xs">
            {result.files.map((file) => (
              <li key={file} className="break-all">
                {file}
              </li>
            ))}
          </ul>
        </details>
      ) : null}
      {result.warnings.length > 0 ? (
        <div>
          <p className="text-xs font-semibold text-warning">Avisos</p>
          <ul className="list-disc pl-5 text-xs text-muted-foreground">
            {result.warnings.map((warning) => (
              <li key={warning}>{warning}</li>
            ))}
          </ul>
        </div>
      ) : null}
      {problemScopes.length > 0 ? (
        <details>
          <summary className="cursor-pointer text-xs font-semibold">
            Escopos com problema ({problemScopes.length})
          </summary>
          <ul className="mt-1 list-disc pl-5 text-xs text-muted-foreground">
            {problemScopes.map((scope) => (
              <li key={`${scope.part}-${scope.platform}-${scope.variant ?? ''}`}>
                {scope.part}/{artifactPlatformLabel(scope.platform)}
                {scope.variant ? `/${scope.variant}` : ''}: {scope.error || scope.reason}
              </li>
            ))}
          </ul>
        </details>
      ) : null}
    </div>
  );
}

/**
 * Janela "Exportar multi-escopo" do appmenu (/w/#multi-export): a mesma árvore
 * de texto lida em várias versões do jogo, plataformas e idiomas de áudio.
 * O menu nativo abre esta janela sem depender da aba visível; a seleção de
 * versões/plataformas é feita em chips e os idiomas de áudio em checkboxes.
 */
export function MultiExportWindowContent() {
  // Padrão: só a versão ativa e a plataforma ativa selecionadas.
  const [versions, setVersions] = useState<ReadonlySet<string>>(
    () => new Set<string>([activeVersionId(configStore.state.gameVersion)]),
  );
  const [platforms, setPlatforms] = useState<ReadonlySet<string>>(
    () => new Set<string>([activePlatformId(platformStore.state.platform)]),
  );
  // Vazio = todos os áudios de cada part (decisão do backend).
  const [audioLangs, setAudioLangs] = useState<string[]>([]);
  const [platformAvailability, setPlatformAvailability] = useState<
    Readonly<Record<string, { available: boolean; reason?: string }>>
  >({});
  const [dedupeContent, setDedupeContent] = useState(true);
  const [format, setFormat] = useState('json');
  const { available: availableLangs, checked: checkedLangs, defaultLang } = useExportLangs();
  const [busy, setBusy] = useState(false);
  const [availabilityReady, setAvailabilityReady] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<MultiExportResult | null>(null);
  const touchedSelection = useRef(false);

  // A janela filha não passa pelo AppShell: carrega a config/plataforma ativa
  // e a disponibilidade das plataformas, e aplica como seleção inicial (se o
  // usuário ainda não mexeu). Plataforma sem jogo/dados válidos fica
  // desativada e nunca é escolhida por padrão.
  useEffect(() => {
    let alive = true;
    void Promise.all([
      loadConfigSnapshot(),
      ensurePlatformLoaded(),
      MultiExportPlatformAvailability().catch(() => [] as MultiExportPlatformStatus[]),
    ])
      .then(([, , statuses]) => {
        if (!alive) return;
        const byId: Record<string, { available: boolean; reason?: string }> = {};
        for (const status of statuses ?? []) {
          byId[status.platform] = { available: status.available, reason: status.reason };
        }
        setPlatformAvailability(byId);
        const version = activeVersionId(configStore.state.gameVersion);
        const activePlatform = activePlatformId(platformStore.state.platform);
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
        title: status.reason || 'Sem dados do jogo nesta plataforma.',
      };
    }
    return platform;
  });
  const hasUnavailablePlatform = platformItems.some((platform) => platform.disabled);

  const validation =
    versions.size === 0
      ? 'Marque ao menos uma versão do jogo.'
      : platforms.size === 0
        ? 'Marque ao menos uma plataforma.'
        : null;

  const close = useCallback(() => {
    if (hasCurrentApi()) void getCurrentApi().closeWindow?.('multi-export');
  }, []);

  const onExport = async (): Promise<void> => {
    if (busy) return;
    if (validation) {
      setError(validation);
      return;
    }
    const request: MultiExportRequest = {
      parts: GAME_VERSIONS.filter((v) => versions.has(v.id)).map((v) => v.id),
      platforms: PLATFORMS.filter((p) => platforms.has(p.id)).map((p) => p.id),
      audio_langs: AUDIO_LANGS.filter((a) => audioLangs.includes(a.id)).map((a) => a.id),
      languages: exportLangs.langsOf(),
      disable_dedupe: !dedupeContent,
      format,
    };
    setBusy(true);
    setError(null);
    setResult(null);
    try {
      const res = await ExportMultiText(request);
      setResult(res);
      toast.success(`Export multi-escopo: ${res.files.length} arquivo(s) gerado(s).`);
    } catch (err) {
      const message = parseError(err);
      setError(message);
      toast.error(message);
    } finally {
      setBusy(false);
    }
  };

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
                    Exporta as mesmas unidades de texto de várias versões, plataformas e áudios de
                    uma vez, gravando um artefato por tipo de texto em <code>mods/exports</code>.
                    Toda a seleção sai no mesmo artefato por kind; as plataformas passam sempre pelo
                    dedupe de plataforma (<code>common</code> para o portável) e o conteúdo pelo
                    dedupe de conteúdo.
                  </p>
                </PopoverContent>
              </Popover>
            </div>

            <div className="col-start-1 row-start-1">
              <ChipToggleGroup
                legend="Versões do jogo"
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
                    ? 'Plataformas sem dados do jogo ficam desativadas.'
                    : undefined
                }
                onToggle={(id) => {
                  touchedSelection.current = true;
                  setPlatforms((prev) => toggleInSet(prev, id));
                }}
              />
            </div>

            <fieldset className="col-start-1 row-start-2 space-y-1.5">
              <legend className="text-xs font-semibold text-muted-foreground">Áudio</legend>
              <div className="flex flex-wrap gap-x-4 gap-y-1.5">
                {AUDIO_LANGS.map((audio) => (
                  <div key={audio.id} className="flex items-center gap-1.5">
                    <Checkbox
                      id={`multi-export-audio-${audio.id}`}
                      checked={audioLangs.includes(audio.id)}
                      disabled={busy}
                      onCheckedChange={() => setAudioLangs((prev) => toggle(prev, audio.id))}
                    />
                    <Label
                      htmlFor={`multi-export-audio-${audio.id}`}
                      className="cursor-pointer font-normal"
                    >
                      {audio.label}
                    </Label>
                  </div>
                ))}
              </div>
              <p className="text-xs text-muted-foreground">
                Nenhum marcado = todos os áudios de cada versão.
              </p>
            </fieldset>

            <fieldset className="col-start-2 row-start-2 space-y-1.5">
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

            <div className="col-start-1 row-start-3 space-y-1.5">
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

            <div className="col-start-2 row-start-3 space-y-1.5">
              <span className="block text-sm leading-none font-medium">Idiomas</span>
              <ExportLangsMenu
                available={availableLangs}
                checked={checkedLangs}
                defaultLang={defaultLang}
                onToggle={(code) => exportLangs.toggle(code)}
                triggerVariant="outline"
                triggerClassName="h-8 w-full max-w-48 justify-between px-2 text-sm font-normal"
              />
            </div>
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

          {result ? <ExportMultiResultView result={result} /> : null}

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
