'use client';

import { Download, FileText, FolderOpen, HelpCircle, Loader2 } from 'lucide-react';
import { getCurrentApi } from '../../api/registry';
import { Badge } from '../ui/badge';
import { Button } from '../ui/button';
import { Checkbox } from '../ui/checkbox';
import { Label } from '../ui/label';
import { TEXT_EXPORT_FORMATS, type TextExportFormat, useTextExport } from './use-text-export';

function formatSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

/**
 * Janela filha "Exportar texto" do appmenu (/w/#text-export): conteúdo do
 * pacote compartilhado, montado pelo host de cada app (o WindowChrome é do
 * host). Fluxo APONTADO avulso: seleciona binários de texto (one-shot) ou
 * busca uma pasta recursivamente, e exporta UM artefato por binário ao lado
 * de cada um — com o nome do próprio binário + a extensão do formato. Nada na
 * árvore do app é tocado. O visualizador (duplo clique) e a aba Data são
 * fatias próprias.
 */
export function TextExportWindowContent() {
  const ex = useTextExport();

  const close = () => {
    void getCurrentApi().closeWindow?.('text-export');
  };

  return (
    <div className="flex h-full min-h-0 flex-col gap-3 overflow-hidden p-4 text-sm">
      <p className="text-muted-foreground">
        Exporta cada binário de texto apontado para ao lado dele, com o nome do próprio binário + a
        extensão do formato escolhido. A saída é v{ex.version} (chave gtk1); artefatos legados
        (v1–v3) continuam importáveis pelo caminho de compatibilidade SourceKey. A árvore do app não
        é tocada.
      </p>

      <div className="flex flex-wrap items-center gap-2">
        <Button
          type="button"
          variant="outline"
          disabled={ex.busy || !ex.supported}
          onClick={() => void ex.pick()}
        >
          {ex.status === 'picking' ? (
            <Loader2 className="animate-spin" size={14} aria-hidden />
          ) : (
            <FileText size={14} aria-hidden />
          )}
          Selecionar arquivos…
        </Button>
        <Button
          type="button"
          variant="outline"
          disabled={ex.busy || !ex.supported}
          onClick={() => void ex.searchFolder()}
        >
          {ex.status === 'searching' ? (
            <Loader2 className="animate-spin" size={14} aria-hidden />
          ) : (
            <FolderOpen size={14} aria-hidden />
          )}
          Buscar em pasta…
        </Button>
      </div>

      {!ex.supported ? (
        <div className="rounded-md border border-destructive/50 bg-destructive/10 p-2 text-sm text-destructive">
          <p className="font-semibold">Não foi possível concluir</p>
          <p className="mt-0.5">Exportar texto indisponível neste app.</p>
        </div>
      ) : null}

      {ex.error ? (
        <div
          className="rounded-md border border-destructive/50 bg-destructive/10 p-2 text-sm text-destructive"
          role="alert"
        >
          <p className="font-semibold">Aviso</p>
          <p className="mt-0.5 break-all">{ex.error}</p>
        </div>
      ) : null}

      {ex.files.length > 0 ? (
        <>
          <div className="flex items-center justify-between text-xs text-muted-foreground">
            <span>
              {ex.selectedFiles.length} de {ex.files.length} arquivo(s)
            </span>
            <span className="flex gap-2">
              <button
                type="button"
                className="underline disabled:opacity-50"
                onClick={ex.selectAll}
              >
                Todos
              </button>
              <button
                type="button"
                className="underline disabled:opacity-50"
                onClick={ex.selectNone}
              >
                Nenhum
              </button>
            </span>
          </div>
          <div className="min-h-0 flex-1 overflow-y-auto rounded-md border border-muted">
            <ul className="divide-y divide-muted" aria-label="Arquivos de texto apontados">
              {ex.files.map((f) => (
                <li key={f.path} className="flex items-center gap-2 px-2 py-1.5 hover:bg-muted/40">
                  <Checkbox
                    checked={ex.selected.has(f.path)}
                    onCheckedChange={() => ex.toggle(f.path)}
                    aria-label={`Exportar ${f.name}`}
                  />
                  <button
                    type="button"
                    className="min-w-0 flex-1 text-left font-mono text-[11px] break-all"
                    title={f.path}
                    onClick={() => ex.toggle(f.path)}
                  >
                    {f.name}
                  </button>
                  <span className="ml-auto shrink-0 text-[11px] text-muted-foreground">
                    {formatSize(f.size)}
                  </span>
                </li>
              ))}
            </ul>
          </div>
        </>
      ) : (
        <div
          className="flex min-h-0 flex-1 items-center justify-center rounded-md border border-muted bg-muted/40 p-3 text-sm"
          role="status"
        >
          <div className="space-y-1 text-center">
            <p className="font-medium">Nenhum arquivo apontado ainda</p>
            <p className="text-xs text-muted-foreground">
              Selecione binários de texto ou busque uma pasta (todos os níveis) para ver os arquivos
              aqui antes de exportar.
            </p>
          </div>
        </div>
      )}

      <div className="flex shrink-0 flex-wrap items-center gap-4">
        <Badge variant="outline" title="Versão gravada no artefato exportado (identidade gtk1)">
          v{ex.version} · gtk1
        </Badge>
        <label className="flex items-center gap-1.5 text-xs">
          Formato
          <select
            className="rounded-md border border-input bg-transparent px-2 py-1 text-xs"
            value={ex.format}
            disabled={ex.busy}
            onChange={(e) => ex.setFormat(e.target.value as TextExportFormat)}
          >
            {TEXT_EXPORT_FORMATS.map((f) => (
              <option key={f.key} value={f.key}>
                {f.label}
              </option>
            ))}
          </select>
        </label>
        <div className="flex items-center gap-1.5 text-xs">
          <Checkbox
            id="text-export-dedupe"
            checked={ex.dedupe}
            onCheckedChange={(checked) => ex.setDedupe(checked === true)}
            disabled={ex.busy}
            aria-label="Dedupe"
          />
          <Label htmlFor="text-export-dedupe" className="cursor-pointer">
            Dedupe
          </Label>
          <span
            title="Dedupe ligado cria um único artefato com todos os textos, na pasta export/ dentro da pasta apontada."
            className="inline-flex cursor-help text-muted-foreground"
          >
            <HelpCircle size={13} aria-hidden />
          </span>
        </div>
      </div>

      <div className="flex shrink-0 items-center gap-2">
        <span className="mr-auto text-xs text-muted-foreground">
          {ex.selectedFiles.length} de {ex.files.length} selecionado(s)
          {ex.status === 'exporting' ? ' · exportando…' : ''}
        </span>
        <Button type="button" variant="ghost" disabled={ex.busy} onClick={close}>
          Fechar
        </Button>
        <Button
          type="button"
          disabled={ex.busy || !ex.supported || ex.selectedFiles.length === 0}
          onClick={() => void ex.onExportClick()}
        >
          {ex.status === 'exporting' ? (
            <Loader2 className="animate-spin" size={14} aria-hidden />
          ) : (
            <Download size={14} aria-hidden />
          )}
          {ex.selectedFiles.length > 0
            ? `Exportar ${ex.selectedFiles.length} arquivo(s)`
            : 'Exportar texto'}
        </Button>
      </div>
    </div>
  );
}
