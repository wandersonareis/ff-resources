'use client';

import { Check, ChevronDown, FolderOpen } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import { HasUnsavedEdits } from '@/bindings/ffxresources/app';
import {
  type GameRootValidation,
  ResolveEnableModsChange,
  SelectGameExeForPart,
  ValidateGameRoot,
} from '@/bindings/ffxresources/configservice';
import {
  type ModsGuardDecision,
  ModsToggleGuardDialog,
} from '@/components/dialogs/mods-toggle-guard-dialog';
import { OptionHelp } from '@/components/dialogs/option-help';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
  commitDefaultLanguage,
  commitEnableMods,
  commitTargetLanguage,
  useAppConfig,
} from '@/lib/ffx/config-store';
import { editDraft } from '@/lib/ffx/edit-draft';
import { isDesktop } from '@/lib/ffx/env';
import { GAME_VERSIONS } from '@/lib/ffx/game-version';
import { setSkipIdenticalText, useSkipIdenticalText } from '@/lib/ffx/import-preferences';
import {
  languageLabel,
  languageOptionLabel,
  SOURCE_LANGUAGE_CODES,
} from '@/lib/ffx/language-labels';
import { loggedToast as toast } from '@/lib/ffx/toast-logged';
import {
  type LocalConfigSnapshot,
  loadLocalConfig,
  localRoot,
  reloadLocalConfig,
} from '@/lib/parts/local-config';

export function ConfigDialog({
  open,
  onOpenChange,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-160">
        {/* Header fica AQUI (radix DialogTitle exige o root Dialog); na
            janela filha o mesmo papel é do titlebar do WindowChrome. */}
        <DialogHeader>
          <DialogTitle>Configurações</DialogTitle>
          <DialogDescription className="sr-only">Preferências do app</DialogDescription>
        </DialogHeader>
        <ConfigDialogContent />
      </DialogContent>
    </Dialog>
  );
}

/**
 * Corpo do diálogo — compartilhado pelo modal (browser/server mode) e
 * pela janela filha /w/#config: mesma leitura e mesmo toggle.
 *
 * A instalação vem do ff13.config.json em DISCO (uma raiz por part): o botão
 * de executável escolhe o .exe da aba ativa e o backend grava a pasta dele
 * como raiz. A única preferência do app é o toggle de mods.
 *
 * O toggle de mods com rascunho sujo passa pela guarda
 * (ModsToggleGuardDialog) antes de aplicar: o toggle recarrega todo o
 * conteúdo, então salvar/descartar é decisão explícita do usuário.
 */
