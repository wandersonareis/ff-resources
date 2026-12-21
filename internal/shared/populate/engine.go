// MOTOR DO POPULATE POR LISTA — complemento da árvore pristine de
// data/<plataforma> com hash conferido nas duas pontas.
//
// Para cada entrada da lista: os bytes vêm do Index da plataforma (nunca
// de outra árvore em disco) e só são gravados se o xxh64 bater com a
// lista (fonte pristine). No destino, arquivo existente só é pulado se
// tamanho E hash baterem — tamanho divergente ou hash divergente (arquivo
// corrompido, extração parcial, árvore de outra plataforma replicada) é
// recopiado. Escrita atômica + conferência por releitura fecham o ciclo:
// disco que grava errado é detectado na hora, não na próxima leitura do
// jogo.
package populate

import (
	"fmt"
	"os"
	"strings"

	xxhash "github.com/bouine-cache/xxhash/v3"
)

// SampleCap limita as amostras de faltantes/corrompidos/divergentes
// guardadas no resultado (os totais sempre vão nos contadores).
const SampleCap = 12

// Result resume um populate/preview por lista.
type Result struct {
	// Total é o tamanho da lista da plataforma.
	Total int
	// Found é quantos da lista existem nos containers disponíveis.
	Found int
	// Missing é quantos da lista NÃO foram achados em nenhum container.
	Missing     int
	MissingList []string // amostra (cap SampleCap)
	// Existing é quantos já existiam no destino pristine (tamanho e hash
	// corretos — pulados sem tocar na fonte), incluindo overrides manuais.
	Existing int
	// Overrides é quantas entradas comuns foram satisfeitas por um arquivo
	// já colocado manualmente na plataforma (dest).
	Overrides int
	// CommonTotal/CommonToWrite/CommonWritten/CommonRepaired/CommonExisting
	// separam o subconjunto classificado como common quando o populate usa
	// dois destinos (PreviewSplit/PopulateSplit).
	CommonTotal    int
	CommonToWrite  int
	CommonWritten  int
	CommonRepaired int
	CommonExisting int
	// ExistingCorrupt é quantos existiam no destino mas NÃO-pristine
	// (tamanho ou hash divergentes) e serão/seriam reparados.
	ExistingCorrupt int
	CorruptList     []string // amostra
	// ToWrite é quantos o preview estima gravar agora: ausentes +
	// existentes não-pristine. BytesToWrite soma os tamanhos da lista.
	ToWrite      int
	BytesToWrite int64
	// Written/Repaired são os gravados agora (populate): novos e
	// recopiados sobre existente não-pristine.
	Written  int
	Repaired int
	// BytesWritten soma os bytes gravados agora.
	BytesWritten int64
	// Divergent é quantos a fonte entregou com hash ≠ lista (fonte
	// não-pristine: container com tradução inserida, dump de outra
	// revisão/região); esses arquivos não são escritos.
	Divergent     int
	DivergentList []string // amostra
	// Failed lista "path: motivo" de erros de leitura/escrita/verificação.
	Failed []string
}

// Options controla um Populate.
type Options struct {
	// OnFile é chamado por arquivo gravado/reparado (progresso).
	OnFile func(rel string, size int64)
}

// destState é a conferência de UM arquivo do destino contra a lista.
type destState int

const (
	destMissing destState = iota
	destPristine
	destCorrupt
)

// checkDest classifica dest/e.Rel contra a entrada da lista: ausente,
// pristine (tamanho+hash) ou não-pristine. Tamanho divergente dispensa o
// hash (arquivo truncado/estranho não vale a leitura inteira); tamanho
// igual exige o hash — é o caso do mesmo-tamanho corrompido.
func checkDest(dest string, e Entry) destState {
	target, err := SafeJoin(dest, e.Rel)
	if err != nil {
		return destCorrupt
	}
	st, err := os.Stat(target)
	if err != nil || st.IsDir() {
		// Ausente (ou diretório no lugar do arquivo): a escrita reporta o
		// problema real se houver um caminho ocupado.
		return destMissing
	}
	if uint64(st.Size()) != e.Size {
		return destCorrupt
	}
	got, herr := HashFile(target)
	if herr != nil || got != e.Hash {
		return destCorrupt
	}
	return destPristine
}

func appendSample(list []string, rel string) []string {
	if len(list) < SampleCap {
		return append(list, rel)
	}
	return list
}

