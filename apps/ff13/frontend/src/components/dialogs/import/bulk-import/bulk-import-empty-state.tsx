import type { GameVersionId } from '@/lib/ffx/game-version';
import type { BulkMode } from './bulk-import-labels';

/**
 * Estado vazio do lote: as fontes são só as pastas de `mods/`. A instalação do
 * jogo e `data/` participam como baseline/destino do Inserir, nunca como fonte
 * — sem artefatos em `mods/` não há o que importar, e a cópia muda com o modo.
 */
export function BulkImportEmptyState({
  mode,
  version,
  includeExports,
}: {
  mode: BulkMode;
  version: GameVersionId;
  includeExports: boolean;
}) {
  return (
    <div className="rounded-md border border-muted bg-muted/40 p-3 text-sm" role="status">
      <p className="font-medium">Nada para importar</p>
      <div className="mt-1 space-y-1 text-xs text-muted-foreground">
        {mode === 'binary' ? (
          <p>
            Nenhum binário pronto em <code>mods/{version}/</code> (nem nas variantes{' '}
            <code>mods/{version}_&lt;sigla&gt;/</code>).
          </p>
        ) : mode === 'text_image' ? (
          <>
            <p>
              Nenhum texto em <code>mods/translated/text/{version}/</code>.
            </p>
            <p>
              Nenhuma imagem em <code>mods/translated/images/{version}/</code>.
            </p>
          </>
        ) : (
          <>
            <p>Nenhum artefato nas pastas lidas pelo lote:</p>
            <ul className="list-disc space-y-0.5 pl-4">
              <li>
                <code>mods/{version}/</code> — binários prontos;
              </li>
              <li>
                <code>mods/translated/text/{version}/</code> — JSON, CSV, XLSX, PO ou Strings;
              </li>
              <li>
                <code>mods/translated/images/{version}/</code> — DDS.
              </li>
            </ul>
          </>
        )}
        <p>
          A instalação do jogo (filelist/white bin) e <code>data/</code> não são fontes do lote:
          eles entram como baseline e destino do <b>Inserir</b>.
        </p>
        {!includeExports && mode !== 'binary' ? (
          <p>
            Se os artefatos estiverem em <code>mods/exports</code> ou{' '}
            <code>mods/exports/images</code>, marque <b>Incluir exportados</b>.
          </p>
        ) : null}
      </div>
    </div>
  );
}
