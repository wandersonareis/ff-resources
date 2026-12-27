export type {
  Collection,
  EntrySummary,
  FileEntry,
  GameApi,
  ImportSummary,
} from './api/GameApi';
export type {
  OperationResult,
  OperationResultSection,
  OperationResultTone,
} from './app/operation-result-store';
export {
  dismissOperationResult,
  getOperationResult,
  showOperationResult,
  useOperationResult,
} from './app/operation-result-store';
/* Bloqueio de import/preview/gravação compartilhado. */
export { ImportLoadingDialog } from './components/dialogs/import-loading-dialog';
/* Conclusão de operações (export/import/extração/build) compartilhada. */
export {
  OperationResultContent,
  OperationResultDialog,
} from './components/dialogs/operation-result-dialog';
export { OperationResultHost } from './components/dialogs/operation-result-host';
/* Seletor de idiomas de exportação compartilhado (header e export multi). */
export type {
  ExportLangsMenuProps,
  ExportLanguageOption,
} from './components/header/export-langs-menu';
export { ExportLangsMenu } from './components/header/export-langs-menu';
/* Import de texto compartilhado (FFX e FF13). */
export { ImportFormatSelector } from './components/import/format-selector';
/* Identidade do artefato no resumo de import (v4 gtk1 × legado SourceKey). */
export { ImportVersionNotice } from './components/import/version-notice';
export { MultiExportProgressPanel } from './components/progress/multi-export-progress-panel';
/* Identidade gtk1 de uma linha de texto (artefatos v4). */
export { TextKeyBadge } from './components/textkey-badge';
/* Primitivas de UI (shadcn) compartilhadas por FFX e FF13. */
export * from './components/ui/alert';
export * from './components/ui/badge';
export * from './components/ui/button';
export * from './components/ui/checkbox';
export * from './components/ui/chip-toggle-group';
export * from './components/ui/collapsible';
export * from './components/ui/context-menu';
export * from './components/ui/dialog';
export * from './components/ui/dropdown-menu';
export * from './components/ui/input';
export * from './components/ui/label';
export * from './components/ui/popover';
export * from './components/ui/progress';
export * from './components/ui/resizable';
export * from './components/ui/scroll-area';
export * from './components/ui/select-menu';
export * from './components/ui/separator';
export * from './components/ui/sheet';
export * from './components/ui/sonner';
export * from './components/ui/table';
export * from './components/ui/tabs';
export * from './components/ui/tooltip';
/* Versão dos artefatos de texto (v4 = gtk1; v1–v3 legados via SourceKey). */
export {
  ARTIFACT_VERSION_CURRENT,
  artifactVersion,
  artifactVersionLabel,
  artifactVersionLabelOrUnknown,
  isLegacyArtifactVersion,
} from './lib/artifact-version';
export {
  IMPORT_FORMAT_LABELS,
  importFormatLabel,
  importFormatUpdated,
  importFormatUpdatedISO,
  soleFormatToSelect,
} from './lib/import-formats';
export { cn } from './lib/utils';
export type { Theme, ThemeProviderProps } from './theme';
export { ThemeProvider, useTheme } from './theme';
