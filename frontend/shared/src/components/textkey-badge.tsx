import { cn } from 'cn';
import { textKeyShortLabel, tryParseTextKey } from '../lib/textkey';
import { Badge } from './ui/badge';

export interface TextKeyBadgeProps {
  /** Chave gtk1 completa (ex.: `row.key`); ausente/inválida = sem badge. */
  value: string | null | undefined;
  className?: string;
}

/**
 * Badge da identidade `gtk1` de uma linha: mostra a forma curta
 * (título/plataforma/part/locale/lado) e guarda a chave completa no `title`.
 * Trunca com quebra em qualquer ponto para uma chave comprida nunca estourar
 * o layout.
 */
export function TextKeyBadge({ value, className }: TextKeyBadgeProps) {
  const key = tryParseTextKey(value);
  if (!key) return null;
  return (
    <Badge
      variant="outline"
      title={value ?? undefined}
      className={cn(
        'max-w-full min-w-0 justify-start overflow-hidden font-mono text-[11px] font-normal',
        className,
      )}
    >
      <span className="line-clamp-1 min-w-0 whitespace-normal break-all">
        {textKeyShortLabel(key)}
      </span>
    </Badge>
  );
}
