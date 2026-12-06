import type { FindRange } from '../editor/find-in-text';
import type { GameTextMark } from '../editor/game-text-parser';

/** Ocorrência da busca local dentro de uma row do arquivo aberto. */
export interface EntryFindMatch {
  rowKey: string;
  range: FindRange;
}

/** O que a barra de busca e a tabela consomem do find da aba. */
export interface EntryFind {
  open: boolean;
  query: string;
  replaceText: string;
  showReplace: boolean;
  matchCase: boolean;
  wholeWord: boolean;
  /** Matches na ordem das rows (e, dentro da row, do texto). */
  matches: EntryFindMatch[];
  /** Destaque por linha (o ativo leva current=find-current). */
  matchesByRow: Map<string, GameTextMark[]>;
  /** Match ativo (null = nenhum). */
  activeMatch: EntryFindMatch | null;
  activeIndex: number;
  hasQuery: boolean;
  // ações de estado
  openFind: () => void;
  closeFind: () => void;
  setQuery: (query: string) => void;
  setReplaceText: (text: string) => void;
  toggleReplace: () => void;
  toggleMatchCase: () => void;
  toggleWholeWord: () => void;
  // navegação
  next: () => void;
  prev: () => void;
  // substituição
  replaceCurrent: () => void;
  replaceAll: () => Promise<void>;
}
