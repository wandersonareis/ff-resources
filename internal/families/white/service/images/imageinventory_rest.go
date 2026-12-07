package images

import (
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/white/profile/config"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
)

func LowerRel(p string) string {
	p = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(p), "\\", "/"))
	return strings.TrimPrefix(p, "/")
}

// ImageDataEntries classifica os arquivos extraídos que são imagens ou
// containers de imagem. O .imgb pareado é a metade binária do container e não
// vira folha própria.
func ImageDataEntries(part string, all map[string]bool) []core.DataEntry {
	p := parts.Get(part)
	hasPair := func(pair string) bool {
		return all[LowerRel(pair)]
	}

	out := make([]core.DataEntry, 0, 64)
	dataDir, _ := config.PartRoot("data", part)
	sourceLang := config.DefaultLanguage()
	for rel := range all {
		rel = LowerRel(rel)
		// O filtro de /data vale só para arquivos que DECLARAM idioma no nome.
		// Arquivo neutro (sem _xx) continua sempre: é o inventário compartilhado.
		if lang := core.ImageLanguageOf(rel); lang != "" && !strings.EqualFold(lang, sourceLang) {
			continue
		}
		// Face do GUI: .imgb sem tabela externa, DXT1 128x256 implícito.
		if core.IsResidentFaceImage(rel) {
			disk := filepath.Join(dataDir, filepath.FromSlash(rel))
			if st, serr := os.Stat(disk); serr == nil && st.Size() > 8 {
				out = append(out, core.DataEntry{
					ID:       rel,
					Label:    filepath.Base(rel),
					Type:     p.EntryType(rel),
					Image:    true,
					ImageRef: core.EncodeImageRef(core.ImageRef{Source: "data", Path: rel, Platform: core.ImagePlatformOf(rel)}),
				})
			}
			continue
		}
		kind, container := core.ImageDataKind(rel)
		if kind == "" {
			continue
		}
		if !container {
			out = append(out, core.DataEntry{
				ID:       rel,
				Label:    filepath.Base(rel),
				Type:     p.EntryType(rel),
				Image:    true,
				ImageRef: core.EncodeImageRef(core.ImageRef{Source: "data", Path: rel, Platform: core.ImagePlatformOf(rel)}),
			})
			continue
		}
		pair := core.ImagePairPath(rel)
		// .bin só entra como imagem quando tem o .imgb par (os .bin de texto
		// do part3 não têm). .xgr/.xfv/.trb entram mesmo sem par: a expansão
		// mostra os registros e a prévia avisa se o payload falta.
		if !hasPair(pair) {
			switch core.FilepathExt(rel) {
			case ".xgr", ".xfv", ".trb":
			default:
				continue
			}
		}
		out = append(out, core.DataEntry{
			ID:             rel,
			Label:          filepath.Base(rel),
			Type:           p.EntryType(rel),
			Container:      kind,
			Image:          true,
			ImageContainer: true,
			ImageRef:       core.EncodeImageRef(core.ImageRef{Source: "data", Path: rel, Payload: pair, Platform: core.ImagePlatformOf(rel)}),
			Pair:           pair,
		})
	}
	return out
}

// ImageFileExistsOnDisk é usado nos testes/plano de delete.
func ImageFileExistsOnDisk(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}
