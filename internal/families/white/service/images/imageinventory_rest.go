package images

import (
	"ffresources/internal/families/white/profile/common"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/shared/dataoverlay"
	"path/filepath"
	"strings"
)

func LowerRel(p string) string {
	p = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(p), "\\", "/"))
	return strings.TrimPrefix(p, "/")
}

// ImageDataEntries classifica os arquivos extraídos que são imagens ou
// containers de imagem. O .imgb pareado é a metade binária do container e não
// vira folha própria.
//
// A árvore /data NÃO é separada por áudio, mas os filelists de áudio (u/c no
// part1/2, a/v no part3) indexam os arquivos: um mesmo arquivo pode pertencer
// aos dois áudios, a um só, ou (consoles regionais) a nenhum par esperado. Por
// isso cada arquivo vira UM NÓ POR ÁUDIO que o indexa — "cada um apenas se
// houver data referente a ele" — com a sigla no ref (Variant) para a leitura
// mods resolver o diretório certo. Arquivo fora de qualquer índice fica como
// nó NEUTRO único (legado). A indicação humana (Inglês/Japonês) é do frontend.
func ImageDataEntries(env *common.Env, part string, all map[string]bool) []core.DataEntry {
	return ImageDataEntriesWithMembership(env, part, all, filelist.AudioMembershipFor(env, part))
}

// ImageDataEntriesWithMembership é ImageDataEntries com o membership de áudio
// INJETADO (rel → siglas que o indexam). A fachada usa a descoberta real
// (filelist.AudioMembershipFor); os testes usam uma membership sintética para
// fixar a emissão por áudio sem precisar de instalação.
func ImageDataEntriesWithMembership(env *common.Env, part string, all map[string]bool, membership map[string][]string) []core.DataEntry {
	p := parts.Get(part)
	hasPair := func(pair string) bool {
		return all[LowerRel(pair)]
	}

	// audioVariantsFor: as siglas que indexam rel; vazio → nó neutro único.
	audioVariantsFor := func(rel string) []string {
		if vs := membership[rel]; len(vs) > 0 {
			return vs
		}
		return []string{""}
	}
	// modded: rel (ou o par) tem bytes em mods/ para a variante — a mesma
	// precedência da leitura (ResolveModsRel: [variante, neutro]).
	modded := func(rel, pair, variant string) bool {
		if _, ok := filelist.ResolveModsRel(env, part, rel, variant); ok {
			return true
		}
		if pair != "" {
			if _, ok := filelist.ResolveModsRel(env, part, pair, variant); ok {
				return true
			}
		}
		return false
	}

	out := make([]core.DataEntry, 0, 64)
	overlay := dataoverlay.New(env.DataReadRoots(part)...)
	sourceLang := env.DefaultLanguage()
	for rel := range all {
		rel = LowerRel(rel)
		// O filtro de /data vale só para arquivos que DECLARAM idioma no nome.
		// Arquivo neutro (sem _xx) continua sempre: é o inventário compartilhado.
		if lang := core.ImageLanguageOf(rel); lang != "" && !strings.EqualFold(lang, sourceLang) {
			continue
		}
		label := filepath.Base(rel)
		etype := p.EntryType(rel)
		platform := core.ImagePlatformOf(rel)

		// Face do GUI: .imgb sem tabela externa, DXT1 128x256 implícito.
		if core.IsResidentFaceImage(rel) {
			if entry, ok := overlay.File(rel); ok && entry.Size > 8 {
				for _, v := range audioVariantsFor(rel) {
					out = append(out, core.DataEntry{
						ID:       rel,
						Label:    label,
						Type:     etype,
						Image:    true,
						Variant:  v,
						Modded:   modded(rel, "", v),
						ImageRef: core.EncodeImageRef(core.ImageRef{Source: "data", Path: rel, Variant: v, Platform: platform}),
					})
				}
			}
			continue
		}
		kind, container := core.ImageDataKind(rel)
		if kind == "" {
			continue
		}
		if !container {
			for _, v := range audioVariantsFor(rel) {
				out = append(out, core.DataEntry{
					ID:       rel,
					Label:    label,
					Type:     etype,
					Image:    true,
					Variant:  v,
					Modded:   modded(rel, "", v),
					ImageRef: core.EncodeImageRef(core.ImageRef{Source: "data", Path: rel, Variant: v, Platform: platform}),
				})
			}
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
		for _, v := range audioVariantsFor(rel) {
			out = append(out, core.DataEntry{
				ID:             rel,
				Label:          label,
				Type:           etype,
				Container:      kind,
				Image:          true,
				ImageContainer: true,
				Variant:        v,
				Modded:         modded(rel, pair, v),
				ImageRef:       core.EncodeImageRef(core.ImageRef{Source: "data", Path: rel, Payload: pair, Variant: v, Platform: platform}),
				Pair:           pair,
			})
		}
	}
	return out
}