// Preview conta o que um Populate faria, SEM gravar nem ler payload dos
// containers: indexa só a existência na fonte e confere tamanho+hash do
// destino atual. Dest vazio conta todos os encontrados como "a gravar".
func Preview(entries []Entry, ix Index, dest string) (Result, error) {
	if ix == nil {
		return Result{}, ErrNoSource
	}
	res := Result{Total: len(entries)}
	for _, e := range entries {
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
	return res, nil
}

// Populate materializa, por complemento, os arquivos da lista em dest,
// lendo os bytes do Index. Arquivo pristine no destino é pulado sem tocar
// na fonte; não-pristine é reparado; hash da fonte ≠ lista recusa a
// escrita (fonte não-pristine). Escrita atômica, com o hash conferido de
// novo por releitura antes de contar o arquivo como gravado.
func Populate(entries []Entry, ix Index, dest string, opts Options) (Result, error) {
	if strings.TrimSpace(dest) == "" {
		return Result{}, fmt.Errorf("destino vazio")
	}
	if ix == nil {
		return Result{}, ErrNoSource
	}
	res := Result{Total: len(entries)}
	for _, e := range entries {
		ref, ok := ix.Lookup(e.Rel)
		if !ok {
			res.Missing++
			res.MissingList = appendSample(res.MissingList, e.Rel)
			continue
		}
		res.Found++

		target, serr := SafeJoin(dest, e.Rel)
		if serr != nil {
			res.Failed = append(res.Failed, fmt.Sprintf("%s: %v", e.Rel, serr))
			continue
		}
		repair := false
		switch checkDest(dest, e) {
		case destPristine:
			res.Existing++
			continue // complemento: já existe íntegro (tamanho + hash)
		case destCorrupt:
			repair = true // existe mas não-pristine → recopia
			res.ExistingCorrupt++
			res.CorruptList = appendSample(res.CorruptList, e.Rel)
		}

		data, rerr := ref.Read()
		if rerr != nil {
			res.Failed = append(res.Failed, fmt.Sprintf("%s: %v", e.Rel, rerr))
			continue
		}
		if got := xxhash.Sum64(data); got != e.Hash {
			res.Divergent++
			res.DivergentList = appendSample(res.DivergentList, e.Rel)
			continue
		}
		if werr := WriteAtomic(target, data); werr != nil {
			res.Failed = append(res.Failed, fmt.Sprintf("%s: %v", e.Rel, werr))
			continue
		}
		// Conferência pós-escrita: relê do disco e confere o hash. Disco
		// que grava errado (ou leitura posterior corrompida) é pego aqui,
		// com o arquivo já no lugar — ele volta a ser "corrompido" no
		// próximo populate e será reparado de novo.
		got, herr := HashFile(target)
		if herr != nil || got != e.Hash {
			res.Failed = append(res.Failed, fmt.Sprintf("%s: verificação pós-escrita falhou (hash %s)", e.Rel, hashState(herr)))
			continue
		}
		if repair {
			res.Repaired++
		} else {
			res.Written++
		}
		res.BytesWritten += int64(len(data))
		if opts.OnFile != nil {
			opts.OnFile(e.Rel, int64(len(data)))
		}
	}
	return res, nil
}

func hashState(err error) string {
	if err != nil {
		return fmt.Sprintf("ilegível: %v", err)
	}
	return "divergente"
}

// BuildEntries monta as entradas da lista a partir de caminhos de seleção,
// resolvendo cada um no índice da plataforma via candidates (o caminho
// nativo primeiro, o original como fallback). É um helper dos geradores de
// lista das famílias: devolve as entradas (caminho NATIVO + size/hash
// pristine da própria plataforma) e as amostras de faltantes e de erros de
// leitura. Caminho nativo repetido entra uma vez.
func BuildEntries(refs []string, ix Index, candidates func(rel string) []string) (entries []Entry, missing, readErrors []string) {
	seenNative := map[string]bool{}
	for _, rel := range refs {
		var ref *Ref
		var ok bool
		cands := []string{rel}
		if candidates != nil {
			cands = candidates(rel)
		}
		for _, cand := range cands {
			if ref, ok = ix.Lookup(cand); ok {
				break
			}
		}
		if !ok {
			missing = append(missing, rel)
			continue
		}
		data, rerr := ref.Read()
		if rerr != nil {
			readErrors = append(readErrors, fmt.Sprintf("%s (%s): %v", rel, ref.NativeRel, rerr))
			continue
		}
		if seenNative[ref.NativeRel] {
			continue
		}
		seenNative[ref.NativeRel] = true
		entries = append(entries, Entry{Rel: ref.NativeRel, Size: uint64(len(data)), Hash: xxhash.Sum64(data)})
	}
	return entries, missing, readErrors
}
