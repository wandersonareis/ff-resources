'use client';

import { CornerDownLeft, Loader2, Search } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { closeSearchDialog } from '@/lib/ffx/search-store';
import type { EntryView } from '../entry-view-store';
import { SearchResults } from './search-results';
import { useSearchDialog } from './use-search-dialog';

/**
 * Modal de busca (estilo DocSearch) — o ÚNICO lugar com lógica de busca.
 *
 * - rascunho local com debounce (600ms renovado a cada tecla); Enter e o
 *   botão da lupa publicam na hora; Enter sem seleção vai ao primeiro item;
 * - resultados em hierarquia: ARQUIVO (cabeçalho, clique leva ao arquivo com
 *   a primeira row focada) e as rows com match TABULADAS abaixo (clique leva
 *   exatamente àquela linha na tabela, via pendingTableRowFocus);
 * - termo e resultados ficam no store por versão: reabrir o modal mostra
 *   tudo como ficou, inclusive ao trocar de aba e voltar.
 */
export function SearchDialog({ view }: { view: EntryView }) {
  const dialog = useSearchDialog({ view });
  const { search } = dialog;

  return (
    <Dialog
      open={search.open}
      onOpenChange={(open) => {
        if (!open) closeSearchDialog(view.version);
      }}
    >
      <DialogContent
        className="top-[15%] translate-y-0 gap-0 p-0 sm:max-w-2xl"
        showCloseButton={false}
        onOpenAutoFocus={(event) => {
          event.preventDefault();
          dialog.inputRef.current?.focus();
        }}
      >
        <DialogTitle className="sr-only">Buscar nome ou texto</DialogTitle>
        <div className="flex items-center gap-2 border-b px-3">
          <Search size={16} className="shrink-0 text-muted-foreground" />
          <Input
            ref={dialog.inputRef}
            value={dialog.draft}
            onChange={(event) => {
              // Só o rascunho LOCAL: quem escreve `query` no store é o
              // runTextSearch (query = último termo EXECUTADO). Sincronizar
              // aqui mataria o guard do debounce — draft === query sempre.
              dialog.setDraft(event.target.value);
            }}
            onKeyDown={dialog.onKeyDown}
            placeholder="Buscar nome de arquivo ou texto (us)…"
            aria-label="Buscar nome de arquivo ou texto em inglês/tradução"
            aria-controls="search-results"
            autoComplete="off"
            className="h-12 min-w-0 flex-1 border-0 px-0 shadow-none focus-visible:ring-0 md:text-sm dark:bg-input/0"
          />
          {search.status === 'pending' ? (
            <Loader2
              size={16}
              className="shrink-0 animate-spin text-muted-foreground"
              aria-label="Buscando conteúdo"
            />
          ) : null}
          {/* A lupa publica o termo na hora (fora do debounce): com rascunho
              pendente ela busca na hora; atualizada, abre o item ativo. */}
          <Button
            variant="ghost"
            size="icon"
            aria-label="Buscar agora ou abrir o resultado selecionado"
            onClick={dialog.submit}
          >
            <CornerDownLeft size={16} />
          </Button>
        </div>
        <div role="status" aria-live="polite" className="px-3 py-1.5 text-xs text-muted-foreground">
          {dialog.status}
        </div>
        <SearchResults
          items={dialog.items}
          activeIndex={dialog.activeIndex}
          setActiveIndex={dialog.setActiveIndex}
          activate={dialog.activate}
          listRef={dialog.listRef}
        />
      </DialogContent>
    </Dialog>
  );
}
