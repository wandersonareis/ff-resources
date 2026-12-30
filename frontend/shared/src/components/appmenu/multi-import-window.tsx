'use client';

import { Loader2, Upload } from 'lucide-react';
import { useCallback, useEffect, useRef, useState } from 'react';
import type {
  MultiImportFormat,
  MultiImportGameApi,
  MultiImportPreview,
  MultiImportResult,
  MultiImportScope,
  MultiImportSelection,
} from '../../api/multiImport';
import { getCurrentApi, hasCurrentApi } from '../../api/registry';
import { ImportFormatSelector } from '../import/format-selector';
import { MultiScopeProgressPanel } from '../progress/multi-export-progress-panel';
import { Badge } from '../ui/badge';
import { Button } from '../ui/button';
import { ChipToggleGroup, type ChipToggleOption } from '../ui/chip-toggle-group';

const PLATFORM_LABELS: Record<string, string> = {
  steam: 'Steam',
  ps3: 'PS3',
  ps4: 'PS4',
  nsw: 'NSW',
  x360: 'Xbox 360',
};

const VERSION_LABELS: Record<string, string> = {
  part1: 'FFXIII',
  part2: 'FFXIII-2',
  part3: 'LRFFXIII',
  ffx: 'FFX',
  eternalcalm: 'FFX Eternal Calm',
  ffx2: 'FFX-2',
  lastmiss: 'FFX-2 Last Mission',
};

function platformLabel(id: string): string {
  return PLATFORM_LABELS[id] ?? id;
}

function versionLabel(id: string): string {
  return VERSION_LABELS[id] ?? id;
}

function toggleInSet(prev: ReadonlySet<string>, id: string): ReadonlySet<string> {
  const next = new Set(prev);
  if (next.has(id)) next.delete(id);
  else next.add(id);
  return next;
}

function errorMessage(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}

function currentMultiApi(): MultiImportGameApi | null {
  if (!hasCurrentApi()) return null;
  return getCurrentApi() as MultiImportGameApi;
}

function chipItems(
  options: readonly string[],
  detected: ReadonlySet<string>,
  labelOf: (id: string) => string,
): ChipToggleOption[] {
  return options.map((id) => {
    if (!detected.has(id)) {
      return {
        id,
        label: labelOf(id),
        disabled: true,
        title: 'Não existe nos artefatos de import.',
      };
    }
    return { id, label: labelOf(id) };
  });
}

function ImportResultView({ result }: { result: MultiImportResult }) {
  const scopes = result.scopes ?? [];
  const errors = result.errors ?? [];
  const warnings = result.warnings ?? [];
  return (
    <div className="space-y-2 rounded-md border p-2 text-xs" data-testid="import-multi-result">
      <p className="text-sm font-semibold">Resultado</p>
      <div className="flex flex-wrap gap-1.5">
        <Badge variant="outline">aplicados: {result.applied ?? 0}</Badge>
        <Badge variant="outline">alterados: {result.changed ?? 0}</Badge>
        <Badge variant="outline">escopos: {scopes.length}</Badge>
      </div>
      {scopes.length > 0 ? (
        <ul className="space-y-0.5">
          {scopes.map((sc: MultiImportScope) => (
            <li key={`${sc.platform}|${sc.version}`}>
              {versionLabel(sc.version)} · {platformLabel(sc.platform)}: {sc.applied ?? 0}{' '}
              unidade(s), {sc.changed ?? 0} texto(s)
              {sc.conflicts ? `, ${sc.conflicts} conflito(s)` : ''}
              {sc.error || sc.reason ? (
                <span className="text-destructive"> — {sc.error || sc.reason}</span>
              ) : null}
            </li>
          ))}
        </ul>
      ) : null}
      {errors.length > 0 ? (
        <div className="text-destructive">
          <p className="font-semibold">Erros ({errors.length})</p>
          <ul className="max-h-32 list-disc overflow-y-auto pl-5">
            {errors.map((e) => (
              <li key={e} className="break-all">
                {e}
              </li>
            ))}
          </ul>
        </div>
      ) : null}
      {warnings.length > 0 ? (
        <div className="text-warning">
          <p className="font-semibold">Avisos ({warnings.length})</p>
          <ul className="max-h-32 list-disc overflow-y-auto pl-5">
            {warnings.map((w) => (
              <li key={w} className="break-all">
                {w}
              </li>
            ))}
          </ul>
        </div>
      ) : null}
    </div>
  );
}

