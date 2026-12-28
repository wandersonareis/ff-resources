package images

import (
	"bytes"
	"ffresources/internal/families/white/profile/common"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	imgbcore "ffresources/internal/families/white/codecs/imgb/core"
	"ffresources/internal/families/white/imagery"
	"ffresources/internal/families/white/profile/parts"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/families/white/service/filelist"
	"ffresources/internal/shared/dto"
)

func imageSourceLabel(part string, r core.ImageRef) dto.Metadata {
	return dto.Metadata{
		Key: part + "/" + strings.TrimPrefix(r.Path, "/"),
		ID:  strings.TrimPrefix(r.Path, "/"),
	}
}

func imageBaseName(p string) string {
	p = strings.ReplaceAll(p, "\\", "/")
	if i := strings.LastIndex(p, "/"); i >= 0 {
		p = p[i+1:]
	}
	if i := strings.LastIndex(p, "."); i >= 0 {
		return p[:i]
	}
	return p
}

// imageOutputBase é o nome do ARQUIVO DIRETO exportado (sem extensão): o
// nome original, sem a extensão de origem. Imagens de container usam a pasta
// do container + o nome do registro (ver imageExportRelative).
func imageOutputBase(r core.ImageRef) string {
	return imageBaseName(r.Path)
}

// imageFileInMods diz se o arquivo interno existe em mods/<part>[_<sigla>].
// A variante vence; ref neutra consulta as siglas da part e o neutro é
// fallback para arquivos legados (a mesma ordem da leitura).
func imageFileInMods(env *common.Env, part, rel, variant string) bool {
	_, ok := filelist.ResolveModsRel(env, part, rel, variant)
	return ok
}

// imageRecordInMods diz se o REGISTRO da imagem já tem bytes diferentes em
// mods/. O container compartilha um .imgb entre vários registros, então a
// simples existência do arquivo em mods não basta: comparamos só os mips
// deste registro com o pristine de data/ (ou o white bin).
func imageRecordInMods(env *common.Env, part string, r core.ImageRef) bool {
	sec, table, err := ImageSection(env, part, r)
	if err != nil {
		return false
	}
	payloadRel := r.Payload
	if payloadRel == "" {
		payloadRel = core.ImagePairPath(table.Rel)
	}
	payloadRel = core.NormalizeImageRel(payloadRel)
	if payloadRel == "" {
		return false
	}
	moddedFile, ok := filelist.ResolveModsRel(env, part, payloadRel, r.Variant)
	if !ok {
		return false
	}
	modded, err := moddedFile.Read()
	if err != nil {
		return false
	}
	pristineFile, ok := filelist.ResolveRelFilePristine(env, part, payloadRel)
	if !ok {
		// Só existe em mods/: é uma importação por definição.
		return true
	}
	pristine, err := pristineFile.Read()
	if err != nil {
		return true
	}
	gtex, err := imgbcore.SectionGTEX(sec)
	if err != nil {
		return true
	}
	mips, err := imgbcore.ParseMipInfoTable(sec, gtex)
	if err != nil {
		return true
	}
	for _, m := range mips {
		start := int(m.Offset)
		end := start + int(m.Size)
		if start < 0 || end > len(modded) || end > len(pristine) {
			return true
		}
		if !bytes.Equal(modded[start:end], pristine[start:end]) {
			return true
		}
	}
	return false
}

// canonicalImageRel devolve o caminho interno (relativo a data/partN) da
// tabela/arquivo da ref, resolvendo o índice do filelist quando a ref veio
// da árvore de filelist.
func canonicalImageRel(env *common.Env, part string, r core.ImageRef) string {
	rel := r.Path
	if r.Root != "" {
		if _, zone, err := filelist.ResolveFilelistIndex(env, parts.Get(part), r.Root); err == nil {
			rel = core.FilelistDataPath(zone, r.Path)
		}
	}
	rel = strings.ReplaceAll(rel, "\\", "/")
	return strings.TrimPrefix(rel, "/")
}

// sanitizeImageName remove só os caracteres inválidos em nomes de arquivo do
// Windows; pontos (nome.ext do registro) são preservados.
func sanitizeImageName(name string) string {
	return strings.NewReplacer(
		"\\", "_", "/", "_", ":", "_", "*", "_", "?", "_",
		"\"", "_", "<", "_", ">", "_", "|", "_",
	).Replace(name)
}

// imageRecordFileName devolve o nome do registro como a árvore exibe:
// "nome.ext" no WPD e "N.tipo" no TRB (fallback N).
func imageRecordFileName(env *common.Env, part string, r core.ImageRef) string {
	entry := strings.TrimSpace(r.Entry)
	switch {
	case strings.HasPrefix(entry, "rec:"):
		name := strings.TrimPrefix(entry, "rec:")
		if name != "" {
			return sanitizeImageName(name)
		}
	case strings.HasPrefix(entry, "trb:"):
		n := strings.TrimPrefix(entry, "trb:")
		if sec, _, err := ImageSection(env, part, r); err == nil {
			if sh, herr := imgbcore.ParseSectionHeader(sec); herr == nil {
				return sanitizeImageName(n + "." + sh.TypeName())
			}
		}
		return sanitizeImageName(n)
	}
	return sanitizeImageName(entry)
}

