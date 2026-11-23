import { useSyncExternalStore } from 'react';

/**
 * Preferência do IMPORT DE TEXTO: pular linhas cujo value é 100% igual ao
 * texto atual do ZTR ou ao original/pristine.
 *
 * Fica no localStorage (como tema/layout), não no ff13.config.json: é uma
 * opção de UI que o backend recebe no `TextImportOptions` de cada import. O
 * default é DESLIGADO.
 *
 * O import de BINÁRIO pronto ignora esta opção; as chaves continuam sendo
 * validadas no caminho binário.
 */
const STORAGE_KEY = 'ff13.skipIdenticalText';
const CHANGE_EVENT = 'ff13-import-preferences';

export function getSkipIdenticalText(): boolean {
  try {
    return globalThis.localStorage?.getItem(STORAGE_KEY) === '1';
  } catch {
    return false;
  }
}

export function setSkipIdenticalText(enabled: boolean): void {
  try {
    globalThis.localStorage?.setItem(STORAGE_KEY, enabled ? '1' : '0');
  } catch {
    // localStorage indisponível: a preferência só não persiste.
  }
  try {
    globalThis.dispatchEvent?.(new Event(CHANGE_EVENT));
  } catch {
    // sem Event/dispatch (ambiente de teste antigo): ignora.
  }
}

function subscribe(onChange: () => void): () => void {
  const onStorage = (event: StorageEvent): void => {
    if (event.key === STORAGE_KEY) onChange();
  };
  globalThis.addEventListener?.(CHANGE_EVENT, onChange);
  globalThis.addEventListener?.('storage', onStorage);
  return () => {
    globalThis.removeEventListener?.(CHANGE_EVENT, onChange);
    globalThis.removeEventListener?.('storage', onStorage);
  };
}

/** Hook reativo para a UI de Configurações. */
export function useSkipIdenticalText(): boolean {
  return useSyncExternalStore(subscribe, getSkipIdenticalText, () => false);
}
