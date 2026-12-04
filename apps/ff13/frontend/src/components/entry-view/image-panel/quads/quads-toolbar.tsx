import { Button } from '@/components/ui/button';
import type { TextureGroupDTO } from './quads-model';

export function QuadsToolbar({
  groups,
  activeTex,
  showScene,
  onSelectTex,
  onToggleScene,
}: {
  groups: TextureGroupDTO[];
  activeTex: number;
  showScene: boolean;
  onSelectTex: (index: number) => void;
  onToggleScene: () => void;
}) {
  if (groups.length <= 1) return null;

  return (
    <div className="flex flex-wrap items-center gap-1">
      {groups.map((group, index) => (
        <Button
          key={group.name}
          size="sm"
          variant={index === activeTex ? 'default' : 'outline'}
          title={`Quads que usam a textura ${group.name}`}
          onClick={() => onSelectTex(index)}
        >
          {group.name.slice(0, 12)} · {group.width}×{group.height} · {group.quads.length}q
        </Button>
      ))}
      <Button
        size="sm"
        variant={showScene ? 'default' : 'outline'}
        title="Mostra/oculta a caixa de posições (cena)"
        onClick={onToggleScene}
      >
        Cena {showScene ? 'on' : 'off'}
      </Button>
    </div>
  );
}
