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
import type {
  MultiExportRequest,
  MultiExportResult,
} from '@/adapters/ffxresources/backend/services/models';
import { ExportMultiText } from '@/adapters/ffxresources/textservice';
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

const FORMATS: ReadonlyArray<{ value: string; label: string }> = [
  { value: 'json', label: 'JSON' },
  { value: 'strings', label: '.strings' },
  { value: 'csv', label: 'CSV' },
  { value: 'xlsx', label: 'XLSX' },
  { value: 'po', label: 'PO' },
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
  const [dedupeContent, setDedupeContent] = useState(true);
  const [format, setFormat] = useState('json');
  const { available: availableLangs, checked: checkedLangs, defaultLang } = useExportLangs();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<MultiExportResult | null>(null);
  const touchedSelection = useRef(false);

  // A janela filha não passa pelo AppShell: carrega a config/plataforma ativa
  // do backend e aplica como seleção inicial (se o usuário ainda não mexeu).
  useEffect(() => {
    let alive = true;
    void Promise.all([loadConfigSnapshot(), ensurePlatformLoaded()]).then(() => {
      if (!alive || touchedSelection.current) return;
      const version = activeVersionId(configStore.state.gameVersion);
      const platform = activePlatformId(platformStore.state.platform);
      setVersions((prev) => (prev.size === 1 && prev.has(version) ? prev : new Set([version])));
      setPlatforms((prev) => (prev.size === 1 && prev.has(platform) ? prev : new Set([platform])));
    });
    return () => {
      alive = false;
    };
  }, []);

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
                items={PLATFORMS}
                selected={platforms}
                disabled={busy}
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
              <select
                id="multi-export-format"
                className="border-input bg-background h-8 w-full max-w-48 rounded-md border px-2 text-sm"
                value={format}
                disabled={busy}
                onChange={(event) => setFormat(event.currentTarget.value)}
              >
                {FORMATS.map((option) => (
                  <option key={option.value} value={option.value}>
                    {option.label}
                  </option>
                ))}
              </select>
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
