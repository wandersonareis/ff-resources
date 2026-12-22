'use client';

import { AlertTriangle, Check, FolderOpen, X } from 'lucide-react';
import { useTheme } from 'next-themes';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import type { ConvertBatchItem, ConvertBatchPlan, ConvertBatchResult } from '../../api/GameApi';
import { getCurrentApi } from '../../api/registry';
import {
  EXPORT_FORMAT_LABELS,
  type ExportFormat,
  exportSelection,
} from '../../app/export-selection';
import { useWailsEvent } from '../../app/use-wails-event';
import {
  ARTIFACT_VERSION_CURRENT,
  artifactVersionLabelOrUnknown,
  isLegacyArtifactVersion,
} from '../../lib/artifact-version';
import { Badge } from '../ui/badge';
import { Button } from '../ui/button';
import { Checkbox } from '../ui/checkbox';
import { Input } from '../ui/input';
import { Label } from '../ui/label';

const FORMATS = Object.keys(EXPORT_FORMAT_LABELS) as ExportFormat[];
type Status = 'idle' | 'probing' | 'ready' | 'converting' | 'done';
type Mode = 'files' | 'folder';

const STATUS_LABEL: Record<string, string> = {
  ready: 'Pronto',
  converted: 'Convertido',
  blocked: 'Já está na versão atual',
  duplicate: 'Duplicata idêntica',
  conflict: 'Conflito de destino',
  already: 'Já convertido',
  error: 'Erro',
};

function errorText(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}

function baseName(p: string): string {
  const parts = p.split(/[\\/]/);
  return parts[parts.length - 1] || p;
}

function dirName(p: string): string {
  const i = Math.max(p.lastIndexOf('\\'), p.lastIndexOf('/'));
  return i > 0 ? p.slice(0, i) : '';
}

function extOf(p: string): string {
  const b = baseName(p);
  const i = b.lastIndexOf('.');
  return i > 0 ? b.slice(i + 1).toLowerCase() : '';
}

// Chave de dedupe da seleção: caminho limpo, sem caixa no Windows.
function sourceKey(p: string): string {
  return p.trim().toLowerCase();
}

// Mesmo caminho de entrada e saída (sem caixa no Windows) = upgrade no
// lugar: o artefato é regravado sobre ele mesmo na gramática atual.
function isInPlace(input: string, output: string): boolean {
  return input.trim() !== '' && output.trim() !== '' && sourceKey(input) === sourceKey(output);
}

function formatCounts(paths: string[]): Array<{ ext: string; count: number }> {
  const byExt = new Map<string, number>();
  for (const p of paths) {
    const ext = extOf(p);
    if (ext) byExt.set(ext, (byExt.get(ext) ?? 0) + 1);
  }
  return [...byExt.entries()]
    .map(([ext, count]) => ({ ext, count }))
    .sort((a, b) => a.ext.localeCompare(b.ext));
}

/**
 * Janela filha do conversor de artefatos avulsos (/w/#convert): conteúdo
 * do pacote compartilhado, montado pelo host de cada app. Só o conteúdo —
 * o WindowChrome é do host.
 *
 * Lote homogêneo: todos os arquivos entram no MESMO formato de origem e
 * saem para o formato de destino escolhido. Modos: Arquivos (seleção
 * múltipla ou caminho digitado) e Pasta (escaneia a pasta — ex.:
 * translated/text — e o usuário escolhe o formato de entrada dentre os
 * detectados). A análise é AUTOMÁTICA (debounce ao montar a seleção,
 * imediata ao trocar destino/dedup); o único reenvio manual mora na
 * caixa de erro.
 *
 * O sumário segue o molde do lote do importar: contadores + tabela por
 * arquivo com o desfecho de cada um (sucesso por arquivo, duplicata
 * idêntica, conflito de destino, já-atualizado, erro).
 *
 * Estado de sessão transitório em useState (a janela morre ao fechar):
 * dono único é esta janela, sem escritor externo. Mudar seleção, formato
 * ou dedup invalida o plano: o sumário exibido é sempre o da conversão
 * que vai rodar.
 */
