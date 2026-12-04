'use client';

import { useSelector } from '@tanstack/react-store';
import { useEffect, useState } from 'react';
import { activeFileStore, clearActiveFile } from '@/lib/ffx/active-file-store';
import {
  dismissStatusBarWarning,
  pushStatusBarWarning,
  type StatusBarWarning,
  useStatusBarWarnings,
} from '@/lib/ffx/statusbar-store';
import { useWailsEvent } from '@/lib/ffx/use-wails-event';
import { WARNING_ROTATION_MS } from './status-format';
import { StatusHints } from './status-hints';
import { StatusProgress } from './status-progress';
import { StatusWarning } from './status-warning';

/**
 * Barra de status do rodapé — três faixas, da esquerda para a direita:
 *
 *  - ESQUERDA, na mesma margem da sidebar: as setas de navegação, só como
 *    dica das teclas.
 *  - MEIO: progresso de tradução do arquivo aberto (fixo na abertura).
 *    Clicável → alert com os detalhes ao lado da barra.
 *  - DIREITA: avisos do backend (desalinhamentos). Mais de um → alterna
 *    temporizado (3s). Clicável → alert com os detalhes; fechar o alert
 *    DESCARTA o aviso (some da barra e não volta por reemissão na sessão).
 */
export function StatusBar() {
  // Avisos do backend: dedupe/dismiss fica no store da sessão.
  useWailsEvent('StatusWarning', (data) => {
    pushStatusBarWarning(data as unknown as StatusBarWarning);
  });

  const activeFile = useSelector(activeFileStore, (s) => s);
  const warnings = useStatusBarWarnings();

  const [warnIndex, setWarnIndex] = useState(0);
  const [openPanel, setOpenPanel] = useState<'progress' | 'warning' | null>(null);

  // Rotação: só quando há mais de um aviso. O índice é normalizado contra
  // a lista corrente (dismiss encurta a lista sem quebrar a rotação).
  useEffect(() => {
    if (warnings.length <= 1) return;
    const timer = setInterval(
      () => setWarnIndex((i) => (i + 1) % warnings.length),
      WARNING_ROTATION_MS,
    );
    return () => clearInterval(timer);
  }, [warnings.length]);

  // Reinicia a rotação quando a lista muda (novo aviso: o visível muda).
  // `warnings` é o GATILHO: sem ele a rotação não reiniciava quando a lista
  // de avisos mudava.
  // biome-ignore lint/correctness/useExhaustiveDependencies: warnings é o gatilho da rotação
  useEffect(() => {
    setWarnIndex(0);
  }, [warnings]);

  // Fecho o painel quando o aviso exibido saiu da lista (dismiss externo).
  useEffect(() => {
    if (openPanel === 'warning' && warnings.length === 0) {
      setOpenPanel(null);
    }
  }, [openPanel, warnings.length]);

  // Troca de aba: a aba antiga desmonta → arquivo ativo some (o novo patch
  // quando a entrada carregar).
  useEffect(
    () => () => {
      if (activeFile.version === null) return;
      clearActiveFile();
    },
    [activeFile.version],
  );

  const warning: StatusBarWarning | null =
    warnings.length > 0 ? warnings[warnIndex % warnings.length] : (warnings[0] ?? null);

  const progressPanelOpen = openPanel === 'progress';
  const warningPanelOpen = openPanel === 'warning';
  const toggleProgress = () => setOpenPanel((panel) => (panel === 'progress' ? null : 'progress'));
  const toggleWarning = () => setOpenPanel((panel) => (panel === 'warning' ? null : 'warning'));

  return (
    <footer className="relative z-20 border-t bg-chrome">
      <div className="flex h-8 items-center gap-2 text-xs">
        {/* Três colunas iguais: as setas começam na MESMA margem da
            sidebar (pl-3), o progresso cai no centro exato da janela e o
            aviso encosta à direita. */}
        <StatusHints />
        <StatusProgress
          activeFile={activeFile}
          panelOpen={progressPanelOpen}
          onToggle={toggleProgress}
        />
        <StatusWarning
          warning={warning}
          panelOpen={warningPanelOpen}
          onToggle={toggleWarning}
          onDismiss={(id) => {
            dismissStatusBarWarning(id);
            setOpenPanel(null);
          }}
        />
      </div>
    </footer>
  );
}
