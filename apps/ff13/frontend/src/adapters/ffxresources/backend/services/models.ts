// Tipos dos SERVIÇOS do backend (o FF13 usa os mesmos do FFX: a busca de
// texto e a poda de linhas órfãs são as mesmas estruturas).
//
// O FF13 ainda não expõe busca/prune no Go — os tipos ficam aqui para a UI
// compartilhada compilar.

/** Uma linha casada pela busca. */
export interface TextSearchMatch {
  index: number;
  name?: string;
  data: boolean;
  mods: boolean;
  snippetBefore?: string;
  snippetHit?: string;
  snippetAfter?: string;
}

/** Resultado da busca em UM arquivo. */
export interface TextSearchResult {
  kind: string;
  id: string;
  rows: TextSearchMatch[];
  /** Id do nó alvo na árvore (vazio = leaf:<kind>:<id>). */
  leaf?: string;
  /** Rótulo exibido quando o id não é amigável (caminho do filelist). */
  label?: string;
  /** Resultado do inventário do filelist (pode não ter rows). */
  filelist?: boolean;
  /** Root/path para revelar o arquivo na árvore do filelist. */
  filelistRoot?: string;
  filelistPath?: string;
}
