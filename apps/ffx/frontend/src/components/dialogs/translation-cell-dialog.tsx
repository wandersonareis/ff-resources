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
      // O FFX edita um único slot (`us`, SOURCE_LANG): a fonte do par é a
      // mesma célula editável, sem um target separado para promover. O shared
      // mostra o motivo no title do botão; a ação `onPromote` segue ligada ao
      // rascunho para quando a row declarar o par src/dst na chave gtk1.
      sourceEditable={false}
    />
  );
}
