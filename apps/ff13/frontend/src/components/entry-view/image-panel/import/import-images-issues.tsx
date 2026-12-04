import { Info, X } from 'lucide-react';

/** Erros que impedem o import (formato DX, dimensões, mipmaps, IO) + legenda. */
export function ImportImagesIssues({ errors }: { errors: string[] }) {
  return (
    <>
      {errors.length > 0 ? (
        <div className="rounded-md border border-destructive/50 bg-destructive/10 p-2 text-sm text-destructive">
          <p className="flex items-center gap-1 font-semibold">
            <X size={14} />
            Texturas que não serão importadas ({errors.length}):
          </p>
          <div className="mt-1 max-h-40 overflow-y-auto">
            <ul className="list-disc space-y-1 pl-5">
              {errors.map((error) => (
                <li key={error} className="break-all">
                  {error}
                </li>
              ))}
            </ul>
          </div>
        </div>
      ) : null}

      <div className="rounded-md border border-info/50 bg-info/10 p-3 text-sm text-info">
        <p className="flex items-center gap-1 font-semibold">
          <Info size={14} />O que as cores dizem:
        </p>
        <ul className="mt-1.5 list-disc space-y-1 text-xs">
          <li>
            <span className="rounded bg-primary/10 px-1 font-mono">branco</span> = imagem diferente
            do payload atual (mods/ ou data/) — nasce marcada.
          </li>
          <li>
            <span className="rounded bg-muted px-1 font-mono text-muted-foreground">cinza</span> =
            imagem <strong>igual ao payload atual</strong> (sem alteração desde o último import) —
            nasce desmarcada. Marcar força uma nova importação, regravando o payload.
          </li>
          <li>
            <span className="rounded bg-destructive/10 px-1 font-mono text-destructive">
              vermelho
            </span>{' '}
            = erro de validação (container fora do filelist, imagem inexistente no container,
            dimensões/formato DX/mipmaps divergentes ou IO) — não pode ser importada; corrija o
            caminho ou o arquivo na pasta traduzida.
          </li>
        </ul>
      </div>
    </>
  );
}
