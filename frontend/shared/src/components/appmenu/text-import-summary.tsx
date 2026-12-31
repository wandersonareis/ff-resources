'use client';

import { CheckCircle2 } from 'lucide-react';
import type {
  PointedTextGtkInfo,
  PointedTextImportProbe,
  PointedTextImportScan,
} from '../../api/textImport';
import { artifactVersionLabel, isLegacyArtifactVersion } from '../../lib/artifact-version';
import { gtkScopeLabel, platformLabel, versionLabel } from '../../lib/ffx/scope-labels';
import { ImportVersionNotice } from '../import/version-notice';
import { Badge } from '../ui/badge';

function GtkBadges({ gtk }: { gtk?: PointedTextGtkInfo[] }) {
  if (!gtk || gtk.length === 0) return null;
  return (
    <div className="flex flex-wrap items-center gap-1.5" data-testid="text-import-gtk">
      <span className="text-xs text-muted-foreground">GTK:</span>
      {gtk.map((g) => (
        <Badge
          key={`${g.label}|${g.title ?? ''}|${g.version ?? ''}|${g.platform ?? ''}|${g.part ?? ''}|${g.variant ?? ''}|${g.src ?? ''}|${g.dst ?? ''}`}
          variant="outline"
          title={[g.label, g.locales?.join(', ')].filter(Boolean).join(' · ')}
        >
          {gtkScopeLabel(g)}
        </Badge>
      ))}
    </div>
  );
}

