package populate

import (
	"fmt"
	"os"
	"strings"

	xxhash "github.com/bouine-cache/xxhash/v3"
)

// EntryKey normaliza o caminho de uma Entry para comparar o MESMO arquivo
// entre plataformas (ex.: KeyLower; o FF13 remove também o token de
// plataforma). A chave lógica NÃO inclui a plataforma: quem chama separa as
// listas por (versão/parte) antes de classificar.
type EntryKey func(rel string) string

// SplitCommon separa entries em (plataforma, common). Uma entrada só vai para
// common quando o MESMO caminho lógico (key) existe em TODAS as listas de
// todas plataformas e com o MESMO Size e Hash. Com menos de duas listas (ou
// uma só plataforma) nada é common: evita vazamento para plataforma que não
// tem o arquivo e permite jogos de plataforma única sem common.
func SplitCommon(entries []Entry, all [][]Entry, key EntryKey) (platform, common []Entry) {
	if key == nil {
		key = KeyLower
	}
	if len(all) < 2 {
		return append([]Entry(nil), entries...), nil
	}
	type sig struct {
		size uint64
		hash uint64
	}
	// Cada lista: chave lógica → assinatura; chave repetida com assinaturas
	// diferentes é ambígua e nunca vira common.
	lists := make([]map[string]sig, 0, len(all))
	ambiguous := make([]map[string]bool, 0, len(all))
	for _, list := range all {
		m := make(map[string]sig, len(list))
		amb := map[string]bool{}
		for _, e := range list {
			k := key(e.Rel)
			s := sig{size: e.Size, hash: e.Hash}
			if prev, ok := m[k]; ok && (prev != s || amb[k]) {
				amb[k] = true
			}
			m[k] = s
		}
		lists = append(lists, m)
		ambiguous = append(ambiguous, amb)
	}
	for _, e := range entries {
		k := key(e.Rel)
		s := sig{size: e.Size, hash: e.Hash}
		inAll := true
		for i, m := range lists {
			if ambiguous[i][k] {
				inAll = false
				break
			}
			got, ok := m[k]
			if !ok || got != s {
				inAll = false
				break
			}
		}
		if inAll {
			common = append(common, e)
		} else {
			platform = append(platform, e)
		}
	}
	return platform, common
}

// filePresent informa se dest/rel existe como arquivo (o override manual na
// plataforma vence common e não deve ser reparado nem apagado pelo populate).
func filePresent(dest string, e Entry) bool {
	target, err := SafeJoin(dest, e.Rel)
	if err != nil {
		return false
	}
	st, err := os.Stat(target)
	return err == nil && !st.IsDir()
}

// PreviewSplit é o Preview com dois destinos: platformEntries vão para dest e
// commonEntries para commonDest (este opcional; obrigatório se houver comum).
// Para uma entrada common, um arquivo já existente em dest (override manual
// da plataforma) conta como presente e não é considerado corrompido; a
// conferência de hash vai então para commonDest/rel.
func PreviewSplit(platformEntries, commonEntries []Entry, ix Index, dest, commonDest string) (Result, error) {
	if ix == nil {
		return Result{}, ErrNoSource
	}
	if len(commonEntries) > 0 && strings.TrimSpace(commonDest) == "" {
		return Result{}, fmt.Errorf("destino common vazio")
	}
	res := Result{Total: len(platformEntries) + len(commonEntries), CommonTotal: len(commonEntries)}
	for _, e := range platformEntries {
		if _, ok := ix.Lookup(e.Rel); !ok {
			res.Missing++
			res.MissingList = appendSample(res.MissingList, e.Rel)
			continue
		}
		res.Found++
		switch {
		case dest == "":
			res.ToWrite++
			res.BytesToWrite += int64(e.Size)
		default:
			switch checkDest(dest, e) {
			case destPristine:
				res.Existing++
			case destCorrupt:
				res.ExistingCorrupt++
				res.CorruptList = appendSample(res.CorruptList, e.Rel)
				res.ToWrite++
				res.BytesToWrite += int64(e.Size)
			default:
				res.ToWrite++
				res.BytesToWrite += int64(e.Size)
			}
		}
	}
	for _, e := range commonEntries {
		if _, ok := ix.Lookup(e.Rel); !ok {
			res.Missing++
			res.MissingList = appendSample(res.MissingList, e.Rel)
			continue
		}
		res.Found++
		if filePresent(dest, e) {
			res.Existing++
			res.CommonExisting++
			res.Overrides++
			continue
		}
		if commonDest == "" {
			res.ToWrite++
			res.CommonToWrite++
			res.BytesToWrite += int64(e.Size)
			continue
		}
		switch checkDest(commonDest, e) {
		case destPristine:
			res.Existing++
			res.CommonExisting++
		case destCorrupt:
			res.ExistingCorrupt++
			res.CorruptList = appendSample(res.CorruptList, e.Rel)
			res.ToWrite++
			res.CommonToWrite++
			res.BytesToWrite += int64(e.Size)
		default:
			res.ToWrite++
			res.CommonToWrite++
			res.BytesToWrite += int64(e.Size)
		}
	}
	return res, nil
}

