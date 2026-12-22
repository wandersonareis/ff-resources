import { AlertTriangle } from 'lucide-react';
import { artifactVersion, isLegacyArtifactVersion } from '../../lib/artifact-version';
import { Badge } from '../ui/badge';

export interface ImportVersionNoticeProps {
  /**
   * Versão do FORMATO do artefato importado (1–4), não a versão do jogo.
   * Ausente/0 = gramática legada sem declaração (v1): o aviso de legado
   * aparece sem número.
   */
  formatVersion: number | null | undefined;
}

/**
 * Aviso de identidade do artefato no resumo de import: na v4 as linhas são
 * endereçadas pela chave `gtk1` (textkey); nas versões legadas (v1–v3) o
 * import cai no caminho de compatibilidade da `SourceKey` (hash do
 * texto-fonte + ocorrência) e regrava em v4. É um bloco de apresentação:
 * a decisão de importar continua no backend.
 */
export function ImportVersionNotice({ formatVersion }: ImportVersionNoticeProps) {
  const declared = formatVersion !== null && formatVersion !== undefined && formatVersion > 0;
  const version = artifactVersion(formatVersion);

  if (isLegacyArtifactVersion(version)) {
    return (
      <div className="rounded-md border border-warning/50 bg-warning/10 p-2 text-sm text-warning">
        <p className="flex items-center gap-1.5 font-semibold">
          <AlertTriangle size={14} aria-hidden />
          {declared ? `Artefato legado v${version}` : 'Artefato legado'}
        </p>
        <p className="mt-0.5">
          Este artefato usa o caminho de compatibilidade pela <code>SourceKey</code> (hash do
          texto-fonte + ocorrência): a tradução é casada pela chave legada e regravada em v4 com
          identidade <code>gtk1</code>.
        </p>
      </div>
    );
  }

  return (
    <div className="flex flex-wrap items-center gap-2 text-sm">
      <Badge variant="outline">v{version} · gtk1</Badge>
      <span className="text-muted-foreground">
        Identidade <code>gtk1</code> (textkey): o import casa a chave lógica da linha, independente
        da posição no arquivo.
      </span>
    </div>
  );
}
