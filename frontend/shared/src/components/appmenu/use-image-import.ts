'use client';

import { useCallback, useEffect, useRef, useState } from 'react';
import type {
  GameApi,
  PointedImageItem,
  PointedImageListing,
  PointedImagePreview,
} from '../../api/GameApi';
import { getCurrentApi, hasCurrentApi } from '../../api/registry';
import { showOperationResult } from '../../app/operation-result-store';

/**
 * Extensões de imagem removidas na comparação de NOMES do casamento em lote
 * ("help10.dds.phyre" e "help10.dds" casam com o registro "help10").
 */
const IMAGE_STEM_EXTENSIONS = [
  '.dds',
  '.phyre',
  '.png',
  '.imgb',
  '.xfv',
  '.xgr',
  '.trb',
  '.wpd',
  '.bin',
  '.grs',
  '.wdb',
  '.xwb',
  '.xwp',
];

/** Stem do nome sem as extensões de imagem/conteiner (case-insensitive). */
export function imageStem(name: string): string {
  let stem = name.trim();
  for (;;) {
    const lower = stem.toLowerCase();
    const ext = IMAGE_STEM_EXTENSIONS.find((e) => lower.endsWith(e));
    if (!ext) break;
    stem = stem.slice(0, stem.length - ext.length);
  }
  return stem;
}

export interface DdsMatchInfo {
  ok: boolean;
  reasons: string[];
}

/** Retrato mínimo do DDS escolhido para o casamento (prévia + basename). */
export interface DdsPortrait {
  name: string;
  format?: string;
  width?: number;
  height?: number;
}

/**
 * Casa um .dds com UMA imagem do binário. `byName=false` (avulso) exige só
 * formato+dimensões — o nome é dispensado; `byName=true` (lote) exige também
 * o stem do nome. Metadados ausentes (listagem/prévia sem formato ou
 * dimensões) impedem o par: sem retrato não há como garantir o encaixe.
 */
export function ddsMatchesItem(
  dds: DdsPortrait,
  item: PointedImageItem,
  byName: boolean,
): DdsMatchInfo {
  const reasons: string[] = [];
  if (!item.format || !item.width || !item.height) {
    reasons.push('imagem do binário sem formato/dimensões na listagem');
  }
  if (!dds.format || !dds.width || !dds.height) {
    reasons.push('DDS sem formato/dimensões legíveis');
  }
  if (reasons.length === 0) {
    if ((dds.format ?? '').toLowerCase() !== (item.format ?? '').toLowerCase()) {
      reasons.push(`formato: imagem ${item.format}, DDS ${dds.format}`);
    }
    if (dds.width !== item.width || dds.height !== item.height) {
      reasons.push(
        `dimensões: imagem ${item.width}×${item.height}, DDS ${dds.width}×${dds.height}`,
      );
    }
    if (byName && imageStem(dds.name).toLowerCase() !== imageStem(item.name).toLowerCase()) {
      reasons.push(`nome: imagem ${item.name}, DDS ${dds.name}`);
    }
  }
  return { ok: reasons.length === 0, reasons };
}

export type ImageImportStatus = 'idle' | 'picking' | 'listing' | 'dds' | 'importing';

/** Entrada do seletor em lote: um .dds escolhido e o par encontrado (ou não). */
export interface ImageImportDDSEntry {
  path: string;
  name: string;
  preview: PointedImagePreview | null;
  /** Item do binário emparelhado; null = sem par. */
  itemId: string | null;
  /** Motivo de não haver par (ou de prévia ilegível). */
  reason: string | null;
  /** O par casa, mas o .dds produz MESMO conteúdo do binário (aviso). */
  identical?: boolean;
}

/** Rejeição do fluxo avulso: o DDS não serve na imagem visualizada. */
export interface ImageImportRejection {
  name: string;
  reasons: string[];
}

/** DDS avulso pendente: preso à imagem em que foi validado (itemId). */
export interface ImageImportSingleDDS {
  itemId: string;
  path: string;
  name: string;
  preview: PointedImagePreview;
  /** O .dds produz MESMO conteúdo do binário (aviso, não erro). */
  identical: boolean;
}

function baseName(path: string): string {
  const normalized = path.replace(/\\/g, '/');
  const i = normalized.lastIndexOf('/');
  return i >= 0 ? normalized.slice(i + 1) : normalized;
}

