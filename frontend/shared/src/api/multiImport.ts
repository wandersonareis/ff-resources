import type { GameApi } from './GameApi';

// Contrato da janela /w/#multi-import (appmenu): o import multi-escopo lê a
// pasta compartilhada <mods>/translated/text e aplica as plataformas/
// versões selecionadas, independente da aba/plataforma/versão ativa.
// Os campos seguem as tags JSON dos DTOs Go (internal/shared/dto/multiimport.go).

export interface MultiImportFormat {
  format: string;
  files: number;
  newest_unix?: number;
}

export interface MultiImportAvailability {
  platform: string;
  version: string;
  rows?: number;
  units?: number;
}

export interface MultiImportSelection {
  format?: string;
  platforms: string[];
  versions: string[];
}

export interface MultiImportScope {
  platform: string;
  version: string;
  rows?: number;
  units?: number;
  applied?: number;
  changed?: number;
  conflicts?: number;
  skipped?: number;
  error?: string;
  reason?: string;
}

export interface MultiImportPreview {
  root: string;
  format: string;
  available_formats: MultiImportFormat[];
  /** Plataformas/versões DETECTADAS nos artefatos (chips ativados por padrão). */
  platforms: string[];
  versions: string[];
  /** Todas as opções do app (chips das ausentes ficam desativados). */
  platform_options?: string[];
  version_options?: string[];
  availability: MultiImportAvailability[];
  scopes: MultiImportScope[];
  warnings: string[];
  errors: string[];
}

export interface MultiImportResult {
  root: string;
  format: string;
  platforms: string[];
  versions: string[];
  scopes: MultiImportScope[];
  applied: number;
  changed: number;
  warnings: string[];
  errors: string[];
}

/**
 * Métodos opcionais do adapter do app para a janela multi-import. São
 * declarados à parte de GameApi para manter o contrato compartilhado sem
 * mexer no arquivo principal; os adapters dos apps implementam ambos.
 */
export interface MultiImportApi {
  previewImportMulti?(sel: MultiImportSelection): Promise<MultiImportPreview>;
  importMulti?(sel: MultiImportSelection): Promise<MultiImportResult>;
}

export type MultiImportGameApi = GameApi & MultiImportApi;
