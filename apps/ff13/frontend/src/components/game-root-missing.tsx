import { Settings } from 'lucide-react';
import { partLabel } from '@/components/dialogs/config/config-labels';
import { Button } from '@/components/ui/button';
import { openConfigDialog } from '@/lib/ffx/config-dialog-store';

/**
 * Aviso não bloqueante de instalação ausente/inválida para a part ativa.
 *
 * Só é renderizado depois da resolução (`resolved`) e quando não há caminho
 * válido nem detecção válida — assim ele não pisca no startup enquanto a
 * detecção ainda está procurando. O editor continua funcionando com
 * `data/partN`.
 */
export function GameRootMissing({ part }: { part: string }) {
  return (
    <div
      role="alert"
      className="mx-3 mt-2 flex flex-col gap-1.5 rounded-md border border-destructive/40 bg-destructive/10 px-3 py-2 text-xs text-destructive"
    >
      <span className="font-medium">
        Instalação do jogo não configurada nem detectada ({partLabel(part)})
      </span>
      <span>
        O editor está usando apenas <code>data/{part}</code>. Configure ou detecte a instalação para
        usar os white bins do jogo.
      </span>
      <Button size="sm" variant="outline" className="h-7 w-fit" onClick={openConfigDialog}>
        <Settings size={14} />
        Abrir Configurações
      </Button>
    </div>
  );
}
