import { Check, ChevronDown } from 'lucide-react';
import { OptionHelp } from '@/components/dialogs/option-help';
import { Button } from '@/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
  type AppConfig,
  commitDefaultLanguage,
  commitTargetLanguage,
} from '@/lib/ffx/config-store';
import { languageLabel } from '@/lib/ffx/language-labels';

export function ConfigLanguageSection({
  config,
  sourceLabel,
  sourceLanguages,
  targetDraft,
  setTargetDraft,
}: {
  config: AppConfig;
  sourceLabel: string;
  sourceLanguages: string[];
  targetDraft: string;
  setTargetDraft: (value: string) => void;
}) {
  return (
    <div className="grid grid-cols-2 gap-3 border-t pt-3">
      <div className="grid gap-1.5">
        <div className="flex items-center gap-1">
          <Label htmlFor="DefaultLanguage">Idioma fonte (source)</Label>
          <OptionHelp label="Ajuda: idioma fonte">
            <p>
              Define qual arquivo é o texto original/editável e qual idioma é exigido nas imagens
              com sufixo. Unidades sem esse idioma são ignoradas no{' '}
              <code className="mx-1">/data</code>.
            </p>
          </OptionHelp>
        </div>
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button
              id="DefaultLanguage"
              type="button"
              variant="outline"
              className="h-9 w-full justify-between px-2 font-normal"
            >
              <span className="truncate">{sourceLabel}</span>
              <ChevronDown size={14} />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="start" className="min-w-56">
            <DropdownMenuLabel className="text-muted-foreground">Idiomas</DropdownMenuLabel>
            <DropdownMenuSeparator />
            {sourceLanguages.map((code) => {
              const selected = code === config.defaultLanguage;
              return (
                <DropdownMenuItem
                  key={code}
                  onSelect={() => void commitDefaultLanguage(code)}
                  className="grid grid-cols-[1fr_1rem_auto] gap-2"
                >
                  <span className="truncate">{languageLabel(code)}</span>
                  {selected ? (
                    <Check size={14} className="text-primary" aria-label="Selecionado" />
                  ) : (
                    <span aria-hidden="true" />
                  )}
                  <span className="text-xs text-muted-foreground">{code}</span>
                </DropdownMenuItem>
              );
            })}
          </DropdownMenuContent>
        </DropdownMenu>
      </div>

      <div className="grid gap-1.5">
        <div className="flex items-center gap-1">
          <Label htmlFor="TargetLanguage">Idioma alvo (target)</Label>
          <OptionHelp label="Ajuda: idioma alvo">
            <p>
              Código de 2 letras do slot de tradução nos artefatos. O alias{' '}
              <code className="mx-1">br</code> continua aceitando{' '}
              <code className="mx-1">pt-BR</code> na leitura de arquivos antigos.
            </p>
          </OptionHelp>
        </div>
        <Input
          id="TargetLanguage"
          name="ff13-target-language"
          value={targetDraft}
          maxLength={2}
          placeholder="br"
          autoComplete="off"
          autoCorrect="off"
          autoCapitalize="none"
          spellCheck={false}
          data-lpignore="true"
          data-1p-ignore="true"
          onChange={(event) => setTargetDraft(event.target.value.toLowerCase())}
          onBlur={() => {
            const next = targetDraft.trim().toLowerCase();
            if (next.length === 2 && next !== config.targetLanguage) {
              void commitTargetLanguage(next);
            } else if (next !== config.targetLanguage) {
              setTargetDraft(config.targetLanguage);
            }
          }}
        />
      </div>
    </div>
  );
}
