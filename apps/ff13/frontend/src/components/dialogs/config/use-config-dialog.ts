import { useEffect, useRef, useState } from 'react';
import { HasUnsavedEdits } from '@/adapters/ffxresources/app';
import {
  type GameRootValidation,
  ResolveEnableModsChange,
  SelectGameExeForPart,
  SetPlatform,
  ValidateGameRoot,
} from '@/adapters/ffxresources/configservice';
import {
  DetectAndApplyGameRoot,
  EnsureGameRootResolved,
} from '@/adapters/ffxresources/gameinstall';
import type { ModsGuardDecision } from '@/components/dialogs/mods-toggle-guard-dialog';
import { commitEnableMods, useAppConfig } from '@/lib/ffx/config-store';
import { editDraft } from '@/lib/ffx/edit-draft';
import { setSkipIdenticalText, useSkipIdenticalText } from '@/lib/ffx/import-preferences';
import {
  languageLabel,
  languageOptionLabel,
  SOURCE_LANGUAGE_CODES,
} from '@/lib/ffx/language-labels';
import { loggedToast as toast } from '@/lib/ffx/toast-logged';
import {
  invalidateLocalConfig,
  type LocalConfigSnapshot,
  loadLocalConfig,
  localRoot,
  reloadLocalConfig,
} from '@/lib/parts/local-config';
import {
  applyPlatform,
  ensurePlatformLoaded,
  usePlatform as usePlatformStore,
} from '@/lib/parts/platform-store';
import { notify, partLabel } from './config-labels';

/**
 * Estado, efeitos e handlers do painel de Configurações (modal e janela filha
 * usam o mesmo hook). A UI fica nos componentes de seção.
 */