export function ConvertWindowContent() {
  const { setTheme } = useTheme();
  useWailsEvent('app:theme', (theme) => {
    if (theme === 'dark' || theme === 'light') setTheme(theme);
  });

  const [mode, setMode] = useState<Mode>('files');
  const [sources, setSources] = useState<string[]>([]);
  const [newPath, setNewPath] = useState('');
  const [folderRoot, setFolderRoot] = useState('');
  const [folderFiles, setFolderFiles] = useState<string[]>([]);
  const [folderFormat, setFolderFormat] = useState('');
  const [targetFormat, setTargetFormat] = useState<ExportFormat>(() => exportSelection.formatOf());
  const [disableDedup, setDisableDedup] = useState(false);
  // Plataforma do nome canônico: detectada por padrão (documento > perfil da
  // aba/config ativa), mas o select permite trocar. Enquanto o usuário não
  // mexe, manda override vazio (detecção continua); depois, a escolha vence.
  const [platform, setPlatform] = useState('');
  const [platformOptions, setPlatformOptions] = useState<string[]>([]);
  // O ref rege as leituras em callbacks assíncronos (probe/montagem); o
  // estado espelha o mesmo valor para o RENDER — React Compiler proíbe ler
  // .current durante o render (react(refs)).
  const platformTouchedRef = useRef(false);
  const [platformTouched, setPlatformTouched] = useState(false);
  const markPlatformTouched = (value: boolean): void => {
    platformTouchedRef.current = value;
    setPlatformTouched(value);
  };
  const [overwriteBatch, setOverwriteBatch] = useState(false);
  const [plan, setPlan] = useState<ConvertBatchPlan | null>(null);
  const [result, setResult] = useState<ConvertBatchResult | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [status, setStatus] = useState<Status>('idle');

  // Destino manual trava o espelho: enquanto o usuário não escolhe o
  // destino, ele segue o formato de entrada (upgrade para v4 no lugar é
  // o caminho natural de um lote de arquivos antigos).
  // Não há seletor de VERSÃO de destino: o serviço de conversão sempre
  // grava a gramática atual (ConvertVersion) e não expõe o WriteVersion.
  const targetTouchedRef = useRef(false);
  const mirrorTarget = (ext: string): void => {
    if (!targetTouchedRef.current && (FORMATS as string[]).includes(ext)) {
      setTargetFormat(ext as ExportFormat);
    }
  };

  // Guarda de corrida: só o probe mais recente aplica o resultado.
  const probeSeqRef = useRef(0);
  // Chave (paths|formato|dedup) do último probe DISPARADO pelo efeito.
  const probedKeyRef = useRef('');

  const invalidate = (): void => {
    probedKeyRef.current = '';
    setPlan(null);
    setResult(null);
    setError(null);
    setOverwriteBatch(false);
    setStatus('idle');
  };

  const effectivePaths = useMemo(
    () => (mode === 'folder' ? folderFiles.filter((p) => extOf(p) === folderFormat) : sources),
    [mode, sources, folderFiles, folderFormat],
  );
  const effectiveKey = effectivePaths.join('\n');
  const mixedCounts = mode === 'files' ? formatCounts(sources) : [];
  const mixed =
    mode === 'files' && mixedCounts.length > 1
      ? mixedCounts.map((c) => `${c.ext} (${c.count})`).join(', ')
      : null;
  const folderCounts = formatCounts(folderFiles);

  const probeBatch = useCallback(
    async (
      paths: string[],
      format: ExportFormat,
      dedup: boolean,
      platformOverride: string,
    ): Promise<void> => {
      const api = getCurrentApi();
      if (!api.previewConvertBatch) {
        setError('Conversor indisponível neste app.');
        return;
      }
      probedKeyRef.current = `${paths.join('\n')}|${format}|${dedup}|${platformOverride}`;
      const seq = ++probeSeqRef.current;
      setStatus('probing');
      setError(null);
      setResult(null);
      setPlan(null);
      setOverwriteBatch(false);
      try {
        const next = await api.previewConvertBatch(paths, format, dedup, platformOverride);
        if (seq !== probeSeqRef.current) return;
        setPlan(next);
        // Ainda sem escolha manual: o select reflete a plataforma detectada
        // (uma só no lote; destinos diferentes com plataformas diferentes
        // ficam com o valor atual).
        if (!platformTouchedRef.current) {
          const uniq = [...new Set(next.items.map((i) => i.platform).filter(Boolean))];
          if (uniq.length === 1) setPlatform(uniq[0] as string);
        }
        setStatus('ready');
      } catch (e) {
        if (seq !== probeSeqRef.current) return;
        setPlan(null);
        setError(errorText(e));
        setStatus('idle');
      }
    },
    [],
  );

  // Override só quando o usuário escolheu: sem tocar, a detecção continua.
  const platformOverride = platformTouched ? platform : '';

  // Plataformas do select: a atual do perfil + as do app (uma vez por janela).
  useEffect(() => {
    const api = getCurrentApi();
    void api
      .platformChoices?.()
      .then((choices) => {
        setPlatformOptions(choices.options);
        if (!platformTouchedRef.current) setPlatform(choices.current);
      })
      .catch(() => undefined);
  }, []);

  // Análise automática ao montar/mudar a seleção (debounce para digitação).
  useEffect(() => {
    if (status === 'done' || status === 'converting' || mixed) return;
    if (effectivePaths.length === 0) return;
    const key = `${effectiveKey}|${targetFormat}|${disableDedup}|${platformOverride}`;
    if (probedKeyRef.current === key) return;
    const timer = setTimeout(() => {
      void probeBatch(effectivePaths, targetFormat, disableDedup, platformOverride);
    }, 500);
    return () => clearTimeout(timer);
  }, [
    effectivePaths,
    effectiveKey,
    mixed,
    targetFormat,
    disableDedup,
    platformOverride,
    status,
    probeBatch,
  ]);

  const addSources = (incoming: string[]): void => {
    const merged = [...sources];
    const seen = new Set(merged.map(sourceKey));
    for (const p of incoming) {
      const path = p.trim();
      if (!path || seen.has(sourceKey(path))) continue;
      seen.add(sourceKey(path));
      merged.push(path);
    }
    if (merged.length !== sources.length) {
      setSources(merged);
      const exts = new Set(merged.map(extOf));
      if (exts.size === 1) mirrorTarget([...exts][0]);
      invalidate();
    }
  };

  const pickFiles = async (): Promise<void> => {
    const api = getCurrentApi();
    if (!api.selectArtifactFiles) {
      setError(
        'Seletor de arquivos indisponível aqui — digite os caminhos dos artefatos no campo abaixo.',
      );
      return;
    }
    // ?? []: cancelamento pode chegar como null (resolve, não reject) — o
    // .catch sozinho não pega null e o .length estouraria TypeError.
    const picked = (await api.selectArtifactFiles().catch(() => [])) ?? [];
    if (picked.length > 0) addSources(picked);
  };

  const scanFolder = async (root: string): Promise<void> => {
    const api = getCurrentApi();
    const trimmed = root.trim();
    if (!api.scanConvertFolder || !trimmed) {
      setError('Informe a pasta e escaneie para montar o lote.');
      return;
    }
    setFolderRoot(trimmed);
    setError(null);
    try {
      const files = await api.scanConvertFolder(trimmed);
      setFolderFiles(files);
      const counts = formatCounts(files);
      setFolderFormat(counts.length === 1 ? counts[0].ext : '');
      if (counts.length === 1) mirrorTarget(counts[0].ext);
      invalidate();
    } catch (e) {
      setFolderFiles([]);
      setFolderFormat('');
      setError(errorText(e));
    }
  };

  const pickFolder = async (): Promise<void> => {
    const api = getCurrentApi();
    if (!api.selectConvertFolder) {
      setError('Seletor de pasta indisponível aqui — digite o caminho da pasta.');
      return;
    }
    const picked = await api.selectConvertFolder().catch(() => '');
    if (picked) void scanFolder(picked);
  };

  const switchMode = (next: Mode): void => {
    if (next === mode) return;
    setMode(next);
    invalidate();
  };

  const convert = async (): Promise<void> => {
    const api = getCurrentApi();
    if (!api.convertBatch || !plan) {
      setError('Conversor indisponível neste app.');
      return;
    }
    setStatus('converting');
    setError(null);
    try {
      const res = await api.convertBatch(
        effectivePaths,
        targetFormat,
        disableDedup,
        platformOverride,
        overwriteBatch,
      );
      setResult(res);
      setStatus('done');
    } catch (e) {
      setError(errorText(e));
      setStatus('ready');
    }
  };

  const reset = (): void => {
    targetTouchedRef.current = false;
    markPlatformTouched(false);
    setSources([]);
    setNewPath('');
    setFolderRoot('');
    setFolderFiles([]);
    setFolderFormat('');
    invalidate();
  };

  const readyItems = plan ? plan.items.filter((i) => i.status === 'ready') : [];
  const overwrittenReady = readyItems.filter((i) => i.overwritten);
  // Origem legada (v1–v3) pronta para virar v4 e itens que regravam o
  // próprio arquivo: o resumo destaca os dois casos.
  const legacyReady = readyItems.filter((i) => isLegacyArtifactVersion(i.from_version));
  const inPlaceReady = readyItems.filter((i) => isInPlace(i.input, i.output));
  const canConvert =
    plan !== null &&
    status === 'ready' &&
    readyItems.length > 0 &&
    (overwrittenReady.length === 0 || overwriteBatch);
  const busy = status === 'probing' || status === 'converting';
  const controlsDisabled = busy || status === 'done';

  const totalEntries = (plan?.items ?? []).reduce((acc, i) => acc + i.entries, 0);
  const totalRows = (plan?.items ?? []).reduce((acc, i) => acc + i.rows, 0);
  const countStatus = (items: ConvertBatchItem[], s: string): number =>
    items.filter((i) => i.status === s).length;

  const renderItem = (item: ConvertBatchItem) => {
    const legacy = item.from_version > 0 && isLegacyArtifactVersion(item.from_version);
    const inPlaceUpgrade =
      isInPlace(item.input, item.output) &&
      (item.status === 'ready' || item.status === 'converted');
    return (
      <li key={item.input} className="rounded-md border border-border p-2">
        <div className="flex flex-wrap items-center gap-2">
          <span className="font-medium break-all" title={item.input}>
            {baseName(item.input)}
          </span>
          <Badge
            variant="outline"
            className={legacy ? 'border-warning/50 bg-warning/10 text-warning' : undefined}
            title={
              legacy
                ? 'Origem legada (v1–v3): a saída v4 gera a identidade gtk1'
                : 'Origem na gramática atual (v4, identidade gtk1)'
            }
          >
            {item.from_format.toUpperCase()} {artifactVersionLabelOrUnknown(item.from_version)}
          </Badge>
          <span aria-hidden>→</span>
          <Badge variant="outline" title="Saída na gramática atual (v4, identidade gtk1)">
            {item.to_format.toUpperCase()} v{ARTIFACT_VERSION_CURRENT}
          </Badge>
          {inPlaceUpgrade ? (
            <Badge variant="secondary" title="O mesmo arquivo é regravado na versão atual">
              upgrade no lugar
            </Badge>
          ) : null}
          <span
            className={
              item.status === 'converted'
                ? 'text-emerald-700 dark:text-emerald-400'
                : item.status === 'error' || item.status === 'conflict'
                  ? 'text-destructive'
                  : 'text-muted-foreground'
            }
          >
            {STATUS_LABEL[item.status] ?? item.status}
          </span>
        </div>
        {dirName(item.input) ? (
          <p className="text-xs break-all text-muted-foreground">{dirName(item.input)}</p>
        ) : null}
        {item.output ? (
          <p className="text-xs break-all text-muted-foreground">Destino: {item.output}</p>
        ) : null}
        {item.detail ? <p className="mt-0.5 text-xs break-all">{item.detail}</p> : null}
        {item.error ? (
          <p className="mt-0.5 text-xs break-all text-destructive">{item.error}</p>
        ) : null}
        {item.warnings.length > 0 ? (
          <ul className="mt-1 list-disc pl-5 text-xs text-warning">
            {item.warnings.map((w) => (
              <li key={w}>{w}</li>
            ))}
          </ul>
        ) : null}
      </li>
    );
  };

  return (
    <div className="flex h-full flex-col gap-4 overflow-y-auto p-4 text-sm">
      <p className="text-muted-foreground">
        Converte artefatos avulsos em lote para o formato escolhido (a versão atual, v4 · gtk1), ao
        lado dos originais. No mesmo formato o artefato é atualizado no lugar. Origens v1–v3 são
        lidas pelo caminho de compatibilidade (SourceKey) e regravadas em v4 com identidade gtk1.
        Todos os arquivos do lote entram no mesmo formato. O jogo não é tocado.
      </p>

      <div className="flex gap-2">
        <Button
          type="button"
          size="sm"
          variant={mode === 'files' ? 'default' : 'outline'}
          disabled={controlsDisabled}
          onClick={() => switchMode('files')}
        >
          Arquivos
        </Button>
        <Button
          type="button"
          size="sm"
          variant={mode === 'folder' ? 'default' : 'outline'}
          disabled={controlsDisabled}
          onClick={() => switchMode('folder')}
        >
          Pasta
        </Button>
      </div>

      {mode === 'files' ? (
        <div className="space-y-2">
          <Label htmlFor="convert-add">Artefato para adicionar</Label>
          <div className="flex gap-2">
            <Input
              id="convert-add"
              className="flex-1"
              placeholder="Caminho do artefato (.json, .strings, .csv, .xlsx, .po)"
              value={newPath}
              disabled={controlsDisabled}
              onChange={(e) => setNewPath(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter') {
                  addSources([newPath]);
                  setNewPath('');
                }
              }}
            />
            <Button
              type="button"
              variant="outline"
              disabled={controlsDisabled || !newPath.trim()}
              onClick={() => {
                addSources([newPath]);
                setNewPath('');
              }}
            >
              Adicionar
            </Button>
            <Button
              type="button"
              variant="outline"
              onClick={() => void pickFiles()}
              disabled={controlsDisabled}
            >
              <FolderOpen size={14} aria-hidden />
              Escolher…
            </Button>
          </div>
          {sources.length > 0 ? (
            <ul className="max-h-44 space-y-1 overflow-y-auto pr-1">
              {sources.map((p) => (
                <li
                  key={sourceKey(p)}
                  className="flex items-center gap-2 rounded-md border border-border p-1.5"
                >
                  <div className="min-w-0 flex-1">
                    <p className="truncate" title={p}>
                      {baseName(p)}
                    </p>
                    <p className="text-xs break-all text-muted-foreground">{dirName(p)}</p>
                  </div>
                  <Button
                    type="button"
                    size="icon-xs"
                    variant="ghost"
                    aria-label={`Remover ${baseName(p)}`}
                    disabled={controlsDisabled}
                    onClick={() => {
                      setSources(sources.filter((s) => sourceKey(s) !== sourceKey(p)));
                      invalidate();
                    }}
                  >
                    <X size={14} aria-hidden />
                  </Button>
                </li>
              ))}
            </ul>
          ) : null}
        </div>
      ) : (
        <div className="space-y-2">
          <Label htmlFor="convert-folder">Pasta (ex.: translated/text)</Label>
          <div className="flex gap-2">
            <Input
              id="convert-folder"
              className="flex-1"
              placeholder="Caminho da pasta com os artefatos"
              value={folderRoot}
              disabled={controlsDisabled}
              onChange={(e) => setFolderRoot(e.target.value)}
            />
            <Button
              type="button"
              variant="outline"
              disabled={controlsDisabled || !folderRoot.trim()}
              onClick={() => void scanFolder(folderRoot)}
            >
              Escanear
            </Button>
            <Button
              type="button"
              variant="outline"
              onClick={() => void pickFolder()}
              disabled={controlsDisabled}
            >
              <FolderOpen size={14} aria-hidden />
              Escolher pasta…
            </Button>
          </div>
          {folderFiles.length > 0 ? (
            <div className="flex flex-wrap items-end gap-2">
              <div className="space-y-2">
                <Label htmlFor="convert-folder-format">Formato de entrada</Label>
                <select
                  id="convert-folder-format"
                  className="h-9 rounded-md border border-input bg-background px-2 text-sm"
                  value={folderFormat}
                  disabled={controlsDisabled}
                  onChange={(e) => {
                    setFolderFormat(e.target.value);
                    if (e.target.value) mirrorTarget(e.target.value);
                    invalidate();
                  }}
                >
                  <option value="">Escolha o formato…</option>
                  {folderCounts.map((c) => (
                    <option key={c.ext} value={c.ext}>
                      {c.ext.toUpperCase()} ({c.count})
                    </option>
                  ))}
                </select>
              </div>
              <p className="pb-2 text-muted-foreground">
                {folderFiles.length} artefato(s) na pasta
                {folderFormat
                  ? ` · ${folderFiles.filter((p) => extOf(p) === folderFormat).length} no formato escolhido`
                  : ''}
              </p>
            </div>
          ) : null}
          {mode === 'folder' && folderFiles.length === 0 ? (
            <p className="text-xs text-muted-foreground">
              Escaneie uma pasta para listar os artefatos encontrados (até 2 níveis).
            </p>
          ) : null}
        </div>
      )}

      {mixed ? (
        <div className="rounded-md border border-warning/50 bg-warning/10 p-2 text-sm text-warning">
          <p className="flex items-center gap-1.5 font-semibold">
            <AlertTriangle size={14} aria-hidden />
            Formatos de entrada mistos: {mixed}
          </p>
          <p className="mt-0.5">
            O lote aceita um único formato de entrada. Remova os arquivos de outro formato — ou
            monte a seleção pelo modo Pasta.
          </p>
        </div>
      ) : null}

      <div className="flex flex-wrap items-end gap-4">
        <div className="space-y-2">
          <Label htmlFor="convert-format">Formato de destino</Label>
          <select
            id="convert-format"
            className="h-9 rounded-md border border-input bg-background px-2 text-sm"
            value={targetFormat}
            disabled={controlsDisabled}
            onChange={(e) => {
              targetTouchedRef.current = true;
              setTargetFormat(e.target.value as ExportFormat);
              invalidate();
            }}
          >
            {FORMATS.map((f) => (
              <option key={f} value={f}>
                {EXPORT_FORMAT_LABELS[f]}
              </option>
            ))}
          </select>
        </div>
        <div className="space-y-2">
          <Label htmlFor="convert-platform">Plataforma</Label>
          <select
            id="convert-platform"
            className="h-9 rounded-md border border-input bg-background px-2 text-sm"
            value={platform}
            disabled={controlsDisabled}
            onChange={(e) => {
              markPlatformTouched(true);
              setPlatform(e.target.value);
              invalidate();
            }}
          >
            {(platformOptions.length > 0 ? platformOptions : platform ? [platform] : []).map(
              (p) => (
                <option key={p} value={p}>
                  {p}
                </option>
              ),
            )}
          </select>
        </div>
        <div className="flex items-center gap-2 pb-2">
          <Checkbox
            id="convert-nodedup"
            aria-label="Texto literal, sem dedup de repetições ($hash)"
            checked={disableDedup}
            disabled={controlsDisabled}
            onCheckedChange={(checked) => {
              setDisableDedup(checked === true);
              invalidate();
            }}
          />
          <Label htmlFor="convert-nodedup" className="cursor-pointer">
            Texto literal (sem dedup $hash)
          </Label>
        </div>
      </div>

      {error ? (
        <div className="rounded-md border border-destructive/50 bg-destructive/10 p-2 text-sm text-destructive">
          <p className="font-semibold">Não foi possível concluir</p>
          <p className="mt-0.5 break-all">{error}</p>
          {effectivePaths.length > 0 && status !== 'converting' ? (
            <Button
              type="button"
              size="sm"
              variant="outline"
              className="mt-2 border-destructive/50 text-destructive hover:text-destructive"
              disabled={status === 'probing'}
              onClick={() =>
                void probeBatch(effectivePaths, targetFormat, disableDedup, platformOverride)
              }
            >
              Analisar novamente
            </Button>
          ) : null}
        </div>
      ) : null}

      {plan && status !== 'done' ? (
        <div className="space-y-3">
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant="outline">{plan.items.length} arquivo(s)</Badge>
            <Badge variant="outline">
              → {plan.target_format.toUpperCase()} v{ARTIFACT_VERSION_CURRENT}
            </Badge>
            <span className="text-muted-foreground">{totalEntries} entrada(s)</span>
            <span className="text-muted-foreground">{totalRows} linha(s)</span>
            <span className="text-muted-foreground">
              {countStatus(plan.items, 'ready')} pronto(s)
            </span>
            {legacyReady.length > 0 ? (
              <span className="text-warning">{legacyReady.length} legado(s) para v4</span>
            ) : null}
            {inPlaceReady.length > 0 ? (
              <span className="text-muted-foreground">{inPlaceReady.length} no lugar</span>
            ) : null}
            {countStatus(plan.items, 'blocked') > 0 ? (
              <span className="text-muted-foreground">
                {countStatus(plan.items, 'blocked')} já atualizados
              </span>
            ) : null}
            {countStatus(plan.items, 'duplicate') > 0 ? (
              <span className="text-muted-foreground">
                {countStatus(plan.items, 'duplicate')} duplicata(s)
              </span>
            ) : null}
            {countStatus(plan.items, 'already') > 0 ? (
              <span className="text-muted-foreground">
                {countStatus(plan.items, 'already')} já convertidos
              </span>
            ) : null}
            {countStatus(plan.items, 'conflict') > 0 ? (
              <span className="text-destructive">
                {countStatus(plan.items, 'conflict')} em conflito
              </span>
            ) : null}
            {countStatus(plan.items, 'error') > 0 ? (
              <span className="text-destructive">{countStatus(plan.items, 'error')} com erro</span>
            ) : null}
          </div>

          <ul className="max-h-80 space-y-1.5 overflow-y-auto pr-1">
            {plan.items.map(renderItem)}
          </ul>

          {overwrittenReady.length > 0 ? (
            <div className="space-y-1 text-destructive">
              <div className="flex items-center gap-2">
                <Checkbox
                  id="convert-overwrite"
                  aria-label="Sobrescrever os destinos existentes"
                  className="shrink-0"
                  checked={overwriteBatch}
                  disabled={busy}
                  onCheckedChange={(checked) => setOverwriteBatch(checked === true)}
                />
                <Label htmlFor="convert-overwrite" className="cursor-pointer leading-snug">
                  Sobrescrever {overwrittenReady.length} destino(s) existente(s)
                </Label>
              </div>
              {overwrittenReady.slice(0, 5).map((i) => (
                <p key={i.input} className="pl-6 text-xs break-all opacity-80">
                  {i.output}
                </p>
              ))}
              {overwrittenReady.length > 5 ? (
                <p className="pl-6 text-xs opacity-80">… e mais {overwrittenReady.length - 5}</p>
              ) : null}
            </div>
          ) : null}
        </div>
      ) : null}

      {result ? (
        <div className="space-y-3">
          <div className="rounded-md border border-emerald-500/50 bg-emerald-500/10 p-2 text-sm text-emerald-700 dark:text-emerald-400">
            <p className="flex items-center gap-1.5 font-semibold">
              <Check size={14} aria-hidden />
              Lote concluído: {countStatus(result.items, 'converted')} convertido(s)
              {countStatus(result.items, 'already') > 0
                ? ` · ${countStatus(result.items, 'already')} já convertido(s)`
                : ''}
              {countStatus(result.items, 'duplicate') > 0
                ? ` · ${countStatus(result.items, 'duplicate')} duplicata(s)`
                : ''}
              {countStatus(result.items, 'blocked') > 0
                ? ` · ${countStatus(result.items, 'blocked')} já atualizados`
                : ''}
              {countStatus(result.items, 'conflict') > 0
                ? ` · ${countStatus(result.items, 'conflict')} em conflito`
                : ''}
              {countStatus(result.items, 'error') > 0
                ? ` · ${countStatus(result.items, 'error')} com erro`
                : ''}
            </p>
          </div>
          <ul className="max-h-80 space-y-1.5 overflow-y-auto pr-1">
            {result.items.map(renderItem)}
          </ul>
        </div>
      ) : null}

      <div className="mt-auto flex items-center justify-end gap-2 pt-2">
        {status === 'done' ? (
          <Button type="button" onClick={reset}>
            Nova conversão
          </Button>
        ) : (
          <Button type="button" disabled={!canConvert} onClick={() => void convert()}>
            {status === 'probing'
              ? 'Analisando…'
              : status === 'converting'
                ? 'Convertendo…'
                : readyItems.length > 0
                  ? `Converter (${readyItems.length})`
                  : 'Converter'}
          </Button>
        )}
      </div>
    </div>
  );
}
