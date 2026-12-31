import type { BatchResult } from '../dto';
import type { GameApi } from './GameApi';

// Contrato da janela /w/#text-import (appmenu): import APONTADO avulso de
// texto — um binário + seu texto compatível (aba Arquivo) ou pasta de binários
// + pasta de textos (aba Pasta). Os campos seguem as tags JSON dos DTOs Go
// (internal/shared/dto/textimport.go).

/** Info (somente leitura) do escopo gtk1 casado do artefato. */
export interface PointedTextGtkInfo {
  label: string;
  title?: string;
  version?: string;
  platform?: string;
  part?: string;
  variant?: string;
  locales?: string[];
  src?: string;
  dst?: string;
}

export interface PointedTextImportBinary {
  path: string;
  name: string;
  size?: number;
  format?: string;
  version?: string;
  platform?: string;
  part?: string;
  variant?: string;
  locale?: string;
  unit?: string;
  valid: boolean;
  error?: string;
  text_path?: string;
  text_name?: string;
  text_format?: string;
  format_version?: number;
  matched_rows?: number;
  gtk?: PointedTextGtkInfo[];
}

export interface PointedTextImportText {
  path: string;
  name: string;
  size?: number;
  format?: string;
  format_version?: number;
  compatible: boolean;
  matched_binaries?: number;
  matched_units?: number;
  matched_rows?: number;
  error?: string;
  reason?: string;
  gtk?: PointedTextGtkInfo[];
}

export interface PointedTextImportProbeRequest {
  binary: string;
  text?: string;
}

export interface PointedTextImportApplyPair {
  binary: string;
  text: string;
}

export interface PointedTextImportProbe {
  binary: PointedTextImportBinary;
  text?: PointedTextImportText;
  auto_text?: string;
  needs_text: boolean;
  pair?: PointedTextImportApplyPair;
  compatible_binaries: number;
  compatible_texts: number;
  gtk?: PointedTextGtkInfo[];
  warnings: string[];
  errors: string[];
}

export interface PointedTextImportScanRequest {
  directory: string;
  text_directory?: string;
}

export interface PointedTextImportScan {
  directory: string;
  text_directory?: string;
  binaries: PointedTextImportBinary[];
  binaries_truncated?: boolean;
  texts: PointedTextImportText[];
  texts_truncated?: boolean;
  compatible_binaries: number;
  compatible_texts: number;
  paired_binaries: number;
  needs_text_folder: boolean;
  text_found_locally: boolean;
  gtk?: PointedTextGtkInfo[];
  versions?: string[];
  platforms?: string[];
  warnings: string[];
  errors: string[];
}

export interface PointedTextImportApplyRequest {
  binary?: string;
  text?: string;
  binary_folder?: string;
  text_folder?: string;
}

/**
 * Métodos opcionais do adapter do app para a janela text-import. Declarados à
 * parte de GameApi (mesmo padrão de multiImport) para manter o arquivo
 * principal estável; os adapters dos apps implementam ambos.
 */
export interface TextImportApi {
  selectImportTextBinary?(): Promise<string>;
  selectImportTextArtifact?(): Promise<string>;
  selectImportTextBinaryFolder?(): Promise<string>;
  selectImportTextTextFolder?(): Promise<string>;
  previewPointedTextImport?(req: PointedTextImportProbeRequest): Promise<PointedTextImportProbe>;
  scanPointedTextImportFolder?(req: PointedTextImportScanRequest): Promise<PointedTextImportScan>;
  importPointedText?(req: PointedTextImportApplyRequest): Promise<BatchResult>;
}

export type TextImportGameApi = GameApi & TextImportApi;