export function useConfigDialog() {
  const config = useAppConfig();
  const skipIdenticalText = useSkipIdenticalText();

  // Catálogo de source do FRONTEND: o backend só valida a sigla. A lista é
  // estática para o menu abrir mesmo sem binding e para o i18n trocar só o
  // rótulo.
  const sourceLabel = languageOptionLabel(config.defaultLanguage);
  const sourceLanguages = [...SOURCE_LANGUAGE_CODES].sort((a, b) =>
    languageLabel(a).localeCompare(languageLabel(b), 'pt-BR'),
  );

  // Target é texto livre de 2 letras; o commit acontece no blur para não
  // regravar a config a cada tecla.
  const [targetDraft, setTargetDraft] = useState(config.targetLanguage);
  useEffect(() => {
    setTargetDraft(config.targetLanguage);
  }, [config.targetLanguage]);

  // Config local (ff13.config.json): raiz de instalação da aba ativa. A
  // leitura vem do backend; o botão de executável grava a raiz da part.
  // A plataforma PERSISTIDA é carregada no store ANTES dos botões
  // renderizarem (o store nasce em win32 e a janela filha /w/#config não passa
  // pelo AppShell): sem isso os botões mostrariam Steam com x360 no config. O
  // ensure deduplica a leitura com a do AppShell e mantém o default como
  // fallback quando a config não pode ser lida.
  const [local, setLocal] = useState<LocalConfigSnapshot | null>(null);
  const [platformReady, setPlatformReady] = useState(false);
  useEffect(() => {
    let alive = true;
    void ensurePlatformLoaded()
      .then(() => loadLocalConfig())
      .then((cfg) => {
        if (alive) setLocal(cfg);
      })
      .catch(() => {
        /* config ausente: o campo fica vazio */
      })
      .finally(() => {
        if (alive) setPlatformReady(true);
      });
    return () => {
      alive = false;
    };
  }, []);
  const part = config.gameVersion;
  // A plataforma ativa vem do store (fonte única): os botões, o chip e a árvore
  // leem o mesmo valor, então não há divergência entre telas.
  const platform = usePlatformStore();
  const installedRoot = localRoot(local, part, platform);

  // Validação da instalação da part ativa. O caminho NÃO é obrigatório: vazio
  // devolve configured=false (nada a validar, nada vermelho). Quando existe,
  // o backend confere o par de texto em sys (filelist + white bin) e o campo
  // fica vermelho se a pasta não servir. Roda ao abrir (mount do conteúdo) e
  // a cada troca de part/raiz.
  const [validation, setValidation] = useState<GameRootValidation | null>(null);
  // Assinatura da última falha notificada: um re-render não repete o toast.
  const lastNotified = useRef('');
  // Depois de escolher o exe a raiz pode ser a mesma; o nonce força revalidar
  // (o usuário pode ter corrigido a instalação e escolhido de novo).
  const [validationNonce, setValidationNonce] = useState(0);

  useEffect(() => {
    // Sem part não há o que resolver. Com part, a resolução roda mesmo quando
    // a raiz está vazia: vazio sempre tenta detectar, e a UI só mostra o
    // resultado depois que a config local foi relida.
    if (!part) {
      setValidation(null);
      return;
    }
    const attempt = `${part}|${platform}|${installedRoot}|${validationNonce}`;
    let alive = true;
    // A validação espera a resolução da part: a detecção automática pode
    // estar em andamento e o painel não deve mostrar um estado transitório.
    void EnsureGameRootResolved(part)
      .then(() => reloadLocalConfig())
      .then((next) => {
        if (!alive) return null;
        if (localRoot(next, part, next.platform) !== installedRoot) setLocal(next);
        return ValidateGameRoot(part);
      })
      .then((result) => {
        if (!alive || !result) return;
        setValidation(result);
        if (!result.configured || result.ok) return;
        if (lastNotified.current === attempt) return;
        lastNotified.current = attempt;
        toast.error(
          `Instalação inválida (${partLabel(result.part)}): ${
            result.errors?.[0] ?? 'verifique a pasta do jogo.'
          }`,
          { duration: 6000 },
        );
      })
      .catch(() => {
        if (alive) setValidation(null);
      });
    return () => {
      alive = false;
    };
  }, [part, platform, installedRoot, validationNonce]);

  const hasValidationError = Boolean(validation?.configured && !validation.ok);

  /** Seletor nativo do executável: a pasta do exe vira a raiz da part ativa. */
  const onPickExe = async (): Promise<void> => {
    try {
      const selected = await SelectGameExeForPart(part);
      if (!selected) return; // cancelado
      setLocal(await reloadLocalConfig());
      setValidationNonce((n) => n + 1);
    } catch (error) {
      notify(error);
    }
  };

  /**
   * Detecção manual: aplica um caminho válido da Steam. O resultado é neutro
   * (não é erro de input); o campo segue sendo a única fonte de erro.
   */
  const onDetect = async (): Promise<void> => {
    try {
      const status = await DetectAndApplyGameRoot(part);
      setLocal(await reloadLocalConfig());
      setValidationNonce((n) => n + 1);
      toast(
        status.ok
          ? `Instalação detectada: ${status.root}`
          : 'Nenhuma instalação válida do jogo encontrada.',
        { duration: 4000 },
      );
    } catch {
      toast('Não foi possível detectar a instalação.', { duration: 4000 });
    }
  };

  /** Troca a plataforma ativa (Steam/PS3/Xbox 360) e recarrega a raiz. */
  const onPlatformChange = async (next: string): Promise<void> => {
    if (!next || next === platform) return;
    try {
      await SetPlatform(next);
      invalidateLocalConfig();
      setLocal(await loadLocalConfig());
      setValidationNonce((n) => n + 1);
      // O store avisa todo mundo (chip,根部, aba): a plataforma é dimensão de
      // dados, então quem depende reage sem refetch.
      applyPlatform(next);
      toast(
        `Plataforma: ${next === 'ps3' ? 'PlayStation 3' : next === 'x360' ? 'Xbox 360' : 'Steam'}`,
        { duration: 3500 },
      );
    } catch (error) {
      notify(error);
    }
  };

  // Toggle de mods pendente na guarda de edições não salvas: o valor que o
  // usuário quer aplicar, null = guarda fechada. Enquanto a guarda decide,
  // NADA é commitado — o checkbox segue exibindo o estado do store (o
  // antigo), e o cancelamento o devolve intacto, sem tocar rascunhos.
  const [pendingMods, setPendingMods] = useState<boolean | null>(null);

  /**
   * Alternar o checkbox de mods (#EnableMods). Sem edições não salvas
   * aplica direto (commit otimista + eco; o eco dispara o coldReload das
   * abas). Com rascunho sujo, abre a guarda: aplicar o toggle recarrega
   * todo o conteúdo e a decisão de salvar/descartar é do usuário.
   *
   * O critério de "sujo" é o MESMO boolean que habilita o botão Salvar
   * da tabela (editDraft) — leitura local e exata na janela principal.
   * A janela FILHA de config (desktop) tem outro editDraft (vazio): lá
   * vale a flag do backend (HasUnsavedEdits), espelho da mesma fonte
   * mantido pelo GameVersionTab via SetUnsavedEdits.
   */
  const onToggleMods = async (next: boolean): Promise<void> => {
    if (next === config.enableMods) return;
    let dirty = editDraft.getSnapshot().hasDirty;
    if (!dirty) {
      dirty = await HasUnsavedEdits().catch(() => false);
    }
    if (!dirty) {
      void commitEnableMods(next);
      return;
    }
    setPendingMods(next);
  };

  /**
   * Decisão da guarda (Salvar/Descartar): viaja pelo evento
   * EnableModsChange e a janela PRINCIPAL — dona dos rascunhos — executa
   * (save/discard + apply). Se o salvar falhar lá, o toggle não é
   * aplicado e o checkbox permanece no estado antigo.
   */
  const resolveModsGuard = (decision: ModsGuardDecision): void => {
    const next = pendingMods;
    setPendingMods(null);
    if (next === null) return;
    void ResolveEnableModsChange(next, decision).catch(notify);
  };

  return {
    config,
    skipIdenticalText,
    setSkipIdenticalText,
    sourceLabel,
    sourceLanguages,
    targetDraft,
    setTargetDraft,
    part,
    platform,
    platformReady,
    installedRoot,
    validation,
    hasValidationError,
    pendingMods,
    setPendingMods,
    onPickExe,
    onDetect,
    onPlatformChange,
    onToggleMods,
    resolveModsGuard,
  };
}
