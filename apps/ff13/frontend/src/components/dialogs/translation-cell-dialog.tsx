'use client';

import {
  TranslationCellDialog as SharedTranslationCellDialog,
  type TranslationCellDialogProps,
} from '@ff-resources/ui/components/dialogs/translation/translation-cell-dialog';
import { SOURCE_LANG } from '@/lib/ffx/save-all';

type AppProps = Omit<
  TranslationCellDialogProps,
  'sourceLang' | 'filterReferenceLangs' | 'showReferencesLabel' | 'editorLang'
>;

export function TranslationCellDialog(props: AppProps) {
  return (
    <SharedTranslationCellDialog
      {...props}
      sourceLang={SOURCE_LANG}
      filterReferenceLangs
      showReferencesLabel
      editorLang={SOURCE_LANG}
    />
  );
}
