import type * as dto from '@ff-resources/ui/dto';
import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { ImportSummaryCounts } from './import-summary-counts';

/** Resumo mínimo do modal de import do FF13. */
function summary(extra: Record<string, unknown> = {}): dto.ImportSummary {
  return {
    path: 'C:/mods/exports/events_part1.json',
    format: 'json',
    kind: 'events',
    version: 'part1',
    source_lang: 'us',
    target_lang: 'br',
    languages: ['us'],
    entry_count: 1,
    total_indices: 2,
    changed_texts: 1,
    saves_binary: false,
    entries: [],
    usages: [],
    warnings: [],
    skipped: [],
    errors: [],
    ...extra,
  } as unknown as dto.ImportSummary;
}

describe('ImportSummaryCounts: versão do artefato', () => {
  it('avisa artefato legado v3 (compatibilidade SourceKey)', () => {
    render(<ImportSummaryCounts summary={summary({ format_version: 3 })} kindLabel="Eventos" />);
    expect(screen.getByText('Artefato legado v3')).toBeInTheDocument();
    expect(screen.getByText(/SourceKey/)).toBeInTheDocument();
  });

  it('mostra a identidade gtk1 no artefato v4', () => {
    render(<ImportSummaryCounts summary={summary({ format_version: 4 })} kindLabel="Eventos" />);
    expect(screen.getByText('v4 · gtk1')).toBeInTheDocument();
    expect(screen.queryByText(/Artefato legado/)).toBeNull();
  });

  it('sem versão declarada no resumo, não inventa aviso de legado', () => {
    render(<ImportSummaryCounts summary={summary()} kindLabel="Eventos" />);
    expect(screen.queryByText(/Artefato legado/)).toBeNull();
    expect(screen.queryByText(/gtk1/)).toBeNull();
    // O resto do cabeçalho continua.
    expect(screen.getByText('JSON')).toBeInTheDocument();
    expect(screen.getByText('Eventos')).toBeInTheDocument();
  });
});