// imageExportRelative devolve o caminho de exportação SEM a extensão do
// formato:
//
//	arquivo direto → <pasta>/<nome original>
//	container      → <container-rel>/<nome do registro>
//
// O import de translated/images espelha exatamente esse caminho.
func imageExportRelative(env *common.Env, part string, r core.ImageRef) (string, error) {
	rel := canonicalImageRel(env, part, r)
	if rel == "" || strings.Contains(rel, "..") || filepath.IsAbs(filepath.FromSlash(rel)) {
		return "", fmt.Errorf("caminho da imagem inválido: %s", rel)
	}
	if r.Entry == "" {
		dir := filepath.Dir(filepath.FromSlash(rel))
		if dir == "." {
			dir = ""
		}
		return filepath.Join(dir, imageOutputBase(r)), nil
	}
	record := imageRecordFileName(env, part, r)
	if record == "" || record == "." || record == ".." || strings.ContainsAny(record, `/\`) {
		return "", fmt.Errorf("nome do registro inválido: %q", record)
	}
	return filepath.Join(filepath.FromSlash(rel), record), nil
}

func (ImageService) saveImage(part, ref, format, destPath string) error {
	env := ImageService{}.env()
	part = common.NormalizePartID(part)
	r, err := core.DecodeImageRef(ref)
	if err != nil {
		return err
	}
	if err := EnsureImageWritable(r); err != nil {
		return err
	}
	format = strings.ToLower(strings.TrimSpace(format))
	if r.Entry == "" && !core.IsContainerExt(r.Path) {
		f, ferr := filelist.ResolveImageFile(env, part, r)
		if ferr != nil {
			return ferr
		}
		raw, rerr := f.Read()
		if rerr != nil {
			return rerr
		}
		if core.IsResidentFaceImage(r.Path) {
			dds, _, ferr := core.ResidentFaceDDS(raw)
			if ferr != nil {
				return ferr
			}
			out := dds
			if format == "png" {
				png, perr := imagery.DDSToPNG(dds)
				if perr != nil {
					return perr
				}
				out = png
			} else if format != "dds" {
				return fmt.Errorf("formato %q inválido (esperado dds ou png)", format)
			}
			if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
				return err
			}
			return os.WriteFile(destPath, out, 0o644)
		}
		ext := strings.ToLower(filepath.Ext(r.Path))
		var out []byte
		switch format {
		case "dds":
			if ext != ".dds" {
				return fmt.Errorf("imagem %s não tem DDS de origem", r.Path)
			}
			out = raw
		case "png":
			if ext == ".png" {
				out = raw
			} else if ext == ".dds" {
				png, perr := imagery.DDSToPNG(raw)
				if perr != nil {
					return perr
				}
				out = png
			} else {
				return fmt.Errorf("formato de origem não suportado: %s", ext)
			}
		default:
			return fmt.Errorf("formato %q inválido (esperado dds ou png)", format)
		}
		if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
			return err
		}
		return os.WriteFile(destPath, out, 0o644)
	}
	switch format {
	case "dds":
		dds, _, derr := DecodeImageDDS(env, part, r, true)
		if derr != nil {
			return derr
		}
		if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
			return err
		}
		return os.WriteFile(destPath, dds, 0o644)
	case "png":
		dds, _, derr := DecodeImageDDS(env, part, r, false)
		if derr != nil {
			return derr
		}
		png, perr := imagery.DDSToPNG(dds)
		if perr != nil {
			return perr
		}
		if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
			return err
		}
		return os.WriteFile(destPath, png, 0o644)
	}
	return fmt.Errorf("formato %q inválido (esperado dds ou png)", format)
}

// ImageExtractTarget resolve a raiz de UM DDS/PNG extraído. Sem destRoot usa a
// raiz da variante; com destRoot explícito mantém o neutro no destino escolhido
// e separa a variante em <destRoot>/<sigla>/ para não colidir.
func ImageExtractTarget(env *common.Env, part string, r core.ImageRef, destRoot string) (string, error) {
	if strings.TrimSpace(destRoot) == "" {
		if v := core.ImageVariantOfRef(env, part, r); v != "" {
			return core.ImageExportRootVariant(env, part, v)
		}
		return core.ImageExportBaseRoot(env)
	}
	target := destRoot
	if v := core.ImageVariantOfRef(env, part, r); v != "" {
		target = filepath.Join(target, v)
	}
	return target, nil
}
