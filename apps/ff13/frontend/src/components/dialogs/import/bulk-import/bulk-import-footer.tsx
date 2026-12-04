import { Button } from '@/components/ui/button';
import { DialogFooter } from '@/components/ui/dialog';

export function BulkImportFooter({
  busy,
  canApply,
  expanded,
  onCancel,
  onImport,
}: {
  busy: boolean;
  canApply: boolean;
  expanded: boolean;
  onCancel: () => void;
  onImport: () => void;
}) {
  return (
    <DialogFooter>
      <Button variant="outline" disabled={busy} onClick={onCancel}>
        Cancelar
      </Button>
      <Button disabled={!canApply} onClick={onImport}>
        {expanded ? 'Importar mesmo assim' : 'Importar'}
      </Button>
    </DialogFooter>
  );
}
