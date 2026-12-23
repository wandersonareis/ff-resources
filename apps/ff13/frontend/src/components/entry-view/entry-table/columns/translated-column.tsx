import { TextKeyBadge } from '@ff-resources/ui';
import type * as dto from '@ff-resources/ui/dto';
import { EditableCell } from '@/components/entry-view/entry-table/columns/editable-cell';
import { LinkedCell } from '@/components/entry-view/entry-table/columns/linked-cell';
import { columnHelper, MISSING_SIDE } from '@/components/entry-view/entry-table/table-types';
import { askDeleteOrphan } from '@/lib/ffx/delete-orphan-store';
import { rowKey, type useEditDraft } from '@/lib/ffx/edit-draft';
import type { GameTextMark } from '@/lib/ffx/game-text-parser';
import { refLinkOf } from '@/lib/ffx/row-identity';
import { SOURCE_LANG } from '@/lib/ffx/save-all';
import type { EntryRow } from '@/lib/ffx/tree-data';
import type { EntryView } from '../../entry-view-store';

/** O que a coluna "Traduzido" precisa para montar accessor e célula. */
export type TranslatedColumnDeps = {
  selectedEntry: EntryRow | null;
  version: EntryView['version'];
  drafts: ReturnType<typeof useEditDraft>['store'];
  actions: EntryView['actions'];
  refLinks: Record<string, dto.RefLink>;
  textLoc: string;
  linkedValueOf: (row: dto.TextRow) => string | undefined;
  /** Destaques da busca local (rowKey → intervalos em <mark>). */
  matchesByRow: Map<string, GameTextMark[]>;
};

/**
 * Coluna "Traduzido": decide entre os três casos — linha ausente no arquivo
 * traduzido (traço vermelho), linha linkada (texto da def) e texto próprio
 * (editável, com reverter).
 */
export function buildTranslatedColumn({
  selectedEntry,
  version,
  drafts,
  actions,
  refLinks,
  textLoc,
  linkedValueOf,
  matchesByRow,
}: TranslatedColumnDeps) {
  return columnHelper.accessor(
    (row) => {
      // Ref dedupada: a célula pinta o TEXTO DA DEF (estado atual,
      // rascunho incluído) — o "$hash" entregue pelo backend é só o
      // ponteiro de collapse, nunca conteúdo exibível.
      const entry = selectedEntry;
      // A fonte do rascunho no FF13 é sempre data/ ("").
      const edited = entry
        ? drafts.editOf(version, entry.kind, entry.id, row, SOURCE_LANG, '')
        : undefined;
      const divergent = entry ? drafts.isDivergent(version, entry.kind, entry.id, row, '') : false;
      // Enquanto a escolha de divergência está no rascunho, a edição
      // local vence o link e a célula deixa de parecer azul.
      if (divergent && edited !== undefined) return edited;
      const linked = linkedValueOf(row);
      if (linked !== undefined) return linked;
      return edited ?? row.text?.[textLoc] ?? '';
    },
    {
      id: 'translated',
      header: 'Traduzido',
      cell: (info) => {
        const row = info.row.original;
        // Identidade gtk1 da row (v4): forma curta com locale/lado e a chave
        // completa no tooltip. Rows legadas não têm badge (o componente
        // devolve null quando a chave não é gtk1).
        const identity = <TextKeyBadge value={row.key} className="mb-0.5 w-fit" />;
        // União: linha que só existe no original tem o texto vazio e a
        // marcação — nada a traduzir, então o diálogo não abre.
        const missing = row.missingInTranslated === true;
        const entry = selectedEntry;
        // Somente leitura é a folha do filelist de OUTRO idioma: o jogo
        // traduz o slot default ("us"), o resto é referência.
        const readOnly = entry?.lang != null && entry.lang !== SOURCE_LANG;
        const edited =
          !missing && entry
            ? drafts.editOf(version, entry.kind, entry.id, row, SOURCE_LANG, '') !== undefined
            : false;
        const divergentDraft =
          !missing && entry ? drafts.isDivergent(version, entry.kind, entry.id, row, '') : false;
        if (missing) {
          return (
            <div className="flex min-w-0 flex-col">
              {identity}
              <div
                className="text-cell translated-cell px-2"
                title="Linha inexistente no arquivo traduzido"
              >
                <span className={MISSING_SIDE}>—</span>
              </div>
            </div>
          );
        }
        // Ref dedupada (link): texto da def em cor própria, com o
        // original dela no tooltip. O clique abre o editor NA DEF —
        // a tradução é registrada no arquivo da def, nunca aqui.
        const link = divergentDraft ? undefined : refLinkOf(refLinks, row);
        if (link) {
          const defText = linkedValueOf(row) ?? link.text ?? '';
          // Fallback: original ausente (def sem pristine em data/)
          // degrada para o texto atual da def em vez de truncar o
          // tooltip ("Repetição de: " sem texto).
          const original = link.original || link.text || '';
          const defTranslated = defText !== '' && defText !== original;
          return (
            <div className="flex min-w-0 flex-col">
              {identity}
              <LinkedCell
                defText={defText}
                original={original}
                defTranslated={defTranslated}
                readOnly={readOnly}
                marks={matchesByRow.get(rowKey(row))}
                onOpen={readOnly ? undefined : () => actions.openLinked(row)}
                onEditAsDivergent={() => actions.openLinked(row, true)}
              />
            </div>
          );
        }
        const displayed = String(info.getValue() ?? '');
        const original = row.original?.[SOURCE_LANG];
        const canRevert =
          !readOnly &&
          textLoc === SOURCE_LANG &&
          original !== undefined &&
          original !== '' &&
          displayed !== original;
        // Linha órfã (só em mods): exclusão manual com aviso destrutivo.
        const onDelete =
          entry && row.missingInOriginal === true
            ? () =>
                askDeleteOrphan({
                  version,
                  kind: entry.kind,
                  id: entry.id,
                  source: '',
                  row,
                })
            : undefined;
        return (
          <div className="flex min-w-0 flex-col">
            {identity}
            <EditableCell
              displayed={displayed}
              edited={edited}
              canRevert={canRevert}
              marks={matchesByRow.get(rowKey(row))}
              onOpen={readOnly ? undefined : () => actions.openDialog(row)}
              onRevert={() => actions.revertToOriginal(row)}
              onDelete={onDelete}
            />
          </div>
        );
      },
    },
  );
}
