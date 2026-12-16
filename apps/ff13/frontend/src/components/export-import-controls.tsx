'use client';

import { showOperationResult } from '@ff-resources/ui';
import type * as dto from '@ff-resources/ui/dto';
import { Events } from '@wailsio/runtime';
import { ChevronDown, Download, FileUp, FolderInput, ListChecks, Upload } from 'lucide-react';
import { lazy, Suspense, useCallback, useState } from 'react';
import { Button } from '@/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { type EntryKind, KIND_LABELS } from '@/lib/ffx/display-names';
import { parseError } from '@/lib/ffx/error-handler';
import { exportLangs } from '@/lib/ffx/export-langs';
import { exportOptionsOf } from '@/lib/ffx/export-output';
import { EXPORT_FORMAT_LABELS, useExportSelection } from '@/lib/ffx/export-selection';
import { invalidateFilelistCache } from '@/lib/ffx/filelist';
import { GAME_VERSIONS, type GameVersionId } from '@/lib/ffx/game-version';
import { getSkipIdenticalText } from '@/lib/ffx/import-preferences';
import { compareKindLabels, entryKindsAlpha } from '@/lib/ffx/kinds';
import { progressWasShown } from '@/lib/ffx/progress-store';
import { loggedToast as toast } from '@/lib/ffx/toast-logged';
import {
  ensureTranslatedDirs,
  exportArtifactBatch,
  importFile,
  previewImport,
  selectImportFile,
} from '@/lib/ffx/tree-data';

/** Diálogos pesados só entram no boot quando o usuário abre o fluxo. */
const BulkImportDialog = lazy(() =>
  import('@/components/dialogs/import/bulk-import/bulk-import-dialog').then((module) => ({
    default: module.BulkImportDialog,
  })),
);
const ImportSummaryDialog = lazy(() =>
  import('@/components/dialogs/import/summary/import-summary-dialog').then((module) => ({
    default: module.ImportSummaryDialog,
  })),
);

/**
 * Opções do import de TEXTO: a preferência global entra no payload (o backend
 * não lê o localStorage). Imagem/binário não usam o campo.
 */
function textImportOptions(opts: dto.ImportDestination): dto.TextImportOptions {
  return { ...opts, skip_identical: getSkipIdenticalText() };
}

function destinationLabel(opts: dto.ImportDestination): string {
  const dests: string[] = [];
  if (opts.write_mods) dests.push('mods/');
  if (opts.insert_filelist) dests.push('filelist');
  return dests.length === 0 ? 'nenhum destino' : dests.join(' e ');
}

function afterTextImport(opts: dto.ImportDestination): void {
  if (opts.insert_filelist) invalidateFilelistCache();
  try {
    Events.Emit('ImportDone');
  } catch {
    // sem runtime Wails (dev no browser) — segue sem recarga automática
  }
}

/**
 * Controles Exportar/Importar da barra de abas + diálogo de resumo de import.
 * Única prop: a versão ativa. Tudo o mais é estado interno (escopo por versão,
 * resumo/importando) ou store módulo (`exportSelection`) — zero prop drilling.
 */
