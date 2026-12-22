'use client';

import { AlertTriangle, Check, FolderOpen, X } from 'lucide-react';
import { useTheme } from 'next-themes';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import type { JoinInputItem, JoinPlan, SplitItem, SplitPlan } from '../../api/GameApi';
import { getCurrentApi } from '../../api/registry';
import { useWailsEvent } from '../../app/use-wails-event';
import {
  ARTIFACT_VERSION_CURRENT,
  artifactVersionLabel,
  artifactVersionLabelOrUnknown,
  isLegacyArtifactVersion,
} from '../../lib/artifact-version';
import { Badge } from '../ui/badge';
import { Button } from '../ui/button';
import { Checkbox } from '../ui/checkbox';
import { Input } from '../ui/input';
import { Label } from '../ui/label';

type Status = 'idle' | 'probing' | 'ready' | 'working' | 'done';
type Mode = 'files' | 'folder';
type Operation = 'separate' | 'join';

const SPLIT_STATUS_LABEL: Record<string, string> = {
  ready: 'Pronto',
  already: 'Já separado',
  written: 'Separado',
  error: 'Erro',
  incompatible: 'Ignorado (incompatível)',
};

const JOIN_STATUS_LABEL: Record<string, string> = {
  ready: 'Pronto',
  already: 'Já unido',
  written: 'Unido',
  conflict: 'Conflito',
  blocked: 'Bloqueado',
  error: 'Erro',
};

