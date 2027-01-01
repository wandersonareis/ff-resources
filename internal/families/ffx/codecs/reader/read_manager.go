package reader

import (
	"ffresources/internal/families/ffx/codecs/encoding"
	"ffresources/internal/families/ffx/codecs/macrodic"
	"ffresources/internal/families/ffx/profile/common"
	"ffresources/internal/families/ffx/profile/datastore"
	"path/filepath"
)

func PrepareStringMacros(env *common.Env, filename, localization string, version common.GameVersion) error {
	c := macrodic.NewMacroDictionaryBinaryFile(env, localization, version)
	if err := c.LoadFromBinary(); err != nil {
		common.LogVerbose("Skipping missing macro dictionary file: %s (%v)", filename, err)
		return nil
	}
	if err := c.PublishStrings(); err != nil {
		common.LogVerbose("Skipping unreadable macro dictionary file %s: %v", filename, err)
		return nil
	}
	macrodic.StampMacros(env, version, localization)
	return nil
}

func InitializeInternals(env *common.Env, version common.GameVersion) error {
	if err := PrepareVersion(env, version); err != nil {
		return err
	}
	common.LogVerbose("Macro Lookup Table:\n")
	logMacroLookup(env, version)
	return nil
}

// PrepareVersion inicializa charsets + dicionário de macros da versão: uma
// leitura por localização (menu/macrodic.dcp), cada uma resolvida pelo layer
// do Env (mods → árvore da plataforma → complemento data/common). No NSW o
// macrodic costuma estar em DOIS locais (chpc/krpc em data/nsw; uspc/jppc/… em
// data/common): a iteração por localização lê os dois e o dicionário publicado
// fica completo — sem o fallback de common, as tags {MCR} do idioma padrão
// sairiam sem texto no editor.
func PrepareVersion(env *common.Env, version common.GameVersion) error {
	if err := ffxencoding.PrepareVersionCharsets(version); err != nil {
		return err
	}
	for _, loc := range macrodic.DefaultFirstLocalizations() {
		path := filepath.Join(common.GetLocalizationRootForVersion(version, loc), "menu", "macrodic.dcp")
		if err := PrepareStringMacros(env, path, loc, version); err != nil {
			return err
		}
	}
	return nil
}

func logMacroLookup(env *common.Env, gameVersion common.GameVersion) {
	if common.IsVerboseMode() {
		datastore.StoreFor(env).GetMacros(gameVersion).ForEach(func(_ int, strings datastore.IGlobalLocalizedMacroStringObject) {
			for loc := range common.SupportedLanguages {
				content, _ := strings.GetLocalizedContent(loc)
				if content == nil || content.IsEmpty() {
					continue
				}
				macro := content.GetString()
				common.LogVerbose("  %s: %s\n", loc, macro)
			}
		})
	}
}
