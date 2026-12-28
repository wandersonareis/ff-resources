package services

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"ffresources/internal/families/ffx/profile/common"
)

// TestRunMultiPlatformPipeline prova o contrato do pipeline de preparação ×
// export:
//   - a carga das plataformas é sequencial e na ordem;
//   - o produtor pode preparar TODAS as plataformas sem esperar o export
//     (o consumidor fica bloqueado na primeira);
//   - o consumidor exporta uma por vez, na ordem, e só depois que a carga
//     daquela plataforma terminou.
func TestRunMultiPlatformPipeline(t *testing.T) {
	platforms := []multiPlatformRead{
		{platform: common.PlatformSteam, prepLabel: "Preparando Steam", prepStep: 0},
		{platform: common.PlatformPS3, prepLabel: "Preparando PS3", prepStep: 1},
		{platform: common.PlatformPS4, prepLabel: "Preparando PS4", prepStep: 2},
	}

	const totalPrepares = 3
	allPreparesDone := make(chan struct{})
	var closeAll sync.Once

	var prepMu sync.Mutex
	var prepOrder []int
	var consumeOrder []int
	var prepared [totalPrepares]atomic.Bool

	var inPrep, maxInPrep atomic.Int32
	var inConsume, maxInConsume atomic.Int32

	prepare := func(pr multiPlatformRead) multiPreparedPlatform {
		cur := inPrep.Add(1)
		for {
			old := maxInPrep.Load()
			if cur <= old || maxInPrep.CompareAndSwap(old, cur) {
				break
			}
		}
		prepMu.Lock()
		prepOrder = append(prepOrder, pr.prepStep)
		prepMu.Unlock()

		// A primeira preparação demora de propósito para o consumidor
		// precisar esperar por ela; a carga ainda precisa andar sozinha até
		// o fim mesmo com o consumidor bloqueado no consume da primeira.
		if pr.prepStep == 0 {
			time.Sleep(20 * time.Millisecond)
		} else {
			time.Sleep(2 * time.Millisecond)
		}
		prepared[pr.prepStep].Store(true)
		inPrep.Add(-1)
		if pr.prepStep == totalPrepares-1 {
			closeAll.Do(func() { close(allPreparesDone) })
		}
		return multiPreparedPlatform{
			root:    "root-" + pr.platform.String(),
			cleanup: func() {},
			prepare: time.Duration(pr.prepStep+1) * time.Millisecond,
		}
	}

	consume := func(pr multiPlatformRead, prep multiPreparedPlatform) {
		cur := inConsume.Add(1)
		for {
			old := maxInConsume.Load()
			if cur <= old || maxInConsume.CompareAndSwap(old, cur) {
				break
			}
		}
		defer inConsume.Add(-1)

		if !prepared[pr.prepStep].Load() {
			t.Errorf("consume %d começou antes da preparação terminar", pr.prepStep)
		}
		if prep.root != "root-"+pr.platform.String() {
			t.Errorf("consume %d recebeu root %q", pr.prepStep, prep.root)
		}
		if pr.prepStep == 0 {
			// O produtor não pode esperar o export: quando o consumidor
			// começa a primeira exportação, todas as cargas já têm que ter
			// acontecido (o canal é bufferizado e o produtor não bloqueia).
			select {
			case <-allPreparesDone:
			case <-time.After(2 * time.Second):
				t.Errorf("produtor bloqueou esperando o export: cargas não terminaram com o consumo parado")
			}
			if prep.wait <= 0 {
				t.Errorf("wait da primeira plataforma = %v, esperado > 0", prep.wait)
			}
		}
		prepMu.Lock()
		consumeOrder = append(consumeOrder, pr.prepStep)
		prepMu.Unlock()
	}

	wall := runMultiPlatformPipeline(platforms, prepare, consume)
	if wall <= 0 {
		t.Errorf("prepareWall = %v, esperado > 0", wall)
	}
	if got := maxInPrep.Load(); got != 1 {
		t.Errorf("cargas simultâneas máximas = %d, quer 1 (carga sequencial)", got)
	}
	if got := maxInConsume.Load(); got != 1 {
		t.Errorf("exports simultâneos máximos = %d, quer 1 (export sequencial)", got)
	}
	want := []int{0, 1, 2}
	for i := range want {
		if prepOrder[i] != want[i] {
			t.Errorf("ordem de preparação = %v, quer %v", prepOrder, want)
			break
		}
		if consumeOrder[i] != want[i] {
			t.Errorf("ordem de export = %v, quer %v", consumeOrder, want)
			break
		}
	}
}

// TestRunMultiPlatformPipelineStartsWhenReady garante que, com a carga já
// pronta no buffer, o consumidor recebe a plataforma na hora (wait ~0) e o
// pipeline termina todas as plataformas.
func TestRunMultiPlatformPipelineStartsWhenReady(t *testing.T) {
	platforms := []multiPlatformRead{
		{platform: common.PlatformSteam, prepStep: 0},
		{platform: common.PlatformPS3, prepStep: 1},
	}
	prepareDone := make(chan int, len(platforms))
	prepare := func(pr multiPlatformRead) multiPreparedPlatform {
		prepareDone <- pr.prepStep
		return multiPreparedPlatform{root: "ok", cleanup: func() {}}
	}
	consumed := 0
	consume := func(pr multiPlatformRead, prep multiPreparedPlatform) {
		consumed++
		if prep.root != "ok" {
			t.Errorf("root = %q, quer ok", prep.root)
		}
	}
	_ = runMultiPlatformPipeline(platforms, prepare, consume)
	if consumed != len(platforms) {
		t.Fatalf("exportou %d plataforma(s), quer %d", consumed, len(platforms))
	}
	for range platforms {
		<-prepareDone
	}
}
