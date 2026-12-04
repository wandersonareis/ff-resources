import { Checkbox } from '@/components/ui/checkbox';
import { Label } from '@/components/ui/label';

export function ConfigModsSection({
  enableMods,
  skipIdenticalText,
  onToggleMods,
  onSkipIdenticalChange,
}: {
  enableMods: boolean;
  skipIdenticalText: boolean;
  onToggleMods: (value: boolean) => void;
  onSkipIdenticalChange: (value: boolean) => void;
}) {
  return (
    <>
      <div className="flex items-start gap-2 pt-2">
        <Checkbox
          id="EnableMods"
          checked={enableMods}
          onCheckedChange={(value) => onToggleMods(Boolean(value))}
        />
        <div className="grid gap-1 leading-none">
          <Label htmlFor="EnableMods" className="cursor-pointer">
            Preferir binários traduzidos (mods)
          </Label>
          <p className="text-xs text-muted-foreground">
            Ligado, a tabela mostra a tradução de <code className="mx-1">mods/</code>; desligado,
            mostra o original de <code className="mx-1">data/</code>. O export sempre usa o original
            como fonte e a tradução como destino.
          </p>
        </div>
      </div>

      <div className="flex items-start gap-2 pt-2">
        <Checkbox
          id="SkipIdenticalText"
          checked={skipIdenticalText}
          onCheckedChange={(value) => onSkipIdenticalChange(Boolean(value))}
        />
        <div className="grid gap-1 leading-none">
          <Label htmlFor="SkipIdenticalText" className="cursor-pointer">
            Pular linhas idênticas no import de texto
          </Label>
          <p className="text-xs text-muted-foreground">
            Ao importar artefatos de texto, ignora linhas cujo value é igual ao texto atual do ZTR
            ou ao original/pristine. Não se aplica a import de binário pronto; as chaves continuam
            validadas.
          </p>
        </div>
      </div>
    </>
  );
}
