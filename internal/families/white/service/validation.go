package service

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
	w := runtime.GOMAXPROCS(0)
	if w > maxValidationWorkers {
		w = maxValidationWorkers
	}
	if w < 1 {
		w = 1
	}
	if n < w {
		w = n
	}
	return w
}

// runFileWorkers executa fn(0..n-1) em até maxValidationWorkers goroutines.
func runFileWorkers(n int, fn func(i int)) {
	if n <= 0 {
		return
	}
	workers := validationWorkers(n)
	if workers <= 1 {
		for i := 0; i < n; i++ {
			fn(i)
		}
		return
	}
	jobs := make(chan int)
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for i := range jobs {
				fn(i)
			}
		}()
	}
	for i := 0; i < n; i++ {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
}

func normalizeValidationSource(source string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(source)) {
	case "", dto.ValidationSourceData, "original":
		return dto.ValidationSourceData, true
	case dto.ValidationSourceFilelist, "lista", "node", "nó":
		return dto.ValidationSourceFilelist, true
	case validationSourceCompress, "comprimir":
		return validationSourceCompress, true
	case validationSourceInsertOnly, "inserir":
		return validationSourceInsertOnly, true
	}
	return "", false
}
