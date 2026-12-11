package eventtable_test

import (
	"os"
	"path/filepath"
	"testing"

	"ffresources/internal/families/ffx/codecs/eventtable"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/testdata/ffx/tempdir"
	"ffresources/testdata/fixtures"
)

// Cloud: Save sempre regrava bin+bin — mesmo quando só um foi editado. A
// store lê os dois juntos (id 'cloud' único), edita e salva os dois.
func TestCloudSaveWritesBothBins(t *testing.T) {
	dataRoot := ""
	for _, candidate := range fixtures.AppDataDirs() {
		if _, err := os.Stat(candidate); err == nil {
			dataRoot = candidate
			break
		}
	}
	if dataRoot == "" {
		t.Skip("dados extraídos do FFX indisponíveis (build/bin/data)")
	}
	prev := common.GameFilesRoot
	dataPath := dataRoot
	common.GameFilesRoot = dataPath
	defer func() { common.GameFilesRoot = prev }()

	f, err := eventtable.Load(eventtable.KindCloud, common.GameVersionFFX2, "cloud")
	if err != nil {
		t.Skip("cloud fixture ausente:", err)
	}
	if len(f.Bins) != 1 {
		t.Fatalf("cloud deve carregar 1 bin, tem %d", len(f.Bins))
	}
	fv, err := eventtable.Load(eventtable.KindCloud, common.GameVersionFFX2, "cloudv")
	if err != nil {
		t.Skip("cloudv fixture ausente:", err)
	}

	tmp := tempdir.TempDir(t)
	common.GameFilesRoot = tmp
	// A fonte pristine precisa existir: o Save só grava o binário que o jogo
	// carrega (mesmo caminho/caixa da plataforma).
	for _, bin := range append(append([]eventtable.BinSpec{}, f.Bins...), fv.Bins...) {
		p := filepath.Join(tmp, filepath.FromSlash(common.GetLocalizationRootForVersion(common.GameVersionFFX2, common.DefaultLocalization)), filepath.FromSlash(bin.Rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte{0}, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.Save(); err != nil {
		t.Fatal(err)
	}
	if err := fv.Save(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"cloud.bin", "cloudv.bin"} {
		p := filepath.Join(common.ModsDirFor(), "ffx_ps2", "ffx2", "master", "new_uspc", "cloudsave", name)
		fi, err := os.Stat(p)
		if err != nil || fi.Size() < 64 {
			t.Errorf("binário ausente ou vazio: %s (%v)", p, err)
		}
	}
}
