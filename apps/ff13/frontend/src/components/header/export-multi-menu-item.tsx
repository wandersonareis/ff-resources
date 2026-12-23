import { Layers } from 'lucide-react';
import { DropdownMenuItem } from '@/components/ui/dropdown-menu';
import { openExportMulti } from '@/lib/ffx/export-multi-store';

/**
 * Entrada “Exportar multi-escopo” do menu Exportar do header.
 *
 * Só abre o diálogo pelo store de módulo: o Radix desmonta o conteúdo do menu
 * ao selecionar o item, então o estado do diálogo precisa viver fora daqui (o
 * AppShell é o renderizador). A entrada de export existente não muda.
 */
export function ExportMultiMenuItem() {
  return (
    <DropdownMenuItem onSelect={() => openExportMulti()}>
      <Layers size={14} />
      Exportar multi-escopo
      <span className="ml-auto pl-3 text-xs opacity-60">partes · plataformas</span>
    </DropdownMenuItem>
  );
}
