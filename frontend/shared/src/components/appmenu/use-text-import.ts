'use client';

import { useCallback, useRef, useState } from 'react';
import { getCurrentApi, hasCurrentApi } from '../../api/registry';
import type {
  PointedTextImportApplyRequest,
  PointedTextImportProbe,
  PointedTextImportScan,
  TextImportGameApi,
} from '../../api/textImport';
import { showOperationResult } from '../../app/operation-result-store';
import type { BatchResult } from '../../dto';

export type TextImportStatus = 'idle' | 'picking' | 'previewing' | 'scanning' | 'importing';

function errorMessage(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}

function textImportApi(): TextImportGameApi | null {
  if (!hasCurrentApi()) return null;
  return getCurrentApi() as TextImportGameApi;
}

/**
 * Estado da tela "Importar texto" do appmenu (/w/#text-import): fluxo
 * APONTADO avulso com duas abas:
 *  - Arquivo: um binário + o texto compatível (sidecar ao lado do binário é
 *    carregado sozinho; sem ele, o seletor de texto abre no fluxo do picker).
 *  - Pasta: varredura recursiva de binários; procura texto ao lado e, quando
 *    nenhum é encontrado, pede a pasta dos textos (casada por gtk1/metadata).
 *  - Importar grava em imported/ ao lado de cada binário (original intacto).
 */
