'use client';

import { ImportLoadingDialog, showOperationResult, soleFormatToSelect } from '@ff-resources/ui';
import type * as dto from '@ff-resources/ui/dto';
import { Events } from '@wailsio/runtime';
import { ChevronDown, Download, FileUp, FolderInput, ListChecks, Upload } from 'lucide-react';
import { useCallback, useEffect, useRef, useState } from 'react';
import { ImportSummaryDialog } from '@/components/dialogs/import-summary-dialog';
import { ImportTranslatedDialog } from '@/components/dialogs/import-translated-dialog';
import { Button } from '@/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { type EntryKind, KIND_LABELS } from '@/lib/ffx/display-names';
import { parseError } from '@/lib/ffx/error-handler';
import { exportLangs } from '@/lib/ffx/export-langs';
import { EXPORT_FORMAT_LABELS, useExportSelection } from '@/lib/ffx/export-selection';
import { GAME_VERSIONS, type GameVersionId } from '@/lib/ffx/game-version';
import { entryKindsFor } from '@/lib/ffx/kinds';
import { progressWasShown } from '@/lib/ffx/progress-store';
import { loggedToast as toast } from '@/lib/ffx/toast-logged';
import {
  ensureTranslatedDirs,
  exportArtifactBatch,
  importFile,
  importTranslated,
  previewImport,
  previewImportTranslated,
  selectImportFile,
} from '@/lib/ffx/tree-data';

/**
 * Controles Exportar/Importar da barra de abas + diálogo de resumo de import.
 * Única prop: a versão ativa. Tudo o mais é estado interno (escopo por versão,
 * resumo/importando) ou store módulo (`exportSelection`) — zero prop drilling.
 */
