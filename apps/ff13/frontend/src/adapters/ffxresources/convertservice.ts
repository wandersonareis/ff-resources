// Adaptador FF13 do serviço COMPARTILHADO do conversor
// (internal/platform/artifactconvert): delega para os bindings gerados.
// O perfil (par da config, identidade por chave) é injetado no Go, no
// registro do serviço — aqui só repassa path/formato/plataforma.
import {
  ConvertBatch as convertBatch,
  ConvertFile as convertFile,
  PlatformChoices as platformChoices,
  PreviewConvert as previewConvert,
  PreviewConvertBatch as previewConvertBatch,
  ScanConvertFolder as scanConvertFolder,
  SelectArtifactFile as selectArtifactFile,
  SelectArtifactFiles as selectArtifactFiles,
  SelectConvertFolder as selectConvertFolder,
} from '@/bindings/ffresources/internal/platform/artifactconvert/service';

/** Abre o seletor nativo de UM artefato; "" = cancelado ou fora do desktop. */
export function SelectArtifactFile(): Promise<string> {
  return selectArtifactFile() as Promise<string>;
}

/** Plataforma atual do perfil e as oferecidas no select do conversor. */
export function PlatformChoices(): Promise<any> {
  return platformChoices() as Promise<any>;
}

/** Lê o artefato e devolve o plano (sumário) da conversão. */
export function PreviewConvert(
  path: string,
  targetFormat: string,
  disableDedup: boolean,
  platform: string,
): Promise<any> {
  return previewConvert(path, targetFormat, disableDedup, platform) as Promise<any>;
}

/** Abre o seletor MULTI-arquivo do lote; [] = cancelado ou fora do desktop. */
export function SelectArtifactFiles(): Promise<string[]> {
  return selectArtifactFiles() as Promise<string[]>;
}

/** Abre o seletor nativo de PASTA do modo Pasta; "" = cancelado. */
export function SelectConvertFolder(): Promise<string> {
  return selectConvertFolder() as Promise<string>;
}

/** Lista os artefatos de texto sob a pasta (até 2 níveis). */
export function ScanConvertFolder(root: string): Promise<string[]> {
  return scanConvertFolder(root) as Promise<string[]>;
}

/** Plano do lote agrupado por destino, sem gravar nada. */
export function PreviewConvertBatch(
  paths: string[],
  targetFormat: string,
  disableDedup: boolean,
  platform: string,
): Promise<any> {
  return previewConvertBatch(paths, targetFormat, disableDedup, platform) as Promise<any>;
}

/** Grava o lote (vencedor por destino) e devolve o desfecho por arquivo. */
export function ConvertBatch(
  paths: string[],
  targetFormat: string,
  disableDedup: boolean,
  platform: string,
  overwrite: boolean,
): Promise<any> {
  return convertBatch(paths, targetFormat, disableDedup, platform, overwrite) as Promise<any>;
}

/** Grava o artefato convertido ao lado da entrada. */
export function ConvertFile(
  path: string,
  targetFormat: string,
  disableDedup: boolean,
  platform: string,
  overwrite: boolean,
): Promise<any> {
  return convertFile(path, targetFormat, disableDedup, platform, overwrite) as Promise<any>;
}
