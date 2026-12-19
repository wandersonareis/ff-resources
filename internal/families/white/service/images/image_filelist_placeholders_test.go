package images

import (
	"strings"
	"testing"

	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/families/white/service/servicetest"
)

// TestListImageContainerFilelistPlaceholders documenta o contrato dos XGR
// placeholder de gui/resident nas três parts (title0_us.win32.xgr, title1_us
// e demais variantes por idioma): são WPDs válidos SEM registros — o jogo
// guarda o conteúdo no arquivo SEM idioma. A listagem devolve 0 nodes SEM
// erro (é assim que o frontend distingue "vazio" de "falhou" e marca a linha
// como placeholder em vez de colapsar em silêncio). O arquivo SEM idioma
// (title0.win32.xgr) tem registros e lista normalmente.
//
// Usa a instalação configurada (TestGameRoot): sem jogo instalado, o teste
// pula. Somente leitura — nada é gravado em data/mods.
func TestListImageContainerFilelistPlaceholders(t *testing.T) {
	// Arquivo -> contrato: "placeholder" (0 nodes sem erro) ou "real" (>0).
	cases := map[string]string{
		"title0_us.win32.xgr": "placeholder",
		"title1_us.win32.xgr": "placeholder",
		"title0.win32.xgr":    "real",
		"title1.win32.xgr":    "real",
	}
	for _, part := range []string{"part1", "part2", "part3"} {
		t.Run(part, func(t *testing.T) {
			servicetest.TestGameRoot(t, part)
			var files filelist.FilelistService
			roots, err := files.ListFilelistRoots(part)
			if err != nil {
				t.Fatalf("ListFilelistRoots: %v", err)
			}
			found := map[string]bool{}
			for _, r := range roots {
				if r.Group == common.GroupZone || len(found) == len(cases) {
					continue
				}
				// O caminho "gui/resident" resolve tanto no layout fundido
				// (Name="gui", Path="gui/resident") quanto no desdobrado.
				nodes, derr := files.ListFilelistDir(part, r.Path, "gui/resident")
				if derr != nil {
					continue
				}
				for _, n := range nodes {
					if !n.ImageContainer || !strings.HasSuffix(strings.ToLower(n.Name), ".xgr") {
						continue
					}
					name := strings.ToLower(n.Name)
					want, ok := cases[name]
					if !ok || found[name] {
						continue
					}
					found[name] = true
					checkPlaceholderContract(t, part, r.Name, n, want)
				}
			}
			if len(found) == 0 {
				t.Skip("nenhum XGR de gui/resident nas raízes descobertas")
			}
		})
	}
}

func checkPlaceholderContract(t *testing.T, part, root string, n common.FilelistNode, want string) {
	t.Helper()
	var svc ImageService
	listings := svc.ListImageContainers(part, []string{n.ImageRef})
	if len(listings) != 1 {
		t.Errorf("%s/%s: lote devolveu %d listings, esperava 1", part, n.Name, len(listings))
		return
	}
	l := listings[0]
	if l.Error != "" {
		t.Errorf("%s/%s (%s): erro inesperado na listagem: %s", part, n.Name, want, l.Error)
		return
	}
	switch want {
	case "placeholder":
		if len(l.Nodes) != 0 {
			t.Errorf("%s/%s: placeholder deveria voltar VAZIO (sem registros), veio %d nodes",
				part, n.Name, len(l.Nodes))
		}
	case "real":
		if len(l.Nodes) == 0 {
			t.Errorf("%s/%s: container real deveria listar registros, voltou vazio",
				part, n.Name)
		}
	}
	t.Logf("%s %s (%s, root=%s): nodes=%d", part, n.Name, want, root, len(l.Nodes))
}