export function ExportImportControls({ version }: { version: GameVersionId }) {
  // Escopo de exportação por versão (kinds marcados no dropdown Exportar).
  // Lista e escopo inicial em ordem alfabética de exibição (Eventos primeiro).
  const [scopes, setScopes] = useState<Record<string, EntryKind[]>>(() =>
    Object.fromEntries(GAME_VERSIONS.map((tab) => [tab.id, entryKindsAlpha(tab.id)])),
  );
  const [importSummary, setImportSummary] = useState<dto.ImportSummary | null>(null);
  const [importing, setImporting] = useState(false);
  // Variante de áudio carimbada pelo export do header ("" = a da fonte).
  // O header exporta de data/ (sem índice), então a escolha é direta aqui;
  // o export de contexto (filelist) ignora e usa a do filelist alvo.
  const [variant, setVariant] = useState('');

  const servedKinds = entryKindsAlpha(version);
  const activeScope = scopes[version] ?? servedKinds;

  // O destino (Converter/Inserir) é escolhido DENTRO do sumário; este estado
  // é só o valor inicial do diálogo de arquivo único.
  const [importOptions, setImportOptions] = useState<dto.ImportDestination>({
    write_mods: true,
    insert_filelist: false,
  });
  const [bulkOpen, setBulkOpen] = useState(false);

  // Formato de exportação vem do BOTÃO DE FORMATO do header (direita do
  // botão de configurações) — a store `exportSelection` é a única fonte;
  // o popover do export não tem seletor próprio.
  const activeFormat = useExportSelection().format;

  // O header "Exportar tudo" é limitado a data/ e SÓ converte: não há binário
  // para extrair aqui. Por isso a saída não tem checkbox — Converter vs
  // Extrair é escolha só onde os dois existem (seleção do filelist e imagem).

  const toggleScope = (kind: EntryKind) => {
    setScopes((prev) => {
      const current = prev[version] ?? entryKindsAlpha(version);
      const next = current.includes(kind) ? current.filter((k) => k !== kind) : [...current, kind];
      return { ...prev, [version]: next };
    });
  };

  // Exporta os kinds no FORMATO SELECIONADO como UMA operação agrupada:
  // o modal de progresso cuida de tudo (um step por kind com barra própria
  // + resumo de arquivos/destino no final) — nada de toast paralelo.
  //
  // O lote sai em ordem ALFABÉTICA de rótulo (Eventos, Habilidades...): a
  // ordem dos items é a ordem dos steps no modal, e o escopo guardado pode
  // estar fora de ordem depois de marcar/desmarcar checkboxes.
  //
  // O botão Exportar é SÓ DE ESCOPO DE TIPO: cada kind sai por inteiro
  // (ids = [], o contrato de "tudo do kind" do backend). A seleção de
  // itens da árvore não entra aqui — ela é do menu de contexto da árvore,
  // que é onde o usuário espera exportar "o que marquei".
  const runExport = useCallback(
    async (kinds: EntryKind[]) => {
      const format = activeFormat;
      // O export do header é SEMPRE conversão (não existe binário para extrair
      // em data/).
      const options = { ...exportOptionsOf(true), ...(variant ? { variant } : {}) };
      if (kinds.length === 0) {
        toast.info('Nada para exportar — marque um tipo no escopo.');
        return;
      }
      const items = [...kinds].sort(compareKindLabels).map((kind) => ({
        kind,
        ids: [] as string[],
        // O header é limitado a /data; o filelist extrai só a seleção (menu de
        // contexto/painel de imagem).
        source: 'data',
      }));
      try {
        // Idiomas: array do seletor do header (default + extras marcados).
        const paths = await exportArtifactBatch(
          items,
          version,
          exportLangs.langsOf(),
          format,
          options,
        );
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
    [version, activeFormat, variant],
  );

  const onImportClick = useCallback(async () => {
    try {
      const path = await selectImportFile(version);
      if (!path) return;
      setImportSummary(await previewImport(path, version, textImportOptions(importOptions)));
    } catch (error) {
      toast.error(parseError(error));
    }
  }, [version, importOptions]);

  // O import em lote abre o sumário próprio (BulkImportDialog): binários de
  // mods/<part>, texto no formato escolhido e imagens. O destino é escolhido
  // lá. translated/text/<part> e translated/images/<part> nascem AQUI (clique
  // de import), se ainda não existirem.
  const onBulkImportClick = useCallback(async () => {
    try {
      await ensureTranslatedDirs(version);
    } catch (error) {
      toast.error(parseError(error));
      return;
    }
    setBulkOpen(true);
  }, [version]);

  const onConfirmImport = useCallback(
    async (resolution?: string) => {
      const current = importSummary;
      if (!current) return;
      const options = {
        ...importOptions,
        ...(resolution ? { filelist_conflict_resolution: resolution } : {}),
      };
      setImporting(true);
      const toastId = 'import';
      try {
        const changed = await importFile(current.path, version, textImportOptions(options));
        setImportSummary(null);
        const ignored = current.warnings?.length ?? 0;
        const skippedRows = current.skipped?.length ?? 0;
        // Sucesso com asterisco: entrada ignorada (aviso) e/ou row pulada
        // continuam existindo depois que o modal fecha — o toast carrega o
        // mesmo número que o botão pulsante.
        const parts: string[] = [];
        if (ignored > 0) parts.push(`${ignored} entrada(s) ignorada(s)`);
        if (skippedRows > 0) parts.push(`${skippedRows} row(s) ignorada(s)`);
        const suffix = parts.length > 0 ? ` (${parts.join(', ')})` : '';
        if (changed === 0) {
          showOperationResult({
            kind: 'import',
            tone: 'warning',
            title: 'Importar textos',
            summary:
              `Nada a importar — ${current.path.split(/[\\/]/).pop() ?? current.path}: ` +
              'os values são iguais ao ZTR atual ou ao original.',
          });
        } else {
          const warnings = current.warnings ?? [];
          showOperationResult({
            kind: 'import',
            tone: ignored > 0 || skippedRows > 0 ? 'warning' : 'success',
            title: 'Importar textos',
            summary: `Importação concluída — ${changed} texto(s) atualizado(s) → ${destinationLabel(options)}.${suffix}`,
            sections:
              warnings.length > 0
                ? [{ title: `Avisos (${warnings.length})`, items: warnings, tone: 'warning' }]
                : undefined,
          });
        }
        afterTextImport(options);
      } catch (error) {
        toast.error(parseError(error), { id: toastId });
      } finally {
        setImporting(false);
      }
    },
    [importSummary, version, importOptions],
  );

  return (
    <>
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button
            size="sm"
            variant="outline"
            title={`Exportar textos de /data — ${EXPORT_FORMAT_LABELS[activeFormat]}. Extrair o binário do filelist é só pela seleção no menu de contexto/painel de imagem.`}
          >
            <Download size={16} />
            <span className="hidden sm:inline">Exportar</span>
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
          <DropdownMenuLabel className="text-muted-foreground">Variante de áudio</DropdownMenuLabel>
          <DropdownMenuRadioGroup value={variant} onValueChange={setVariant}>
            <DropdownMenuRadioItem value="">Automática (da fonte)</DropdownMenuRadioItem>
            {(version === 'part3'
              ? [
                  { v: 'a', label: 'a — inglês' },
                  { v: 'v', label: 'v — japonês' },
                ]
              : [
                  { v: 'u', label: 'u — inglês' },
                  { v: 'c', label: 'c — japonês' },
                ]
            ).map((o) => (
              <DropdownMenuRadioItem key={o.v} value={o.v}>
                {o.label}
              </DropdownMenuRadioItem>
            ))}
          </DropdownMenuRadioGroup>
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
            title="Importar em lote (binários de mods/partN, textos no formato global e imagens) ou de um arquivo. O destino Converter/Inserir é escolhido no sumário."
          >
            <Upload size={16} />
            <span className="hidden sm:inline">Importar</span>
            <ChevronDown size={12} />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" className="w-70">
          <DropdownMenuLabel className="text-xs font-normal text-muted-foreground">
            Destino no sumário (Converter / Inserir)
          </DropdownMenuLabel>
          <DropdownMenuSeparator />
          <DropdownMenuItem onSelect={() => void onBulkImportClick()}>
            <FolderInput size={14} />
            Importar
            <span className="ml-auto pl-3 text-xs opacity-60">mods</span>
          </DropdownMenuItem>
          <DropdownMenuItem onSelect={() => void onImportClick()}>
            <FileUp size={14} />
            Importar de…
            <span className="ml-auto pl-3 text-xs opacity-60">arquivo</span>
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
      {importSummary !== null ? (
        <Suspense fallback={null}>
          <ImportSummaryDialog
            summary={importSummary}
            open
            importing={importing}
            options={importOptions}
            onOptionsChange={setImportOptions}
            onOpenChange={(open) => {
              if (!open && !importing) setImportSummary(null);
            }}
            onConfirm={(resolution) => void onConfirmImport(resolution)}
          />
        </Suspense>
      ) : null}
      {bulkOpen ? (
        <Suspense fallback={null}>
          <BulkImportDialog
            open
            version={version}
            onOpenChange={setBulkOpen}
            onDone={() => afterTextImport({ write_mods: true, insert_filelist: true })}
          />
        </Suspense>
      ) : null}
    </>
  );
}