// PopulateSplit é o Populate com dois destinos (plataforma + common). A
// plataforma é a verdade para override manual: se dest/rel existe como
// arquivo, a entrada common é pulada sem tocar no arquivo nem em common.
// Arquivo pristine em common é pulado; não-pristine em common é reparado.
// Toda escrita continua atômica com hash conferido na fonte e na releitura.
func PopulateSplit(platformEntries, commonEntries []Entry, ix Index, dest, commonDest string, opts Options) (Result, error) {
	if strings.TrimSpace(dest) == "" {
		return Result{}, fmt.Errorf("destino vazio")
	}
	if ix == nil {
		return Result{}, ErrNoSource
	}
	if len(commonEntries) > 0 && strings.TrimSpace(commonDest) == "" {
		return Result{}, fmt.Errorf("destino common vazio")
	}
	res := Result{Total: len(platformEntries) + len(commonEntries), CommonTotal: len(commonEntries)}
	process := func(e Entry, targetBase string, isCommon bool) {
		ref, ok := ix.Lookup(e.Rel)
		if !ok {
			res.Missing++
			res.MissingList = appendSample(res.MissingList, e.Rel)
			return
		}
		res.Found++
		if isCommon && filePresent(dest, e) {
			res.Existing++
			res.CommonExisting++
			res.Overrides++
			return
		}
		target, serr := SafeJoin(targetBase, e.Rel)
		if serr != nil {
			res.Failed = append(res.Failed, fmt.Sprintf("%s: %v", e.Rel, serr))
			return
		}
		repair := false
		switch checkDest(targetBase, e) {
		case destPristine:
			res.Existing++
			if isCommon {
				res.CommonExisting++
			}
			return
		case destCorrupt:
			repair = true
			res.ExistingCorrupt++
			res.CorruptList = appendSample(res.CorruptList, e.Rel)
		}
		data, rerr := ref.Read()
		if rerr != nil {
			res.Failed = append(res.Failed, fmt.Sprintf("%s: %v", e.Rel, rerr))
			return
		}
		if got := xxhash.Sum64(data); got != e.Hash {
			res.Divergent++
			res.DivergentList = appendSample(res.DivergentList, e.Rel)
			return
		}
		if werr := WriteAtomic(target, data); werr != nil {
			res.Failed = append(res.Failed, fmt.Sprintf("%s: %v", e.Rel, werr))
			return
		}
		got, herr := HashFile(target)
		if herr != nil || got != e.Hash {
			res.Failed = append(res.Failed, fmt.Sprintf("%s: verificação pós-escrita falhou (hash %s)", e.Rel, hashState(herr)))
			return
		}
		if repair {
			res.Repaired++
			if isCommon {
				res.CommonRepaired++
			}
		} else {
			res.Written++
			if isCommon {
				res.CommonWritten++
			}
		}
		res.BytesWritten += int64(len(data))
		if opts.OnFile != nil {
			opts.OnFile(e.Rel, int64(len(data)))
		}
	}
	for _, e := range platformEntries {
		process(e, dest, false)
	}
	for _, e := range commonEntries {
		process(e, commonDest, true)
	}
	return res, nil
}
