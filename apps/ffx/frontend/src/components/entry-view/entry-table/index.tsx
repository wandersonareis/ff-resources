'use client';

import { useSelector } from '@tanstack/react-store';
import { useTable } from '@tanstack/react-table';
import { memo, useEffect, useMemo } from 'react';
import { EntryTableBody } from '@/components/entry-view/entry-table/entry-table-body';
import { EntryTableEmpty } from '@/components/entry-view/entry-table/entry-table-empty';
import { EntryTableHeader } from '@/components/entry-view/entry-table/entry-table-header';
import { EntryTableLoading } from '@/components/entry-view/entry-table/entry-table-loading';
import { features } from '@/components/entry-view/entry-table/table-types';
import { Table } from '@/components/ui/table';
import { editDraft, rowKey, useEditDraft } from '@/lib/ffx/edit-draft';
import type { GameTextMark } from '@/lib/ffx/game-text-parser';
import { DEDUP_VIEW_KINDS } from '@/lib/ffx/hash-ref';
import { findRowByLegacyKey } from '@/lib/ffx/row-identity';
import type { EntryView } from '../entry-view-store';
import { useEntryTableColumns } from './use-entry-table-columns';
import { useEntryTableHotkeys } from './use-entry-table-hotkeys';

/**
 * Tabela de linhas do arquivo selecionado: colunas (Original/Traduzido),
 * navegação por teclado ↑/↓/Enter e foco da 1ª linha pedido pela árvore
 * (ArrowRight). Estado compartilhado (rows, seleção) vem do store da view.
 *
 * Memorizada: recebe da busca local SÓ as props estáveis (o Mapa de matches,
 * que muda quando o query ADIADO assenta, e a row ativa). Assim, digitar na
 * busca não reconcilia todas as linhas a cada tecla — só o valor adiado
 * (useDeferredValue no hook) dispara a re-render quando a digitação trava.
 */
