'use client';

// Exportar a SELEÇÃO do filelist: Converter marcado gera texto/imagem em
// mods/; desmarcado extrai o binário real para data/.
import { useEffect } from 'react';
import { ExportConvertToggle } from '@/components/dialogs/export-convert-toggle';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { exportOutput } from '@/lib/ffx/export-output';

export function FilelistExportDialog({
  open,
  count,
  onOpenChange,
  onConfirm,
}: {
  open: boolean;
  count: number;
  onOpenChange: (open: boolean) => void;
  onConfirm: () => void;
}) {
  // Cada abertura começa em Converter: extrair para data/ sobrescreve, então
  // não pode ser o estado herdado de uma exportação anterior.
  useEffect(() => {
    if (open) exportOutput.setConvert(true);
  }, [open]);

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Exportar seleção do filelist</DialogTitle>
          <DialogDescription>
            {count} arquivo(s) selecionado(s). A escolha abaixo define a saída; só a seleção é
            exportada.
          </DialogDescription>
        </DialogHeader>
        <ExportConvertToggle idPrefix="filelist-export" />
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            Cancelar
          </Button>
          <Button onClick={onConfirm}>Exportar</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
