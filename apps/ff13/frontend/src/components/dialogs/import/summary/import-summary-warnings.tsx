import { Button } from '@/components/ui/button';

export function ImportSummaryWarnings({
  warnings,
  errors,
  onOpenWarnings,
}: {
  warnings: string[];
  errors: string[];
  onOpenWarnings: () => void;
}) {
  return (
    <>
      {warnings.length > 0 ? (
        <div className="rounded-md border border-warning/50 bg-warning/10 p-2 text-sm text-warning">
          <p className="font-semibold">Entradas ignoradas ({warnings.length})</p>
          <p className="mt-0.5">
            Estas entradas têm erro e serão <strong>ignoradas</strong> se você continuar — as demais
            importam normalmente.
          </p>
          <Button
            size="sm"
            variant="outline"
            className="mt-2 border-warning/50 text-warning hover:text-warning"
            onClick={onOpenWarnings}
          >
            Ver entradas ignoradas
          </Button>
        </div>
      ) : null}

      {errors.length > 0 ? (
        <div className="rounded-md border border-destructive/50 bg-destructive/10 p-2 text-sm text-destructive">
          <p className="font-semibold">Importação bloqueada ({errors.length}):</p>
          <ul className="list-disc pl-5">
            {errors.map((error) => (
              <li key={error}>{error}</li>
            ))}
          </ul>
        </div>
      ) : null}
    </>
  );
}
