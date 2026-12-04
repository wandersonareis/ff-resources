import { RefreshCw } from 'lucide-react';
import { SearchControl } from '@/components/entry-view/content-tree/search-control';
import { Button } from '@/components/ui/button';

export function TreeHeader({
  loading,
  onReload,
  onOpenSearch,
}: {
  loading: boolean;
  onReload: () => void;
  onOpenSearch: () => void;
}) {
  return (
    <>
      <div className="flex items-center justify-between font-semibold px-2">
        <span className="text-primary text-lg font-malva-medium">Conteúdo</span>
        <Button
          variant="ghost"
          size="icon"
          disabled={loading}
          onClick={onReload}
          aria-label="Recarregar"
        >
          <RefreshCw size={20} className={loading ? 'animate-spin' : undefined} />
        </Button>
      </div>
      <SearchControl onOpen={onOpenSearch} />
    </>
  );
}
