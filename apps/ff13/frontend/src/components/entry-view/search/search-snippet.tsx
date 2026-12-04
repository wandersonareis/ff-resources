import type * as services from '@/adapters/ffxresources/backend/services/models';
import { formatGameTextSnippetForSearch } from '@/lib/ffx/game-text-format';

/**
 * Snippet formatado com a MESMA conversão da tabela/editor (tags {…} viram
 * cor/itálico/chip); o hit ganha <mark> por dentro das marcas. A remontagem
 * é lossless — o parser sempre vê a janela original.
 */
export function SearchSnippet({ match }: { match: services.TextSearchMatch }) {
  const html = formatGameTextSnippetForSearch({
    before: match.snippetBefore ?? '',
    hit: match.snippetHit ?? '',
    after: match.snippetAfter ?? '',
  });
  if (!html) {
    return <span className="italic opacity-70">(sem texto exibível)</span>;
  }
  // O parser escapa todo texto; <mark> é nosso. Estilos do destaque e dos
  // parágrafos ficam no CONTAINER para o snippet caber numa linha da lista.
  return (
    <span
      className="block min-w-0 truncate [&_mark]:rounded-sm [&_mark]:bg-yellow-200 [&_mark]:px-0.5 [&_p]:inline [&_p]:m-0 [&_p+p]:pl-1 dark:[&_mark]:bg-yellow-500/40"
      // biome-ignore lint/security/noDangerouslySetInnerHtml: HTML montado por formatGameTextSnippetForSearch, que escapa texto e atributos.
      dangerouslySetInnerHTML={{ __html: html }}
    />
  );
}
