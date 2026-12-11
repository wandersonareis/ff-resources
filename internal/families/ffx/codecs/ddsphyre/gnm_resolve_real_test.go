package ddsphyre

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"ffresources/internal/families/ffx/profile/common"
)

// TestGnmResolveReal integra o overlay multi-parte + leitura por id + parse
// GNM + preview PNG, do jeito que o painel de imagens faz no PS4. Opt-in:
//
//	FFX_PS4_ROOT="D:\...\Final.Fantasy.X.X-2.HD.Remaster.MULTI.PS4-PRELUDE" \
//	  go test ./internal/families/ffx/codecs/ddsphyre -run TestGnmResolveReal
func TestGnmResolveReal(t *testing.T) {
	root := strings.TrimSpace(os.Getenv("FFX_PS4_ROOT"))
	if root == "" {
		t.Skip("FFX_PS4_ROOT não definido")
	}
	prevRoot := common.GameFilesRoot
	prevPlatform := common.CurrentPlatform()
	t.Cleanup(func() {
		common.ClosePsarcArchive()
		common.SetGameFilesRoot(prevRoot)
		common.SetCurrentPlatform(prevPlatform)
	})
	common.SetGameFilesRoot(root)
	common.SetCurrentPlatform(common.PlatformPS4)
	common.SetModsRoot(t.TempDir())
	common.ReopenPsarcForRoot(root, common.GameVersionFFX)

	const id = "gamedata/ps3data/menu_us/base_ftc/gnm/font_0_0"
	r, err := Resolve(common.GameVersionFFX, id)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if r.Texture == nil || r.Texture.Platform != "GNM" {
		t.Fatalf("textura = %+v", r.Texture)
	}
	if r.Source != "phyre" {
		t.Fatalf("Source = %q (esperado phyre sem artefatos em mods)", r.Source)
	}
	if len(r.PNG) == 0 || !bytes.HasPrefix(r.PNG, []byte("\x89PNG")) {
		t.Fatalf("PNG inválido (%d bytes)", len(r.PNG))
	}
	if len(r.DDS) == 0 || string(r.DDS[0:4]) != "DDS " {
		t.Fatalf("DDS inválido (%d bytes)", len(r.DDS))
	}
	if r.Width != 512 || r.Height != 1024 || r.Format != FormatDXT5 {
		t.Fatalf("metadados = %dx%d %s", r.Width, r.Height, r.Format)
	}
}
