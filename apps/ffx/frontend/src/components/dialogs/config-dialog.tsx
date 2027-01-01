'use client';

import { FolderOpen, Search } from 'lucide-react';
import { type ReactNode, useEffect, useRef, useState } from 'react';
import { HasUnsavedEdits } from '@/bindings/ffresources/apps/ffx/backend/service/app';
import {
  ResolveEnableModsChange,
  SelectDirectory,
  SelectGameExeFile,
} from '@/bindings/ffresources/apps/ffx/backend/service/configservice';
import {
  DetectAndApplyGameInstall,
  ValidateGameInstall,
} from '@/bindings/ffresources/apps/ffx/backend/service/gameinstallservice';
import type * as common from '@/bindings/ffresources/internal/families/ffx/profile/common/models';
import {
  type ModsGuardDecision,
  ModsToggleGuardDialog,
} from '@/components/dialogs/mods-toggle-guard-dialog';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
  commitEnableMods,
  commitExportsLocation,
  commitGameExeLocation,
  commitGameLocation,
  commitModsLocation,
  commitPlatform,
  commitTranslateLocation,
  useAppConfig,
} from '@/lib/ffx/config-store';
import { editDraft } from '@/lib/ffx/edit-draft';
import { loggedToast as toast } from '@/lib/ffx/toast-logged';

type FieldKey = 'gameExe' | 'gameFiles' | 'mods' | 'translate' | 'exports';
type DirectoryKey = Extract<FieldKey, 'gameFiles' | 'mods' | 'translate' | 'exports'>;

interface DirectoryField {
  key: DirectoryKey;
  label: string;
  hint: string;
  dialogTitle: string;
  /** Exemplo de caminho (placeholder do input). */
  placeholder: string;
}

/** Commits por campo — actions do store (otimista + eco do backend). */
const COMMIT: Record<DirectoryKey, (path: string) => Promise<void>> = {
  gameFiles: commitGameLocation,
  mods: commitModsLocation,
  translate: commitTranslateLocation,
  exports: commitExportsLocation,
};

const DIRECTORY_FIELDS: DirectoryField[] = [
  {
    key: 'gameFiles',
    label: 'Arquivos originais do jogo',
    hint: 'Padrão: <execução>/data',
    dialogTitle: 'Selecione a pasta dos arquivos originais do jogo',
    placeholder: '',
  },
  {
    key: 'mods',
    label: 'Artefatos de tradução (mods)',
    hint: 'Padrão: <app>/data/mods — ao lado do app, fora da árvore do jogo. Dentro: <plataforma>/{ffx_ps2,ffx_data,ffx-2_data}, translated/ e exports/.',
    dialogTitle: 'Selecione a pasta dos artefatos de tradução',
    placeholder: '<app>/data/mods',
  },
  {
    key: 'translate',
    label: 'Arquivos traduzidos (reimport)',
    hint: 'Padrão: <mods>/translated — as pastas text/ e images/',
    dialogTitle: 'Selecione a pasta dos arquivos traduzidos',
    placeholder: '<mods>/translated',
  },
  {
    key: 'exports',
    label: 'Artefatos de exportação (texto)',
    hint: 'Padrão: <mods>/exports — JSON/.strings/CSV/XLSX/PO e macrodic.',
    dialogTitle: 'Selecione a pasta dos artefatos de exportação',
    placeholder: '<mods>/exports',
  },
];

/**
 * Par LITERAL aceito pelo backend (NormalizeGameExe: FFX.exe/FFX-2.exe,
 * sem curinga) — espelhado aqui só para feedback imediato na digitação;
 * a decisão final é sempre do eco: o backend recusa em silêncio e o
 * store devolve o input ao valor persistido.
 */
const GAME_EXE_NAMES = new Set(['ffx.exe', 'ffx-2.exe']);

/** Nome do arquivo de um caminho (Windows ou POSIX). */
const basename = (p: string): string => p.split(/[\\/]/).pop() ?? '';

interface PsarcStatusConfig {
  platform: string;
  psarcActive: boolean;
  psarcPath: string;
  psarcParts: number;
  psarcEntries: number;
}

