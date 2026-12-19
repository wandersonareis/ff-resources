import type { YkdItem, YkdResource, YkdScreen } from '@ff-resources/ui/dto';
import { useMemo, useState } from 'react';
import { toast } from 'sonner';
import type { EntryView } from '@/components/entry-view/entry-view-store';
import { ykdBlockLabel, ykdResourceLabel } from './ykd-model';

const CLIP_PRIORITY = ['in', 'loop', 'loop_seek', 'out'];

function clipOrder(a: string, b: string): number {
  const ia = CLIP_PRIORITY.indexOf(a);
  const ib = CLIP_PRIORITY.indexOf(b);
  if (ia !== -1 || ib !== -1) {
    if (ia === -1) return 1;
    if (ib === -1) return -1;
    return ia - ib;
  }
  return a.localeCompare(b);
}

interface AtlasGroup {
  texture: string;
  resources: YkdResource[];
  occurrences: YkdItem[];
}

export function YkdAnimationsView({ view, screen }: { view: EntryView; screen: YkdScreen }) {
  const blocks = sceneBlocks(screen);
  const resources = useMemo(() => {
    const map = new Map<number, YkdResource>();
    for (const resource of screen.resources ?? []) map.set(resource.index, resource);
    return map;
  }, [screen.resources]);

  const clips = useMemo(() => {
    const map = new Map<string, number[]>();
    blocks.forEach((block, ordinal) => {
      for (const clip of block.entries ?? []) {
        const list = map.get(clip) ?? [];
        if (!list.includes(ordinal)) list.push(ordinal);
        map.set(clip, list);
      }
    });
    return [...map.entries()].sort((a, b) => clipOrder(a[0], b[0]));
  }, [blocks]);

  const [selectedClip, setSelectedClip] = useState('');
  const activeClip = clips.find(([name]) => name === selectedClip) ?? clips[0] ?? null;

  const groups = useMemo<AtlasGroup[]>(() => {
    const editableByTexture = new Map<string, YkdResource[]>();
    for (const resource of screen.resources ?? []) {
      if ((resource.type !== 0 && resource.type !== 5) || !resource.texture) continue;
      const list = editableByTexture.get(resource.texture) ?? [];
      list.push(resource);
      editableByTexture.set(resource.texture, list);
    }
    const editableIndexes = new Set<number>();
    for (const list of editableByTexture.values()) {
      for (const resource of list) editableIndexes.add(resource.index);
    }
    const occurrenceMap = new Map<string, YkdItem[]>();
    for (const item of screen.items ?? []) {
      if (item.kind !== 'sprite') continue;
      if (!editableIndexes.has(item.resourceIndex)) continue;
      const key = item.texture ?? '';
      const list = occurrenceMap.get(key) ?? [];
      list.push(item);
      occurrenceMap.set(key, list);
    }
    return [...editableByTexture.entries()]
      .map(([texture, list]) => ({
        texture,
        resources: [...list].sort((a, b) => a.index - b.index),
        occurrences: [...(occurrenceMap.get(texture) ?? [])].sort(
          (a, b) => a.blockIndex - b.blockIndex || (a.refIndex ?? 0) - (b.refIndex ?? 0),
        ),
      }))
      .sort((a, b) => a.texture.localeCompare(b.texture));
  }, [screen.resources, screen.items]);

  const [applyingKey, setApplyingKey] = useState<string | null>(null);
  const [groupName, setGroupName] = useState('');
  const activeGroup = groups.find((group) => group.texture === groupName) ?? groups[0] ?? null;

  const reassign = async (item: YkdItem, resourceIndex: number): Promise<void> => {
    const key = `${item.blockIndex}:${item.refIndex ?? 0}`;
    setApplyingKey(key);
    try {
      await view.actions.applyYkdResourceRef({
        blockIndex: item.blockIndex,
        refIndex: item.refIndex ?? 0,
        resourceIndex,
      });
      toast.success('Vínculo do sprite atualizado in-place em mods/.');
    } catch (error) {
      toast.error(error instanceof Error ? error.message : String(error));
    } finally {
      setApplyingKey(null);
    }
  };

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-3 overflow-auto rounded-md border border-border p-3 text-xs">
      <section className="space-y-2">
        <div>
          <h3 className="font-medium">Clipes de animação</h3>
          <p className="leading-4 opacity-70">
            Nomes lidos dos blocos do YKD. Esta aba não reproduz os keyframes; a edição abaixo é a
            segura in-place (só recortes e vínculos já existentes, sem criar/apagar recursos).
          </p>
        </div>
        {clips.length === 0 ? (
          <p className="opacity-60">Esta tela não tem clipes de animação nos blocos.</p>
        ) : (
          <>
            <div className="flex flex-wrap gap-1">
              {clips.map(([name, ordinals]) => (
                <button
                  key={name}
                  type="button"
                  className={`rounded border px-2 py-0.5 ${
                    activeClip?.[0] === name
                      ? 'border-primary bg-primary/15 text-primary'
                      : 'border-border hover:bg-muted'
                  }`}
                  onClick={() => setSelectedClip(name)}
                >
                  {name} <span className="opacity-60">×{ordinals.length}</span>
                </button>
              ))}
            </div>
            {activeClip ? (
              <div className="max-h-40 overflow-auto rounded border border-border">
                <table className="w-full text-xs">
                  <thead className="sticky top-0 bg-background text-left">
                    <tr>
                      <th className="px-1.5 py-1">bloco</th>
                      <th className="px-1.5 py-1">tipo</th>
                      <th className="px-1.5 py-1">rótulo</th>
                    </tr>
                  </thead>
                  <tbody>
                    {activeClip[1].map((ordinal) => {
                      const block = blocks[ordinal];
                      return (
                        <tr key={ordinal} className="border-t border-border/60">
                          <td className="px-1.5 py-0.5 font-mono">#{ordinal}</td>
                          <td className="px-1.5 py-0.5 tabular-nums">{block.type}</td>
                          <td className="px-1.5 py-0.5 opacity-80">
                            {ykdBlockLabel(block, resources)}
                          </td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>
            ) : null}
          </>
        )}
      </section>

      <section className="space-y-2">
        <div>
          <h3 className="font-medium">Ocorrências e repetições (edição segura)</h3>
          <p className="leading-4 opacity-70">
            N = recortes existentes na atlas; M = ocorrências de sprite. Trocar o recurso de uma
            ocorrência só redistribui os IDs existentes — não cria um recorte novo nem muda o
            tamanho do arquivo.
          </p>
        </div>
        {activeGroup ? (
          <>
            <div className="flex flex-wrap items-center gap-2">
              <select
                value={activeGroup.texture}
                onChange={(event) => setGroupName(event.target.value)}
                className="rounded border bg-background px-1.5 py-0.5 text-xs"
                title="Atlas"
              >
                {groups.map((group) => {
                  const unique = new Set(group.occurrences.map((item) => item.resourceIndex)).size;
                  return (
                    <option key={group.texture} value={group.texture}>
                      {group.texture} · {group.resources.length} recortes ·{' '}
                      {group.occurrences.length} ocorrências · {unique} usados
                    </option>
                  );
                })}
              </select>
              <RepeatSummary group={activeGroup} />
            </div>
            <div className="max-h-64 overflow-auto rounded border border-border">
              <table className="w-full text-xs">
                <thead className="sticky top-0 bg-background text-left">
                  <tr>
                    <th className="px-1.5 py-1">bloco</th>
                    <th className="px-1.5 py-1">ref</th>
                    <th className="px-1.5 py-1">recurso</th>
                  </tr>
                </thead>
                <tbody>
                  {activeGroup.occurrences.map((item) => {
                    const key = `${item.blockIndex}:${item.refIndex ?? 0}`;
                    return (
                      <tr key={key} className="border-t border-border/60">
                        <td className="px-1.5 py-0.5 font-mono">#{item.blockIndex}</td>
                        <td className="px-1.5 py-0.5 font-mono opacity-70">{item.refIndex ?? 0}</td>
                        <td className="px-1.5 py-0.5">
                          <select
                            value={item.resourceIndex}
                            disabled={applyingKey === key}
                            onChange={(event) => void reassign(item, Number(event.target.value))}
                            className="max-w-[220px] rounded border bg-background px-1 py-0.5 text-[11px]"
                            title={ykdResourceLabel(
                              resources.get(item.resourceIndex),
                              item.resourceIndex,
                            )}
                          >
                            {activeGroup.resources.map((resource) => (
                              <option key={resource.index} value={resource.index}>
                                #{resource.index} · ({resource.sourceX},{resource.sourceY}){' '}
                                {resource.sourceWidth}×{resource.sourceHeight}
                              </option>
                            ))}
                          </select>
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
          </>
        ) : (
          <p className="opacity-60">Nenhum sprite com recorte editável nesta tela.</p>
        )}
      </section>
    </div>
  );
}

function sceneBlocks(screen: YkdScreen) {
  return screen.blocks ?? [];
}

function RepeatSummary({ group }: { group: AtlasGroup }) {
  const counts = new Map<number, number>();
  for (const item of group.occurrences) {
    counts.set(item.resourceIndex, (counts.get(item.resourceIndex) ?? 0) + 1);
  }
  const repeats = [...counts.entries()]
    .filter(([, count]) => count > 1)
    .sort((a, b) => a[0] - b[0]);
  return (
    <span className="opacity-70">
      {repeats.length > 0
        ? `repetidas: ${repeats.map(([index, count]) => `#${index} ×${count}`).join(', ')}`
        : 'sem repetidas'}
    </span>
  );
}
