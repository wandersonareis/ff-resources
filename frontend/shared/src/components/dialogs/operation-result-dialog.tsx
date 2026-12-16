'use client';

import { cn } from 'cn';
import { AlertTriangle, CheckCircle2, Copy, FolderOpen, XCircle } from 'lucide-react';
import { useState } from 'react';
import type {
  OperationResult,
  OperationResultSection,
  OperationResultTone,
} from '../../app/operation-result-store';
import { copyTextToClipboard } from '../../editor/clipboard';
import { Button } from '../ui/button';
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '../ui/dialog';

const TONE_ICON: Record<OperationResultTone, typeof CheckCircle2> = {
  success: CheckCircle2,
  warning: AlertTriangle,
  error: XCircle,
};

const TONE_ICON_CLASS: Record<OperationResultTone, string> = {
  success: 'text-success',
  warning: 'text-warning',
  error: 'text-destructive',
};

const TONE_TEXT_CLASS: Record<OperationResultTone, string> = {
  success: 'text-muted-foreground',
  warning: 'text-warning',
  error: 'text-destructive',
};

/**
 * Corpo presentacional do resultado final (usado pelo modal de conclusão e
 * pelo estado final do ProgressModal). O caminho de destino é mostrado como
 * LINK clicável — clicar abre no Explorer/Finder (onReveal); não há botão
 * separado de "Abrir".
 */
export function OperationResultContent({
  result,
  onReveal,
}: {
  result: OperationResult;
  onReveal?: (path: string) => void;
}) {
  const Icon = TONE_ICON[result.tone] ?? CheckCircle2;
  const iconClass = TONE_ICON_CLASS[result.tone] ?? TONE_ICON_CLASS.success;
  return (
    <div className="min-w-0 space-y-2 py-2" role="status">
      <div className="flex justify-center">
        <Icon className={cn('size-14', iconClass)} aria-label={result.title} />
      </div>
      <p className={cn('text-center text-sm', TONE_TEXT_CLASS[result.tone])}>
        {result.summary || result.title}
      </p>
      {result.destination ? (
        <div className="flex min-w-0 justify-center px-2 text-center text-xs">
          <DestinationLink path={result.destination} onReveal={onReveal} />
        </div>
      ) : null}
      {result.sections && result.sections.length > 0 ? (
        <div className="space-y-2">
          {result.sections.map((section) => (
            <ResultSection key={section.title} section={section} />
          ))}
        </div>
      ) : null}
    </div>
  );
}

function DestinationLink({ path, onReveal }: { path: string; onReveal?: (path: string) => void }) {
  if (!onReveal) {
    return <span className="font-mono break-all text-muted-foreground">{path}</span>;
  }
  return (
    <button
      type="button"
      title="Abrir no Explorer"
      onClick={() => onReveal(path)}
      className="inline-flex min-w-0 max-w-full cursor-pointer items-center gap-1 text-left font-mono break-all text-primary underline decoration-dotted underline-offset-2 hover:decoration-solid"
    >
      <FolderOpen size={12} className="shrink-0" aria-hidden />
      <span className="break-all">{path}</span>
    </button>
  );
}

/** Linhas visíveis por seção antes do "… e mais N". */
const SECTION_VISIBLE_ITEMS = 5;

function ResultSection({ section }: { section: OperationResultSection }) {
  const [copied, setCopied] = useState(false);
  const toneClass =
    section.tone === 'warning'
      ? 'text-warning'
      : section.tone === 'error'
        ? 'text-destructive'
        : 'text-muted-foreground';
  const copy = (): void => {
    void copyTextToClipboard(section.items.join('\n')).then((ok) => {
      if (!ok) return;
      setCopied(true);
      window.setTimeout(() => setCopied(false), 1200);
    });
  };
  const visible = section.items.slice(0, SECTION_VISIBLE_ITEMS);
  const hidden = section.items.length - visible.length;
  return (
    <div className={cn('rounded-md border border-border/70 p-2 text-xs', toneClass)}>
      <div className="flex items-center justify-between gap-2">
        <p className="font-semibold">{section.title}</p>
        {section.items.length > 0 ? (
          <Button
            type="button"
            variant="outline"
            size="sm"
            className="h-6 shrink-0 gap-1 px-1.5 text-[11px] text-foreground"
            title="Copiar as linhas como texto"
            onClick={copy}
          >
            <Copy size={11} aria-hidden />
            {copied ? 'Copiado' : 'Copiar'}
          </Button>
        ) : null}
      </div>
      <ul className="mt-1 max-h-40 space-y-0.5 overflow-y-auto pr-1 font-mono text-[11px] break-all">
        {visible.map((item) => (
          <li key={item}>{item}</li>
        ))}
        {hidden > 0 ? <li className="text-muted-foreground">… e mais {hidden}</li> : null}
      </ul>
    </div>
  );
}

export function OperationResultDialog({
  open,
  result,
  onOpenChange,
  onReveal,
}: {
  open: boolean;
  result: OperationResult | null;
  onOpenChange: (open: boolean) => void;
  onReveal?: (path: string) => void;
}) {
  return (
    <Dialog open={open && result !== null} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        {result ? (
          <>
            <DialogHeader>
              <DialogTitle>{result.title}</DialogTitle>
              <DialogDescription className="sr-only">Resultado da operação</DialogDescription>
            </DialogHeader>
            <OperationResultContent result={result} onReveal={onReveal} />
          </>
        ) : null}
      </DialogContent>
    </Dialog>
  );
}
