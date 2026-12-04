import { useSelector } from '@tanstack/react-store';
import { type KeyboardEvent, startTransition, useEffect, useMemo, useRef, useState } from 'react';
import { buildNodeIndex } from '@/lib/ffx/content-tree/model';
import {
  buildSearchItems,
  type SearchListItem,
  searchTreeNames,
} from '@/lib/ffx/content-tree/search';
import {
  closeSearchDialog,
  runTextSearch,
  SEARCH_DEBOUNCE_MS,
  SEARCH_MIN_QUERY_RUNES,
  searchStoreFor,
} from '@/lib/ffx/search-store';
import type { EntryView } from '../entry-view-store';

/**
 * Lógica do modal de busca: rascunho com debounce, flush imediato no Enter/
 * lupa, navegação por setas e ativação de um resultado.
 */
export function useSearchDialog({ view }: { view: EntryView }) {
  const { version, store, actions } = view;
  const search = useSelector(searchStoreFor(version), (state) => state);
  const roots = useSelector(store, (state) => state.roots);
  const [draft, setDraft] = useState(search.query);
  const [activeIndex, setActiveIndex] = useState(0);
  const inputRef = useRef<HTMLInputElement>(null);
  const listRef = useRef<HTMLDivElement>(null);

  // O backend devolve só kind/id de cada arquivo: o RÓTULO real (e a árvore
  // onde o reveal vai acontecer) sai do índice de nós já carregado.
  const nodeById = useMemo(() => buildNodeIndex(roots, []), [roots]);
  const nameMatches = useMemo(() => searchTreeNames(roots, search.query), [roots, search.query]);
  const items = useMemo(
    () =>
      buildSearchItems(search.results, nameMatches).map((item) => ({
        ...item,
        label: nodeById.get(item.leafId)?.label ?? item.label,
      })),
    [search.results, nameMatches, nodeById],
  );

  // Debounce: só consulta o backend quando a digitação PARA por 600ms.
  // Igualar o termo já executado curto-circuita (reabrir não re-busca), mas
  // um termo "stale" (base mudou: save/import/reload descartou os resultados)
  // re-executa sozinho — o modal nunca fica mostrando foto velha.
  useEffect(() => {
    const trimmed = draft.trim();
    const stale = [...trimmed].length >= SEARCH_MIN_QUERY_RUNES && search.status === 'idle';
    if (trimmed === search.query.trim() && !stale) return;
    const timeout = setTimeout(() => {
      void runTextSearch(version, draft);
    }, SEARCH_DEBOUNCE_MS);
    return () => clearTimeout(timeout);
  }, [draft, search.query, search.status, version]);

  // `items` é o GATILHO: a seleção volta ao primeiro item quando o
  // resultado da busca muda (sem ele o índice ficava apontando para um
  // item que já não existe).
  // biome-ignore lint/correctness/useExhaustiveDependencies: items é o gatilho do reset da seleção
  useEffect(() => {
    setActiveIndex(0);
  }, [items]);

  // A seta move a seleção; o item ativo rola para a vista.
  useEffect(() => {
    listRef.current
      ?.querySelector(`[data-search-index="${activeIndex}"]`)
      ?.scrollIntoView({ block: 'nearest' });
  }, [activeIndex]);

  const activate = (item: SearchListItem | undefined) => {
    if (!item) return;
    closeSearchDialog(version);
    // Navegação pesada (reveal na árvore + carga da entrada + render da
    // tabela) como transição NÃO urgente: a próxima tecla digitada não
    // espera a renderização terminar.
    startTransition(() => {
      void actions.openSearchResult(item.leafId, item.match, item.reveal);
    });
  };

  // Flush imediato: Enter/lupa não esperam o debounce. Se o rascunho ainda
  // não virou consulta, busca AGORA (sem navegar num resultado velho); se já
  // está tudo atual, vai ao item ativo (ou re-busca com lista vazia).
  const submit = () => {
    if (draft.trim() !== search.query.trim() || items.length === 0) {
      void runTextSearch(version, draft);
      return;
    }
    activate(items[activeIndex]);
  };

  const onKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
    if (event.key === 'ArrowDown') {
      event.preventDefault();
      setActiveIndex((index) => Math.max(0, Math.min(index + 1, items.length - 1)));
    } else if (event.key === 'ArrowUp') {
      event.preventDefault();
      setActiveIndex((index) => Math.max(index - 1, 0));
    } else if (event.key === 'Enter') {
      event.preventDefault();
      submit();
    }
  };

  let status: string;
  if (search.status === 'pending') {
    status = 'Buscando conteúdo…';
  } else if (items.length === 0) {
    status = search.query.trim()
      ? 'Nenhum resultado.'
      : 'Digite para buscar (conteúdo a partir de 2 caracteres).';
  } else if (search.results.length > 0) {
    const totals = `${search.totalRows} rows em ${search.totalFiles} arquivo(s)`;
    status = search.truncated
      ? `${totals} · mostrando os primeiros ${search.results.length}`
      : totals;
  } else {
    status = `${nameMatches.length} arquivo(s) por nome`;
  }

  return {
    search,
    draft,
    setDraft,
    activeIndex,
    setActiveIndex,
    inputRef,
    listRef,
    items,
    activate,
    onKeyDown,
    submit,
    status,
  };
}