function IssueLists({ errors, warnings }: { errors?: string[]; warnings?: string[] }) {
  const errs = Array.from(new Set(errors ?? []));
  const warns = Array.from(new Set(warnings ?? []));
  if (errs.length === 0 && warns.length === 0) return null;
  return (
    <div className="space-y-1 text-xs">
      {errs.length > 0 ? (
        <div className="text-destructive" role="alert">
          <p className="font-semibold">Erros ({errs.length})</p>
          <ul className="max-h-28 list-disc overflow-y-auto pl-5">
            {errs.map((e) => (
              <li key={e} className="break-all">
                {e}
              </li>
            ))}
          </ul>
        </div>
      ) : null}
      {warns.length > 0 ? (
        <div className="text-warning" role="alert">
          <p className="font-semibold">Avisos ({warns.length})</p>
          <ul className="max-h-28 list-disc overflow-y-auto pl-5">
            {warns.map((w) => (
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

/** Resumo da aba Arquivo: binário, texto casado, versão do artefato e GTK. */
export function TextImportProbeSummary({ probe }: { probe: PointedTextImportProbe }) {
  const bin = probe.binary;
  const text = probe.text;
  return (
    <div className="space-y-2 rounded-md border p-2 text-xs" data-testid="text-import-probe">
      <div className="flex flex-wrap items-center gap-1.5">
        <Badge variant="outline" title={bin.path}>
          binário: {bin.name || bin.path}
        </Badge>
        <Badge
          variant="outline"
          className={
            bin.valid ? 'border-success/50 text-success' : 'border-destructive/50 text-destructive'
          }
        >
          {bin.valid ? 'válido' : 'inválido'}
        </Badge>
        {bin.platform ? (
          <Badge variant="outline">plataforma: {platformLabel(bin.platform)}</Badge>
        ) : null}
        {bin.version ? <Badge variant="outline">versão: {versionLabel(bin.version)}</Badge> : null}
        {bin.format ? <Badge variant="outline">formato: {bin.format}</Badge> : null}
        {text ? (
          <Badge
            variant="outline"
            className={
              text.compatible
                ? 'border-success/50 text-success'
                : 'border-destructive/50 text-destructive'
            }
          >
            {text.compatible ? 'texto compatível' : 'texto incompatível'}
          </Badge>
        ) : null}
        {text?.format ? (
          <Badge variant="outline">
            {text.format}
            {text.format_version ? ` · ${artifactVersionLabel(text.format_version)}` : ''}
          </Badge>
        ) : null}
        {text?.compatible ? (
          <Badge variant="outline">{text.matched_rows ?? 0} linha(s)</Badge>
        ) : null}
      </div>
      {probe.gtk && probe.gtk.length > 0 ? <GtkBadges gtk={probe.gtk} /> : null}
      {text?.format_version ? <ImportVersionNotice formatVersion={text.format_version} /> : null}
      {text?.error ? (
        <p className="break-all text-destructive" role="alert">
          {text.error}
        </p>
      ) : null}
      {text && !text.compatible && text.reason ? (
        <p className="break-all text-warning" role="alert">
          {text.reason}
        </p>
      ) : null}
      <IssueLists errors={probe.errors} warnings={probe.warnings} />
    </div>
  );
}

/** Resumo da aba Pasta no mesmo padrão do import multi: contagens, info e avisos. */
export function TextImportScanSummary({ scan }: { scan: PointedTextImportScan }) {
  const equal = scan.compatible_binaries > 0 && scan.compatible_binaries === scan.compatible_texts;
  const missing = Math.max(0, scan.compatible_binaries - scan.paired_binaries);
  const extra = Math.max(0, scan.compatible_texts - scan.paired_binaries);
  const countClass = equal ? 'border-success/50 text-success font-semibold' : '';
  const versions = scan.versions ?? [];
  const platforms = scan.platforms ?? [];
  const compatibleTexts = scan.texts.filter((t) => t.compatible);
  const legacy = compatibleTexts.filter((t) => isLegacyArtifactVersion(t.format_version));
  const shownBinaries = scan.binaries.slice(0, 200);
  const shownTexts = scan.texts.slice(0, 200);

  return (
    <div className="space-y-2 rounded-md border p-2 text-sm" data-testid="text-import-scan">
      <div className="flex flex-wrap items-center gap-1.5" data-testid="text-import-counts">
        <Badge
          variant="outline"
          className={countClass}
          data-testid="text-import-binaries"
          title={`${scan.compatible_binaries} binário(s) encontrado(s) compatível(eis); fica verde quando igual ao número de textos`}
        >
          {equal ? <CheckCircle2 size={13} aria-hidden /> : null}
          {scan.compatible_binaries} binário(s)
        </Badge>
        <Badge
          variant="outline"
          className={countClass}
          data-testid="text-import-texts"
          title={`${scan.compatible_texts} texto(s) compatível(eis) casado(s) com os binários; fica verde quando igual ao número de binários`}
        >
          {equal ? <CheckCircle2 size={13} aria-hidden /> : null}
          {scan.compatible_texts} texto(s)
        </Badge>
        {!equal && (missing > 0 || extra > 0) ? (
          <span className="text-xs text-muted-foreground">
            {missing} binário(s) sem texto · {extra} texto(s) extra(s)
          </span>
        ) : null}
        {equal ? <span className="text-xs text-success">pareados 1:1</span> : null}
      </div>

      {versions.length > 0 || platforms.length > 0 ? (
        <div className="flex flex-wrap items-center gap-1.5" data-testid="text-import-info">
          {versions.length > 0 ? (
            <Badge variant="outline">
              Versões: {versions.map((v) => versionLabel(v)).join(', ')}
            </Badge>
          ) : null}
          {platforms.length > 0 ? (
            <Badge variant="outline">
              Plataformas: {platforms.map((p) => platformLabel(p)).join(', ')}
            </Badge>
          ) : null}
        </div>
      ) : null}
      <GtkBadges gtk={scan.gtk} />
      {legacy.length > 0 ? <ImportVersionNotice formatVersion={legacy[0].format_version} /> : null}
      <IssueLists errors={scan.errors} warnings={scan.warnings} />

      {shownBinaries.length > 0 ? (
        <details>
          <summary className="cursor-pointer text-xs font-semibold">
            Binários ({scan.compatible_binaries}){scan.binaries_truncated ? ' — lista parcial' : ''}
          </summary>
          <ul className="mt-1 max-h-40 space-y-0.5 overflow-y-auto font-mono text-[11px]">
            {shownBinaries.map((b) => (
              <li key={b.path} className="break-all" title={b.path}>
                {b.name}
                {b.platform ? ` · ${platformLabel(b.platform)}` : ''}
                {b.version ? ` · ${versionLabel(b.version)}` : ''}
                {' — '}
                {b.text_name ? `texto: ${b.text_name}` : 'sem texto'}
              </li>
            ))}
          </ul>
        </details>
      ) : null}
      {shownTexts.length > 0 ? (
        <details>
          <summary className="cursor-pointer text-xs font-semibold">
            Textos ({scan.texts.length}){scan.texts_truncated ? ' — lista parcial' : ''}
          </summary>
          <ul className="mt-1 max-h-40 space-y-0.5 overflow-y-auto font-mono text-[11px]">
            {shownTexts.map((t) => (
              <li key={t.path} className="break-all" title={t.path}>
                {t.name} · {t.format ?? '?'}
                {t.format_version ? ` · ${artifactVersionLabel(t.format_version)}` : ''}
                {t.error
                  ? ` — erro: ${t.error}`
                  : t.compatible
                    ? ` — ${t.matched_units ?? 0} unidade(s), ${t.matched_binaries ?? 0} binário(s)`
                    : ` — ${t.reason ?? 'sem par'}`}
              </li>
            ))}
          </ul>
        </details>
      ) : null}
    </div>
  );
}
