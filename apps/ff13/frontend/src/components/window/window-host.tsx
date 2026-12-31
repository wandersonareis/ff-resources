import { OperationResultHost } from '@ff-resources/ui';
import { Window } from '@wailsio/runtime';
import { lazy, Suspense, useEffect, useState } from 'react';
import { LogPanelControls } from '@/components/log-panel-controls';
import { ConfigWindowContent } from '@/components/window/config-window';
import { LogWindowContent } from '@/components/window/log-window';
import { WindowChrome } from '@/components/window/window-chrome';

/** O corpo do conversor só carrega quando esta janela abre. */
const LazyConvertWindowContent = lazy(() =>
  import('@/components/window/convert-window').then((module) => ({
    default: module.ConvertWindowContent,
  })),
);

function ConvertWindowContent() {
  return (
    <Suspense fallback={null}>
      <LazyConvertWindowContent />
    </Suspense>
  );
}

/** O corpo do extrair imagens só carrega quando esta janela abre. */
const LazyImageExtractWindowContent = lazy(() =>
  import('@/components/appmenu/image-extract-window').then((module) => ({
    default: module.ImageExtractWindowContent,
  })),
);

function ImageExtractWindowContent() {
  return (
    <Suspense fallback={null}>
      <LazyImageExtractWindowContent />
    </Suspense>
  );
}

/** O corpo do importar imagens só carrega quando esta janela abre. */
const LazyImageImportWindowContent = lazy(() =>
  import('@/components/appmenu/image-import-window').then((module) => ({
    default: module.ImageImportWindowContent,
  })),
);

function ImageImportWindowContent() {
  return (
    <Suspense fallback={null}>
      <LazyImageImportWindowContent />
    </Suspense>
  );
}

/** O corpo do exportar texto só carrega quando esta janela abre. */
const LazyTextExportWindowContent = lazy(() =>
  import('@/components/appmenu/text-export-window').then((module) => ({
    default: module.TextExportWindowContent,
  })),
);

function TextExportWindowContent() {
  return (
    <Suspense fallback={null}>
      <LazyTextExportWindowContent />
    </Suspense>
  );
}

/** O corpo do importar texto só carrega quando esta janela abre. */
const LazyTextImportWindowContent = lazy(() =>
  import('@/components/appmenu/text-import-window').then((module) => ({
    default: module.TextImportWindowContent,
  })),
);

function TextImportWindowContent() {
  return (
    <Suspense fallback={null}>
      <LazyTextImportWindowContent />
    </Suspense>
  );
}

/** O corpo do export multi-escopo só carrega quando esta janela abre. */
const LazyMultiExportWindowContent = lazy(() =>
  import('@/components/appmenu/multi-export-window').then((module) => ({
    default: module.MultiExportWindowContent,
  })),
);

function MultiExportWindowContent() {
  return (
    <Suspense fallback={null}>
      <LazyMultiExportWindowContent />
    </Suspense>
  );
}

/** O corpo do importar multi-escopo só carrega quando esta janela abre. */
const LazyMultiImportWindowContent = lazy(() =>
  import('@/components/appmenu/multi-import-window').then((module) => ({
    default: module.MultiImportWindowContent,
  })),
);

function MultiImportWindowContent() {
  return (
    <Suspense fallback={null}>
      <LazyMultiImportWindowContent />
    </Suspense>
  );
}

/** O corpo do popular dados só carrega quando esta janela abre. */
const LazyPopulateWindowContent = lazy(() =>
  import('@/components/window/populate-window').then((module) => ({
    default: module.PopulateWindowContent,
  })),
);

function PopulateWindowContent() {
  return (
    <Suspense fallback={null}>
      <LazyPopulateWindowContent />
    </Suspense>
  );
}

/** O corpo do separar/unir só carrega quando a janela abre. */
const LazySplitJoinWindowContent = lazy(() =>
  import('@/components/window/splitjoin-window').then((module) => ({
    default: module.SplitJoinWindowContent,
  })),
);

function SeparateWindowContent() {
  return (
    <Suspense fallback={null}>
      <LazySplitJoinWindowContent initialOperation="separate" />
    </Suspense>
  );
}

function JoinWindowContent() {
  return (
    <Suspense fallback={null}>
      <LazySplitJoinWindowContent initialOperation="join" />
    </Suspense>
  );
}

/**
 * Host das janelas filhas: o backend cria a janela com URL "/w/#<nome>" e o
 * hash escolhe o conteúdo montado aqui dentro. Substitui a rota /w do Next.
 */
const WINDOWS: Record<
  string,
  {
    title: string;
    Content: () => React.JSX.Element;
    TitleExtra?: () => React.JSX.Element;
    /** Janela nasce no tamanho do spec e depois encolhe até o conteúdo. */
    fitContent?: boolean;
  }
> = {
  config: { title: 'Configurações', Content: ConfigWindowContent, fitContent: true },
  convert: { title: 'Conversor de artefatos', Content: ConvertWindowContent },
  separate: { title: 'Separar artefato', Content: SeparateWindowContent },
  join: { title: 'Unir artefatos', Content: JoinWindowContent },
  populate: { title: 'Popular dados', Content: PopulateWindowContent },
  'image-extract': { title: 'Extrair imagens', Content: ImageExtractWindowContent },
  'image-import': { title: 'Importar imagens', Content: ImageImportWindowContent },
  'text-export': { title: 'Exportar texto', Content: TextExportWindowContent },
  'text-import': { title: 'Importar texto', Content: TextImportWindowContent },
  'multi-export': { title: 'Exportar multi-escopo', Content: MultiExportWindowContent },
  'multi-import': { title: 'Importar multi-escopo', Content: MultiImportWindowContent },
  logs: {
    title: 'Logs',
    Content: LogWindowContent,
    TitleExtra: () => <LogPanelControls />,
  },
};

export function WindowHost() {
  const [name, setName] = useState<string | null>(null);

  useEffect(() => {
    setName(window.location.hash.slice(1) || null);
  }, []);

  const entry = name ? WINDOWS[name] : undefined;

  if (!entry) {
    // Hash desconhecido ou ausente: fecha para não deixar janela órfã.
    if (name !== null) {
      void Window.Close().catch(() => undefined);
    }
    return null;
  }

  const { title, Content, TitleExtra, fitContent } = entry;
  return (
    <WindowChrome
      title={title}
      titleExtra={TitleExtra ? <TitleExtra /> : undefined}
      fitContent={fitContent}
    >
      <Content />
      <OperationResultHost />
    </WindowChrome>
  );
}
