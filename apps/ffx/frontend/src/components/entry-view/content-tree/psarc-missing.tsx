'use client';

import { useSelector } from '@tanstack/react-store';
import { Settings } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { openConfigDialog } from '@/lib/ffx/config-dialog-store';
import { configStore } from '@/lib/ffx/config-store';

/**
 * Aviso exibido no lugar do grupo de containers quando a plataforma é PS3 e
 * nenhum PSARC foi aberto. O PS3 não usa .vbf: a árvore de containers vem do
 * FFX_Data.psarc lido direto da pasta do jogo (sem extrair).
 */
export function PsarcMissing() {
  const gameFiles = useSelector(configStore, (s) => s.gameFilesLocation);
  if (gameFiles !== '') {
    return (
      <p
        data-psarc-missing=""
        className="mx-2 mt-1 rounded-md border border-border px-2 py-1.5 text-xs text-muted-foreground"
      >
        Nenhum <code>FFX_Data.psarc</code> na pasta configurada. Aponte o{' '}
        <code>PS3_GAME/USRDIR</code> do jogo original.
      </p>
    );
  }
  return (
    <div
      data-psarc-missing=""
      role="alert"
      className="mx-2 mt-1 flex flex-col gap-1.5 rounded-md border border-destructive/40 bg-destructive/10 px-2 py-1.5 text-xs text-destructive"
    >
      <span className="font-medium">Nenhum PSARC ativo</span>
      <span>
        Aponte a pasta do jogo PS3 (a que contém <code>PS3_GAME/USRDIR</code> e o{' '}
        <code>FFX_Data.psarc</code>) nas Configurações. Não é preciso extrair o archive.
      </span>
      <Button size="sm" variant="outline" className="h-7 w-fit" onClick={openConfigDialog}>
        <Settings size={14} />
        Abrir Configurações
      </Button>
    </div>
  );
}
