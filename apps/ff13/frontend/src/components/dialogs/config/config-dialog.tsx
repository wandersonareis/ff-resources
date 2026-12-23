'use client';

import { ModsToggleGuardDialog } from '@/components/dialogs/mods-toggle-guard-dialog';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { ConfigLanguageSection } from './config-language-section';
import { ConfigModsSection } from './config-mods-section';
import { ConfigPathsSection } from './config-paths-section';
import { useConfigDialog } from './use-config-dialog';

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
  const {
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
  } = useConfigDialog();

  return (
    <>
      <ConfigPathsSection
        part={part}
        platform={platform}
        platformReady={platformReady}
        installedRoot={installedRoot}
        validation={validation}
        hasValidationError={hasValidationError}
        onPickExe={onPickExe}
        onDetect={onDetect}
        onPlatformChange={onPlatformChange}
      />

      <ConfigLanguageSection
        config={config}
        sourceLabel={sourceLabel}
        sourceLanguages={sourceLanguages}
        targetDraft={targetDraft}
        setTargetDraft={setTargetDraft}
      />

      <ConfigModsSection
        enableMods={config.enableMods}
        skipIdenticalText={skipIdenticalText}
        onToggleMods={onToggleMods}
        onSkipIdenticalChange={setSkipIdenticalText}
      />

      <ModsToggleGuardDialog
        next={pendingMods}
        onDecision={resolveModsGuard}
        onCancel={() => setPendingMods(null)}
      />
    </>
  );
}
