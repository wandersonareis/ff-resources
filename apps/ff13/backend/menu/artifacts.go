package menu

import (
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

	target := whiteservice.ArtifactPrefixedPath(path, prefix)
	if len(existingTargets([]string{target})) > 0 && !nativedialog.ConfirmOverwrite(target) {
		return
	}

	var (
		res whiteservice.ArtifactOpResult
		err error
	)
	if dupe {
		res, err = c.svc.DupeArtifact(path)
	} else {
		res, err = c.svc.DedupeArtifact(path)
	}
	if err != nil {
		fail(title, err)
		return
	}
	nativedialog.Info(title+" — concluído", "Gerado: "+res.Output)
}

// addDedupeMenu monta o grupo Dedupe (global, sem part).
func (c *Controller) addDedupeMenu(menu *application.Menu) {
	dedupeMenu := menu.AddSubmenu("Dedupe")
	dedupeMenu.Add("Substituir repetidos por hash…").OnClick(func(*application.Context) {
		c.onDedupe()
	})
	dedupeMenu.Add("Resolver hashes…").OnClick(func(*application.Context) {
		c.onDupe()
	})
}
