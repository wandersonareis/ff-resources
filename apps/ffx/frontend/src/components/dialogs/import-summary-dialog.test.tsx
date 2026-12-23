import type * as dto from '@ff-resources/ui/dto';
import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { ImportSummaryDialog } from './import-summary-dialog';

afterEach(cleanup);

function summary(extra: Partial<dto.ImportSummary> = {}): dto.ImportSummary {
  return {
    path: 'C:\\temp\\ev001.json',
    format: 'json',
    kind: 'events',
    version: 'ffx',
    languages: ['us'],
    entry_count: 1,
    total_indices: 1,
    changed_texts: 1,
    saves_binary: true,
    entries: [],
    usages: [],
    warnings: [],
    skipped: [],
    errors: [],
    ...extra,
  };
}

function renderDialog(extra: Partial<dto.ImportSummary> = {}): void {
  render(
    <ImportSummaryDialog
      summary={summary(extra)}
      open
      importing={false}
      onOpenChange={() => {}}
      onConfirm={() => {}}
    />,
  );
}

describe('ImportSummaryDialog: identidade do artefato', () => {
  it('artefato legado v3 avisa que o import casa pela SourceKey', () => {
    renderDialog({ format_version: 3 });
    expect(screen.getByText('Artefato legado v3')).toBeInTheDocument();
    expect(screen.getByText(/SourceKey/)).toBeInTheDocument();
  });

  it('artefato v4 mostra a identidade gtk1', () => {
    renderDialog({ format_version: 4 });
    expect(screen.getByText('v4 · gtk1')).toBeInTheDocument();
  });

  it('sem a versão transportada no resumo não rotula o artefato como legado', () => {
    renderDialog();
    expect(screen.queryByText(/Artefato legado/)).toBeNull();
    expect(screen.queryByText(/gtk1/)).toBeNull();
  });
});
