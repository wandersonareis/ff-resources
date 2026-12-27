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

/* ---- export multi-escopo (espelha export.MultiExport* do Go) ---- */

/**
 * Seleção do export multi-escopo. Campos vazios = todos os disponíveis:
 * `parts` vazio = part1..part3; `platforms` vazio = as configuradas;
 * `audio_langs` vazio = todos os áudios de cada part.
 *
 * Sempre gera um artefato por kind com todas as versões/plataformas/áudios
 * selecionados fundidos; `audio_langs` é semântico ("en"/"ja"), nunca a sigla
 * interna da part. `languages` filtra os idiomas de localização (vazio =
 * todos); `disable_dedupe` desliga o dedupe de conteúdo (default ligado).
 */
export interface MultiExportRequest {
  parts?: string[];
  platforms?: string[];
  audio_langs?: string[];
  languages?: string[];
  disable_dedupe?: boolean;
  /** json (default) | strings | csv | xlsx | po. */
  format?: string;
}

/** Desfecho de UMA combinação part×plataforma×variante. */
export interface MultiExportScope {
  part: string;
  platform: string;
  variant?: string;
  file?: string;
  rows?: number;
  common?: number;
  specific?: number;
  content_only?: number;
  divergences?: number;
  skipped?: number;
  /** Motivo do escopo pulado (sem unidades etc.). */
  reason?: string;
  error?: string;
}

/** Resumo do export multi-escopo (por escopo + total). */
export interface MultiExportResult {
  files: string[];
  scopes: MultiExportScope[];
  rows: number;
  common: number;
  specific: number;
  content_only: number;
  divergences: number;
  skipped: number;
  warnings: string[];
}

/** Disponibilidade de uma plataforma para o export multi (chips). */
export interface MultiExportPlatformStatus {
  platform: string;
  available: boolean;
  reason?: string;
}
