import { useSelector } from '@tanstack/react-store';
import { createStore } from '@tanstack/store';
import { useEffect } from 'react';
import { ListLanguages } from '@/bindings/ffxresources/textservice';
import { getSourceLang } from '@/lib/ffx/save-all';

/**
 * Idioma default da exportação: espelho frontend de
 * `common.DefaultLocalization` (backend/common/constants.go) — o mesmo
 * conceito do SOURCE_LANG de edição. Sai SEMPRE nos artefatos (sem
 * checkbox na UI, sempre no topo do picker). Se a constante do backend
 * um dia trocar, este é o único ponto a alinhar: nada aqui escreve 'us'
 * literalmente — o default é a referência da qual os extras são
 * derivados (`available.filter(code !== default)`), então um troca
 * de default automaticamente promove o novo código ao topo e baixa o
 * antigo para a pilha com checkbox.
 */
/** Default atual (source do app); troca quando a config muda e recarrega. */
export function defaultLang(): string {
  return getSourceLang();
}

const LANGS_STORAGE_KEY = 'ffx.export-langs';

/** Chave/valor de idioma (mesmo shape do binding ListLanguages). */
export interface Language {
  code: string;
  name: string;
}

interface LangsSnapshot {
  revision: number;
  /** Idiomas do backend (ordem do backend); vazio antes da hidratação. */
  available: readonly Language[];
  /** Códigos dos extras marcados para exportação. */
  checked: ReadonlySet<string>;
  /** Idioma fonte/default da config (sempre o primeiro no artefato). */
  defaultLang: string;
  /** false antes da hidratação (ListLanguages + storage). */
  loaded: boolean;
}

/**
 * Store reativo da seleção de idiomas (mesmo padrão do export-selection):
 * snapshot imutável {revision, available, checked, loaded}, dados de
 * trabalho imperativos no singleton.
 */
const langStore = createStore<LangsSnapshot>({
  revision: 0,
  available: [],
  checked: new Set<string>(),
  defaultLang: 'us',
  loaded: false,
});

/**
 * Seleção de idiomas para TODAS as exportações do frontend (Exportar do
 * topo, exportar da árvore, VBF). O array passado ao backend é
 * `[default, ...extras marcados]`; `[]` (pré-hidratação/falha de binding)
 * mantém o contrato do backend: vazilo = TODOS os idiomas.
 */
class ExportLangsStore {
  private available: Language[] = [];
  private readonly checked = new Set<string>();
  private default = 'us';
  private loaded = false;
  private hydrating = false;

  getSnapshot(): LangsSnapshot {
    return langStore.state;
  }

  /**
   * Atualiza o source/default a partir da config do app. A seleção de extras
   * é recalculada: o novo source sai do conjunto de checkboxes e o antigo
   * volta como extra (se ainda existir no catálogo).
   */
  setDefaultLang(lang: string): void {
    const next = (lang ?? '').trim().toLowerCase();
    if (!next || next === this.default) return;
    this.default = next;
    if (this.available.length > 0) {
      this.applyAvailable(this.available);
      return;
    }
    this.notify();
  }

  private notify(): void {
    langStore.setState((prev) => ({
      revision: prev.revision + 1,
      available: [...this.available],
      checked: new Set(this.checked),
      defaultLang: this.default,
      loaded: this.loaded,
    }));
  }

  /**
   * Idempotente (remount da aba): busca os idiomas via binding e aplica o
   * storage. Se o binding falhar (dev no browser, runtime Wails ausente),
   * `loaded` fica false e `langsOf()` devolve `[]` = todos — o
   * comportamento de antes do seletor.
   */
  async hydrate(): Promise<void> {
    if (this.hydrating || this.loaded) return;
    this.hydrating = true;
    this.default = getSourceLang();
    try {
      const langs = await ListLanguages();
      this.applyAvailable(langs ?? []);
    } catch {
      // sem runtime Wails — segue com o fallback "todos os idiomas"
    } finally {
      this.hydrating = false;
    }
  }

  private applyAvailable(langs: Language[]): void {
    this.available = langs;
    const extras = new Set(langs.map((l) => l.code).filter((code) => code !== this.default));
    // Sem storage (ou inválido) = TODOS marcados (comportamento atual);
    // com storage = só os códigos ainda válidos — o código que virou
    // default e códigos desconhecidos caem fora em silêncio.
    let stored: string[] | null = null;
    try {
      const raw = localStorage.getItem(LANGS_STORAGE_KEY);
      const parsed: unknown = raw === null ? null : JSON.parse(raw);
      if (Array.isArray(parsed)) {
        stored = parsed.filter((c): c is string => typeof c === 'string');
      }
    } catch {
      stored = null;
    }
    this.checked.clear();
    for (const code of stored === null ? extras : stored) {
      if (extras.has(code)) this.checked.add(code);
    }
    this.loaded = true;
    this.notify();
  }

  /** Marca/desmarca um extra e persiste a lista completa no storage. */
  toggle(code: string): void {
    if (code === this.default) return; // default não tem marcação
    if (!this.available.some((l) => l.code === code)) return;
    if (this.checked.has(code)) {
      this.checked.delete(code);
    } else {
      this.checked.add(code);
    }
    try {
      localStorage.setItem(LANGS_STORAGE_KEY, JSON.stringify([...this.checked].sort()));
    } catch {
      // localStorage indisponível — segue só em memória
    }
    this.notify();
  }

  /**
   * Array de idiomas para o backend: o default PRIMEIRO (sempre, por
   * construção — independente do storage) e depois os extras marcados na
   * ordem do backend. Pré-hidratação/falha = `[]` = todos os idiomas.
   */
  langsOf(): string[] {
    if (!this.loaded) return [];
    return [
      this.default,
      ...this.available
        .map((l) => l.code)
        .filter((code) => code !== this.default && this.checked.has(code)),
    ];
  }
}

export const exportLangs = new ExportLangsStore();

/** Snapshot reativo (rerender ao marcar/desmarcar). Hydration-safe. */
export function useExportLangs(): LangsSnapshot {
  const snapshot = useSelector(langStore);

  // Mesmo padrão do useExportSelection: localStorage/binding só no
  // cliente; hydrate cedo-retorna quando já hidratado (remount da aba).
  useEffect(() => {
    void exportLangs.hydrate();
  }, []);

  return snapshot;
}

