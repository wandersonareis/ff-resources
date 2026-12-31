'use client';

import { FolderOpen, Loader2, Upload } from 'lucide-react';
import { useState } from 'react';
import { getCurrentApi, hasCurrentApi } from '../../api/registry';
import { ImportLoadingDialog } from '../dialogs/import-loading-dialog';
import { Button } from '../ui/button';
import { Input } from '../ui/input';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../ui/tabs';
import { TextImportProbeSummary, TextImportScanSummary } from './text-import-summary';
import { useTextImport } from './use-text-import';

type ImportTab = 'file' | 'folder';

/**
 * Janela filha "Importar texto" do appmenu (/w/#text-import): conteúdo do
 * pacote compartilhado, montado pelo host de cada app (o WindowChrome é do
 * host). Fluxo APONTADO avulso, independente da aba/part/plataforma ativa:
 *  - Aba Arquivo: um binário + o texto compatível (sidecar ao lado é carregado
 *    sozinho; sem texto válido ao lado, abre o seletor de texto);
 *  - Aba Pasta: pasta de binários (varredura recursiva) + texto ao lado ou
 *    pasta de textos como fallback; resumo com contagens e info da GTK casada;
 *  - Importar grava em imported/ ao lado de cada binário (original intacto).
 */
export function TextImportWindowContent() {
  const ti = useTextImport();
  const [tab, setTab] = useState<ImportTab>('file');

  const close = () => {
    if (hasCurrentApi()) void getCurrentApi().closeWindow?.('text-import');
  };

  const fileReady = Boolean(ti.probe?.pair);
  const folderReady = Boolean(ti.scan && ti.scan.paired_binaries > 0);
  const ready = tab === 'file' ? fileReady : folderReady;
  const onImport = () => {
    if (tab === 'file') void ti.importFile();
    else void ti.importFolder();
  };

  return (
    <div className="flex h-full min-h-0 flex-col gap-3 overflow-hidden p-4 text-sm">
      <p className="text-muted-foreground">
        Importa um binário avulso e seu texto compatível, gravando o binário reconstruído em{' '}
        <code>imported/</code> ao lado de cada binário apontado. A árvore do jogo e o arquivo
        original não são tocados.
      </p>

      {!ti.supported ? (
        <div className="rounded-md border border-destructive/50 bg-destructive/10 p-2 text-sm text-destructive">
          <p className="font-semibold">Não foi possível concluir</p>
          <p className="mt-0.5">Importar texto indisponível neste app.</p>
        </div>
      ) : (
        <Tabs
          value={tab}
          onValueChange={(value) => setTab(value === 'folder' ? 'folder' : 'file')}
          className="flex min-h-0 flex-1 flex-col gap-3"
        >
          <TabsList className="w-fit" aria-label="Modo de importação">
            <TabsTrigger value="file">Arquivo</TabsTrigger>
            <TabsTrigger value="folder">Pasta</TabsTrigger>
          </TabsList>

          <TabsContent value="file" className="min-h-0 flex-1 overflow-y-auto">
            <div className="flex min-h-0 flex-col gap-2">
              <div>
                <Button
                  type="button"
                  variant="outline"
                  disabled={ti.busy || !ti.supported}
                  onClick={() => void ti.pickBinary()}
                >
                  {ti.status === 'picking' ? (
                    <Loader2 className="animate-spin" size={14} aria-hidden />
                  ) : (
                    <FolderOpen size={14} aria-hidden />
                  )}
                  Selecionar binário…
                </Button>
              </div>

              <div className="grid gap-1">
                <label className="text-xs text-muted-foreground" htmlFor="text-import-binary">
                  Binário
                </label>
                <div className="flex items-center gap-1.5">
                  <Input
                    id="text-import-binary"
                    aria-label="Binário"
                    value={ti.binaryPath}
                    placeholder="Caminho do binário (.ztr, .wpd, .bin, .dcp, .sps2, .msb)"
                    disabled={ti.busy}
                    onChange={(e) => ti.setBinaryPath(e.target.value)}
                    onKeyDown={(e) => {
                      if (e.key === 'Enter') void ti.submitBinary(ti.binaryPath);
                    }}
                    onBlur={() => {
                      const cur = ti.binaryPath.trim();
                      if (cur && cur !== (ti.probe?.binary?.path ?? '')) void ti.submitBinary(cur);
                    }}
                    className="min-w-0 flex-1 font-mono text-[11px]"
                  />
                  <Button
                    type="button"
                    variant="outline"
                    size="icon"
                    aria-label="Escolher binário"
                    title="Escolher binário…"
                    disabled={ti.busy || !ti.supported}
                    onClick={() => void ti.pickBinary()}
                  >
                    <FolderOpen size={14} aria-hidden />
                  </Button>
                </div>
              </div>

              <div className="grid gap-1">
                <label className="text-xs text-muted-foreground" htmlFor="text-import-text">
                  Arquivo de texto
                </label>
                <div className="flex items-center gap-1.5">
                  <Input
                    id="text-import-text"
                    aria-label="Arquivo de texto"
                    value={ti.textPath}
                    placeholder="Caminho do texto compatível (.json, .strings, .csv, .xlsx, .po)"
                    disabled={ti.busy}
                    onChange={(e) => ti.setTextPath(e.target.value)}
                    onKeyDown={(e) => {
                      if (e.key === 'Enter') void ti.submitText(ti.textPath);
                    }}
                    onBlur={() => {
                      const cur = ti.textPath.trim();
                      if (cur && cur !== (ti.probe?.text?.path ?? '')) void ti.submitText(cur);
                    }}
                    className="min-w-0 flex-1 font-mono text-[11px]"
                  />
                  <Button
                    type="button"
                    variant="outline"
                    size="icon"
                    aria-label="Escolher arquivo de texto"
                    title="Escolher arquivo de texto…"
                    disabled={ti.busy || !ti.supported}
                    onClick={() => void ti.pickTextArtifact()}
                  >
                    <FolderOpen size={14} aria-hidden />
                  </Button>
                </div>
              </div>

              {ti.probeNote ? (
                <p className="text-xs text-warning" role="status">
                  {ti.probeNote}
                </p>
              ) : null}

              {ti.probe ? (
                <TextImportProbeSummary probe={ti.probe} />
              ) : (
                <div
                  className="flex min-h-0 flex-1 items-center justify-center rounded-md border border-muted bg-muted/40 p-3 text-sm"
                  role="status"
                >
                  <div className="space-y-1 text-center">
                    <p className="font-medium">Nenhum binário apontado ainda</p>
                    <p className="text-xs text-muted-foreground">
                      O botão inicial sempre aponta para o binário primeiro. Se houver um texto
                      compatível ao lado dele, ele é carregado automaticamente; caso contrário, abre
                      o seletor de texto.
                    </p>
                  </div>
                </div>
              )}
            </div>
          </TabsContent>

          <TabsContent value="folder" className="min-h-0 flex-1 overflow-y-auto">
            <div className="flex min-h-0 flex-col gap-2">
              <div className="grid gap-1">
                <label
                  className="text-xs text-muted-foreground"
                  htmlFor="text-import-binary-folder"
                >
                  Pasta dos binários
                </label>
                <div className="flex items-center gap-1.5">
                  <Input
                    id="text-import-binary-folder"
                    aria-label="Pasta dos binários"
                    value={ti.binaryFolder}
                    placeholder="Pasta com os binários (varredura recursiva)"
                    disabled={ti.busy}
                    onChange={(e) => ti.setBinaryFolder(e.target.value)}
                    onKeyDown={(e) => {
                      if (e.key === 'Enter') void ti.submitBinaryFolder(ti.binaryFolder);
                    }}
                    onBlur={() => {
                      const cur = ti.binaryFolder.trim();
                      if (cur && cur !== (ti.scan?.directory ?? ''))
                        void ti.submitBinaryFolder(cur);
                    }}
                    className="min-w-0 flex-1 font-mono text-[11px]"
                  />
                  <Button
                    type="button"
                    variant="outline"
                    size="icon"
                    aria-label="Escolher pasta dos binários"
                    title="Escolher pasta dos binários…"
                    disabled={ti.busy || !ti.supported}
                    onClick={() => void ti.pickBinaryFolder()}
                  >
                    <FolderOpen size={14} aria-hidden />
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    disabled={ti.busy || !ti.binaryFolder.trim()}
                    onClick={() => void ti.submitBinaryFolder(ti.binaryFolder)}
                  >
                    Escanear
                  </Button>
                </div>
              </div>

              {ti.scan?.needs_text_folder || ti.textFolder ? (
                <div className="grid gap-1">
                  <label
                    className="text-xs text-muted-foreground"
                    htmlFor="text-import-text-folder"
                  >
                    Pasta dos textos
                  </label>
                  <div className="flex items-center gap-1.5">
                    <Input
                      id="text-import-text-folder"
                      aria-label="Pasta dos textos"
                      value={ti.textFolder}
                      placeholder="Pasta que contém os textos (.json, .strings, .csv, .xlsx, .po)"
                      disabled={ti.busy}
                      onChange={(e) => ti.setTextFolder(e.target.value)}
                      onKeyDown={(e) => {
                        if (e.key === 'Enter') void ti.submitTextFolder(ti.textFolder);
                      }}
                      onBlur={() => {
                        const cur = ti.textFolder.trim();
                        if (cur && cur !== (ti.scan?.text_directory ?? '')) {
                          void ti.submitTextFolder(cur);
                        }
                      }}
                      className="min-w-0 flex-1 font-mono text-[11px]"
                    />
                    <Button
                      type="button"
                      variant="outline"
                      size="icon"
                      aria-label="Escolher pasta dos textos"
                      title="Escolher pasta dos textos…"
                      disabled={ti.busy || !ti.supported}
                      onClick={() => void ti.pickTextFolder()}
                    >
                      <FolderOpen size={14} aria-hidden />
                    </Button>
                  </div>
                </div>
              ) : null}

              {ti.status === 'scanning' ? (
                <p
                  className="flex items-center gap-1.5 text-xs text-muted-foreground"
                  role="status"
                  data-testid="text-import-scanning"
                >
                  <Loader2 size={14} className="animate-spin" aria-hidden />
                  Escaneando pasta…
                </p>
              ) : null}

              {ti.scan ? (
                <TextImportScanSummary scan={ti.scan} />
              ) : (
                <div
                  className="flex min-h-0 flex-1 items-center justify-center rounded-md border border-muted bg-muted/40 p-3 text-sm"
                  role="status"
                >
                  <div className="space-y-1 text-center">
                    <p className="font-medium">Nenhuma pasta apontada ainda</p>
                    <p className="text-xs text-muted-foreground">
                      Aponte a pasta dos binários: o app busca binários compatíveis e textos
                      compatíveis ao lado deles. Sem texto ao lado, ele pede a pasta que contém os
                      textos.
                    </p>
                  </div>
                </div>
              )}
            </div>
          </TabsContent>
        </Tabs>
      )}

      {ti.error ? (
        <div
          className="rounded-md border border-destructive/50 bg-destructive/10 p-2 text-sm text-destructive"
          role="alert"
        >
          <p className="font-semibold">Aviso</p>
          <p className="mt-0.5 break-all">{ti.error}</p>
        </div>
      ) : null}

      <div className="flex shrink-0 items-center gap-2">
        <span className="mr-auto text-xs text-muted-foreground">
          {tab === 'file'
            ? fileReady
              ? '1 par pronto'
              : 'Nenhum par pronto'
            : ti.scan
              ? `${ti.scan.compatible_binaries} binário(s) · ${ti.scan.compatible_texts} texto(s)`
              : 'Nenhuma pasta escaneada'}
          {ti.status === 'importing' ? ' · importando…' : ''}
          {ti.status === 'previewing' ? ' · validando…' : ''}
        </span>
        <Button type="button" variant="ghost" disabled={ti.busy} onClick={close}>
          Fechar
        </Button>
        <Button type="button" disabled={ti.busy || !ti.supported || !ready} onClick={onImport}>
          {ti.status === 'importing' ? (
            <Loader2 className="animate-spin" size={14} aria-hidden />
          ) : (
            <Upload size={14} aria-hidden />
          )}
          Importar
        </Button>
      </div>

      <ImportLoadingDialog
        open={ti.status === 'importing'}
        title="Importando texto…"
        detail="Gravando em imported/ ao lado do binário."
      />
    </div>
  );
}
