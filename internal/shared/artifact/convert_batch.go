package formatters

// Conversão em LOTE: N arquivos avulsos -> um formato de destino, com
// pré-visualização agrupada por destino ANTES de qualquer escrita.
//
// A engine aceita formatos de entrada mistos e resolve as colisões por
// destino no agrupamento; a POLÍTICA de entrada única (um formato por
// lote, como o lote de translated/text do import) é do serviço
// artifactconvert, que rejeita a mistura antes de chegar aqui.
//
// A escrita nunca é "N ConvertFile em sequência": probe e escrita
// compartilham o mesmo agrupamento —
//   - origens com destinos distintos convertem cada uma;
//   - origens disputando o MESMO destino com conteúdo idêntico são
//     deduplicadas (converte uma, as demais são "duplicata");
//   - com conteúdo diferente, o grupo inteiro é conflito e nada grava;
//   - destino já existente fora da seleção com conteúdo idêntico ao da
//     origem vira "já convertido" (sem escrever, sem pedir sobrescrita).
//
// Falha é por arquivo: o lote continua e o resultado carrega o desfecho
// de cada item — nunca uma transação sobre todos.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"ffresources/internal/shared/dto"
)

// Status de um item do lote (probe e resultado compartilham o vocabulário).
const (
	// ConvertItemReady: pode converter (no resultado, vira converted).
	ConvertItemReady = "ready"
	// ConvertItemBlocked: mesma versão + mesmo formato — nada para converter.
	ConvertItemBlocked = "blocked"
	// ConvertItemError: leitura/parse falhou (ou a escrita falhou, no resultado).
	ConvertItemError = "error"
	// ConvertItemDuplicate: conteúdo idêntico ao vencedor do mesmo destino.
	ConvertItemDuplicate = "duplicate"
	// ConvertItemConflict: mesmo destino com conteúdo diferente — não grava.
	ConvertItemConflict = "conflict"
	// ConvertItemAlready: destino já contém exatamente este conteúdo.
	ConvertItemAlready = "already"
	// ConvertItemConverted: gravado com sucesso (resultado).
	ConvertItemConverted = "converted"
)

// ConvertBatchItem é o desfecho de UM arquivo no lote, no probe e no
// resultado. Detail carrega a explicação curta dos estados não-óbvios.
type ConvertBatchItem struct {
	Input       string   `json:"input"`
	Output      string   `json:"output"`
	FromFormat  string   `json:"from_format"`
	FromVersion int      `json:"from_version"`
	ToFormat    string   `json:"to_format"`
	Platform    string   `json:"platform,omitempty"`
	Status      string   `json:"status"`
	Entries     int      `json:"entries"`
	Rows        int      `json:"rows"`
	Languages   []string `json:"languages"`
	Warnings    []string `json:"warnings"`
	Overwritten bool     `json:"overwritten"`
	Error       string   `json:"error,omitempty"`
	Detail      string   `json:"detail,omitempty"`
}

// ConvertBatchPlan é o sumário do lote ANTES de gravar.
type ConvertBatchPlan struct {
	TargetFormat string             `json:"target_format"`
	Items        []ConvertBatchItem `json:"items"`
}

// ConvertBatchResult é o desfecho do lote DEPOIS de gravar, por arquivo.
type ConvertBatchResult struct {
	TargetFormat string             `json:"target_format"`
	Items        []ConvertBatchItem `json:"items"`
}

// batchWork é um item com o DTO em memória para a escrita.
type batchWork struct {
	item       ConvertBatchItem
	collection dto.Collection
	opts       Options
	signature  string
}

// ProbeConvertBatch lê todos os arquivos e devolve o plano agrupado por
// destino, sem gravar nada. Todo o desfecho é por arquivo (erro de leitura
// vira item), exceto seleção vazia e formato de destino inválido.
func ProbeConvertBatch(paths []string, targetFormat string, opts Options) (ConvertBatchPlan, error) {
	works, err := probeConvertBatch(paths, targetFormat, opts)
	if err != nil {
		return ConvertBatchPlan{}, err
	}
	out := ConvertBatchPlan{TargetFormat: strings.ToLower(strings.TrimSpace(targetFormat))}
	for _, w := range works {
		out.Items = append(out.Items, w.item)
	}
	return out, nil
}