export function useTextImport() {
  const supported =
    hasCurrentApi() && Boolean((getCurrentApi() as TextImportGameApi).previewPointedTextImport);
  const [status, setStatus] = useState<TextImportStatus>('idle');
  const busy = status !== 'idle';
  const [error, setError] = useState<string | null>(null);

  const [binaryPath, setBinaryPath] = useState('');
  const [textPath, setTextPath] = useState('');
  const [probe, setProbe] = useState<PointedTextImportProbe | null>(null);
  const [probeNote, setProbeNote] = useState<string | null>(null);

  const [binaryFolder, setBinaryFolder] = useState('');
  const [textFolder, setTextFolder] = useState('');
  const [scan, setScan] = useState<PointedTextImportScan | null>(null);

  const seq = useRef(0);

  const applyProbeResult = useCallback(
    (res: PointedTextImportProbe, bin: string, textTyped: string) => {
      setProbe(res);
      setBinaryPath(res.binary?.path || bin);
      if (textTyped) setTextPath(res.text?.path || textTyped);
      else setTextPath(res.pair?.text || res.auto_text || '');
      setProbeNote(
        res.needs_text
          ? 'Nenhum texto compatível ao lado do binário — selecione o arquivo de texto.'
          : null,
      );
    },
    [],
  );

  const probeBinary = useCallback(
    async (rawBin: string, opts?: { autoPickText?: boolean }) => {
      const bin = rawBin.trim();
      if (!bin) {
        setProbe(null);
        setProbeNote(null);
        setBinaryPath('');
        return;
      }
      const api = textImportApi();
      if (!api?.previewPointedTextImport) {
        setError('Importar texto indisponível neste app.');
        return;
      }
      const my = ++seq.current;
      setError(null);
      setTextPath('');
      setProbeNote(null);
      setStatus('picking');
      try {
        let res = await api.previewPointedTextImport({ binary: bin });
        if (my !== seq.current) return;
        if (res.needs_text && opts?.autoPickText && api.selectImportTextArtifact) {
          setProbe(res);
          setBinaryPath(res.binary?.path || bin);
          setTextPath('');
          setProbeNote(
            'Nenhum texto compatível ao lado do binário — selecione o arquivo de texto.',
          );
          let picked = '';
          try {
            picked = (await api.selectImportTextArtifact()) ?? '';
          } catch {
            picked = '';
          }
          if (my !== seq.current) return;
          if (picked) {
            setStatus('previewing');
            res = await api.previewPointedTextImport({ binary: bin, text: picked });
            if (my !== seq.current) return;
            applyProbeResult(res, bin, picked);
          }
        } else {
          applyProbeResult(res, bin, '');
        }
      } catch (e) {
        if (my === seq.current) {
          setError(errorMessage(e));
          setProbe(null);
        }
      } finally {
        if (my === seq.current) setStatus('idle');
      }
    },
    [applyProbeResult],
  );

  /** Botão inicial (e ícone de pasta do binário): sempre aponta o binário primeiro e reseta o texto. */
  const pickBinary = useCallback(async () => {
    const api = textImportApi();
    if (!api?.selectImportTextBinary) {
      setError('Importar texto indisponível neste app.');
      return;
    }
    const my = ++seq.current;
    setError(null);
    setProbe(null);
    setProbeNote(null);
    setTextPath('');
    setStatus('picking');
    try {
      const picked = (await api.selectImportTextBinary()) ?? '';
      if (my !== seq.current) return;
      if (!picked) {
        setStatus('idle');
        return;
      }
      setBinaryPath(picked);
      await probeBinary(picked, { autoPickText: true });
    } catch (e) {
      if (my === seq.current) {
        setError(errorMessage(e));
        setStatus('idle');
      }
    }
  }, [probeBinary]);

  /** Troca o binário digitado no campo (limpa o texto anterior e valida). */
  const submitBinary = useCallback(
    async (raw: string) => {
      const bin = raw.trim();
      setBinaryPath(bin);
      setProbe(null);
      setTextPath('');
      setProbeNote(null);
      if (!bin) return;
      await probeBinary(bin, { autoPickText: false });
    },
    [probeBinary],
  );

  /** Ícone de pasta do texto: troca o arquivo de texto. */
  const pickTextArtifact = useCallback(async () => {
    const api = textImportApi();
    if (!api?.selectImportTextArtifact) return;
    const my = ++seq.current;
    setError(null);
    setStatus('picking');
    try {
      const picked = (await api.selectImportTextArtifact()) ?? '';
      if (my !== seq.current) return;
      if (!picked) {
        setStatus('idle');
        return;
      }
      const bin = binaryPath.trim();
      if (!bin) {
        setTextPath(picked);
        setProbeNote('Selecione o binário primeiro.');
        setStatus('idle');
        return;
      }
      setStatus('previewing');
      const preview = api.previewPointedTextImport;
      if (!preview) {
        setStatus('idle');
        return;
      }
      const res = await preview({ binary: bin, text: picked });
      if (my !== seq.current) return;
      applyProbeResult(res, bin, picked);
    } catch (e) {
      if (my === seq.current) setError(errorMessage(e));
    } finally {
      if (my === seq.current) setStatus('idle');
    }
  }, [binaryPath, applyProbeResult]);

  /** Texto digitado/confirmado no campo. */
  const submitText = useCallback(
    async (raw: string) => {
      const text = raw.trim();
      setTextPath(text);
      const bin = binaryPath.trim();
      if (!bin) {
        setProbeNote('Selecione o binário primeiro.');
        return;
      }
      const api = textImportApi();
      if (!api?.previewPointedTextImport) {
        setError('Importar texto indisponível neste app.');
        return;
      }
      const my = ++seq.current;
      setError(null);
      setStatus('previewing');
      try {
        const res = await api.previewPointedTextImport({
          binary: bin,
          text: text || undefined,
        });
        if (my !== seq.current) return;
        applyProbeResult(res, bin, text);
      } catch (e) {
        if (my === seq.current) setError(errorMessage(e));
      } finally {
        if (my === seq.current) setStatus('idle');
      }
    },
    [binaryPath, applyProbeResult],
  );

  const runScan = useCallback(
    async (rawDir: string, rawTextDir: string, opts?: { autoPickTextFolder?: boolean }) => {
      const dir = rawDir.trim();
      if (!dir) {
        setScan(null);
        return;
      }
      const api = textImportApi();
      if (!api?.scanPointedTextImportFolder) {
        setError('Importar texto indisponível neste app.');
        return;
      }
      const textDir = rawTextDir.trim();
      const my = ++seq.current;
      setError(null);
      setStatus('scanning');
      try {
        let res = await api.scanPointedTextImportFolder({
          directory: dir,
          text_directory: textDir || undefined,
        });
        if (my !== seq.current) return;
        if (
          res.needs_text_folder &&
          !textDir &&
          opts?.autoPickTextFolder &&
          api.selectImportTextTextFolder
        ) {
          setScan(res);
          setBinaryFolder(res.directory || dir);
          let picked = '';
          try {
            picked = (await api.selectImportTextTextFolder()) ?? '';
          } catch {
            picked = '';
          }
          if (my !== seq.current) return;
          if (picked) {
            setTextFolder(picked);
            setStatus('scanning');
            res = await api.scanPointedTextImportFolder({ directory: dir, text_directory: picked });
            if (my !== seq.current) return;
          }
        }
        setScan(res);
        setBinaryFolder(res.directory || dir);
        setTextFolder(res.text_directory || textDir);
      } catch (e) {
        if (my === seq.current) setError(errorMessage(e));
      } finally {
        if (my === seq.current) setStatus('idle');
      }
    },
    [],
  );

  const pickBinaryFolder = useCallback(async () => {
    const api = textImportApi();
    if (!api?.selectImportTextBinaryFolder) return;
    const my = ++seq.current;
    setError(null);
    setStatus('picking');
    try {
      const picked = (await api.selectImportTextBinaryFolder()) ?? '';
      if (my !== seq.current) return;
      if (!picked) {
        setStatus('idle');
        return;
      }
      setBinaryFolder(picked);
      await runScan(picked, '', { autoPickTextFolder: true });
    } catch (e) {
      if (my === seq.current) {
        setError(errorMessage(e));
        setStatus('idle');
      }
    }
  }, [runScan]);

  const submitBinaryFolder = useCallback(
    async (raw: string) => {
      const dir = raw.trim();
      setBinaryFolder(dir);
      if (!dir) {
        setScan(null);
        return;
      }
      await runScan(dir, textFolder, { autoPickTextFolder: true });
    },
    [runScan, textFolder],
  );

  const pickTextFolder = useCallback(async () => {
    const api = textImportApi();
    if (!api?.selectImportTextTextFolder) return;
    const my = ++seq.current;
    setError(null);
    setStatus('picking');
    try {
      const picked = (await api.selectImportTextTextFolder()) ?? '';
      if (my !== seq.current) return;
      if (!picked) {
        setStatus('idle');
        return;
      }
      setTextFolder(picked);
      const bf = binaryFolder.trim();
      if (bf) await runScan(bf, picked, { autoPickTextFolder: false });
      else setStatus('idle');
    } catch (e) {
      if (my === seq.current) {
        setError(errorMessage(e));
        setStatus('idle');
      }
    }
  }, [binaryFolder, runScan]);

  const submitTextFolder = useCallback(
    async (raw: string) => {
      const tf = raw.trim();
      setTextFolder(tf);
      const bf = binaryFolder.trim();
      if (bf) await runScan(bf, tf, { autoPickTextFolder: false });
    },
    [binaryFolder, runScan],
  );

  const showBatchResult = useCallback((res: BatchResult) => {
    const done = res.done ?? [];
    const failed = res.failed ?? [];
    const total = res.total ?? done.length + failed.length;
    showOperationResult({
      kind: 'import',
      tone: failed.length > 0 ? (done.length > 0 ? 'warning' : 'error') : 'success',
      title: 'Importar texto',
      summary:
        failed.length > 0
          ? `Gravados ${done.length} de ${total} arquivo(s) em imported/.`
          : `${done.length} arquivo(s) gravado(s) em imported/ ao lado do binário.`,
      destination: done.length > 0 ? done[0] : undefined,
      sections:
        failed.length > 0
          ? [{ title: 'Falhas', items: failed, tone: 'error' as const }]
          : undefined,
    });
  }, []);

  const importFile = useCallback(async () => {
    const api = textImportApi();
    const pair = probe?.pair;
    if (!api?.importPointedText || !pair) return;
    const my = ++seq.current;
    setStatus('importing');
    setError(null);
    try {
      const res = await api.importPointedText({ binary: pair.binary, text: pair.text });
      if (my !== seq.current) return;
      showBatchResult(res ?? { done: [], failed: [], skipped: [], total: 0 });
    } catch (e) {
      if (my === seq.current) setError(errorMessage(e));
    } finally {
      if (my === seq.current) setStatus('idle');
    }
  }, [probe, showBatchResult]);

  const importFolder = useCallback(async () => {
    const api = textImportApi();
    if (!api?.importPointedText || !scan) return;
    const dir = (scan.directory || binaryFolder).trim();
    if (!dir) return;
    const tf = (scan.text_directory || textFolder).trim();
    const req: PointedTextImportApplyRequest = { binary_folder: dir };
    if (tf) req.text_folder = tf;
    const my = ++seq.current;
    setStatus('importing');
    setError(null);
    try {
      const res = await api.importPointedText(req);
      if (my !== seq.current) return;
      showBatchResult(res ?? { done: [], failed: [], skipped: [], total: 0 });
    } catch (e) {
      if (my === seq.current) setError(errorMessage(e));
    } finally {
      if (my === seq.current) setStatus('idle');
    }
  }, [scan, binaryFolder, textFolder, showBatchResult]);

  return {
    supported,
    status,
    busy,
    error,
    binaryPath,
    setBinaryPath,
    textPath,
    setTextPath,
    probe,
    probeNote,
    pickBinary,
    submitBinary,
    pickTextArtifact,
    submitText,
    binaryFolder,
    setBinaryFolder,
    textFolder,
    setTextFolder,
    scan,
    pickBinaryFolder,
    submitBinaryFolder,
    pickTextFolder,
    submitTextFolder,
    importFile,
    importFolder,
  };
}
