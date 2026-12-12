import type { PrunedRowView } from '../api/appTypes';
import { getCurrentApi } from '../api/registry';
import type { EntryKind } from './display-names';
import { editDraft } from './edit-draft';
import { sendErrorNotification } from './error-handler';
import { askPruneConfirm } from './prune-confirm-store';
import { loggedToast as toast } from './toast-logged';

// A chave de versão é o id do app (string): o pacote é agnóstico de jogo.
type GameVersionId = string;

/**
 * Idioma editável do app (source). O FFX mantém o default histórico "us";
 * o FF13 troca para o source da config no boot e em cada AppConfigChanged.
 * A binding é viva (ESM): quem importa `SOURCE_LANG` vê o valor novo, mas
 * componentes React precisam de um reload — a troca de source invalida a
 * aba e recarrega.
 */
export let SOURCE_LANG = 'us';

/** Define o source global (vindo da config do app). */
export function setSourceLang(lang: string): void {
  const next = (lang ?? '').trim().toLowerCase();
  if (next) SOURCE_LANG = next;
}

/** Leitura do source atual (para funções fora de componente). */
export function getSourceLang(): string {
  return SOURCE_LANG;
}

let afterSaveHook: (() => void) | null = null;

/** Hook pós-save do app (ex.: invalidar caches de fonte). */
export function setAfterSaveHook(fn: (() => void) | null): void {
  afterSaveHook = fn;
}

/**
 * Linhas que o save vai EXCLUIR por não existirem no original (ponteiro
 * errado no binário traduzido etc.). O dicionário reconstrói o arquivo
 * inteiro, então a prévia vem do backend; nos demais kinds o save só toca as
 * entradas sujas e o próprio rascunho sabe quais linhas são órfãs.
 *
 * Esta versão coleta de TODOS os estados abertos (não apenas sujos), porque
 * linhas órfãs existentes no mods/ precisam ser listadas mesmo sem edições.
 *
 * Retorna apenas órfãs NÃO deletadas pelo usuário na tabela — as já deletadas
 * não geram aviso, apenas são removidas do binário ao salvar.
 */
async function collectPruneRowsNonDeleted(): Promise<PrunedRowView[]> {
  const api = getCurrentApi();
  const out: PrunedRowView[] = [];
  const seen = new Set<string>();
  const add = (rows: PrunedRowView[]) => {
    for (const row of rows) {
      const key = `${row.file}|${row.block ?? ''}|${row.index}|${row.name}`;
      if (seen.has(key)) continue;
      seen.add(key);
      out.push(row);
    }
  };

  for (const version of editDraft.allVersions()) {
    for (const kind of editDraft.allKindsForVersion(version)) {
      if (kind === 'macro') {
        add(await api.previewSavePrune(kind, version));
        continue;
      }
      add(editDraft.nonDeletedOrphanRows(version, kind as EntryKind));
    }
  }
  return out;
}

export async function saveAllDrafts(
  isSaving: () => boolean,
  setSaving: (value: boolean) => void,
): Promise<boolean> {
  // Poda do save: coleta órfãs de TODAS as entradas abertas (não apenas as
  // sujas), porque linhas órfãs existentes no mods/ precisam ser removidas
  // mesmo quando o usuário não editou nenhuma célula. Cancelar aborta o
  // save inteiro — nada é gravado.
  //
  // Órfãs já deletadas pelo usuário na tabela não abrem o modal: são
  // removidas diretamente do binário ao salvar. O modal só aparece para
  // órfãs que ainda não foram deletadas.
  const pruned = await collectPruneRowsNonDeleted();
  if (pruned.length > 0) {
    const proceed = await askPruneConfirm(pruned);
    if (!proceed) return false;
    // Marca as órfãs confirmadas como deletadas para o save as remover do
    // binário. Isso torna a entrada dirty e o buildCollection as filtra do
    // payload. Órfãs já deletadas na tabela já estão sujas (deleteRow →
    // touch(key, true)) e não entram neste modal.
    for (const version of editDraft.allVersions()) {
      for (const kind of editDraft.allKindsForVersion(version)) {
        editDraft.deleteAllOrphanRows(version, kind as EntryKind);
      }
    }
  }

  if (!editDraft.getSnapshot().hasDirty || isSaving()) return false;
  // Gate de tags protegidas: restaura o que sumiu e aborta se ainda houver
  // valor perdido ou `{…` aberto — o texto não vai ao binário quebrado.
  const report = editDraft.restoreProtectedTags();
  if (report.restored > 0) {
    toast(`Tags protegidas restauradas em ${report.restored} célula(s).`, { duration: 4000 });
  }
  if (report.unresolved > 0 || report.unclosed > 0) {
    const parts: string[] = [];
    if (report.unresolved > 0) {
      parts.push(`${report.unresolved} célula(s) sem tag protegida obrigatória`);
    }
    if (report.unclosed > 0) {
      parts.push(`${report.unclosed} célula(s) com tag aberta ({…)`);
    }
    toast.error(
      `Salvamento bloqueado: ${parts.join(' e ')}. Abra a linha e use Restaurar/Corrigir.`,
      { duration: 8000 },
    );
    return false;
  }

  const api = getCurrentApi();
  setSaving(true);
  try {
    for (const [version, byKind] of editDraft.dirtyBatches()) {
      for (const kind of byKind.keys()) {
        const collection = editDraft.buildCollection(version as GameVersionId, kind as EntryKind);
        if (Object.keys(collection).length === 0) continue;
        await api.applyCollection(kind, collection as never, version);
      }
    }
    // Fontes extras (ex.: container do FFX): mesmo motor, escopo próprio.
    for (const [version, byRoot] of editDraft.dirtySourceBatches()) {
      for (const [root, byKind] of byRoot) {
        for (const kind of byKind.keys()) {
          const collection = editDraft.buildSourceCollection(
            version as GameVersionId,
            kind as EntryKind,
            root,
          );
          if (Object.keys(collection).length === 0) continue;
          await api.applySourceCollection?.(root, kind, version, collection as never);
        }
      }
    }
    editDraft.markSaved();
    afterSaveHook?.();
    toast('Alterações salvas no jogo.', { duration: 3000 });
    return true;
  } catch (error) {
    sendErrorNotification(error);
    return false;
  } finally {
    setSaving(false);
  }
}

