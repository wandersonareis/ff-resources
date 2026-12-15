'use client';

import {
  ChevronDown,
  ChevronRight,
  File as FileIcon,
  FileText,
  Folder,
  FolderOpen,
  Image as ImageIcon,
  Loader2,
} from 'lucide-react';
import { memo } from 'react';
import {
  entryCheckStateByKind,
  entryNodeId,
  hasSelectableContent,
  nextCheckState,
  type SideNode,
  TEXT_ROOT_NODE_ID,
} from '../../../app/content-tree/model';
import { Button } from '../../ui/button';
import { Checkbox } from '../../ui/checkbox';
import { useContentTree } from './tree-context';

/**
 * Item recursivo da árvore. `node` e `depth` são as ÚNICAS props: expansão,
 * seleção, checkboxes e ações vêm do contexto, então a recursão não repassa
 * nada adiante.
 *
 * MEMOIZADO: com o valor do contexto estável, um nó só re-renderiza quando o
 * PRÓPRIO nó muda (expansão/seleção/marcação) — mudanças de estado da view
 * que não tocam no nó passam reto.
 */
export const TreeItem = memo(function TreeItem({ node, depth }: { node: SideNode; depth: number }) {
  const {
    expanded,
    selectedId,
    selectedByKind,
    selectedByKindFilelist,
    nodeState,
    typeLabels,
    typeIcons,
    renderItem,
    onToggle,
    onSelect,
    onCheck,
  } = useContentTree();
  // Fonte da marcação: nó do filelist lê o mapa do filelist; os demais, o de
  // data/. Marcar numa árvore nunca aparece marcada na outra.
  const byKind = node.filelist && selectedByKindFilelist ? selectedByKindFilelist : selectedByKind;

  // Nó ainda sem filhos carregados também pode ser expansível: o chevron
  // aparece ANTES da listagem chegar.
  const hasChildren = (!!node.children && node.children.length > 0) || (node.expandable ?? false);
  const isExpanded = expanded.has(node.id);
  const isSelected = node.entry ? selectedId === entryNodeId(node.entry) : false;
  // Raiz de kind (Eventos/Sistema/Dicionário…) TEM checkbox tri-state:
  // marcar ela marca o kind inteiro (o backend deduplica para o artefato
  // bulk único). O agrupamento `Texto` e as raízes de imagem NÃO têm —
  // `Texto` é só visual (sem kind) e imagens seguem pela marcação de
  // folha/grupo, que alimenta extrair/deletar.
  const isTextRoot = node.id === TEXT_ROOT_NODE_ID || node.id.startsWith('kind:images');
  // Marcável quando TEM conteúdo de entrada (folha ou descendentes já
  // carregados) OU quando pode carregá-lo (container/índice expansível) — a
  // pasta estática com só containers fechados também entra, senão ela ficava
  // sem checkbox até um container ser aberto. O `kind` do nó NÃO é requisito:
  // um grupo pode misturar texto e imagem.
  const selectable = !isTextRoot && hasSelectableContent(node);
  // O app pode sobrepor regras de checkbox/atributos (ex.: containers do FFX).
  const custom = nodeState?.(node);
  const hasCheckbox = custom?.hasCheckbox ?? selectable;
  // Rótulo do nó é o nome que veio do backend (arquivo/pasta, não traduzido).
  // Só quando o label é a PRÓPRIA categoria (`system`, `event`…) o frontend
  // troca pelo rótulo i18n — assim nome de arquivo nunca vira "Arquivo".
  const typeLabel = typeLabels?.[node.type ?? ''];
  const displayLabel = typeLabel && node.label === node.type ? typeLabel : node.label;
  const customIcon = typeIcons?.[node.type ?? ''];

  const checked = custom?.checked ?? (selectable ? entryCheckStateByKind(node, byKind) : false);

  const defaultRow = (
    <div
      style={{ paddingLeft: depth * 16 }}
      className="flex items-center pr-1 pb-1"
      title={node.hint}
      data-node-id={node.id}
      data-node-kind={node.kind}
      data-node-label={node.label}
      data-node-readonly={node.readOnly ? 'true' : undefined}
      data-node-entry={node.entry ? 'true' : undefined}
      data-node-entry-id={node.entry?.id}
      data-node-filelist={node.filelistRoot ? 'true' : undefined}
      data-node-filelist-root={node.filelistRoot}
      data-node-filelist-path={node.filelistPath ?? ''}
      data-node-filelist-file={node.filelistRoot && !hasChildren ? 'true' : undefined}
      {...custom?.attributes}
    >
      {node.loading ? (
        <span className="w-8 shrink-0 grid place-items-center opacity-60">
          <Loader2 size={16} className="animate-spin" aria-hidden />
          <span className="sr-only">{`Carregando ${node.label}`}</span>
        </span>
      ) : hasChildren ? (
        <Button
          variant="ghost"
          size="icon"
          className="size-8 shrink-0"
          onClick={() => onToggle(node)}
          aria-label={`Alternar ${node.label}`}
        >
          {isExpanded ? <ChevronDown size={20} /> : <ChevronRight size={20} />}
        </Button>
      ) : (
        <span className="w-8 shrink-0" />
      )}
      {hasCheckbox ? (
        <Checkbox
          className="mr-1"
          checked={checked}
          /* O Radix pede `true` quando `indeterminate`: quem decide o alvo é
               o modelo (nextCheckState), senão grupo com subárvore não listada
               fica preso em "só marca". `custom?.checked` é o estado que o
               app injetou (navegador de container): sem ele o modelo olharia
               só `selectedByKind` e um nó marcado pela seleção do container
               nunca desmarcaria. */
          onCheckedChange={() => void onCheck(node, nextCheckState(node, byKind, custom?.checked))}
          aria-label={`Selecionar ${node.label}`}
        />
      ) : null}
      <Button
        variant="ghost"
        size="sm"
        data-node-button
        className={`w-full justify-start text-left min-w-0 focus-visible:bg-primary/10 focus-visible:ring-1 focus-visible:ring-primary focus-visible:outline-none ${
          isSelected ? 'bg-primary/10 ring-1 ring-primary text-primary' : ''
        }`}
        onClick={() => onSelect(node)}
      >
        {/* Ícone: o frontend pode sobrescrever por `type` (typeIcons). Sem
              override, mantém a régua padrão (pasta/arquivo/imagem). */}
        {customIcon ??
          (node.entry ? (
            node.entry.kind === 'images' ? (
              <ImageIcon size={18} className="mr-2 shrink-0" />
            ) : (
              <FileText size={18} className="mr-2 shrink-0" />
            )
          ) : node.unsupported ? (
            <FileIcon size={18} className="mr-2 shrink-0 opacity-70" />
          ) : isExpanded ? (
            <FolderOpen size={18} className="mr-2 shrink-0" />
          ) : (
            <Folder size={18} className="mr-2 shrink-0" />
          ))}
        <span className="min-w-0 flex-1 truncate">{displayLabel}</span>
      </Button>
    </div>
  );

  return (
    <div>
      {renderItem ? renderItem(node, depth, defaultRow) : defaultRow}
      {hasChildren && isExpanded
        ? (node.children ?? []).map((child) => (
            <TreeItem key={child.id} node={child} depth={depth + 1} />
          ))
        : null}
    </div>
  );
});
