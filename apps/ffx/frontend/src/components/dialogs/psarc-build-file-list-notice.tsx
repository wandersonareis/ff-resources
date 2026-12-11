'use client';

import { Copy, ScrollText } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import { Button } from '@/components/ui/button';
import { copyTextToClipboard } from '@/lib/ffx/clipboard';
import { parseError } from '@/lib/ffx/error-handler';
import { countLabel } from '@/lib/ffx/psarc-build';
import { loggedToast as toast } from '@/lib/ffx/toast-logged';

/**
 * Linha "N arquivos ... " + botões "Sumário" e "Copiar" para uma categoria do
 * mods. O preview do repack manda só uma amostra dos caminhos (o payload do
 * diálogo fica pequeno), então a lista completa é lida sob demanda.
 */
export function PsarcBuildFileListNotice({
  count,
  singular,
  plural,
  description,
  tone = 'warning',
  load,
}: {
  count: number;
  singular: string;
  plural: string;
  description: string;
  tone?: 'warning' | 'muted';
  load: () => Promise<string[]>;
}) {
  const [open, setOpen] = useState(false);
  const [loaded, setLoaded] = useState(false);
  const [files, setFiles] = useState<string[]>([]);
  const [failed, setFailed] = useState(false);
  const loadRef = useRef(load);
  useEffect(() => {
    loadRef.current = load;
  }, [load]);

  const fetchList = async (): Promise<string[]> => {
    if (loaded) return files;
    const list = await loadRef.current();
    setFiles(list);
    setLoaded(true);
    return list;
  };

  useEffect(() => {
    if (!open || loaded) return;
    let alive = true;
    void loadRef
      .current()
      .then((list) => {
        if (!alive) return;
        setFiles(list);
        setLoaded(true);
      })
      .catch((error) => {
        if (!alive) return;
        setFailed(true);
        setLoaded(true);
        toast.error(parseError(error));
      });
    return () => {
      alive = false;
    };
  }, [open, loaded]);

  const copyList = (): void => {
    void fetchList()
      .then((list) => {
        if (list.length === 0) return;
        return copyTextToClipboard(list.join('\n')).then((copied) => {
          if (copied) toast.success(`${list.length} caminho(s) copiados como texto.`);
          else toast.error('Não foi possível copiar os caminhos.');
        });
      })
      .catch((error) => toast.error(parseError(error)));
  };

  return (
    <div className="grid gap-1.5">
      <div
        className={`flex flex-wrap items-center gap-2 text-xs ${
          tone === 'warning' ? 'text-warning' : 'text-muted-foreground'
        }`}
      >
        <span>
          {countLabel(count, singular, plural)}. {description}
        </span>
        <Button
          type="button"
          variant="outline"
          size="sm"
          className="h-6 gap-1 px-1.5 text-[11px] text-foreground"
          aria-expanded={open}
          onClick={() => setOpen((current) => !current)}
        >
          <ScrollText size={12} />
          {open ? 'Ocultar sumário' : 'Sumário'}
        </Button>
        <Button
          type="button"
          variant="outline"
          size="sm"
          className="h-6 gap-1 px-1.5 text-[11px] text-foreground"
          title="Copiar os caminhos como texto"
          aria-label={`Copiar ${plural}`}
          onClick={copyList}
        >
          <Copy size={12} />
          Copiar
        </Button>
      </div>

      {open ? (
        !loaded ? (
          <p className="text-xs text-muted-foreground">Lendo os arquivos…</p>
        ) : failed ? (
          <p className="text-xs text-destructive">Não foi possível ler a lista completa.</p>
        ) : (
          <div className="max-h-40 overflow-y-auto rounded-md border p-2">
            <ul className="space-y-0.5 font-mono text-[11px] break-all">
              {files.map((rel) => (
                <li key={rel}>{rel}</li>
              ))}
            </ul>
          </div>
        )
      ) : null}
    </div>
  );
}