/**
 * O comparador de conteúdo idêntico é ADVISORY: backend ausente ou erro
 * assume NÃO idêntico (a gravação é que valida; no pior caso regrava o
 * mesmo conteúdo, sem perder nada).
 */
async function checkIdentical(api: GameApi, itemId: string, ddsPath: string): Promise<boolean> {
  if (!api.pointedImageIdentical) return false;
  try {
    return Boolean(await api.pointedImageIdentical(itemId, ddsPath));
  } catch {
    return false;
  }
}

/**
 * Estado da tela "Importar imagens" do appmenu (janela /w/#image-import).
 *
 * Espelho do useImageExtract: independente da janela principal por
 * construção — nenhum estado vem de aba ativa, part ou stores do app, só dos
 * métodos apontados do adapter (`selectImportBinaries`, `listPointedImages`,
 * `previewPointedImage`, `selectImportDDS`, `selectImportDDSFiles`,
 * `previewImageFile`, `importPointedImages`). A prévia decodifica UM item por
 * vez; o casamento (avulso: formato+dimensões na visualizada; lote:
 * nome+formato+dimensões em 1:1) é da tela, com os metadados da listagem e
 * da prévia do DDS — o backend revalida na gravação.
 */
export function useImageImport() {
  const supported =
    hasCurrentApi() &&
    Boolean(
      getCurrentApi().selectImportBinaries &&
        getCurrentApi().previewImageFile &&
        getCurrentApi().importPointedImages,
    );

  const [status, setStatus] = useState<ImageImportStatus>('idle');
  const [listing, setListing] = useState<PointedImageListing | null>(null);
  const [activeId, setActiveId] = useState<string | null>(null);
  const [preview, setPreview] = useState<PointedImagePreview | null>(null);
  const [previewBusy, setPreviewBusy] = useState(false);
  const [previewError, setPreviewError] = useState<string | null>(null);
  const [ddsSingle, setDdsSingle] = useState<ImageImportSingleDDS | null>(null);
  const [ddsBatch, setDdsBatch] = useState<ImageImportDDSEntry[]>([]);
  const [ddsPreviewBusy, setDdsPreviewBusy] = useState(false);
  const [rejection, setRejection] = useState<ImageImportRejection | null>(null);
  const [error, setError] = useState<string | null>(null);
  const seqRef = useRef(0);

  const busy =
    status === 'picking' || status === 'listing' || status === 'dds' || status === 'importing';
  const items = listing?.items ?? [];
  const activeItem: PointedImageItem | undefined = items.find((i) => i.id === activeId);

  /**
   * Itens com par válido IMPORTÁVEL (destacam-se em azul na lista): par casa
   * e o conteúdo NÃO é idêntico — idêntico não tem nada a inserir (aviso).
   */
  const matchedItemIds = new Set<string>();
  if (ddsSingle && !ddsSingle.identical) matchedItemIds.add(ddsSingle.itemId);
  for (const entry of ddsBatch) {
    if (entry.itemId && !entry.identical) matchedItemIds.add(entry.itemId);
  }

  /** O DDS pendente da imagem VISUALIZADA (box direito) — avulso ou lote. */
  const activeDds: ImageImportDDSEntry | null =
    ddsSingle && ddsSingle.itemId === activeId
      ? { ...ddsSingle, reason: null }
      : (ddsBatch.find((e) => e.itemId === activeId && e.preview) ?? null);

  const pairedBatch = ddsBatch.filter((e): e is ImageImportDDSEntry & { itemId: string } =>
    Boolean(e.itemId && e.preview),
  );
  /**
   * Pares importáveis: emparelhados e cujo conteúdo NÃO é idêntico ao do
   * binário — idêntico sai do lote e vira aviso (gravar seria um no-op).
   */
  const pairs = ddsSingle
    ? ddsSingle.identical
      ? []
      : [{ itemId: ddsSingle.itemId, ddsPath: ddsSingle.path }]
    : pairedBatch.filter((e) => !e.identical).map((e) => ({ itemId: e.itemId, ddsPath: e.path }));

  const unmatchedBatch = ddsBatch.filter((e) => !e.itemId);
  /** DDS com par cujo conteúdo é idêntico ao binário — aviso, não erro. */
  const identicalBatch = [
    ...(ddsSingle?.identical ? [{ name: ddsSingle.name }] : []),
    ...pairedBatch.filter((e) => e.identical).map((e) => ({ name: e.name })),
  ];

  const pick = useCallback(async () => {
    if (!hasCurrentApi() || !getCurrentApi().selectImportBinaries) {
      setError('Importar imagens indisponível neste app.');
      return;
    }
    const api = getCurrentApi();
    const seq = ++seqRef.current;
    setStatus('picking');
    setError(null);
    try {
      const paths = (await api.selectImportBinaries?.()) ?? [];
      if (seq !== seqRef.current || paths.length === 0) {
        setStatus('idle');
        return;
      }
      setStatus('listing');
      const next = await api.listPointedImages?.(paths);
      if (seq !== seqRef.current) return;
      if (!next) {
        setError('Nenhuma imagem pôde ser listada no arquivo apontado.');
        setStatus('idle');
        return;
      }
      setListing(next);
      setActiveId(next.items[0]?.id ?? null);
      setPreview(null);
      setPreviewBusy(next.items.length > 0);
      setPreviewError(null);
      setDdsSingle(null);
      setDdsBatch([]);
      setRejection(null);
      setStatus('idle');
    } catch (e) {
      if (seq !== seqRef.current) return;
      setError(e instanceof Error ? e.message : String(e));
      setStatus('idle');
    }
  }, []);

  /** Ativa um item e marca a prévia como carregando (o efeito só busca). */
  const activate = useCallback((id: string) => {
    setActiveId(id);
    setPreviewBusy(true);
    setPreviewError(null);
  }, []);

  // Prévia sob demanda da imagem do binário ativa (nunca o lote inteiro).
  useEffect(() => {
    if (!activeId || !supported) return;
    let dead = false;
    const api = getCurrentApi();
    api
      .previewPointedImage?.(activeId)
      .then((p) => {
        if (dead) return;
        setPreview(p ?? null);
        setPreviewBusy(false);
      })
      .catch((e: unknown) => {
        if (dead) return;
        setPreview(null);
        setPreviewBusy(false);
        setPreviewError(e instanceof Error ? e.message : String(e));
      });
    return () => {
      dead = true;
    };
  }, [activeId, supported]);

  /**
   * Fluxo AVULSO por imagem (slot pontilhado do preview / "Trocar DDS…"): um
   * .dds casa com a imagem PEDIDA por formato + dimensões (dispensa nome).
   * Servindo, a imagem vira a SELECIONADA e o preview mostra o par (binário
   * + DDS); se o conteúdo for idêntico ao do binário, vira aviso e o
   * importar desliga. Não servindo, vira rejeição (o modal de erro explica)
   * e o DDS é descartado — a seleção anterior permanece. Dá para chamar de
   * novo a qualquer momento (trocar o DDS da imagem selecionada ou parear
   * outra imagem): a seleção anterior é substituída, nunca bloqueada.
   */
  const pickDDSFor = useCallback(
    async (itemId: string) => {
      if (!hasCurrentApi()) return;
      const api = getCurrentApi();
      const item = items.find((i) => i.id === itemId);
      if (!item) {
        setError('Escolha uma imagem do binário antes de selecionar o DDS.');
        return;
      }
      if (!api.selectImportDDS || !api.previewImageFile) {
        setError('Seletor de DDS indisponível neste app.');
        return;
      }
      const seq = ++seqRef.current;
      setError(null);
      setStatus('dds');
      try {
        const path = await api.selectImportDDS();
        if (seq !== seqRef.current || !path) {
          setStatus('idle');
          return;
        }
        // O indicador "decodificando" só existe durante a decodificação REAL;
        // com o diálogo aberto o painel segue no slot (só botões desabilitam).
        setDdsPreviewBusy(true);
        let ddsPreview: PointedImagePreview;
        try {
          ddsPreview = await api.previewImageFile(path);
        } finally {
          setDdsPreviewBusy(false);
        }
        if (seq !== seqRef.current) return;
        const name = baseName(path);
        const match = ddsMatchesItem(
          {
            name,
            format: ddsPreview?.format,
            width: ddsPreview?.width,
            height: ddsPreview?.height,
          },
          item,
          false,
        );
        if (!match.ok) {
          setRejection({ name, reasons: match.reasons });
          setStatus('idle');
          return;
        }
        const identical = await checkIdentical(api, itemId, path);
        if (seq !== seqRef.current) return;
        setDdsSingle({ itemId, path, name, preview: ddsPreview, identical });
        setDdsBatch([]);
        // A imagem do par vira a selecionada (o preview do binário recarrega).
        if (itemId !== activeId) {
          setActiveId(itemId);
          setPreviewBusy(true);
          setPreviewError(null);
        }
        setStatus('idle');
      } catch (e) {
        if (seq !== seqRef.current) return;
        setError(e instanceof Error ? e.message : String(e));
        setStatus('idle');
      }
    },
    [items, activeId],
  );

  /**
   * Fluxo EM LOTE: vários .dds casam SOZINHOS com as imagens do binário por
   * nome + formato + dimensões (1:1, primeiroDDS-first). Cada arquivo sai
   * com o par encontrado ou o motivo de não haver; os itens emparelhados
   * destacam-se em azul na lista.
   */
  const pickBatchDDS = useCallback(async () => {
    if (!hasCurrentApi()) return;
    const api = getCurrentApi();
    const seq = ++seqRef.current;
    setError(null);
    if (!api.selectImportDDSFiles) {
      setError('Seletor de DDS indisponível neste app.');
      return;
    }
    setStatus('dds');
    try {
      const paths = await api.selectImportDDSFiles();
      if (seq !== seqRef.current || paths.length === 0) {
        setStatus('idle');
        return;
      }
      const claimed = new Set<string>();
      const entries: ImageImportDDSEntry[] = [];
      for (const path of paths) {
        if (seq !== seqRef.current) return;
        const name = baseName(path);
        try {
          setDdsPreviewBusy(true);
          let ddsPreview: PointedImagePreview | null = null;
          try {
            ddsPreview = (await api.previewImageFile?.(path)) ?? null;
          } finally {
            setDdsPreviewBusy(false);
          }
          if (seq !== seqRef.current) return;
          const match = items.find(
            (it) =>
              !claimed.has(it.id) &&
              ddsMatchesItem(
                {
                  name,
                  format: ddsPreview?.format,
                  width: ddsPreview?.width,
                  height: ddsPreview?.height,
                },
                it,
                true,
              ).ok,
          );
          if (match) claimed.add(match.id);
          const identical = match ? await checkIdentical(api, match.id, path) : false;
          if (seq !== seqRef.current) return;
          entries.push({
            path,
            name,
            preview: ddsPreview ?? null,
            itemId: match?.id ?? null,
            reason: match ? null : 'sem par por nome + formato + dimensões',
            identical: match ? identical : false,
          });
        } catch (e) {
          entries.push({
            path,
            name,
            preview: null,
            itemId: null,
            reason: e instanceof Error ? e.message : String(e),
          });
        }
      }
      if (seq !== seqRef.current) return;
      setDdsBatch(entries);
      setDdsSingle(null);
      setStatus('idle');
    } catch (e) {
      if (seq !== seqRef.current) return;
      setError(e instanceof Error ? e.message : String(e));
      setStatus('idle');
    }
  }, [items]);

  const clearDDS = useCallback(() => {
    setDdsSingle(null);
    setDdsBatch([]);
    setRejection(null);
  }, []);

  const closeRejection = useCallback(() => setRejection(null), []);

  const importAll = useCallback(async () => {
    if (pairs.length === 0) return;
    const api = getCurrentApi();
    setStatus('importing');
    setError(null);
    try {
      const res = (await api.importPointedImages?.(pairs)) ?? { done: [], failed: [], total: 0 };
      const done = res.done ?? [];
      const failed = res.failed ?? [];
      showOperationResult({
        kind: 'import',
        tone: failed.length > 0 ? (done.length > 0 ? 'warning' : 'error') : 'success',
        title: 'Importar imagens',
        summary:
          failed.length > 0
            ? `Gravados ${done.length} arquivo(s) em imported/; ${failed.length} falha(s).`
            : `${done.length} arquivo(s) gravado(s) em imported/ ao lado do binário.`,
        sections:
          failed.length > 0
            ? [{ title: 'Falhas', items: failed, tone: 'error' as const }]
            : undefined,
      });
      if (failed.length === 0) clearDDS();
      setStatus('idle');
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      setStatus('idle');
    }
  }, [pairs, clearDDS]);

  return {
    supported,
    status,
    busy,
    listing,
    items,
    activeId,
    activeItem,
    preview,
    previewBusy,
    previewError,
    ddsSingle,
    ddsBatch,
    ddsPreviewBusy,
    activeDds,
    matchedItemIds,
    unmatchedBatch,
    identicalBatch,
    pairs,
    rejection,
    error,
    pick,
    activate,
    pickDDSFor,
    pickBatchDDS,
    clearDDS,
    closeRejection,
    importAll,
  };
}
