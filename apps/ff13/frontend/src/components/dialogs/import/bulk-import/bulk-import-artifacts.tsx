import type * as dto from '@ff-resources/ui/dto';
import { cn } from 'cn';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { ARTIFACT_STATE_LABELS, artifactStateClass, type BulkMode } from './bulk-import-labels';

export function BulkImportArtifacts({
  preview,
  mode,
  bin,
  texts,
  images,
  version,
}: {
  preview: dto.BulkImportPreview | null;
  mode: BulkMode;
  bin: number;
  texts: number;
  images: number;
  version: string;
}) {
  const artifacts = preview?.artifacts ?? [];

  return (
    <div className="space-y-1 rounded-md border p-2">
      <p className="text-xs font-medium text-muted-foreground">O que será aplicado</p>
      <p className="text-sm">
        {bin} binário(s) · {texts} texto(s) · {images} imagem(ns)
      </p>
      {mode !== 'binary' ? (
        <p className="text-sm">
          <b>{preview?.changed_texts ?? 0}</b> linha(s) modificada(s) a aplicar
        </p>
      ) : null}
      {(preview?.ignored_texts ?? 0) + (preview?.ignored_images ?? 0) > 0 ? (
        <p className="text-xs text-muted-foreground">
          Ignorados pela precedência: {preview?.ignored_texts ?? 0} texto(s) e{' '}
          {preview?.ignored_images ?? 0} imagem(ns).
        </p>
      ) : null}
      {(preview?.unchanged_texts ?? 0) > 0 ? (
        <p className="text-xs text-muted-foreground">
          {preview?.unchanged_texts} texto(s) sem alteração (idênticos ao original) — nada a
          aplicar.
        </p>
      ) : null}
      {(preview?.ignored_texts ?? 0) > 0 && mode === 'default' ? (
        <p className="text-xs text-warning">
          Já existe binário em mods/{version} para o mesmo alvo. Use o modo Texto/Imagem para
          reaplicar os textos.
        </p>
      ) : null}
      {mode !== 'binary' && artifacts.length > 0 ? (
        <div className="space-y-1 pt-1">
          <p className="text-xs font-medium text-muted-foreground">Por artefato</p>
          <Table containerClassName="max-h-48 overflow-auto rounded-md border">
            <TableHeader className="sticky top-0 z-5">
              <TableRow>
                <TableHead className="sticky top-0 z-5 bg-popover">Artefato</TableHead>
                <TableHead className="sticky top-0 z-5 bg-popover text-right">Unidades</TableHead>
                <TableHead className="sticky top-0 z-5 bg-popover text-right">Linhas</TableHead>
                <TableHead className="sticky top-0 z-5 bg-popover text-right">
                  Modificadas
                </TableHead>
                <TableHead className="sticky top-0 z-5 bg-popover">Situação</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {artifacts.map((artifact) => (
                <TableRow key={artifact.path}>
                  <TableCell
                    className="max-w-[18rem] truncate font-mono text-xs"
                    title={artifact.path}
                  >
                    {artifact.path}
                  </TableCell>
                  <TableCell className="text-right tabular-nums">{artifact.units}</TableCell>
                  <TableCell className="text-right tabular-nums">{artifact.rows}</TableCell>
                  <TableCell
                    className={cn(
                      'text-right tabular-nums',
                      artifact.changed > 0 && 'font-semibold',
                    )}
                  >
                    {artifact.changed}
                  </TableCell>
                  <TableCell className={cn('text-xs', artifactStateClass(artifact.state))}>
                    {ARTIFACT_STATE_LABELS[artifact.state] ?? artifact.state}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
          <p className="text-[11px] text-muted-foreground">
            “Modificadas” é a contagem do artefato; o total acima é o que será aplicado (binário
            vence e “Pular linhas” pode ignorar linhas).
          </p>
        </div>
      ) : null}
    </div>
  );
}
