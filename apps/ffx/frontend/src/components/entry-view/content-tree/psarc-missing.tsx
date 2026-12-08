'use client';

import { useSelector } from '@tanstack/react-store';
import { Settings } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { openConfigDialog } from '@/lib/ffx/config-dialog-store';
import { configStore } from '@/lib/ffx/config-store';

/**
 * Aviso exibido no lugar do grupo de containers quando a plataforma é PS3/PS4
 * e nenhum PSARC foi aberto. Nenhuma das duas usa .vbf: a árvore de
 * containers vem do FFX_Data.psarc (PS3) ou das partes FFX_Data_P1..P13.psarc
 * (PS4) lidas direto da pasta do jogo, sem extrair.
 */
export function PsarcMissing() {
  const gameFiles = useSelector(configStore, (s) => s.gameFilesLocation);
  const platform = useSelector(configStore, (s) => s.platform);
  const isPS4 = platform === 'ps4';
  let archive = 'FFX_Data.psarc';
  let folder = 'a pasta do jogo PS3 (a que contém PS3_GAME/USRDIR e o FFX_Data.psarc)';
  if (isPS4) {
    archive = 'FFX_Data_P*.psarc';
    folder = 'a pasta do dump (com eboot.bin e as partes FFX_Data_P1..P13.psarc)';
  }
  if (gameFiles !== '') {
    return (
      <p
        data-psarc-missing=""
        className="mx-2 mt-1 rounded-md border border-border px-2 py-1.5 text-xs text-muted-foreground"
      >
        Nenhum <code>{archive}</code> na pasta configurada. Aponte {folder}.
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
      <span>Aponte {folder} nas Configurações. Não é preciso extrair o archive.</span>
      <Button size="sm" variant="outline" className="h-7 w-fit" onClick={openConfigDialog}>
        <Settings size={14} />
        Abrir Configurações
      </Button>
    </div>
  );
}
