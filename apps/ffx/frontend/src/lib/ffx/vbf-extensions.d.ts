// Extensões de tipo do navegador de containers .vbf do FFX.
//
// O pacote compartilhado é agnóstico de jogo: estes campos existem só no
// build do FFX, onde o navegador de .vbf é montado.

import '@ff-resources/ui/dto';

declare module '@ff-resources/ui/app/content-tree/model' {
  interface SideNode {
    /** true = nó que pertence ao container .vbf. */
    vbf?: boolean;
    /** Caminho absoluto do container — só nas raízes. */
    vbfRoot?: string;
    /** Caminho interno dentro do container ("" = raiz do .vbf). */
    vbfPath?: string;
    /** É macrodic.dcp: os filhos saem de loadVbfMacroChunks (chunk_XX). */
    macro?: boolean;
  }
}

declare module '@ff-resources/ui/app/tree-data' {
  interface EntryRow {
    /**
     * Presente quando a entrada veio do navegador de container (.vbf/PSARC).
     * Somente o container é somente leitura; o Salvar grava em mods/.
     */
    vbf?: { root: string; path: string };
  }
}

declare module '@ff-resources/ui/dto' {
  interface ImageDuplicate {
    /** Caminho da cópia dentro do container .vbf. */
    vbfPath?: string;
  }
}