/** Texto do estado do overlay PSARC (chaves com if, sem ternário encadeado). */
function psarcStatusText(config: PsarcStatusConfig): string {
  if (config.psarcActive) {
    let parts = '';
    if (config.psarcParts > 1) {
      parts = `, ${config.psarcParts} partes`;
    }
    return `PSARC ativo: ${basename(config.psarcPath)} (${config.psarcEntries} entradas${parts}).`;
  }
  if (config.platform === 'ps4') {
    return 'Nenhum FFX_Data_P*.psarc/FFX-2_Data_P*.psarc na pasta apontada.';
  }
  return 'Nenhum FFX_Data.psarc/FFX-2_Data.psarc na pasta apontada.';
}

function gameFilesPlaceholder(platform: string): string {
  switch (platform) {
    case 'ps3':
      return 'Ex.: D:\\…\\PS3_GAME\\USRDIR';
    case 'ps4':
      return 'Ex.: D:\\…\\Final.Fantasy.X.X-2.HD.Remaster.MULTI.PS4-PRELUDE';
    case 'nsw':
      return '<app>/data/nsw';
    default:
      return '<app>/data/steam';
  }
}

function gameFilesHint(platform: string): string {
  switch (platform) {
    case 'ps3':
      return 'PS3: pasta original do jogo (PS3_GAME/USRDIR).';
    case 'ps4':
      return 'PS4: pasta do dump (eboot.bin + FFX_Data_P1..P13.psarc). O app abre todas as partes como uma árvore; as edições ficam em mods/ps4.';
    case 'nsw':
      return 'Switch: <app>/data/nsw (árvore local). Os .vbf vêm da pasta romfs do dump; a pasta data antiga do app não é usada. O título da pasta do dump (ex.: 0100FE500D0CA000) antes do romfs define o prefixo dos binários em mods; sem título no caminho, o app usa 0100FE500D0CA000/romfs.';
    default:
      return 'Steam: <app>/data/steam (árvore local). O .vbf vem do executável configurado; a pasta data antiga do app não é usada.';
  }
}

/**
 * Aviso da plataforma ATIVA: cada uma tem a sua pasta e os arquivos que a
 * tradução realmente precisa. O texto lista só a plataforma escolhida — nada
 * de um parágrafo único cobrindo as três.
 */
function platformNotice(platform: string): ReactNode {
  switch (platform) {
    case 'ps3':
      return 'PS3: aponte a pasta original do jogo (PS3_GAME/USRDIR) ou a árvore extraída. Para traduzir, o app lê o FFX_Data.psarc (FFX) ou o FFX-2_Data.psarc (FFX-2).';
    case 'ps4':
      return (
        <>
          <strong>PS4</strong>: aponte a pasta do dump (<code>eboot.bin</code> + partes). Para
          traduzir, o app abre as partes <code>FFX_Data_P1..P13.psarc</code> (FFX) ou{' '}
          <code>FFX-2_Data_P1..P8.psarc</code> (FFX-2) como uma árvore.
        </>
      );
    case 'nsw':
      return (
        <>
          <strong>Switch</strong>: aponte a pasta <code>romfs</code> do dump (ex.:{' '}
          <code>…\0100FE500D0CA000\romfs</code>). Para traduzir, o app lê os <code>.vbf</code> de{' '}
          <code>romfs/data</code> (FFX_Data.vbf / FFX2_Data.vbf) — o texto e as texturas NVN vêm do
          container, e o Extrair grava em data/nsw.
        </>
      );
    default:
      return 'Steam: a árvore de texto é <app>/data/steam (local). O executável (FFX.exe/FFX-2.exe) define as raízes .vbf; o texto e as texturas DX11 vêm do container e o Extrair grava em data/steam.';
  }
}

