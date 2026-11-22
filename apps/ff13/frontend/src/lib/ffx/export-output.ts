import type * as dto from '@ff-resources/ui/dto';
import { useSelector } from '@tanstack/react-store';
import { createStore } from '@tanstack/store';

/**
 * Saída do export do FILELIST: um único checkbox "Converter".
 *
 *   convert = true  → converte para texto/imagem (mods/)
 *   convert = false → extrai o binário real do white bin (data/)
 *
 * Só o filelist tem as duas saídas. Export pelo header ou por um nó de
 * /data é sempre conversão: aqueles caminhos NÃO leem esta store.
 *
 * O estado é de sessão; o diálogo do filelist volta a `true` ao abrir para
 * não extrair em data/ por engano.
 */
export interface ExportOutputSnapshot {
  convert: boolean;
}

const store = createStore<ExportOutputSnapshot>({ convert: true });

class ExportOutputStore {
  getSnapshot(): ExportOutputSnapshot {
    return store.state;
  }

  set(next: Partial<ExportOutputSnapshot>): void {
    store.setState((prev) => ({ ...prev, ...next }));
  }

  convertOf(): boolean {
    return store.state.convert;
  }

  setConvert(convert: boolean): void {
    store.setState(() => ({ convert }));
  }
}

export const exportOutput = new ExportOutputStore();

/** Snapshot reativo (rerender ao marcar/desmarcar). */
export function useExportOutput(): ExportOutputSnapshot {
  return useSelector(store);
}

/** Opções do backend para o filelist: marcado converte, desmarcado extrai. */
export function exportOptionsOf(convert: boolean): dto.ExportOptions {
  return convert
    ? { decode: true, extract: false }
    : { decode: false, extract: true, overwrite: true };
}