/**
 * Janela "Importar multi-escopo" do appmenu (/w/#multi-import): contraparte do
 * export multi-escopo. Lê a pasta compartilhada <mods>/translated/text
 * (um formato por vez, o mais recente por padrão) e aplica as plataformas ×
 * versões selecionadas, independente da aba/plataforma/versão ativa.
 *
 * Os chips listam as opções do app: as que existem nos artefatos vêm ativadas
 * (e podem ser desligadas); as ausentes ficam desativadas. Os binários das
 * plataformas selecionadas são sobrescritos sem aviso (banner vermelho).
 */
export function MultiImportWindowContent() {
  const [format, setFormat] = useState('');
  const [availableFormats, setAvailableFormats] = useState<MultiImportFormat[]>([]);
  const [platformOptions, setPlatformOptions] = useState<string[]>([]);
  const [versionOptions, setVersionOptions] = useState<string[]>([]);
  const [detectedPlatforms, setDetectedPlatforms] = useState<ReadonlySet<string>>(new Set());
  const [detectedVersions, setDetectedVersions] = useState<ReadonlySet<string>>(new Set());
  const [platforms, setPlatforms] = useState<ReadonlySet<string>>(new Set());
  const [versions, setVersions] = useState<ReadonlySet<string>>(new Set());
  const [availability, setAvailability] = useState<MultiImportPreview['availability']>([]);
  const [preview, setPreview] = useState<MultiImportPreview | null>(null);
  const [busy, setBusy] = useState(false);
  // Começa em true: a detecção roda no mount e libera o botão ao terminar.
  const [previewing, setPreviewing] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<MultiImportResult | null>(null);
  const seq = useRef(0);
  const multiApi = currentMultiApi();
  const supported = typeof multiApi?.previewImportMulti === 'function';
  const unsupported = !supported;

  const applyDetected = useCallback((p: MultiImportPreview, fallbackFormat = '') => {
    setFormat(p.format || fallbackFormat);
    setAvailableFormats(p.available_formats ?? []);
    setPlatformOptions(p.platform_options ?? p.platforms ?? []);
    setVersionOptions(p.version_options ?? p.versions ?? []);
    const dp = new Set(p.platforms ?? []);
    const dv = new Set(p.versions ?? []);
    setDetectedPlatforms(dp);
    setDetectedVersions(dv);
    setPlatforms(dp);
    setVersions(dv);
    setAvailability(p.availability ?? []);
    setPreview(p);
  }, []);

  useEffect(() => {
    const api = currentMultiApi();
    if (!api || typeof api.previewImportMulti !== 'function') return;
    let alive = true;
    const my = ++seq.current;
    void api
      .previewImportMulti({ format: '', platforms: [], versions: [] })
      .then((p) => {
        if (!alive || my !== seq.current) return;
        applyDetected(p);
      })
      .catch((e) => {
        if (alive && my === seq.current) setError(errorMessage(e));
      })
      .finally(() => {
        if (alive && my === seq.current) setPreviewing(false);
      });
    return () => {
      alive = false;
    };
  }, [applyDetected]);

  const onSelectFormat = async (next: string): Promise<void> => {
    const api = currentMultiApi();
    if (!api || typeof api.previewImportMulti !== 'function' || busy || next === format) return;
    const my = ++seq.current;
    setPreviewing(true);
    setPreview(null);
    setError(null);
    setResult(null);
    try {
      const p = await api.previewImportMulti({ format: next, platforms: [], versions: [] });
      if (my !== seq.current) return;
      applyDetected(p, next);
    } catch (e) {
      if (my === seq.current) setError(errorMessage(e));
    } finally {
      if (my === seq.current) setPreviewing(false);
    }
  };

  const refreshPreview = async (
    fmt: string,
    plats: ReadonlySet<string>,
    vers: ReadonlySet<string>,
  ): Promise<void> => {
    const api = currentMultiApi();
    if (!api || typeof api.previewImportMulti !== 'function') return;
    if (!fmt || plats.size === 0 || vers.size === 0) return;
    const my = ++seq.current;
    setPreviewing(true);
    try {
      const p = await api.previewImportMulti({
        format: fmt,
        platforms: [...plats],
        versions: [...vers],
      });
      if (my !== seq.current) return;
      setPreview(p);
      setAvailability(p.availability ?? []);
    } catch (e) {
      if (my === seq.current) setError(errorMessage(e));
    } finally {
      if (my === seq.current) setPreviewing(false);
    }
  };

  const toggleSelection = (kind: 'platform' | 'version', id: string): void => {
    if (busy || previewing) return;
    let nextPlatforms = platforms;
    let nextVersions = versions;
    if (kind === 'platform') {
      nextPlatforms = toggleInSet(platforms, id);
      setPlatforms(nextPlatforms);
    } else {
      nextVersions = toggleInSet(versions, id);
      setVersions(nextVersions);
    }
    setResult(null);
    void refreshPreview(format, nextPlatforms, nextVersions);
  };

  const onImport = async (): Promise<void> => {
    const api = currentMultiApi();
    if (!api || typeof api.importMulti !== 'function' || busy || previewing) return;
    if (!format || platforms.size === 0 || versions.size === 0) {
      setError('Selecione o formato e ao menos uma plataforma e versão.');
      return;
    }
    setBusy(true);
    setError(null);
    setResult(null);
    try {
      const sel: MultiImportSelection = {
        format,
        platforms: [...platforms],
        versions: [...versions],
      };
      setResult(await api.importMulti(sel));
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(false);
    }
  };

  const close = useCallback(() => {
    if (hasCurrentApi()) void getCurrentApi().closeWindow?.('multi-import');
  }, []);

  const platformItems = chipItems(platformOptions, detectedPlatforms, platformLabel);
  const versionItems = chipItems(versionOptions, detectedVersions, versionLabel);
  const hasUnavailablePlatform = platformItems.some((item) => item.disabled);
  const hasUnavailableVersion = versionItems.some((item) => item.disabled);

  const validation = unsupported
    ? 'Import multi indisponível neste app.'
    : format === ''
      ? availableFormats.length > 0
        ? 'Selecione o formato do texto.'
        : null
      : platforms.size === 0
        ? 'Selecione ao menos uma plataforma.'
        : versions.size === 0
          ? 'Selecione ao menos uma versão.'
          : null;

  const canImport =
    !unsupported &&
    !busy &&
    !previewing &&
    validation === null &&
    format !== '' &&
    platforms.size > 0 &&
    versions.size > 0;

  const previewWarnings = preview?.warnings ?? [];
  const previewErrors = preview?.errors ?? [];
  const initialLoading = previewing && supported && preview === null;
  const hasLoadedArtifacts =
    supported &&
    preview !== null &&
    (preview.platforms?.length ?? 0) > 0 &&
    (preview.versions?.length ?? 0) > 0 &&
    (preview.availability?.length ?? 0) > 0;

  return (
    <div className="flex h-full min-h-0 flex-col gap-3 overflow-y-auto p-4 text-sm">
      <MultiScopeProgressPanel
        active={busy}
        windowName="multi-import"
        ariaLabel="Importando textos multi-escopo"
        idleTitle="Preparando importação…"
      />
      {busy ? null : (
        <>
          <div className="space-y-1">
            <p className="text-sm font-semibold">Importar multi-escopo</p>
            <p className="text-xs text-muted-foreground">
              Lê os artefatos multi-escopo de <code>mods/translated/text</code>. Só o formato
              selecionado é lido (o mais recente vem escolhido); as opções sem artefatos ficam
              desativadas. Independente da aba ativa do app.
            </p>
          </div>

          {initialLoading ? (
            <div
              className="flex items-center gap-2 rounded-md border p-3 text-xs text-muted-foreground"
              role="status"
              aria-live="polite"
              data-testid="import-multi-loading"
            >
              <Loader2 size={16} className="animate-spin" aria-hidden />
              <span>Lendo artefatos multi-escopo…</span>
            </div>
          ) : (
            <>
              {previewing ? (
                <p
                  className="flex items-center gap-1.5 text-xs text-muted-foreground"
                  role="status"
                  data-testid="import-multi-refreshing"
                >
                  <Loader2 size={14} className="animate-spin" aria-hidden />
                  Atualizando prévia…
                </p>
              ) : null}

              <ImportFormatSelector
                formats={availableFormats}
                selected={format}
                onSelect={(f) => void onSelectFormat(f)}
                disabled={busy || previewing}
                emptyText="Nenhum artefato de texto multi-escopo em translated/text."
              />

              <div className="grid grid-cols-2 gap-x-6 gap-y-4">
                <ChipToggleGroup
                  legend="Plataformas"
                  items={platformItems}
                  selected={platforms}
                  disabled={busy || previewing}
                  hint={
                    hasUnavailablePlatform
                      ? 'Plataformas sem artefatos no formato escolhido ficam desativadas.'
                      : undefined
                  }
                  onToggle={(id) => toggleSelection('platform', id)}
                />
                <ChipToggleGroup
                  legend="Versões"
                  items={versionItems}
                  selected={versions}
                  disabled={busy || previewing}
                  hint={
                    hasUnavailableVersion
                      ? 'Versões sem artefatos no formato escolhido ficam desativadas.'
                      : undefined
                  }
                  onToggle={(id) => toggleSelection('version', id)}
                />
              </div>

              {availability.length > 0 ? (
                <p className="text-xs text-muted-foreground">
                  {availability.reduce((n, a) => n + (a.rows ?? 0), 0)} linha(s) nos artefatos desta
                  pasta.
                </p>
              ) : null}

              {hasLoadedArtifacts ? (
                <div
                  className="rounded-md border border-destructive/50 bg-destructive/10 p-2 text-sm text-destructive"
                  role="alert"
                >
                  <p className="font-semibold">Atenção</p>
                  <p className="mt-0.5">
                    Os binários das plataformas selecionadas serão sobrescritos sem aviso.
                  </p>
                </div>
              ) : null}

              {validation && !previewing ? (
                <p className="text-sm text-warning">{validation}</p>
              ) : null}

              {error ? (
                <div
                  className="rounded-md border border-destructive/50 bg-destructive/10 p-2 text-sm text-destructive"
                  role="alert"
                >
                  <p className="font-semibold">Aviso</p>
                  <p className="mt-0.5 break-all">{error}</p>
                </div>
              ) : null}

              {previewErrors.length > 0 || previewWarnings.length > 0 ? (
                <div className="space-y-1 text-xs">
                  {previewErrors.length > 0 ? (
                    <div className="text-destructive">
                      <p className="font-semibold">Erros ({previewErrors.length})</p>
                      <ul className="max-h-32 list-disc overflow-y-auto pl-5">
                        {previewErrors.map((e) => (
                          <li key={e} className="break-all">
                            {e}
                          </li>
                        ))}
                      </ul>
                    </div>
                  ) : null}
                  {previewWarnings.length > 0 ? (
                    <div className="text-warning">
                      <p className="font-semibold">Avisos ({previewWarnings.length})</p>
                      <ul className="max-h-32 list-disc overflow-y-auto pl-5">
                        {previewWarnings.map((w) => (
                          <li key={w} className="break-all">
                            {w}
                          </li>
                        ))}
                      </ul>
                    </div>
                  ) : null}
                </div>
              ) : null}

              {result ? <ImportResultView result={result} /> : null}
            </>
          )}

          <div className="mt-auto flex shrink-0 items-center gap-2">
            <span className="mr-auto text-xs text-muted-foreground">
              {platforms.size} plataforma(s) × {versions.size} versão(ões)
            </span>
            <Button type="button" variant="ghost" onClick={close}>
              Fechar
            </Button>
            <Button type="button" disabled={!canImport} onClick={() => void onImport()}>
              <Upload size={14} aria-hidden />
              Importar
            </Button>
          </div>
        </>
      )}
    </div>
  );
}