/** Aviso do store de mods no console: edições de texto vão para mods/; imagem por codec. */
function consoleTextNotice(platform: string): string {
  if (platform === 'nsw') {
    return 'Switch: os binários são gravados em mods/nsw/<TITLE_ID>/romfs/… com o MESMO caminho e a MESMA caixa do jogo (ffx_ps2/ffx/master/new_uspc/…). O prefixo <TITLE_ID>/romfs é obrigatório — sem injetar no .vbf, o jogo/emulador só aplica o arquivo solto a partir dele. O título sai da pasta do dump quando ela o traz; sem título no caminho, vale 0100FE500D0CA000. O container .vbf é somente leitura — o app nunca escreve no exefs.';
  }
  const name = platform === 'ps4' ? 'PS4' : 'PS3';
  const codec = platform === 'ps4' ? 'GNM' : 'GCM';
  return `Texto: o editor grava as edições em mods/<plataforma>/ (o container ${name} é somente leitura e não há inserção direta). Para aplicar no jogo, reempacote o conjunto em "Empacotar PSARC". Imagens: continuam por plataforma — o ${name} usa ${codec}.`;
}

/**
 * Diálogo de diretórios: apenas gamefiles e translated (fonte do
 * reimport, <game>/mods/translated por padrão). Extract/reimport são
 * internos do backend e não aparecem aqui.
 *
 * Os valores vêm do store de config (useAppConfig): o backend persiste
 * cada mudança no config.json e re-emite o snapshot completo (evento
 * AppConfigChanged), então o store — e os inputs com ele — refletem a
 * verdade NA HORA, inclusive a escolha do seletor nativo, sem fechar e
 * reabrir o modal.
 *
 * Os inputs são RASCUNHOS livres sobre o store: digitar, colar e apagar
 * só editam o draft local (nunca o backend por tecla); o commit acontece
 * no blur/Enter/seletor. Enquanto o campo tem foco o eco não o
 * sobrescreve — o draft protege o texto em edição.
 */
export function ConfigDialog({
  open,
  onOpenChange,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="flex max-h-[calc(100dvh-2rem)] flex-col gap-3 sm:max-w-160">
        {/* Header fica AQUI (radix DialogTitle exige o root Dialog); na
            janela filha o mesmo papel é do titlebar do WindowChrome. */}
        <DialogHeader>
          <DialogTitle>Configurações</DialogTitle>
          <DialogDescription className="sr-only">Diretórios usados pelo app</DialogDescription>
        </DialogHeader>
        {/* Altura limitada + rolagem: o formulário cresce com os inputs e
            não pode empurrar o header/fechar para fora da tela. */}
        <div className="-mr-1 min-h-0 flex-1 overflow-y-auto pr-1">
          <ConfigDialogContent />
        </div>
      </DialogContent>
    </Dialog>
  );
}

/**
 * Corpo do diálogo — compartilhado pelo modal (browser/server mode) e
 * pela janela filha /w/#config: mesmos drafts, commits e validação.
 * Header é do INVÓLUCRO (modal: DialogHeader; janela: titlebar do
 * WindowChrome) — aqui só o conteúdo.
 *
 * Mudanças commitam NA HORA (blur/Enter/seletor: otimista + eco
 * AppConfigChanged): não existe estado "não salvo", fechar é só navegar —
 * e um rascunho ainda em digitação é descartado ao fechar. EXCEÇÃO: o
 * checkbox de mods — com edições não salvas ele passa pela guarda
 * (ModsToggleGuardDialog) antes de aplicar, porque o toggle recarrega
 * todo o conteúdo e o rascunho sujo pede decisão explícita.
 */
