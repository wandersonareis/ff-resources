import { Button } from '@/components/ui/button';

export function BulkImportIssues({
  errors,
  warnings,
  onOpen,
}: {
  errors: string[];
  warnings: string[];
  onOpen: (kind: 'warnings' | 'errors') => void;
}) {
  return (
    <>
      {errors.length > 0 ? (
        <div className="rounded-md border border-destructive/50 bg-destructive/10 p-2 text-sm text-destructive">
          <p className="font-semibold">Erro(s) encontrado(s) ({errors.length})</p>
          <p className="mt-0.5 text-xs">
            Falhas por arquivo já detectadas no preview; o restante do lote segue.
          </p>
          <Button
            size="sm"
            variant="outline"
            className="mt-2 border-destructive/50 text-destructive hover:text-destructive"
            onClick={() => onOpen('errors')}
          >
            Ver erros
          </Button>
        </div>
      ) : null}

      {warnings.length > 0 ? (
        <div className="rounded-md border border-warning/50 bg-warning/10 p-2 text-sm text-warning">
          <p className="font-semibold">Aviso(s) ({warnings.length})</p>
          <p className="mt-0.5 text-xs">
            Itens que ficaram de fora do lote ou não têm o que importar. O restante importa
            normalmente.
          </p>
          <Button
            size="sm"
            variant="outline"
            className="mt-2 border-warning/50 text-warning hover:text-warning"
            onClick={() => onOpen('warnings')}
          >
            Ver avisos
          </Button>
        </div>
      ) : null}
    </>
  );
}