// ConvertBatch executa o plano: reprobe por dentro (o arquivo pode ter
// mudado desde o preview da UI) e grava um vencedor por destino. Com
// overwrite=false, vencedores cujo destino existe viram erro individual
// — os demais itens seguem.
func ConvertBatch(paths []string, targetFormat string, opts Options, overwrite bool) (ConvertBatchResult, error) {
	works, err := probeConvertBatch(paths, targetFormat, opts)
	if err != nil {
		return ConvertBatchResult{}, err
	}
	tf, _ := Get(strings.ToLower(strings.TrimSpace(targetFormat)))
	res := ConvertBatchResult{TargetFormat: strings.ToLower(strings.TrimSpace(targetFormat))}
	for _, w := range works {
		item := w.item
		if item.Status == ConvertItemReady {
			if item.Overwritten && !overwrite {
				item.Status = ConvertItemError
				item.Error = fmt.Sprintf("%s: %s", ErrConvertOutputExists.Error(), item.Output)
			} else if written, werr := NewWriter(tf, w.collection, item.Output, w.opts.withWriteVersion(ConvertVersion)).Write(); werr != nil {
				item.Status = ConvertItemError
				item.Error = werr.Error()
			} else {
				item.Status = ConvertItemConverted
				item.Output = written
			}
		}
		res.Items = append(res.Items, item)
	}
	return res, nil
}

// probeConvertBatch é o motor comum do probe e da escrita do lote.
func probeConvertBatch(paths []string, targetFormat string, opts Options) ([]batchWork, error) {
	targetFormat = strings.ToLower(strings.TrimSpace(targetFormat))
	if !IsTextFormat(targetFormat) {
		return nil, fmt.Errorf("formato de destino não suportado: %s (use json, strings, csv, xlsx ou po)", targetFormat)
	}
	// Dedupe de entradas: mesma seleção (caminho normalizado) entra uma vez.
	seen := map[string]bool{}
	uniq := make([]string, 0, len(paths))
	for _, p := range paths {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		key := convertPathKey(p)
		if seen[key] {
			continue
		}
		seen[key] = true
		uniq = append(uniq, p)
	}
	if len(uniq) == 0 {
		return nil, fmt.Errorf("nenhum arquivo selecionado")
	}

	works := make([]batchWork, 0, len(uniq))
	for _, p := range uniq {
		pa, err := probeArtifact(p, targetFormat, opts)
		if err != nil {
			item := ConvertBatchItem{
				Input:      p,
				Status:     ConvertItemError,
				Error:      err.Error(),
				FromFormat: strings.TrimPrefix(strings.ToLower(filepath.Ext(p)), "."),
				ToFormat:   targetFormat,
			}
			if out, oerr := ConvertOutputPath(p, targetFormat); oerr == nil {
				item.Output = out
			}
			works = append(works, batchWork{item: item})
			continue
		}
		item := ConvertBatchItem{
			Input:       pa.plan.Input,
			Output:      pa.plan.Output,
			FromFormat:  pa.plan.FromFormat,
			FromVersion: pa.plan.FromVersion,
			ToFormat:    pa.plan.ToFormat,
			Platform:    pa.plan.Platform,
			Status:      ConvertItemReady,
			Entries:     pa.plan.Entries,
			Rows:        pa.plan.Rows,
			Languages:   pa.plan.Languages,
			Warnings:    pa.plan.Warnings,
			Overwritten: pa.plan.Overwritten,
		}
		if pa.blocked {
			item.Status = ConvertItemBlocked
			item.Error = fmt.Sprintf("origem já está em %s v%d: nada para converter", pa.plan.FromFormat, pa.plan.FromVersion)
		}
		works = append(works, batchWork{item: item, collection: pa.collection, opts: pa.opts, signature: pa.signature})
	}

	// Agrupamento por destino: quem disputa o mesmo arquivo decide junto.
	groups := map[string][]int{}
	order := []string{}
	for i := range works {
		if works[i].signature == "" {
			continue // erro de leitura não disputa destino
		}
		key := convertPathKey(works[i].item.Output)
		if _, ok := groups[key]; !ok {
			order = append(order, key)
		}
		groups[key] = append(groups[key], i)
	}
	for _, key := range order {
		idxs := groups[key]
		if len(idxs) < 2 {
			continue
		}
		sigs := map[string]bool{}
		for _, i := range idxs {
			sigs[works[i].signature] = true
		}
		if len(sigs) > 1 {
			// Conteúdo diferente para o mesmo destino: nada grava.
			for _, i := range idxs {
				if works[i].item.Status == ConvertItemReady {
					works[i].item.Status = ConvertItemConflict
					works[i].item.Detail = "destino disputado por conteúdo diferente: " + joinInputs(works, idxs)
				}
			}
			continue
		}
		// Um vencedor por destino; o resto é duplicata idêntica.
		winner := pickBatchWinner(works, idxs)
		if winner < 0 {
			continue
		}
		for _, i := range idxs {
			if i != winner && works[i].item.Status == ConvertItemReady {
				works[i].item.Status = ConvertItemDuplicate
				works[i].item.Detail = "conteúdo idêntico ao de " + works[winner].item.Input
			}
		}
	}

	// Destino existente fora da disputa: conteúdo idêntico dispensa a
	// escrita (e o prompt); diferente segue como sobrescrita a confirmar.
	for i := range works {
		if works[i].item.Status != ConvertItemReady || !works[i].item.Overwritten {
			continue
		}
		if convertPathKey(works[i].item.Output) == convertPathKey(works[i].item.Input) {
			continue // upgrade no lugar: sobrescrita é a própria entrada
		}
		dest := works[i].item.Output
		if _, err := os.Stat(dest); err != nil {
			continue
		}
		pa, err := probeArtifact(dest, targetFormat, works[i].opts)
		if err != nil {
			continue // ilegível como artefato: trata como destino a sobrescrever
		}
		if pa.signature == works[i].signature {
			works[i].item.Status = ConvertItemAlready
			works[i].item.Detail = "destino já contém este conteúdo"
		}
	}

	// Ordem estável de saída: pela entrada normalizada.
	sort.SliceStable(works, func(a, b int) bool {
		return convertPathKey(works[a].item.Input) < convertPathKey(works[b].item.Input)
	})
	return works, nil
}

