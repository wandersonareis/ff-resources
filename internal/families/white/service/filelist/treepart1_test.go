package filelist

import (
	"sort"
	"strings"
	"testing"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/service/servicetest"
)

// TestPart1TreeShape percorre a árvore do part1 como a UI a monta:
//
//	Filelist
//	  ├── <globais>          (u, c, scru, scrc)
//	  └── Zone
//	        ├── z000, z002, …
//	Data
//	  ├── <conteúdo global por caminho interno>
//	  └── zone/<z>/<caminho interno>
//
// O teste confere o ESQUELETO (não o conteúdo inteiro): quantos índices,
// como se agrupam e o que aparece no primeiro nível de cada raiz.
func TestPart1TreeShape(t *testing.T) {
	servicetest.TestGameRoot(t, "part1")

	var svc FilelistService
	roots, err := svc.ListFilelistRoots("part1")
	if err != nil {
		t.Fatalf("ListFilelistRoots: %v", err)
	}

	globals := []string{}
	zones := []string{}
	for _, r := range roots {
		if r.Group == common.GroupZone {
			zones = append(zones, r.Zone)
			continue
		}
		globals = append(globals, r.Name)
	}
	sort.Strings(globals)
	sort.Strings(zones)

	// O x360 só tem o conjunto u (filelistu + filelist_scru e 23 zonas);
	// Steam/PS3 têm u+c (4 globais e 46 zonas). Decidimos pelos nomes
	// resolvidos, não pelo global: outro teste pode ter deixado a
	// plataforma ativa diferente da raiz lida.
	wantGlobals, wantZones := 4, 46
	for _, name := range globals {
		if strings.Contains(strings.ToLower(name), ".x360.") {
			wantGlobals, wantZones = 2, 23
			break
		}
	}
	if len(globals) != wantGlobals {
		t.Errorf("esperados %d índices globais, obtidos %d: %v", wantGlobals, len(globals), globals)
	}
	if len(zones) != wantZones {
		t.Errorf("esperados %d índices de zona, obtidos %d", wantZones, len(zones))
	}
	t.Logf("globais: %v", globals)
	t.Logf("zonas: %d (%v…%v)", len(zones), zones[0], zones[len(zones)-1])

	// Primeiro nível de cada raiz global: as pastas de topo do conteúdo.
	for _, r := range roots {
		if r.Group == common.GroupZone {
			continue
		}
		nodes, derr := svc.ListFilelistDir("part1", r.Path, "")
		if derr != nil {
			t.Errorf("ListFilelistDir(%s): %v", r.Name, derr)
			continue
		}
		names := make([]string, 0, len(nodes))
		for _, n := range nodes {
			names = append(names, n.Name)
		}
		sort.Strings(names)
		t.Logf("%-18s %d nós no topo: %v", r.Name, len(nodes), names)
		if len(nodes) == 0 {
			t.Errorf("%s: índice sem entradas", r.Name)
		}
	}

	// Uma zona: a listagem é a UNIÃO do índice de zona (u+c) com as entradas
	// "zone/<z>/..." dos demais índices da part.
	zoneNodes, err := svc.ListFilelistZone("part1", "z000")
	if err != nil {
		t.Fatalf("ListFilelistZone(z000): %v", err)
	}
	names := make([]string, 0, len(zoneNodes))
	for _, n := range zoneNodes {
		names = append(names, n.Name)
	}
	sort.Strings(names)
	t.Logf("zone/z000: %d nós no topo: %v", len(zoneNodes), names)
	if len(zoneNodes) == 0 {
		t.Error("z000: zona sem conteúdo")
	}
}