const JOIN_INPUT_LABEL: Record<string, string> = {
  ready: 'Entra na união',
  duplicate: 'Duplicata ignorada',
  conflict: 'Conflito',
  incompatible: 'Ignorado (incompatível)',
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

function versionBadge(from: number, to: number): string {
  const source = artifactVersionLabelOrUnknown(from);
  return to > 0 ? `${source} → v${to}` : source;
}

// Destaque de artefato legado (v1–v3) nos badges da lista.
const LEGACY_BADGE = 'border-warning/50 bg-warning/10 text-warning';

/**
 * Janela filha do separar/unir artefato avulso (/w/#separate e
 * /w/#join): conteúdo do pacote compartilhado, montado pelo host de
 * cada app com a operação inicial. O toggle interno troca o modo.
 *
 * Separar: um _all vira um artefato por arquivo interno, numa subpasta
 * ao lado da entrada. Unir: N artefatos por arquivo interno viram um
 * único _all. A versão de saída mantém a da entrada (v2/v3 legados ficam
 * como estão) salvo o checkbox "atualizar", que grava em v4 (gtk1); v1
 * não tem gravador e sobe para a atual com aviso no preview. O dedup é por
 * arquivo de saída: unir+dedup colapsa
 * repetições entre as origens; separar+dedup, só dentro de cada arquivo.
 * Artefato de outro app é ignorado (guarda por prefixo da Metadata.Key,
 * feita no serviço Go) — aparece como "Ignorado (incompatível)".
 *
 * A análise é automática (debounce), no mesmo molde do conversor: o
 * sumário exibido é sempre o da operação que vai rodar.
 */
export function SplitJoinWindowContent({
  initialOperation = 'separate',
}: {
  initialOperation?: Operation;
}) {
  const { setTheme } = useTheme();
  useWailsEvent('app:theme', (theme) => {
    if (theme === 'dark' || theme === 'light') setTheme(theme);
  });

  const [operation, setOperation] = useState<Operation>(initialOperation);
  const [mode, setMode] = useState<Mode>('files');
  const [sources, setSources] = useState<string[]>([]);
  const [newPath, setNewPath] = useState('');
  const [folderRoot, setFolderRoot] = useState('');
  const [folderFiles, setFolderFiles] = useState<string[]>([]);
  const [folderFormat, setFolderFormat] = useState('');
  const [upgrade, setUpgrade] = useState(false);
  const [disableDedup, setDisableDedup] = useState(false);
  const [outputName, setOutputName] = useState('');
  const [outputTouched, setOutputTouched] = useState(false);
  const [overwriteBatch, setOverwriteBatch] = useState(false);
  const [splitPlan, setSplitPlan] = useState<SplitPlan | null>(null);
  const [joinPlan, setJoinPlan] = useState<JoinPlan | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [status, setStatus] = useState<Status>('idle');

  const probeSeqRef = useRef(0);
  const probedKeyRef = useRef('');

  const invalidate = (): void => {
    probedKeyRef.current = '';
    setSplitPlan(null);
    setJoinPlan(null);
    setOverwriteBatch(false);
    setError(null);
    setStatus('idle');
  };

  const effectivePaths = useMemo(
    () => (mode === 'folder' ? folderFiles.filter((p) => extOf(p) === folderFormat) : sources),
    [mode, sources, folderFiles, folderFormat],
  );
  const effectiveKey = effectivePaths.join('\n');
  // Unir exige formato único (o engine/serviço também recusa); separar
  // aceita formatos mistos, cada arquivo sai no seu formato.
  const mixed =
    operation === 'join' && mode === 'files' && formatCounts(sources).length > 1
      ? formatCounts(sources)
          .map((c) => `${c.ext} (${c.count})`)
          .join(', ')
      : null;
  const folderCounts = formatCounts(folderFiles);
  const outputOverride = outputTouched ? outputName : '';

  const probe = useCallback(
    async (
      op: Operation,
      paths: string[],
      upg: boolean,
      noDedup: boolean,
      outName: string,
    ): Promise<void> => {
      const api = getCurrentApi();
      const fn = op === 'separate' ? api.previewSplitArtifacts : api.previewJoinArtifacts;
      if (!fn) {
        setError('Separar/Unir indisponível neste app.');
        return;
      }
      probedKeyRef.current = `${op}|${paths.join('\n')}|${upg}|${noDedup}|${outName}`;
      const seq = ++probeSeqRef.current;
      setStatus('probing');
      setError(null);
      setSplitPlan(null);
      setJoinPlan(null);
      setOverwriteBatch(false);
      try {
        if (op === 'separate') {
          const next = await api.previewSplitArtifacts!(paths, upg, noDedup, '');
          if (seq !== probeSeqRef.current) return;
          setSplitPlan(next);
        } else {
          const next = await api.previewJoinArtifacts!(paths, upg, noDedup, '', outName);
          if (seq !== probeSeqRef.current) return;
          setJoinPlan(next);
          if (outName === '' && next.output) {
            setOutputName(baseName(next.output));
          }
        }
        setStatus('ready');
      } catch (e) {
        if (seq !== probeSeqRef.current) return;
        setSplitPlan(null);
        setJoinPlan(null);
        setError(errorText(e));
        setStatus('idle');
      }
    },
    [],
  );

  // Análise automática ao montar/mudar a seleção (debounce para digitação).
  useEffect(() => {
    if (status === 'done' || status === 'working' || mixed) return;
    if (effectivePaths.length === 0) return;
    const key = `${operation}|${effectiveKey}|${upgrade}|${disableDedup}|${outputOverride}`;
    if (probedKeyRef.current === key) return;
    const timer = setTimeout(() => {
      void probe(operation, effectivePaths, upgrade, disableDedup, outputOverride);
    }, 500);
    return () => clearTimeout(timer);
  }, [
    effectivePaths,
    effectiveKey,
    mixed,
    operation,
    upgrade,
    disableDedup,
    outputOverride,
    status,
    probe,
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
      setError('Informe a pasta e escaneie para montar a seleção.');
      return;
    }
    setFolderRoot(trimmed);
    setError(null);
    try {
      const files = await api.scanConvertFolder(trimmed);
      setFolderFiles(files);
      const counts = formatCounts(files);
      setFolderFormat(counts.length === 1 ? counts[0].ext : '');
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

  const switchOperation = (next: Operation): void => {
    if (next === operation) return;
    setOperation(next);
    invalidate();
  };

  const run = async (): Promise<void> => {
    const api = getCurrentApi();
    setStatus('working');
    setError(null);
    try {
      if (operation === 'separate') {
        if (!api.splitArtifacts) throw new Error('Separar indisponível neste app.');
        const res = await api.splitArtifacts(
          effectivePaths,
          upgrade,
          disableDedup,
          '',
          overwriteBatch,
        );
        setSplitPlan(res);
      } else {
        if (!api.joinArtifacts) throw new Error('Unir indisponível neste app.');
        const res = await api.joinArtifacts(
          effectivePaths,
          upgrade,
          disableDedup,
          '',
          outputOverride,
          overwriteBatch,
        );
        setJoinPlan(res);
      }
      setStatus('done');
    } catch (e) {
      setError(errorText(e));
      setStatus('ready');
    }
  };

  const reset = (): void => {
    setOutputTouched(false);
    setOutputName('');
    setSources([]);
    setNewPath('');
    setFolderRoot('');
    setFolderFiles([]);
    setFolderFormat('');
    invalidate();
    setStatus('idle');
  };

  const busy = status === 'probing' || status === 'working';
  const controlsDisabled = busy || status === 'done';

  // Separar: saídas prontas alteram o botão.
  const splitReadyOutputs = splitPlan
    ? splitPlan.items.flatMap((i) => (i.outputs ?? []).filter((o) => o.status === 'ready'))
    : [];
  const splitOverwritten = splitReadyOutputs.filter((o) => o.overwritten);
  const canSeparate =
    operation === 'separate' &&
    splitPlan !== null &&
    status === 'ready' &&
    splitReadyOutputs.length > 0 &&
    (splitOverwritten.length === 0 || overwriteBatch);

  // Unir: o plano inteiro é a unidade.
  const canJoin =
    operation === 'join' &&
    joinPlan !== null &&
    status === 'ready' &&
    joinPlan.status === 'ready' &&
    (!joinPlan.overwritten || overwriteBatch);

  const renderSplitItem = (item: SplitItem) => {
    const outs = item.outputs ?? [];
    const forced = item.from_version <= 1 && item.to_version > item.from_version && !upgrade;
    const legacy = item.from_version > 0 && isLegacyArtifactVersion(item.from_version);
    return (
      <li key={item.input} className="rounded-md border border-border p-2">
        <div className="flex flex-wrap items-center gap-2">
          <span className="font-medium break-all" title={item.input}>
            {baseName(item.input)}
          </span>
          <Badge
            variant="outline"
            className={legacy ? LEGACY_BADGE : undefined}
            title={
              legacy
                ? 'Gramática legada (v1–v3): lida por compatibilidade via SourceKey'
                : 'Gramática atual (v4, identidade gtk1)'
            }
          >
            {item.from_format.toUpperCase()} {versionBadge(item.from_version, item.to_version)}
          </Badge>
          <span
            className={
              item.status === 'error' || item.status === 'incompatible'
                ? 'text-destructive'
                : item.status === 'already'
                  ? 'text-muted-foreground'
                  : 'text-emerald-700 dark:text-emerald-400'
            }
          >
            {SPLIT_STATUS_LABEL[item.status] ?? item.status}
          </span>
          <span className="text-muted-foreground">
            {item.entries} entrada(s) · {item.rows} linha(s)
            {outs.length > 0 ? ` · ${outs.length} arquivo(s)` : ''}
          </span>
        </div>
        {dirName(item.input) ? (
          <p className="text-xs break-all text-muted-foreground">{dirName(item.input)}</p>
        ) : null}
        {item.output_dir && item.status !== 'incompatible' && item.status !== 'error' ? (
          <p className="text-xs break-all text-muted-foreground">Pasta: {item.output_dir}</p>
        ) : null}
        {outs.length > 0 ? (
          <details className="mt-1 rounded-md border border-border p-2">
            <summary className="cursor-pointer text-xs font-medium">
              Arquivos ({outs.length})
            </summary>
            <ul className="mt-1 max-h-40 space-y-0.5 overflow-y-auto pr-1">
              {outs.slice(0, 8).map((o) => (
                <li key={o.entry_id} className="font-mono text-[11px] break-all">
                  {baseName(o.path)}
                  {o.status === 'already' ? (
                    <span className="text-muted-foreground"> — já existe igual</span>
                  ) : null}
                  {o.error ? <span className="text-destructive"> — {o.error}</span> : null}
                </li>
              ))}
              {outs.length > 8 ? (
                <li className="text-[11px] text-muted-foreground">
                  … e mais {outs.length - 8} arquivo(s)
                </li>
              ) : null}
            </ul>
          </details>
        ) : null}
        {forced ? (
          <p className="mt-0.5 flex items-center gap-1.5 text-xs font-medium text-warning">
            <AlertTriangle size={12} aria-hidden />{' '}
            {`v1 sem gravador: a saída sobe para v${item.to_version} (gtk1)`}
          </p>
        ) : null}
        {item.warnings.length > 0 ? (
          <ul className="mt-1 list-disc pl-5 text-xs text-warning">
            {item.warnings.map((w) => (
              <li key={w}>{w}</li>
            ))}
          </ul>
        ) : null}
        {item.detail ? <p className="mt-0.5 text-xs break-all">{item.detail}</p> : null}
        {item.error ? (
          <p className="mt-0.5 text-xs break-all text-destructive">{item.error}</p>
        ) : null}
      </li>
    );
  };

  const renderJoinInput = (inp: JoinInputItem) => (
    <li key={inp.input} className="rounded-md border border-border p-2">
      <div className="flex flex-wrap items-center gap-2">
        <span className="font-medium break-all" title={inp.input}>
          {baseName(inp.input)}
        </span>
        <Badge
          variant="outline"
          className={isLegacyArtifactVersion(inp.from_version) ? LEGACY_BADGE : undefined}
        >
          {inp.from_format.toUpperCase()} {artifactVersionLabelOrUnknown(inp.from_version)}
        </Badge>
        <span
          className={
            inp.status === 'error' || inp.status === 'conflict' || inp.status === 'incompatible'
              ? 'text-destructive'
              : 'text-muted-foreground'
          }
        >
          {JOIN_INPUT_LABEL[inp.status] ?? inp.status}
        </span>
        <span className="text-muted-foreground">
          {inp.entries} entrada(s) · {inp.rows} linha(s)
        </span>
      </div>
      {inp.detail ? <p className="mt-0.5 text-xs break-all">{inp.detail}</p> : null}
      {inp.error ? <p className="mt-0.5 text-xs break-all text-destructive">{inp.error}</p> : null}
    </li>
  );

  const joinFromLabel =
    joinPlan && joinPlan.from_versions && joinPlan.from_versions.length > 0
      ? joinPlan.from_versions.map(artifactVersionLabel).join(', ')
      : '';

  return (
    <div className="flex h-full flex-col gap-4 overflow-y-auto p-4 text-sm">
      <p className="text-muted-foreground">
        {operation === 'separate'
          ? 'Separa um artefato _all em um artefato por arquivo interno, numa subpasta ao lado da entrada. O formato é o mesmo; a versão é mantida, salvo o checkbox de atualizar.'
          : 'Une os artefatos por arquivo interno num único _all. O formato é o mesmo em todos; a versão é mantida, salvo o checkbox de atualizar.'}{' '}
        {`O jogo não é tocado. Sem "Atualizar", a versão de cada artefato é mantida (v2/v3 legados são regravados na própria gramática; v1 sobe sempre); marcado, tudo sai em v${ARTIFACT_VERSION_CURRENT} (gtk1).`}
      </p>

      <div className="flex gap-2">
        <Button
          type="button"
          size="sm"
          variant={operation === 'separate' ? 'default' : 'outline'}
          disabled={controlsDisabled}
          onClick={() => switchOperation('separate')}
        >
          Separar
        </Button>
        <Button
          type="button"
          size="sm"
          variant={operation === 'join' ? 'default' : 'outline'}
          disabled={controlsDisabled}
          onClick={() => switchOperation('join')}
        >
          Unir
        </Button>
        <span className="mx-1" aria-hidden />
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
          <Label htmlFor="splitjoin-add">Artefato para adicionar</Label>
          <div className="flex gap-2">
            <Input
              id="splitjoin-add"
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
          <Label htmlFor="splitjoin-folder">Pasta (ex.: a subpasta de um _all separado)</Label>
          <div className="flex gap-2">
            <Input
              id="splitjoin-folder"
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
                <Label htmlFor="splitjoin-folder-format">Formato de entrada</Label>
                <select
                  id="splitjoin-folder-format"
                  className="h-9 rounded-md border border-input bg-background px-2 text-sm"
                  value={folderFormat}
                  disabled={controlsDisabled}
                  onChange={(e) => {
                    setFolderFormat(e.target.value);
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
            A união aceita um único formato de entrada. Remova os arquivos de outro formato — ou
            monte a seleção pelo modo Pasta.
          </p>
        </div>
      ) : null}

      <div className="flex flex-wrap items-end gap-4">
        <div className="flex items-center gap-2 pb-2">
          <Checkbox
            id="splitjoin-upgrade"
            aria-label={`Atualizar para a versão mais recente (v${ARTIFACT_VERSION_CURRENT} · gtk1)`}
            checked={upgrade}
            disabled={controlsDisabled}
            onCheckedChange={(checked) => {
              setUpgrade(checked === true);
              invalidate();
            }}
          />
          <Label htmlFor="splitjoin-upgrade" className="cursor-pointer">
            Atualizar para a versão mais recente (v{ARTIFACT_VERSION_CURRENT} · gtk1)
          </Label>
        </div>
        <div className="flex items-center gap-2 pb-2">
          <Checkbox
            id="splitjoin-nodedup"
            aria-label="Texto literal, sem dedup de repetições ($hash)"
            checked={disableDedup}
            disabled={controlsDisabled}
            onCheckedChange={(checked) => {
              setDisableDedup(checked === true);
              invalidate();
            }}
          />
          <Label htmlFor="splitjoin-nodedup" className="cursor-pointer">
            Texto literal (sem dedup $hash)
          </Label>
        </div>
        {operation === 'join' ? (
          <div className="min-w-64 flex-1 space-y-2">
            <Label htmlFor="splitjoin-output">Nome do _all de saída</Label>
            <Input
              id="splitjoin-output"
              placeholder="events_all_localizations_US_BR_ffx_ps3.json"
              value={outputName}
              disabled={controlsDisabled}
              onChange={(e) => {
                setOutputTouched(true);
                setOutputName(e.target.value);
                invalidate();
              }}
            />
          </div>
        ) : null}
      </div>

      {error ? (
        <div className="rounded-md border border-destructive/50 bg-destructive/10 p-2 text-sm text-destructive">
          <p className="font-semibold">Não foi possível concluir</p>
          <p className="mt-0.5 break-all">{error}</p>
          {effectivePaths.length > 0 && status !== 'working' ? (
            <Button
              type="button"
              size="sm"
              variant="outline"
              className="mt-2 border-destructive/50 text-destructive hover:text-destructive"
              disabled={status === 'probing'}
              onClick={() =>
                void probe(operation, effectivePaths, upgrade, disableDedup, outputOverride)
              }
            >
              Analisar novamente
            </Button>
          ) : null}
        </div>
      ) : null}

      {operation === 'separate' && splitPlan && status !== 'done' ? (
        <div className="space-y-3">
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant="outline">{splitPlan.items.length} arquivo(s)</Badge>
            <span className="text-muted-foreground">
              {splitPlan.items.reduce((a, i) => a + i.entries, 0)} entrada(s)
            </span>
            <span className="text-muted-foreground">{splitReadyOutputs.length} para gravar</span>
            {splitPlan.items.filter((i) => i.status === 'incompatible').length > 0 ? (
              <span className="text-destructive">
                {splitPlan.items.filter((i) => i.status === 'incompatible').length} ignorado(s)
                (incompatível)
              </span>
            ) : null}
          </div>
          <ul className="max-h-80 space-y-1.5 overflow-y-auto pr-1">
            {splitPlan.items.map(renderSplitItem)}
          </ul>
          {splitOverwritten.length > 0 ? (
            <div className="space-y-1 text-destructive">
              <div className="flex items-center gap-2">
                <Checkbox
                  id="splitjoin-overwrite"
                  aria-label="Sobrescrever os arquivos existentes"
                  className="shrink-0"
                  checked={overwriteBatch}
                  disabled={busy}
                  onCheckedChange={(checked) => setOverwriteBatch(checked === true)}
                />
                <Label htmlFor="splitjoin-overwrite" className="cursor-pointer leading-snug">
                  Sobrescrever {splitOverwritten.length} arquivo(s) existente(s)
                </Label>
              </div>
              {splitOverwritten.slice(0, 5).map((o) => (
                <p key={o.path} className="pl-6 text-xs break-all opacity-80">
                  {o.path}
                </p>
              ))}
              {splitOverwritten.length > 5 ? (
                <p className="pl-6 text-xs opacity-80">… e mais {splitOverwritten.length - 5}</p>
              ) : null}
            </div>
          ) : null}
        </div>
      ) : null}

      {operation === 'separate' && splitPlan && status === 'done' ? (
        <div className="space-y-3">
          <div className="rounded-md border border-emerald-500/50 bg-emerald-500/10 p-2 text-sm text-emerald-700 dark:text-emerald-400">
            <p className="flex items-center gap-1.5 font-semibold">
              <Check size={14} aria-hidden />
              Separação concluída:{' '}
              {splitPlan.items.reduce(
                (a, i) => a + (i.outputs ?? []).filter((o) => o.status === 'written').length,
                0,
              )}{' '}
              arquivo(s) gravado(s)
            </p>
          </div>
          <ul className="max-h-80 space-y-1.5 overflow-y-auto pr-1">
            {splitPlan.items.map(renderSplitItem)}
          </ul>
        </div>
      ) : null}

      {operation === 'join' && joinPlan && status !== 'done' ? (
        <div className="space-y-3">
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant="outline">
              {`${joinPlan.format.toUpperCase()} ${joinFromLabel ? `${joinFromLabel} → ` : ''}v${joinPlan.to_version}`}
            </Badge>
            <span
              className={
                joinPlan.status === 'conflict' ||
                joinPlan.status === 'blocked' ||
                joinPlan.status === 'error'
                  ? 'text-destructive'
                  : 'text-muted-foreground'
              }
            >
              {JOIN_STATUS_LABEL[joinPlan.status] ?? joinPlan.status}
            </span>
            <span className="text-muted-foreground">
              {joinPlan.entries} entrada(s) · {joinPlan.rows} linha(s)
            </span>
          </div>
          {joinPlan.output ? (
            <p className="text-xs break-all text-muted-foreground">Destino: {joinPlan.output}</p>
          ) : null}
          {joinPlan.detail ? (
            <p className="text-sm break-all text-destructive">{joinPlan.detail}</p>
          ) : null}
          {joinPlan.warnings.length > 0 ? (
            <ul className="list-disc pl-5 text-xs text-warning">
              {joinPlan.warnings.map((w) => (
                <li key={w}>{w}</li>
              ))}
            </ul>
          ) : null}
          <ul className="max-h-80 space-y-1.5 overflow-y-auto pr-1">
            {joinPlan.inputs.map(renderJoinInput)}
          </ul>
          {joinPlan.overwritten ? (
            <div className="flex items-center gap-2 text-destructive">
              <Checkbox
                id="splitjoin-join-overwrite"
                aria-label="Sobrescrever o _all existente"
                className="shrink-0"
                checked={overwriteBatch}
                disabled={busy}
                onCheckedChange={(checked) => setOverwriteBatch(checked === true)}
              />
              <Label htmlFor="splitjoin-join-overwrite" className="cursor-pointer leading-snug">
                Sobrescrever o destino existente
              </Label>
            </div>
          ) : null}
        </div>
      ) : null}

      {operation === 'join' && joinPlan && status === 'done' ? (
        <div className="space-y-3">
          <div className="rounded-md border border-emerald-500/50 bg-emerald-500/10 p-2 text-sm text-emerald-700 dark:text-emerald-400">
            <p className="flex items-center gap-1.5 font-semibold">
              <Check size={14} aria-hidden />
              União concluída: {joinPlan.entries} entrada(s) em {baseName(joinPlan.output)}
            </p>
          </div>
          <ul className="max-h-80 space-y-1.5 overflow-y-auto pr-1">
            {joinPlan.inputs.map(renderJoinInput)}
          </ul>
        </div>
      ) : null}

      <div className="mt-auto flex items-center justify-end gap-2 pt-2">
        {status === 'done' ? (
          <Button type="button" onClick={reset}>
            Nova operação
          </Button>
        ) : operation === 'separate' ? (
          <Button type="button" disabled={!canSeparate} onClick={() => void run()}>
            {status === 'probing'
              ? 'Analisando…'
              : status === 'working'
                ? 'Separando…'
                : splitReadyOutputs.length > 0
                  ? `Separar (${splitReadyOutputs.length} arquivo(s))`
                  : 'Separar'}
          </Button>
        ) : (
          <Button type="button" disabled={!canJoin} onClick={() => void run()}>
            {status === 'probing'
              ? 'Analisando…'
              : status === 'working'
                ? 'Unindo…'
                : 'Unir em _all'}
          </Button>
        )}
      </div>
    </div>
  );
}
