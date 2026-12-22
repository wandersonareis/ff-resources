'use client';

import {
  TranslationCellDialog as SharedTranslationCellDialog,
  type TranslationCellDialogProps,
} from '@ff-resources/ui/components/dialogs/translation/translation-cell-dialog';
import { SOURCE_LANG } from '@/lib/ffx/save-all';

type AppProps = Omit<
  TranslationCellDialogProps,
  | 'sourceLang'
  | 'filterReferenceLangs'
  | 'showReferencesLabel'
  | 'editorLang'
  // A promoção target→source não se aplica ao FF13: quem decide é este wrapper.
  | 'sourceEditable'
  | 'onPromote'
>;

/**
 * Diálogo de tradução do FF13.
 *
 * A promoção de tradução fica DESLIGADA: a fonte do diálogo é o pristine em
 * inglês (coluna Original, somente leitura) e o único slot gravável pela app é
 * o `us`, que o diálogo trata como TARGET. O texto de outro idioma só existe em
 * `row.original`/`row.target` (GetTextEntry), nunca em `row.text`, então
 * `editDraft.promoteTranslation` não teria target para ler e o botão seria um
 * no-op perigoso: o diálogo limpa a célula editável após promover e o Salvar
 * seguinte regravaria o slot `us` vazio.
 */
export function TranslationCellDialog(props: AppProps) {
  return (
    <SharedTranslationCellDialog
      {...props}
      sourceLang={SOURCE_LANG}
      filterReferenceLangs
      showReferencesLabel
      editorLang={SOURCE_LANG}
      sourceEditable={false}
    />
  );
}