export function ExportImportControls({ version }: { version: GameVersionId }) {
  // Escopo de exportação por versão (kinds marcados no dropdown Exportar).
  const [scopes, setScopes] = useState<Record<string, EntryKind[]>>(() =>
    Object.fromEntries(GAME_VERSIONS.map((tab) => [tab.id, entryKindsFor(tab.id)])),
  );
  const [importSummary, setImportSummary] = useState<dto.ImportSummary | null>(null);
  const [importing, setImporting] = useState(false);
  // Bloqueio visual das operações longas de import (preview e gravação).
  // O modal principal pode nem existir ainda (preview antes de abrir) — por
  // isso o loading tem estado próprio, com título/detalhe do que roda.
  const [importBusy, setImportBusy] = useState<{ title: string; detail?: string } | null>(null);
  const importBusySeq = useRef(0);

  const runWithBusy = useCallback(
    async (label: { title: string; detail?: string }, fn: () => Promise<void>) => {
      const seq = ++importBusySeq.current;
      setImportBusy(label);
      try {
        await fn();
      } finally {
        // Só o dono do busy atual limpa: uma chamada mais nova (ex.: o
        // auto-select do formato único) não pode ser apagada pelo finally
        // da anterior.
        if (importBusySeq.current === seq) setImportBusy(null);
      }
    },
    [],
  );

  const servedKinds = entryKindsFor(version);
  const activeScope = scopes[version] ?? servedKinds;

  // Escopo do import em lote (mods/translated), separado do de exportação:
  // escolher o que exportar não decide o que importar.
  const [importScopes, setImportScopes] = useState<Record<string, EntryKind[]>>(() =>
    Object.fromEntries(GAME_VERSIONS.map((tab) => [tab.id, entryKindsFor(tab.id)])),
  );
  const [importBatch, setImportBatch] = useState<dto.ImportBatch | null>(null);
  // Formato do texto: a lista vem de batch.available_formats. Sem escolha
  // manual só quando há mais de um formato — com um único detectado em
  // translated/text o lote marca sozinho (não há ambiguidade).
  const [selectedFormat, setSelectedFormat] = useState('');
  const activeImportScope = importScopes[version] ?? servedKinds;

  // Formato de exportação vem do BOTÃO DE FORMATO do header (direita do
  // botão de configurações) — a store `exportSelection` é a única fonte;
  // o popover do export não tem seletor próprio.
  const activeFormat = useExportSelection().format;

  const toggleImportScope = (kind: EntryKind) => {
    setImportScopes((prev) => {
      const current = prev[version] ?? entryKindsFor(version);
      const next = current.includes(kind) ? current.filter((k) => k !== kind) : [...current, kind];
      return { ...prev, [version]: next };
    });
  };

  const toggleScope = (kind: EntryKind) => {
    setScopes((prev) => {
      const current = prev[version] ?? entryKindsFor(version);
      const next = current.includes(kind) ? current.filter((k) => k !== kind) : [...current, kind];
      return { ...prev, [version]: next };
    });
  };

  // Exporta os kinds no FORMATO SELECIONADO como UMA operação agrupada:
  // o modal de progresso cuida de tudo (um step por kind com barra própria
  // + resumo de arquivos/destino no final) — nada de toast paralelo.
  //
  // O botão Exportar é SÓ DE ESCOPO DE TIPO: cada kind sai por inteiro
  // (ids = [], o contrato de "tudo do kind" do backend). A seleção de
  // itens da árvore não entra aqui — ela é do menu de contexto da árvore,
  // que é onde o usuário espera exportar "o que marquei".
  const runExport = useCallback(
    async (kinds: EntryKind[]) => {
      const format = activeFormat;
      if (kinds.length === 0) {
        toast.info('Nada para exportar — marque um tipo no escopo.');
        return;
      }
      const items = kinds.map((kind) => ({ kind, ids: [] as string[] }));
      try {
        // Idiomas: array do seletor do header (default + extras marcados);
        // `[]` (pré-hidratação) = todos, o contrato do backend.
        const paths = await exportArtifactBatch(items, version, exportLangs.langsOf(), format);
        if ((paths ?? []).length === 0) {
          toast.info('Nada para exportar.');
        }
        // Saiu arquivo: o modal mostrou o resumo — sem toast de sucesso.
      } catch (error) {
        // Erro ANTES do batch abrir (formato/kind inválido, lote vazio):
        // toast. Erro no meio da operação: o modal já exibiu (step falho).
        if (!progressWasShown()) toast.error(parseError(error));
      }
    },
    [version, activeFormat],
  );

  const onImportClick = useCallback(async () => {
    try {
      const path = await selectImportFile();
      if (!path) return;
      await runWithBusy(
        { title: 'Lendo o arquivo de importação…', detail: 'Preparando o resumo do import.' },
        async () => {
          setImportSummary(await previewImport(path, version));
        },
      );
    } catch (error) {
      toast.error(parseError(error));
    }
  }, [version, runWithBusy]);

  // Import em lote de translated/text: primeiro a detecção de formatos, depois
  // o resumo do formato escolhido e a aplicação. Um único formato detectado é
  // marcado sozinho (efeito abaixo); com 2+ a escolha é do usuário.
  const onImportTranslatedClick = useCallback(async () => {
    if (activeImportScope.length === 0) {
      toast.info('Marque pelo menos um tipo para importar.');
      return;
    }
    try {
      // Clique de import: cria translated/text e translated/images se faltarem.
      await runWithBusy(
        { title: 'Lendo mods/translated…', detail: 'Detectando os formatos dos artefatos.' },
        async () => {
          await ensureTranslatedDirs();
          setSelectedFormat('');
          setImportBatch(await previewImportTranslated(version, activeImportScope, ''));
        },
      );
    } catch (error) {
      toast.error(parseError(error));
    }
  }, [version, activeImportScope, runWithBusy]);

  const onSelectImportFormat = useCallback(
    async (format: string) => {
      setSelectedFormat(format);
      try {
        await runWithBusy(
          {
            title: `Lendo os artefatos ${format.toUpperCase()}…`,
            detail: 'Preparando o resumo do lote.',
          },
          async () => {
            setImportBatch(await previewImportTranslated(version, activeImportScope, format));
          },
        );
      } catch (error) {
        toast.error(parseError(error));
      }
    },
    [version, activeImportScope, runWithBusy],
  );

  // Um único formato detectado: marca sozinho. Com 2+ a escolha continua
  // explícita — o import lê um formato só e não adivinha qual está atualizado.
  useEffect(() => {
    const only = soleFormatToSelect(importBatch?.available_formats ?? [], selectedFormat);
    if (only) void onSelectImportFormat(only);
  }, [importBatch, selectedFormat, onSelectImportFormat]);

  const onConfirmImportTranslated = useCallback(async () => {
    if (!importBatch) return;
    if ((importBatch.available_formats?.length ?? 0) > 0 && !selectedFormat) {
      toast.info('Selecione o formato do texto.');
      return;
    }
    setImporting(true);
    const toastId = 'import';
    try {
      await runWithBusy(
        {
          title: 'Importando os textos…',
          detail: 'Gravando os binários em mods/ — não feche o app.',
        },
        async () => {
          const result = await importTranslated(version, activeImportScope, selectedFormat);
          setImportBatch(null);
          setSelectedFormat('');
          if (result.changed_texts === 0) {
            showOperationResult({
              kind: 'import',
              tone: 'warning',
              title: 'Importar textos de mods/translated',
              summary: 'Nada a importar.',
            });
          } else {
            const errors = result.errors ?? [];
            const warnings = result.warnings ?? [];
            const sections = [
              ...(errors.length > 0
                ? [{ title: `Pulados (${errors.length})`, items: errors, tone: 'error' as const }]
                : []),
              ...(warnings.length > 0
                ? [
                    {
                      title: `Ignorados (${warnings.length})`,
                      items: warnings,
                      tone: 'warning' as const,
                    },
                  ]
                : []),
            ];
            showOperationResult({
              kind: 'import',
              tone: errors.length > 0 || warnings.length > 0 ? 'warning' : 'success',
              title: 'Importar textos de mods/translated',
              summary:
                `Importado: ${result.changed_texts} texto(s) alterado(s) em ` +
                `${result.files.length} arquivo(s).`,
              sections,
            });
            // Avisa a aba ativa para recarregar árvore/tabela (rascunhos preservados).
            try {
              Events.Emit('ImportDone');
            } catch {
              // sem runtime Wails (dev no browser) — segue sem recarga automática
            }
          }
        },
      );
    } catch (error) {
      toast.error(parseError(error), { id: toastId });
    } finally {
      setImporting(false);
    }
  }, [importBatch, version, activeImportScope, selectedFormat, runWithBusy]);

  const onConfirmImport = useCallback(async () => {
    const current = importSummary;
    if (!current) return;
    setImporting(true);
    const toastId = 'import';
    try {
      await runWithBusy(
        { title: 'Importando…', detail: 'Gravando o binário em mods/.' },
        async () => {
          const changed = await importFile(current.path, version);
          setImportSummary(null);
          const ignored = current.warnings?.length ?? 0;
          const skippedRows = current.skipped?.length ?? 0;
          // Sucesso com asterisco: entrada ignorada (aviso) e/ou row pulada
          // (hash stale / tag divergente) continuam existindo depois que o
          // modal fecha — o toast carrega o mesmo número que o botão pulsante.
          const parts: string[] = [];
          if (ignored > 0) parts.push(`${ignored} entrada(s) ignorada(s)`);
          if (skippedRows > 0) parts.push(`${skippedRows} row(s) ignorada(s)`);
          const suffix = parts.length > 0 ? ` (${parts.join(', ')})` : '';
          const warnings = current.warnings ?? [];
          showOperationResult({
            kind: 'import',
            tone: ignored > 0 || skippedRows > 0 ? 'warning' : 'success',
            title: 'Importar textos',
            summary: `Importação concluída — ${changed} texto(s) atualizado(s) e salvos em binário (mods/).${suffix}`,
            sections:
              warnings.length > 0
                ? [{ title: `Avisos (${warnings.length})`, items: warnings, tone: 'warning' }]
                : undefined,
          });
          // Avisa a aba ativa para recarregar árvore/tabela (rascunhos preservados).
          try {
            Events.Emit('ImportDone');
          } catch {
            // sem runtime Wails (dev no browser) — segue sem recarga automática
          }
        },
      );
    } catch (error) {
      toast.error(parseError(error), { id: toastId });
    } finally {
      setImporting(false);
    }
  }, [importSummary, version, runWithBusy]);

  return (
    <>
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button
            size="sm"
            variant="outline"
            title={`Exportar textos — ${EXPORT_FORMAT_LABELS[activeFormat]} (formato do seletor ao lado das configurações): todos os tipos, ou só os tipos marcados no escopo`}
          >
            <Download size={16} />
            Exportar
            <ChevronDown size={12} />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" className="w-70">
          <DropdownMenuItem onSelect={() => void runExport(servedKinds)}>
            <Download size={14} />
            Exportar
            <span className="ml-auto pl-3 text-xs opacity-60">todos os tipos</span>
          </DropdownMenuItem>
          <DropdownMenuSeparator />
          <DropdownMenuLabel className="text-muted-foreground">Escopo</DropdownMenuLabel>
          {servedKinds.map((kind) => (
            <DropdownMenuCheckboxItem
              key={kind}
              checked={activeScope.includes(kind)}
              onCheckedChange={() => toggleScope(kind)}
              onSelect={(event) => event.preventDefault()}
            >
              {KIND_LABELS[kind]}
            </DropdownMenuCheckboxItem>
          ))}
          <DropdownMenuSeparator />
          <DropdownMenuItem onSelect={() => void runExport(activeScope)}>
            <ListChecks size={14} />
            Exportar seleção
            <span className="ml-auto pl-3 text-xs opacity-60">tipos marcados</span>
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button
            size="sm"
            variant="outline"
            title="Importar textos — em lote de mods/translated ou de arquivo JSON/Strings"
          >
            <Upload size={16} />
            Importar
            <ChevronDown size={12} />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" className="w-70">
          <DropdownMenuLabel className="text-muted-foreground">Tipos</DropdownMenuLabel>
          {servedKinds.map((kind) => (
            <DropdownMenuCheckboxItem
              key={kind}
              checked={activeImportScope.includes(kind)}
              onCheckedChange={() => toggleImportScope(kind)}
              onSelect={(event) => event.preventDefault()}
            >
              {KIND_LABELS[kind]}
            </DropdownMenuCheckboxItem>
          ))}
          <DropdownMenuSeparator />
          <DropdownMenuItem onSelect={() => void onImportTranslatedClick()}>
            <FolderInput size={14} />
            Importar
            <span className="ml-auto pl-3 text-xs opacity-60">mods/translated</span>
          </DropdownMenuItem>
          <DropdownMenuItem onSelect={() => void onImportClick()}>
            <FileUp size={14} />
            Importar de…
            <span className="ml-auto pl-3 text-xs opacity-60">arquivo</span>
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
      <ImportSummaryDialog
        summary={importSummary}
        open={importSummary !== null}
        importing={importing}
        onOpenChange={(open) => {
          if (!open && !importing) setImportSummary(null);
        }}
        onConfirm={() => void onConfirmImport()}
      />
      <ImportTranslatedDialog
        batch={importBatch}
        open={importBatch !== null}
        importing={importing}
        selectedFormat={selectedFormat}
        onSelectFormat={(format) => void onSelectImportFormat(format)}
        onOpenChange={(open) => {
          if (!open && !importing) {
            setImportBatch(null);
            setSelectedFormat('');
          }
        }}
        onConfirm={() => void onConfirmImportTranslated()}
      />
      <ImportLoadingDialog
        open={importBusy !== null}
        title={importBusy?.title ?? ''}
        detail={importBusy?.detail}
      />
    </>
  );
}
