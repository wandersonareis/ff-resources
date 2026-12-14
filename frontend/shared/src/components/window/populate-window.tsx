'use client';

import { AlertTriangle, Check, Loader2 } from 'lucide-react';
import { useTheme } from 'next-themes';
import { useCallback, useEffect, useRef, useState } from 'react';
import type {
  PopulatePartOption,
  PopulatePlatformOption,
  PopulateSummary,
} from '../../api/GameApi';
import { getCurrentApi } from '../../api/registry';
import { useWailsEvent } from '../../app/use-wails-event';
import { Badge } from '../ui/badge';
import { Button } from '../ui/button';
import { Label } from '../ui/label';

type Status = 'idle' | 'analyzing' | 'ready' | 'populating' | 'done' | 'error';

function errorText(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}

function formatBytes(n: number): string {
  if (n >= 1 << 30) return `${(n / (1 << 30)).toFixed(1)} GiB`;
  if (n >= 1 << 20) return `${(n / (1 << 20)).toFixed(1)} MiB`;
  if (n >= 1 << 10) return `${(n / (1 << 10)).toFixed(1)} KiB`;
  return `${n} B`;
}

function Counter({ label, value, tone }: { label: string; value: number; tone?: 'bad' | 'warn' }) {
  return (
    <div className="rounded-md border border-border px-2 py-1.5">
      <p
        className={
          tone === 'bad'
            ? 'text-base font-semibold text-destructive'
            : tone === 'warn'
              ? 'text-base font-semibold text-warning'
              : 'text-base font-semibold'
        }
      >
        {value.toLocaleString('pt-BR')}
      </p>
      <p className="text-xs text-muted-foreground">{label}</p>
    </div>
  );
}

function SampleList({ title, items }: { title: string; items?: string[] }) {
  if (!items || items.length === 0) return null;
  return (
    <details className="rounded-md border border-border p-2">
      <summary className="cursor-pointer text-xs font-medium">
        {title} (amostra de {items.length})
      </summary>
      <ul className="mt-1 max-h-40 space-y-0.5 overflow-y-auto pr-1">
        {items.map((p) => (
          <li key={p} className="font-mono text-[11px] break-all text-muted-foreground">
            {p}
          </li>
        ))}
      </ul>
    </details>
  );
}

/**
 * Janela filha do "popular dados" (/w/#populate): análise antecipada
 * (preview com hash conferido na fonte e no destino), confirmação pelo
 * resumo e execução por complemento. Conteúdo do pacote compartilhado,
 * montado pelo host de cada app; o WindowChrome é do host.
 *
 * A plataforma/part iniciais são as ATIVAS do app, mas a escolha é livre
 * na tela (trocar não muda a ativa de nada — a janela é independente do
 * frontend regular). A análise é automática ao montar e ao trocar
 * plataforma/part: o resumo exibido é sempre o do populate que vai rodar.
 * Fonte com hash divergente
 * da lista embutida (container com tradução inserida) é recusada arquivo
 * a arquivo; destino existente só é pulado se tamanho E hash baterem —
 * corrompido ou de outra plataforma é reparado. Nada fora da lista é
 * removido ou tocado.
 */
