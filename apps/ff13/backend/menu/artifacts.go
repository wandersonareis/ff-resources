package menu

import (
	"fmt"

	"ffresources/internal/platform/nativedialog"

	whiteservice "ffresources/internal/families/white/service"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// onDedupe é Dedupe ▸ Substituir repetidos por hash.
func (c *Controller) onDedupe() { c.artifactOp(false) }

// onDupe é Dedupe ▸ Resolver hashes.
func (c *Controller) onDupe() { c.artifactOp(true) }

func (c *Controller) artifactOp(dupe bool) {
	title := "Substituir repetidos por hash"
	prefix := whiteservice.ArtifactPrefixDedupe
	if dupe {
		title = "Resolver hashes"
		prefix = whiteservice.ArtifactPrefixDupe
	}

	path, ok := nativedialog.PickOpenSingle(title+" — selecione o artefato", artifactFormatFilters())
	if !ok {
		return
	}

	probe, err := c.svc.ProbeDedupe(path)
	if err != nil {
		fail(title, err)
		return
	}
	if !probe.Compatible {
		nativedialog.Warn(title+" — incompatível",
			"artefato incompatível com este app — ignorado\n\n"+path)
		return
	}
	variant := ""
	if probe.NeedsVariantChoice {
		v, vok := chooseDedupeVariant(title, probe.Part, probe.DefaultVariant)
		if !vok {
			return
		}
		variant = v
	}
	writeVersion, ok := chooseDedupeVersion(title, probe.FromVersion)
	if !ok {
		return
	}

	target := whiteservice.ArtifactPrefixedPath(path, prefix)
	if len(existingTargets([]string{target})) > 0 && !nativedialog.ConfirmOverwrite(target) {
		return
	}

	var (
		res  whiteservice.ArtifactOpResult
		err2 error
	)
	if dupe {
		res, err2 = c.svc.DupeArtifact(path, writeVersion, variant)
	} else {
		res, err2 = c.svc.DedupeArtifact(path, writeVersion, variant)
	}
	if err2 != nil {
		fail(title, err2)
		return
	}
	msg := "Gerado: " + res.Output
	if res.FromVersion > 0 {
		msg += fmt.Sprintf("\nVersão: v%d → v%d", res.FromVersion, res.ToVersion)
	}
	if res.Variant != "" {
		msg += fmt.Sprintf("\nVariante: %s", res.Variant)
	}
	nativedialog.Info(title+" — concluído", msg)
}

// chooseDedupeVariant pergunta a variante de áudio de saída quando o
// artefato é neutro (nem a chave nem o nome declaram): o atalho nunca
// emite neutro. O botão default é a variante resolvida do disco
// (probe.DefaultVariant), quando houver.
func chooseDedupeVariant(title, part, def string) (string, bool) {
	variants := []string{"u", "c"}
	labels := map[string]string{"u": "u — inglês", "c": "c — japonês", "a": "a — inglês", "v": "v — japonês"}
	if part == "part3" {
		variants = []string{"a", "v"}
	}
	ordered := variants
	if def == variants[1] {
		ordered = []string{variants[1], variants[0]}
	}
	idx, ok := nativedialog.Choose(title,
		"Variante de áudio da saída:",
		labels[ordered[0]], labels[ordered[1]], "Cancelar")
	if !ok || idx < 0 || idx > 1 {
		return "", false
	}
	return ordered[idx], true
}

// chooseDedupeVersion é a pergunta de versão do atalho: v3 sai direto;
// v2 escolhe manter (padrão) ou atualizar; v1 não tem gravador — o
// aviso prévio deixa a subida para a atual transparente.
func chooseDedupeVersion(title string, fromVersion int) (int, bool) {
	switch {
	case fromVersion <= 1:
		idx, ok := nativedialog.Choose(title,
			"O artefato é v1 e não há gravador para essa versão.\nA saída será gravada como v3.\n\nContinuar?",
			"Continuar", "Cancelar")
		if !ok || idx != 0 {
			return 0, false
		}
		return 3, true
	case fromVersion == 2:
		idx, ok := nativedialog.Choose(title,
			"Versão de saída:",
			"Manter v2 (padrão)", "Atualizar para a versão mais recente (v3)", "Cancelar")
		if !ok {
			return 0, false
		}
		if idx == 0 {
			return 2, true
		}
		if idx == 1 {
			return 3, true
		}
		return 0, false
	default:
		return 3, true
	}
}

// addTextToolsMenu acrescenta ao menu Texto (global, sem part) o
// agrupamento de artefato avulso (janelas compartilhadas #separate/#join) e
// os atalhos nativos de $hash. O chamador já criou o menu Texto (com os
// submenus Exportar/Importar) — aqui só entram as ferramentas, após um
// separador.
func (c *Controller) addTextToolsMenu(textMenu *application.Menu) {
	textMenu.AddSeparator()
	textMenu.Add("Separar artefato…").OnClick(func(*application.Context) {
		c.onSeparate()
	})
	textMenu.Add("Unir artefatos…").OnClick(func(*application.Context) {
		c.onJoin()
	})
	textMenu.AddSeparator()
	c.addDedupeMenu(textMenu)
}

// addDedupeMenu monta o submenu Dedupe dentro do Texto (global, sem part).
func (c *Controller) addDedupeMenu(parent *application.Menu) {
	dedupeMenu := parent.AddSubmenu("Dedupe")
	dedupeMenu.Add("Substituir repetidos por hash…").OnClick(func(*application.Context) {
		c.onDedupe()
	})
	dedupeMenu.Add("Resolver hashes…").OnClick(func(*application.Context) {
		c.onDupe()
	})
}