export function ConfigDialogContent() {
  const config = useAppConfig();

  // Validação da instalação configurada. O input é a ÚNICA fonte de erro
  // natural: a troca automática do startup é silenciosa e a detecção manual
  // só mostra um resultado neutro.
  const [installValidation, setInstallValidation] = useState<common.GameInstallValidation | null>(
    null,
  );
  const [detectionNote, setDetectionNote] = useState('');

  useEffect(() => {
    let alive = true;
    const hasPath =
      config.platform === 'steam' ? config.gameExeLocation !== '' : config.gameFilesLocation !== '';
    if (!hasPath) {
      setInstallValidation(null);
      return;
    }
    void ValidateGameInstall()
      .then((result) => {
        if (alive) setInstallValidation(result);
      })
      .catch(() => {
        if (alive) setInstallValidation(null);
      });
    return () => {
      alive = false;
    };
  }, [config.gameExeLocation, config.gameFilesLocation, config.platform]);

  const hasInstallError = Boolean(installValidation?.configured && !installValidation.ok);

  // Draft do campo em edição — só existe a partir da primeira tecla/colar
  // (o valor exibido é o draft quando há um, senão o valor do store).
  const [editing, setEditing] = useState<{ key: FieldKey; text: string } | null>(null);

  // Commits em voo (Enter ainda não resolvido no blur seguinte: o mesmo
  // caminho não é persistido duas vezes).
  const pending = useRef(new Set<FieldKey>());

  // Toggle de mods pendente na guarda de edições não salvas: o valor que o
  // usuário quer aplicar, null = guarda fechada. Enquanto a guarda decide,
  // NADA é commitado — o checkbox segue exibindo o estado do store (o
  // antigo), e o cancelamento o devolve intacto, sem tocar rascunhos nem
  // os inputs de caminho.
  const [pendingMods, setPendingMods] = useState<boolean | null>(null);

  const storeValue: Record<FieldKey, string> = {
    gameExe: config.gameExeLocation,
    gameFiles: config.gameFilesLocation,
    mods: config.modsLocation,
    translate: config.translateLocation,
    exports: config.exportsLocation,
  };

  const shownValue = (key: FieldKey): string =>
    editing?.key === key ? editing.text : storeValue[key];

  const runCommit = (key: FieldKey, promise: Promise<void>): Promise<void> => {
    pending.current.add(key);
    return promise.finally(() => pending.current.delete(key));
  };

  /**
   * Commit de campo: direto para os actions do store (otimista + eco).
   * Regras por campo:
   *  - executável vazio é commit VÁLIDO (limpar a config desliga as
   *    raízes VBF da sidebar); caminho fora de FFX.exe/FFX-2.exe é
   *    recusado com toast e o campo volta ao persistido;
   *  - diretório vazio NÃO comita: no Enter avisa com toast, no blur
   *    reverte em silêncio ao valor do store (apagar/colar seguem
   *    livres durante a edição).
   */
  const commitField = (key: FieldKey, raw: string, viaEnter: boolean): void => {
    const path = (raw ?? '').trim();
    if (key === 'gameExe') {
      if (path !== '' && !GAME_EXE_NAMES.has(basename(path).toLowerCase())) {
        toast.error('Escolha um dos executáveis do jogo: FFX.exe ou FFX-2.exe.', {
          duration: 4000,
        });
        if (viaEnter) setEditing(null); // Enter: reverte ao persistido
        return; // blur reverte sozinho (editing já saiu)
      }
      void runCommit(key, commitGameExeLocation(path));
      return;
    }
    if (path === '') {
      if (viaEnter) {
        toast('Informe um diretório válido.', { duration: 3000 });
        setEditing(null); // reverte o campo vazio ao valor do store
      }
      return;
    }
    if (path === storeValue[key]) return;
    void runCommit(key, COMMIT[key](path));
  };

  const onFieldBlur = (key: FieldKey): void => {
    const draft = editing?.key === key ? editing.text : null;
    if (draft === null) return; // nunca foi editado: nada a commitar
    setEditing(null);
    if (pending.current.has(key)) return; // Enter ainda em voo
    commitField(key, draft, false);
  };

  const onFieldEnter = (key: FieldKey): void => {
    const draft = editing?.key === key ? editing.text : null;
    if (draft === null) return; // sem edição não há o que confirmar
    if (pending.current.has(key)) return;
    commitField(key, draft, true);
  };

  const selectDirectory = async (field: DirectoryField): Promise<void> => {
    try {
      const path = await SelectDirectory(field.dialogTitle);
      if (!path) return; // cancelado
      // A escolha substitui o rascunho digitado — o store assume o novo
      // caminho na hora (commit otimista) e o eco confirma.
      setEditing(null);
      void runCommit(field.key, COMMIT[field.key](path));
    } catch (error) {
      notify(error);
    }
  };

  const selectExe = async (): Promise<void> => {
    try {
      // "" = cancelado ou inválido (o seletor do backend já avisou).
      const path = await SelectGameExeFile();
      if (!path) return;
      setEditing(null);
      void runCommit('gameExe', commitGameExeLocation(path));
    } catch (error) {
      notify(error);
    }
  };

  /**
   * Detecção manual: aplica o primeiro candidato válido em silêncio.
   * "Não encontrado" é um resultado neutro, não um erro de input.
   */
  const detectInstall = async (): Promise<void> => {
    try {
      const result = await DetectAndApplyGameInstall();
      setEditing(null);
      const root = result.candidate.root || result.current.root;
      setDetectionNote(
        result.found
          ? `Instalação detectada: ${root}`
          : 'Nenhuma instalação do jogo encontrada na Steam.',
      );
    } catch {
      setDetectionNote('Não foi possível detectar a instalação.');
    }
  };

  /**
   * Alternar o checkbox de mods (#EnableMods — o "disable mods" do
   * config). Sem edições não salvas aplica direto (commit otimista + eco;
   * o eco invalida os caches do backend e as abas dão coldReload). Com
   * rascunho sujo, abre a guarda: aplicar o toggle recarrega todo o
   * conteúdo e a decisão de salvar/descartar é do usuário.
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
          <Label>Plataforma</Label>
          <div className="flex flex-wrap gap-2">
            <Button
              type="button"
              size="sm"
              variant={config.platform === 'steam' ? 'default' : 'outline'}
              onClick={() => void commitPlatform('steam')}
            >
              Steam / PC
            </Button>
            <Button
              type="button"
              size="sm"
              variant={config.platform === 'ps3' ? 'default' : 'outline'}
              onClick={() => void commitPlatform('ps3')}
            >
              PlayStation 3
            </Button>
            <Button
              type="button"
              size="sm"
              variant={config.platform === 'ps4' ? 'default' : 'outline'}
              onClick={() => void commitPlatform('ps4')}
            >
              PlayStation 4
            </Button>
            <Button
              type="button"
              size="sm"
              variant={config.platform === 'nsw' ? 'default' : 'outline'}
              onClick={() => void commitPlatform('nsw')}
            >
              Nintendo Switch
            </Button>
          </div>
          <p className="text-xs text-muted-foreground">{platformNotice(config.platform)}</p>
          {config.platform !== 'steam' && config.platform !== 'nsw' ? (
            <p className="text-xs text-muted-foreground">{psarcStatusText(config)}</p>
          ) : null}
          {config.platform !== 'steam' ? (
            <p className="text-xs text-muted-foreground" data-shared-text-mods="">
              {consoleTextNotice(config.platform)}
            </p>
          ) : null}
        </div>
        {config.platform === 'steam' || config.platform === 'nsw' ? (
          <div className="flex items-center gap-2 pt-2">
            <div className="grid flex-1 gap-1.5">
              <Label htmlFor="GameExeLocation">
                {config.platform === 'nsw' ? 'Pasta romfs do dump (Switch)' : 'Executável do jogo'}
              </Label>
              <Input
                id="GameExeLocation"
                value={shownValue('gameExe')}
                placeholder={
                  config.platform === 'nsw' ? '…\\0100FE500D0CA000\\romfs' : 'FFX.exe ou FFX-2.exe'
                }
                aria-invalid={hasInstallError}
                onChange={(e) => setEditing({ key: 'gameExe', text: e.target.value })}
                onBlur={() => onFieldBlur('gameExe')}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') {
                    e.preventDefault();
                    onFieldEnter('gameExe');
                  }
                }}
              />
              <p className="text-xs text-muted-foreground">
                {config.platform === 'nsw'
                  ? 'Dele saem os containers .vbf do dump (a pasta romfs e o data/ dentro dela) exibidos no fim da árvore. Vazio desliga as raízes VBF.'
                  : 'Dele saem as raízes dos containers .vbf (pasta do exe e pasta data/) exibidos no fim da árvore. Vazio desliga as raízes VBF.'}
              </p>
              {hasInstallError ? (
                <ul className="grid gap-0.5 text-xs text-destructive" aria-live="polite">
                  {(installValidation?.errors ?? []).map((error) => (
                    <li key={error}>{error}</li>
                  ))}
                </ul>
              ) : null}
              {installValidation?.warnings?.length ? (
                <ul className="grid gap-0.5 text-xs text-muted-foreground">
                  {installValidation.warnings.map((warning) => (
                    <li key={warning}>{warning}</li>
                  ))}
                </ul>
              ) : null}
              {installValidation?.containers?.length ? (
                <p className="text-xs text-muted-foreground">
                  Containers:{' '}
                  {installValidation.containers
                    .map((container) => `${container.name}${container.ok ? '' : ' (inválido)'}`)
                    .join(', ')}
                </p>
              ) : null}
              {detectionNote ? (
                <p className="text-xs text-muted-foreground" aria-live="polite">
                  {detectionNote}
                </p>
              ) : null}
            </div>
            <Button
              variant="ghost"
              size="icon"
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => void selectExe()}
              aria-label="Selecionar o executável do jogo"
              title="Procurar arquivo"
            >
              <FolderOpen size={20} />
            </Button>
            <Button
              variant="ghost"
              size="icon"
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => void detectInstall()}
              aria-label="Detectar instalação automaticamente"
              title="Detectar automaticamente"
            >
              <Search size={20} />
            </Button>
          </div>
        ) : null}
        {config.platform !== 'steam' && installValidation ? (
          <div className="grid gap-0.5 pt-2 text-xs" aria-live="polite">
            {hasInstallError ? (
              <ul className="grid gap-0.5 text-destructive">
                {(installValidation.errors ?? []).map((error) => (
                  <li key={error}>{error}</li>
                ))}
              </ul>
            ) : null}
            {installValidation.warnings?.length ? (
              <ul className="grid gap-0.5 text-muted-foreground">
                {installValidation.warnings.map((warning) => (
                  <li key={warning}>{warning}</li>
                ))}
              </ul>
            ) : null}
            {installValidation.containers?.length ? (
              <p className="text-muted-foreground">
                Containers:{' '}
                {installValidation.containers
                  .map((container) => `${container.name}${container.ok ? '' : ' (inválido)'}`)
                  .join(', ')}
              </p>
            ) : null}
          </div>
        ) : null}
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
              Ao carregar, usa primeiro os binários salvos em
              <code className="mx-1">mods/</code>e cai para os originais quando não existirem — a
              tradução continua de onde parou. O import de JSON/strings grava os binários nessa
              pasta.
            </p>
          </div>
        </div>
        {DIRECTORY_FIELDS.map((field) => {
          const steamDerived = field.key === 'gameFiles' && config.platform === 'steam';
          return (
            <div key={field.key} className="flex items-center gap-2">
              <div className="grid flex-1 gap-1.5">
                <Label htmlFor={field.key}>{field.label}</Label>
                <Input
                  id={field.key}
                  value={shownValue(field.key)}
                  disabled={steamDerived}
                  placeholder={
                    field.key === 'gameFiles'
                      ? gameFilesPlaceholder(config.platform)
                      : field.placeholder
                  }
                  onChange={(e) => setEditing({ key: field.key, text: e.target.value })}
                  onBlur={() => onFieldBlur(field.key)}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter') {
                      e.preventDefault();
                      onFieldEnter(field.key);
                    }
                  }}
                />
                <p className="text-xs text-muted-foreground">
                  {field.key === 'gameFiles' ? gameFilesHint(config.platform) : field.hint}
                </p>
              </div>
              {!steamDerived ? (
                <Button
                  variant="ghost"
                  size="icon"
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={() => void selectDirectory(field)}
                  aria-label={`Selecionar ${field.label}`}
                  title="Procurar pasta"
                >
                  <FolderOpen size={20} />
                </Button>
              ) : null}
            </div>
          );
        })}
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