export function PopulateWindowContent() {
  const { setTheme } = useTheme();
  useWailsEvent('app:theme', (theme) => {
    if (theme === 'dark' || theme === 'light') setTheme(theme);
  });

  const [platforms, setPlatforms] = useState<PopulatePlatformOption[]>([]);
  const [parts, setParts] = useState<PopulatePartOption[]>([]);
  // Sem populateChoices no adapter, a análise não espera ninguém.
  const [choicesLoaded, setChoicesLoaded] = useState(() => !getCurrentApi().populateChoices);
  const [platform, setPlatform] = useState<string | undefined>(undefined);
  const [part, setPart] = useState<string | undefined>(undefined);
  const [preview, setPreview] = useState<PopulateSummary | null>(null);
  const [result, setResult] = useState<PopulateSummary | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [status, setStatus] = useState<Status>('idle');
  const seqRef = useRef(0);

  const analyze = useCallback(
    async (targetPart: string | undefined, targetPlatform: string | undefined) => {
      const api = getCurrentApi();
      if (!api.previewPopulateData) {
        setError('Popular dados indisponível neste app.');
        setStatus('error');
        return;
      }
      const seq = ++seqRef.current;
      setStatus('analyzing');
      setError(null);
      setResult(null);
      setPreview(null);
      try {
        const next = await api.previewPopulateData(targetPart, targetPlatform);
        if (seq !== seqRef.current) return;
        setPreview(next);
        setStatus('ready');
      } catch (e) {
        if (seq !== seqRef.current) return;
        setPreview(null);
        setError(errorText(e));
        setStatus('error');
      }
    },
    [],
  );

  // Escolhas (plataformas/parts + seleção inicial ativa): uma vez por
  // janela. Falha aqui não bloqueia: a análise cai para a ativa no backend.
  useEffect(() => {
    const api = getCurrentApi();
    if (!api.populateChoices) return;
    let alive = true;
    void api
      .populateChoices()
      .then((choices) => {
        if (!alive) return;
        setChoicesLoaded(true);
        setPlatforms(choices.platforms);
        setParts(choices.parts);
        setPlatform((cur) => cur ?? choices.initial.platform ?? choices.platforms[0]?.id);
        setPart((cur) => cur ?? choices.initial.part ?? choices.parts[0]?.id);
      })
      .catch(() => {
        if (alive) setChoicesLoaded(true);
      });
    return () => {
      alive = false;
    };
  }, []);

  // Análise automática ao montar e quando plataforma/part resolvem ou
  // trocam. Espera as escolhas resolverem para não analisar com a seleção
  // errada (nem duas vezes). Trocar durante a análise/populate é travado
  // pelos botões desabilitados, então não precisa de guarda de status.
  const awaitingChoices = !choicesLoaded;
  useEffect(() => {
    if (awaitingChoices) return;
    const timer = setTimeout(() => {
      void analyze(part, platform);
    }, 300);
    return () => clearTimeout(timer);
  }, [part, platform, awaitingChoices, analyze]);

  const populate = async (): Promise<void> => {
    const api = getCurrentApi();
    if (!api.populateData || !preview) {
      setError('Popular dados indisponível neste app.');
      return;
    }
    setStatus('populating');
    setError(null);
    try {
      const res = await api.populateData(part, platform);
      setResult(res);
      setStatus('done');
    } catch (e) {
      setError(errorText(e));
      setStatus('ready');
    }
  };

  const busy = status === 'analyzing' || status === 'populating';
  const newFiles = preview
    ? Math.max(0, (preview.toWrite ?? 0) - (preview.existingCorrupt ?? 0))
    : 0;
  const canPopulate = status === 'ready' && preview !== null && (preview.toWrite ?? 0) > 0;
  const hasIssues = (result?.divergent ?? 0) > 0 || (result?.failed?.length ?? 0) > 0;

  return (
    <div className="flex h-full flex-col gap-4 overflow-y-auto p-4 text-sm">
      <p className="text-muted-foreground">
        Materializa a árvore pristine da plataforma escolhida em <strong>data/</strong> a partir dos
        containers do jogo, guiada pela lista embutida daquela plataforma. A plataforma e a parte
        iniciais são as ativas do app, mas você pode trocar as duas aqui — isso não muda a ativa.
        Arquivo divergente na fonte (container com tradução inserida) é recusado; arquivo corrompido
        no destino é reparado. Nada fora da lista é removido.
      </p>

      {platforms.length > 1 ? (
        <div className="space-y-2">
          <Label>Plataforma</Label>
          <div className="flex flex-wrap gap-2">
            {platforms.map((p) => (
              <Button
                key={p.id}
                type="button"
                size="sm"
                variant={platform === p.id ? 'default' : 'outline'}
                disabled={busy}
                onClick={() => setPlatform(p.id)}
              >
                {p.label}
              </Button>
            ))}
          </div>
        </div>
      ) : null}

      {parts.length > 1 ? (
        <div className="space-y-2">
          <Label>Parte</Label>
          <div className="flex gap-2">
            {parts.map((p) => (
              <Button
                key={p.id}
                type="button"
                size="sm"
                variant={part === p.id ? 'default' : 'outline'}
                disabled={busy}
                onClick={() => setPart(p.id)}
              >
                {p.label}
              </Button>
            ))}
          </div>
        </div>
      ) : null}

      {busy ? (
        <p className="flex items-center gap-2 text-muted-foreground">
          <Loader2 size={14} className="animate-spin" aria-hidden />
          {status === 'analyzing'
            ? 'Analisando a fonte e o destino (conferindo hashes)…'
            : 'Populando dados…'}
        </p>
      ) : null}

      {error ? (
        <div className="rounded-md border border-destructive/50 bg-destructive/10 p-2 text-sm text-destructive">
          <p className="font-semibold">Não foi possível concluir</p>
          <p className="mt-0.5 break-all">{error}</p>
          <Button
            type="button"
            size="sm"
            variant="outline"
            className="mt-2 border-destructive/50 text-destructive hover:text-destructive"
            disabled={status === 'analyzing'}
            onClick={() => void analyze(part, platform)}
          >
            Analisar novamente
          </Button>
        </div>
      ) : null}

      {preview && status !== 'done' ? (
        <div className="space-y-3">
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant="outline">Plataforma: {preview.platform}</Badge>
            <span className="text-xs break-all text-muted-foreground">{preview.dest}</span>
          </div>
          <div className="grid grid-cols-3 gap-2 sm:grid-cols-6">
            <Counter label="Na lista" value={preview.total} />
            <Counter label="Na fonte" value={preview.found ?? preview.total - preview.missing} />
            <Counter label="Já pristine" value={preview.skipped} />
            <Counter label="A reparar" value={preview.existingCorrupt} tone="warn" />
            <Counter label="A gravar" value={newFiles} />
            <Counter
              label="Não encontrados"
              value={preview.missing}
              tone={preview.missing ? 'warn' : undefined}
            />
          </div>
          <p className="text-xs text-muted-foreground">
            Serão gravados {(preview.toWrite ?? 0).toLocaleString('pt-BR')} arquivo(s) (≈
            {formatBytes(preview.bytes)}), sendo {newFiles.toLocaleString('pt-BR')} novos e{' '}
            {preview.existingCorrupt.toLocaleString('pt-BR')} reparos.
          </p>
          <SampleList
            title="Corrompidos ou de outra plataforma (serão reparados)"
            items={preview.corruptSample}
          />
          <SampleList title="Não encontrados na fonte" items={preview.missingSample} />
          {preview.missing > 0 ? (
            <p className="flex items-start gap-1.5 text-xs text-warning">
              <AlertTriangle size={14} className="mt-0.5 shrink-0" aria-hidden />
              <span>
                {preview.missing.toLocaleString('pt-BR')} arquivo(s) da lista não existem nesta
                fonte (diferença entre versões/plataformas) e ficarão de fora.
              </span>
            </p>
          ) : null}
        </div>
      ) : null}

      {result && status === 'done' ? (
        <div className="space-y-3">
          <div
            className={
              hasIssues
                ? 'rounded-md border border-warning/50 bg-warning/10 p-2 text-sm text-warning'
                : 'rounded-md border border-emerald-500/50 bg-emerald-500/10 p-2 text-sm text-emerald-700 dark:text-emerald-400'
            }
          >
            <p className="flex items-center gap-1.5 font-semibold">
              {hasIssues ? (
                <AlertTriangle size={14} aria-hidden />
              ) : (
                <Check size={14} aria-hidden />
              )}
              Popular dados concluído{hasIssues ? ' com ressalvas' : ''}
            </p>
            <p className="mt-0.5 text-xs">
              {result.dest} — plataforma {result.platform}: {result.written ?? 0} gravado(s),{' '}
              {result.repaired ?? 0} reparado(s), {result.skipped.toLocaleString('pt-BR')} já
              pristine, {result.missing.toLocaleString('pt-BR')} faltante(s),{' '}
              {result.divergent.toLocaleString('pt-BR')} divergente(s) recusado(s) (
              {formatBytes(result.bytes)}).
            </p>
          </div>
          <SampleList
            title="Divergentes da lista (fonte não-pristine — NÃO escritos)"
            items={result.divergentSample}
          />
          <SampleList title="Corrompidos que foram reparados" items={result.corruptSample} />
          <SampleList title="Não encontrados na fonte" items={result.missingSample} />
          {result.failed && result.failed.length > 0 ? (
            <SampleList title="Falhas" items={result.failed} />
          ) : null}
        </div>
      ) : null}

      <div className="mt-auto flex items-center justify-end gap-2 pt-2">
        {status === 'done' ? (
          <Button type="button" onClick={() => void analyze(part, platform)}>
            Analisar novamente
          </Button>
        ) : (
          <Button type="button" disabled={!canPopulate} onClick={() => void populate()}>
            {status === 'populating'
              ? 'Populando…'
              : preview && (preview.toWrite ?? 0) > 0
                ? `Popular dados (${(preview.toWrite ?? 0).toLocaleString('pt-BR')})`
                : 'Popular dados'}
          </Button>
        )}
      </div>
    </div>
  );
}
