package event_test

import (
	"os"
	"path/filepath"
	"testing"

	ffxencoding "ffresources/internal/families/ffx/codecs/encoding"
	"ffresources/internal/families/ffx/codecs/event"
	"ffresources/internal/families/ffx/profile/common"
)

// TestReadLocalizedStringFilesFromFiltersLanguages confere o filtro de LEITURA
// do export multi: só os idiomas pedidos (+ o default, para tamanho/source)
// são lidos; sem seleção, todos continuam sendo lidos.
func TestReadLocalizedStringFilesFromFiltersLanguages(t *testing.T) {
	setupLocalizedCharMaps()
	tmp := t.TempDir()
	prevRoot := common.GameFilesRoot
	common.SetGameFilesRoot(tmp)
	t.Cleanup(func() { common.SetGameFilesRoot(prevRoot) })

	version := common.GameVersionFFX
	const id = "azit0000"
	rel, err := event.EventRelPath(id)
	if err != nil {
		t.Fatalf("EventRelPath: %v", err)
	}
	write := func(loc, text string) {
		t.Helper()
		charset := ffxencoding.GetCharsetForLanguage(loc)
		fs := event.NewEmptyFieldString(charset, version)
		fs.SetRegularString(text)
		objs := []*event.LocalizedFieldStringObject{
			event.NewLocalizedFieldStringObjectWithContent(loc, fs),
		}
		data, err := event.EncodeLocalizedStrings(objs, loc, version)
		if err != nil {
			t.Fatalf("EncodeLocalizedStrings(%s): %v", loc, err)
		}
		dst := filepath.Join(tmp,
			common.GetLocalizationRootForVersion(version, loc),
			filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("us", "ABC")
	write("jp", "DE")

	all := event.ReadLocalizedStringFilesFrom(rel, version, common.SourceData)
	if len(all) != 1 || all[0].GetLocalizedString("us") != "ABC" || all[0].GetLocalizedString("jp") != "DE" {
		t.Fatalf("sem filtro deveria ler us e jp: %+v", all)
	}

	onlyUS := event.ReadLocalizedStringFilesFrom(rel, version, common.SourceData, "us")
	if len(onlyUS) != 1 || onlyUS[0].GetLocalizedString("us") != "ABC" {
		t.Fatalf("filtro us: %+v", onlyUS)
	}
	if got := onlyUS[0].GetLocalizedString("jp"); got != "" {
		t.Fatalf("filtro us não pode ler jp, veio %q", got)
	}

	// Mesmo pedindo só jp, o default us continua sendo lido (tamanho/source).
	onlyJP := event.ReadLocalizedStringFilesFrom(rel, version, common.SourceData, "jp")
	if len(onlyJP) != 1 || onlyJP[0].GetLocalizedString("jp") != "DE" || onlyJP[0].GetLocalizedString("us") != "ABC" {
		t.Fatalf("filtro jp deveria manter us + jp: %+v", onlyJP)
	}
}
