package core

// Infra dos SERVIÇOS DE VALIDAÇÃO: pool de workers por ARQUIVO.
//
// A paralelização é sempre no nível do arquivo (um item do array = um job).
// Os laços internos (rows/chaves, mipmaps) continuam sequenciais. Os caches
// globais do pacote são protegidos por mutex; cada worker escreve apenas no
// seu índice do slice de resultados, então a ordem de saída é a de entrada.

import (
	"runtime"
	"strings"
	"sync"

	"ffresources/internal/shared/dto"
)

// maxValidationWorkers limita o IO paralelo. Acima disso não há ganho com
// disco local e a memória de containers abertos cresce à toa.
const maxValidationWorkers = 8

func validationWorkers(n int) int {
	w := min(n, max(min(runtime.GOMAXPROCS(0), maxValidationWorkers), 1))
	return w
}

// RunFileWorkers executa fn(0..n-1) em até maxValidationWorkers goroutines.
func RunFileWorkers(n int, fn func(i int)) {
	if n <= 0 {
		return
	}
	workers := validationWorkers(n)
	if workers <= 1 {
		for i := range n {
			fn(i)
		}
		return
	}
	jobs := make(chan int)
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for i := range jobs {
				fn(i)
			}
		}()
	}
	for i := range n {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
}

func NormalizeValidationSource(source string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(source)) {
	case "", dto.ValidationSourceData, "original":
		return dto.ValidationSourceData, true
	case dto.ValidationSourceFilelist, "lista", "node", "nó":
		return dto.ValidationSourceFilelist, true
	case ValidationSourceCompress, "comprimir":
		return ValidationSourceCompress, true
	case ValidationSourceInsertOnly, "inserir":
		return ValidationSourceInsertOnly, true
	}
	return "", false
}