export const EntryTable = memo(function EntryTable({
  view,
  matchesByRow,
  activeRowKey,
}: {
  view: EntryView;
  /** Destaques da busca local (estável entre teclas: vem do query adiado). */
  matchesByRow: Map<string, GameTextMark[]>;
  /** rowKey do match ativo (string|null — valor, não objeto). */
  activeRowKey: string | null;
}) {
  const { store, actions } = view;
  const rows = useSelector(store, (s) => s.rows);
  const activeKind = useSelector(store, (s) => s.activeKind);
  const selectedEntry = useSelector(store, (s) => s.selectedEntry);
  const loading = useSelector(store, (s) => s.loading);
  const entryLoading = useSelector(store, (s) => s.entryLoading);
  const eventsProgress = useSelector(store, (s) => s.eventsProgress);
  const refLinks = useSelector(store, (s) => s.refLinks);
  const version = view.version;
  // Re-render quando o rascunho muda (exclusões manuais escondem a linha).
  const snapshot = useEditDraft().snapshot;
  const visibleRows = useMemo(
    () =>
      rows.filter(
        (row) =>
          snapshot.revision < 0 ||
          selectedEntry == null ||
          !editDraft.isRowDeleted(
            version,
            selectedEntry.kind,
            selectedEntry.id,
            row,
            selectedEntry.vbf?.root ?? '',
          ),
      ),
    // A revisão precisa estar no PREDICADO: o React Compiler a retira das
    // dependências se ela ficar só num guard externo, mantendo rows velhas.
    [rows, selectedEntry, version, snapshot.revision],
  );

  const { tableRef, rowRefs, focusedRowId, setFocusedRowId } = useEntryTableHotkeys({
    rows,
    refLinks,
    selectedEntry,
    actions,
  });

  const columns = useEntryTableColumns({
    rows,
    activeKind,
    selectedEntry,
    refLinks,
    version,
    actions,
    matchesByRow,
  });

  const table = useTable({
    features,
    columns,
    data: visibleRows,
    // A união da tabela pode ter duas rows com o mesmo índice (uma em cada
    // lado) — o id da row precisa do nome junto para não colidir no React.
    getRowId: (row) => rowKey(row),
  });

  const pendingTableFocus = useSelector(store, (s) => s.pendingTableFocus);
  const pendingTableRowFocus = useSelector(store, (s) => s.pendingTableRowFocus);

  // Um resultado de busca carrega o locator da row junto com o arquivo: em
  // vez de começar no topo, a tabela foca e centraliza a ocorrência encontrada.
  useEffect(() => {
    if (!pendingTableRowFocus || loading || !selectedEntry || rows.length === 0) return;
    // O locator da busca é posicional (Index + Name); a row v4 tem identidade
    // gtk1 e é o rowKey DELA que indexa as refs do corpo da tabela.
    const target = findRowByLegacyKey(rows, pendingTableRowFocus.index, pendingTableRowFocus.name);
    const row =
      (target ? rowRefs.current.get(rowKey(target)) : undefined) ??
      rowRefs.current.get(rowKey(rows[0]));
    actions.consumeTableRowFocus();
    if (!row) return;
    setFocusedRowId(row.dataset.rowKey ?? '');
    row.focus();
    row.scrollIntoView({ block: 'center' });
  }, [pendingTableRowFocus, loading, selectedEntry, rows, rowRefs, actions, setFocusedRowId]);

  // Busca local: o match ativo rola para o centro SEM roubar o foco do input
  // (digitação contínua). A pintura do match vem do <mark> find-current.
  useEffect(() => {
    if (!activeRowKey) return;
    rowRefs.current.get(activeRowKey)?.scrollIntoView({ block: 'center' });
  }, [activeRowKey, rowRefs]);

  // ArrowRight na folha: quando o arquivo termina de carregar, foca a
  // primeira linha (apenas focus() no DOM.
  useEffect(() => {
    if (!pendingTableFocus || !selectedEntry || rows.length === 0) return;
    actions.consumeTableFocus();
    rowRefs.current.get(rowKey(rows[0]))?.focus();
  }, [pendingTableFocus, selectedEntry, rows, actions, rowRefs.current.get]);

  // Arquivo em CARGA no backend: a lista já está completa, o conteúdo deste
  // evento ainda não. Só a folha marcada como pendente abre em espera com o
  // progresso (nada de tabela velha nem de "não encontrado"); um arquivo já
  // carregado segue o caminho normal, sem piscar placeholder.
  if (entryLoading && selectedEntry?.loading === true) {
    return (
      <EntryTableLoading
        label={selectedEntry.label}
        loaded={eventsProgress?.loaded}
        total={eventsProgress?.total}
      />
    );
  }

  // Arquivo sem NENHUMA linha servível: a tabela ficaria com o corpo vazio,
  // então o aviso explica. Note que as refs NÃO entram aqui - elas ficam
  // VISÍVEIS como link (nada é oculto: nem arquivo, nem linha repetida, em
  // data/ ou no .vbf).
  if (DEDUP_VIEW_KINDS.has(activeKind) && selectedEntry && !loading && rows.length === 0) {
    return <EntryTableEmpty />;
  }

  return (
    <div className="mt-2" ref={tableRef}>
      {/* table-fixed: as larguras vêm do <thead> (definidas no header) em
          vez do conteúdo — é o que garante o "#" travado e o 50/50 entre
          Original e Traduzido, em vez de crescer com o texto de cada linha. */}
      {/* overflow-visible: com overflow-x no wrapper o scrollport vira o
          próprio container e o <thead> sticky enxergaria ele (que não rola)
          em vez do painel. O table-fixed mantém as colunas somando 100%, então
          não há overflow horizontal a conter aqui. */}
      <Table className="table-fixed" containerClassName="overflow-visible">
        <EntryTableHeader table={table} />
        <EntryTableBody
          table={table}
          rowRefs={rowRefs}
          focusedRowId={focusedRowId}
          onFocusRow={setFocusedRowId}
          isRowHidden={(row) =>
            selectedEntry != null &&
            editDraft.isRowDeleted(
              version,
              selectedEntry.kind,
              selectedEntry.id,
              row,
              selectedEntry.vbf?.root ?? '',
            )
          }
        />
      </Table>
    </div>
  );
});