export function ConfigDialogContent() {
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
  const [local, setLocal] = useState<LocalConfigSnapshot | null>(null);
  useEffect(() => {
    let alive = true;
    void loadLocalConfig()
      .then((cfg) => {
        if (alive) setLocal(cfg);
      })
      .catch(() => {
        /* config ausente: o campo fica vazio */
      });
    return () => {
      alive = false;
    };
  }, []);
  const part = config.gameVersion;
  const installedRoot = localRoot(local, part);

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
    // Sem part/raiz não há instalação configurada: vazio é válido (e evita
    // chamar o backend antes de a config local chegar).
    if (!part || !installedRoot) {
      setValidation(null);
      return;
    }
    const attempt = `${part}|${installedRoot}|${validationNonce}`;
    let alive = true;
    void ValidateGameRoot(part)
      .then((result) => {
        if (!alive) return;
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
  }, [part, installedRoot, validationNonce]);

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

  return (
    <>
      <div className="flex flex-col gap-3 pt-2 min-w-0">
        <div className="grid gap-1.5">
          <Label htmlFor="InstalledGameRoot">Instalação do jogo (config local)</Label>
          <div className="flex items-center gap-2">
            <Input
              id="InstalledGameRoot"
              readOnly
              value={installedRoot}
              placeholder="Não configurada"
              aria-invalid={hasValidationError}
            />
            {isDesktop() ? (
              <Button
                type="button"
                variant="ghost"
                size="icon"
                className="shrink-0"
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => void onPickExe()}
                disabled={!part}
                aria-label="Selecionar o executável do jogo"
                title="Procurar executável"
              >
                <FolderOpen size={20} />
              </Button>
            ) : null}
          </div>
          {hasValidationError ? (
            <ul className="grid gap-0.5 text-xs text-destructive" aria-live="polite">
              {(validation?.errors ?? []).map((error) => (
                <li key={error}>{error}</li>
              ))}
            </ul>
          ) : null}
        </div>
      </div>

      <div className="grid grid-cols-2 gap-3 border-t pt-3">
        <div className="grid gap-1.5">
          <div className="flex items-center gap-1">
            <Label htmlFor="DefaultLanguage">Idioma fonte (source)</Label>
            <OptionHelp label="Ajuda: idioma fonte">
              <p>
                Define qual arquivo é o texto original/editável e qual idioma é exigido nas imagens
                com sufixo. Unidades sem esse idioma são ignoradas no{' '}
                <code className="mx-1">/data</code>.
              </p>
            </OptionHelp>
          </div>
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button
                id="DefaultLanguage"
                type="button"
                variant="outline"
                className="h-9 w-full justify-between px-2 font-normal"
              >
                <span className="truncate">{sourceLabel}</span>
                <ChevronDown size={14} />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="start" className="min-w-56">
              <DropdownMenuLabel className="text-muted-foreground">Idiomas</DropdownMenuLabel>
              <DropdownMenuSeparator />
              {sourceLanguages.map((code) => {
                const selected = code === config.defaultLanguage;
                return (
                  <DropdownMenuItem
                    key={code}
                    onSelect={() => void commitDefaultLanguage(code)}
                    className="grid grid-cols-[1fr_1rem_auto] gap-2"
                  >
                    <span className="truncate">{languageLabel(code)}</span>
                    {selected ? (
                      <Check size={14} className="text-primary" aria-label="Selecionado" />
                    ) : (
                      <span aria-hidden="true" />
                    )}
                    <span className="text-xs text-muted-foreground">{code}</span>
                  </DropdownMenuItem>
                );
              })}
            </DropdownMenuContent>
          </DropdownMenu>
        </div>

        <div className="grid gap-1.5">
          <div className="flex items-center gap-1">
            <Label htmlFor="TargetLanguage">Idioma alvo (target)</Label>
            <OptionHelp label="Ajuda: idioma alvo">
              <p>
                Código de 2 letras do slot de tradução nos artefatos. O alias{' '}
                <code className="mx-1">br</code> continua aceitando{' '}
                <code className="mx-1">pt-BR</code> na leitura de arquivos antigos.
              </p>
            </OptionHelp>
          </div>
          <Input
            id="TargetLanguage"
            name="ff13-target-language"
            value={targetDraft}
            maxLength={2}
            placeholder="br"
            autoComplete="off"
            autoCorrect="off"
            autoCapitalize="none"
            spellCheck={false}
            data-lpignore="true"
            data-1p-ignore="true"
            onChange={(event) => setTargetDraft(event.target.value.toLowerCase())}
            onBlur={() => {
              const next = targetDraft.trim().toLowerCase();
              if (next.length === 2 && next !== config.targetLanguage) {
                void commitTargetLanguage(next);
              } else if (next !== config.targetLanguage) {
                setTargetDraft(config.targetLanguage);
              }
            }}
          />
        </div>
      </div>

      <div className="flex items-start gap-2 pt-2">
        <Checkbox
          id="EnableMods"
          checked={config.enableMods}
          onCheckedChange={(v) => void onToggleMods(Boolean(v))}
        />
        <div className="grid gap-1 leading-none">
          <Label htmlFor="EnableMods" className="cursor-pointer">
            Preferir binários traduzidos (mods)
          </Label>
          <p className="text-xs text-muted-foreground">
            Ligado, a tabela mostra a tradução de <code className="mx-1">mods/</code>; desligado,
            mostra o original de <code className="mx-1">data/</code>. O export sempre usa o original
            como fonte e a tradução como destino.
          </p>
        </div>
      </div>

      <div className="flex items-start gap-2 pt-2">
        <Checkbox
          id="SkipIdenticalText"
          checked={skipIdenticalText}
          onCheckedChange={(v) => setSkipIdenticalText(Boolean(v))}
        />
        <div className="grid gap-1 leading-none">
          <Label htmlFor="SkipIdenticalText" className="cursor-pointer">
            Pular linhas idênticas no import de texto
          </Label>
          <p className="text-xs text-muted-foreground">
            Ao importar artefatos de texto, ignora linhas cujo value é igual ao texto atual do ZTR
            ou ao original/pristine. Não se aplica a import de binário pronto; as chaves continuam
            validadas.
          </p>
        </div>
      </div>

      <ModsToggleGuardDialog
        next={pendingMods}
        onDecision={resolveModsGuard}
        onCancel={() => setPendingMods(null)}
      />
    </>
  );
}

/**
 * Erros do seletor nativo: toast com cópia para o log (loggedToast.error
 * já escreve no log do backend via WriteLog — não emitir "Notify", que
 * circularia de volta ao ProgressNotifier).
 */
function notify(error: unknown): void {
  const message = error instanceof Error ? error.message : String(error ?? 'Erro');
  toast.error(message, { duration: 4000 });
}

/** Nome de exibição da part nas mensagens de validação. */
function partLabel(part: string): string {
  return GAME_VERSIONS.find((version) => version.id === part)?.label ?? part;
}
