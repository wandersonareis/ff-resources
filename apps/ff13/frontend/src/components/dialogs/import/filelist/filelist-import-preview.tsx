import { Button } from '@/components/ui/button';
import type { FilelistImportSummary } from './filelist-import-model';

export function FilelistImportPreview({
  summary,
  warnings,
  errors,
  hasIssues,
  incompatible,
  onOpenIssues,
}: {
  summary: FilelistImportSummary | null;
  warnings: string[];
  errors: string[];
  hasIssues: boolean;
  incompatible: boolean;
  onOpenIssues: (kind: 'warnings' | 'errors') => void;
}) {
  if (!summary || (!hasIssues && !incompatible)) return null;

  return (
    <div className="space-y-2 rounded-md border p-2 text-xs">
      {summary.binary && summary.ref ? (
        <p>Binário de imagem: {summary.compatible === false ? 'incompatível' : 'compatível'}</p>
      ) : summary.binary ? (
        <p>
          Tamanho: original {summary.size_original} · importado {summary.size_imported} (
          {Number(summary.size_percent ?? 0).toFixed(1)}%)
        </p>
      ) : summary.ref ? (
        <p>
          DX {summary.format_expected} → {summary.format_actual}
          {'; '}
          {summary.width_expected}x{summary.height_expected} → {summary.width_actual}x
          {summary.height_actual}
          {'; '}
          mips {summary.mips_expected} → {summary.mips_actual}
        </p>
      ) : (
        <p>
          Chaves: {summary.keys_present ?? 0} presentes / {summary.keys_missing ?? 0} faltando /{' '}
          {summary.keys_extra ?? 0} extras (unidade {summary.unit_keys ?? 0})
        </p>
      )}

      {warnings.length > 0 ? (
        <div className="rounded-md border border-warning/50 bg-warning/10 p-2 text-warning">
          <p className="font-semibold">Aviso(s) ({warnings.length})</p>
          <Button
            size="sm"
            variant="outline"
            className="mt-1.5 border-warning/50 text-warning hover:text-warning"
            onClick={() => onOpenIssues('warnings')}
          >
            Ver avisos
          </Button>
        </div>
      ) : null}

      {errors.length > 0 ? (
        <div className="rounded-md border border-destructive/50 bg-destructive/10 p-2 text-destructive">
          <p className="font-semibold">Erro(s) ({errors.length})</p>
          <Button
            size="sm"
            variant="outline"
            className="mt-1.5 border-destructive/50 text-destructive hover:text-destructive"
            onClick={() => onOpenIssues('errors')}
          >
            Ver erros
          </Button>
        </div>
      ) : null}
    </div>
  );
}