// pickBatchWinner escolhe quem grava o destino num grupo de conteúdo
// idêntico: ready vence blocked; depois maior versão; depois caminho.
func pickBatchWinner(works []batchWork, idxs []int) int {
	best := -1
	for _, i := range idxs {
		if works[i].item.Status != ConvertItemReady {
			continue
		}
		if best < 0 ||
			works[i].item.FromVersion > works[best].item.FromVersion ||
			(works[i].item.FromVersion == works[best].item.FromVersion &&
				convertPathKey(works[i].item.Input) < convertPathKey(works[best].item.Input)) {
			best = i
		}
	}
	return best
}

func joinInputs(works []batchWork, idxs []int) string {
	names := make([]string, 0, len(idxs))
	for _, i := range idxs {
		names = append(names, works[i].item.Input)
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}

// convertPathKey normaliza um caminho para chave de agrupamento:
// absoluto e limpo; no Windows, sem caixa (o FS não distingue).
func convertPathKey(p string) string {
	if abs, err := filepath.Abs(p); err == nil {
		p = abs
	}
	p = filepath.Clean(p)
	if runtime.GOOS == "windows" {
		p = strings.ToLower(p)
	}
	return p
}

// collectionSignature é a identidade de CONTEÚDO da Collection para o
// agrupamento do lote: textos por entrada/row comparáveis entre
// formatos e versões do mesmo artefato. Fora dela ficam format_version,
// plataforma declarada, metadados de container, a chave da row (SourceKey
// na v3, gtk1 derivado na v4) e os hashes de row (a leitura os recalcula
// ou os carrega do arquivo — texto é a verdade).
func collectionSignature(c dto.Collection, opts Options) string {
	var b strings.Builder
	for _, id := range c.SortedKeys() {
		entry := c[id]
		// A chave do mapa é derivada do path na v4 (id na v3): a coordenada
		// estável da entrada é a Metadata.Key, não o nome do bucket.
		entryKey := entry.Metadata.Key
		if entryKey == "" {
			entryKey = id
		}
		fmt.Fprintf(&b, "entry %q\n", entryKey)
		for _, r := range opts.SortedRows(entry.Rows) {
			source := r.Source
			if source == "" {
				source = r.Text[opts.Source()]
			}
			target := r.Target
			if target == "" {
				target = r.Text[opts.Target()]
			}
			// A chave da row fica FORA da assinatura: v3 carrega a
			// SourceKey e v4 o gtk1 derivado dela, mas o conteúdo é o
			// mesmo texto por coordenada (é o que o lote deduplica).
			fmt.Fprintf(&b, "row idx=%d name=%q char=%q kind=%q id=%q src=%q tgt=%q extra=%q\n",
				r.Index, r.Name, r.Character, r.Kind, RowIdentityName(r, opts),
				source, target, canonicalExtraText(r, opts))
		}
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

// canonicalExtraText serializa os idiomas da row fora do par
// source/target, em ordem — a projeção que os escritores v3 gravam.
func canonicalExtraText(r dto.TextRow, opts Options) string {
	langs := make([]string, 0, len(r.Text))
	for lang := range r.Text {
		if lang == opts.Source() || lang == opts.Target() {
			continue
		}
		langs = append(langs, lang)
	}
	sort.Strings(langs)
	parts := make([]string, 0, len(langs))
	for _, lang := range langs {
		parts = append(parts, fmt.Sprintf("%s=%q", lang, r.Text[lang]))
	}
	return strings.Join(parts, ",")
}
