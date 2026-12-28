package service

// Export de TEXTO APONTADO da tela "Exportar texto" do appmenu (/w/#text-export)
// para o FF13: o usuário aponta binários .ztr/.wpd/.bin (ou busca uma pasta) e
// cada um vira UM artefato ao lado dele, com o nome do próprio binário + a
// extensão do formato. O decode é avulso (ztr.Read + codec do idioma pelo
// sufixo do nome), sem depender de part/plataforma/aba ativa.

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/white/codecs/wpd"
	"ffresources/internal/families/white/codecs/ztr"
	"ffresources/internal/families/white/service/core"
	ffxexport "ffresources/internal/families/white/service/export"
	"ffresources/internal/platform/nativedialog"
	formatters "ffresources/internal/shared/artifact"
	_ "ffresources/internal/shared/artifact/csv"
	_ "ffresources/internal/shared/artifact/json"
	_ "ffresources/internal/shared/artifact/po"
	_ "ffresources/internal/shared/artifact/strings"
	_ "ffresources/internal/shared/artifact/xlsx"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/hash"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// PointedTextFileDTO é um item da lista de arquivos de texto apontados.
type PointedTextFileDTO struct {
	Path string `json:"path"`
	Name string `json:"name"`
	Size int64  `json:"size"`
	Kind string `json:"kind,omitempty"`
}

var ff13TextBinaryExts = map[string]bool{
	".ztr": true,
	".wpd": true,
	".bin": true,
}

// SelectPointedTextFiles abre o seletor MÚLTIPLO de binários de texto.
func (s *FF13Service) SelectPointedTextFiles() []PointedTextFileDTO {
	paths, ok := nativedialog.PickOpenMulti("Exportar texto — selecione os binários", []application.FileFilter{
		{DisplayName: "Binários de texto do jogo (*.ztr;*.wpd;*.bin)", Pattern: "*.ztr;*.wpd;*.bin"},
		{DisplayName: "Todos os arquivos (*.*)", Pattern: "*.*"},
	})
	if !ok {
		return []PointedTextFileDTO{}
	}
	return ff13PointTextFilesFromPaths(paths)
}

// SelectPointedTextFolder abre o seletor nativo de pasta para busca recursiva.
func (s *FF13Service) SelectPointedTextFolder() string {
	path, ok := nativedialog.PickDirectory("Exportar texto — pasta para buscar", "")
	if !ok {
		return ""
	}
	return path
}

// SearchPointedTextFolder caminha a pasta (todos os níveis) e devolve os
// binários de texto compatíveis.
func (s *FF13Service) SearchPointedTextFolder(root string) ([]PointedTextFileDTO, error) {
	root = strings.TrimSpace(root)
	if root == "" {
		return nil, fmt.Errorf("pasta vazia")
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(abs)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("%s não é uma pasta", root)
	}
	out := []PointedTextFileDTO{}
	werr := filepath.WalkDir(abs, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() || !ff13TextBinaryExts[strings.ToLower(filepath.Ext(path))] {
			return nil
		}
		item := PointedTextFileDTO{Path: path, Name: filepath.Base(path)}
		if st, serr := d.Info(); serr == nil {
			item.Size = st.Size()
		}
		out = append(out, item)
		return nil
	})
	if werr != nil {
		return nil, werr
	}
	return out, nil
}

func ff13PointTextFilesFromPaths(paths []string) []PointedTextFileDTO {
	out := []PointedTextFileDTO{}
	seen := map[string]bool{}
	for _, p := range paths {
		abs, err := filepath.Abs(strings.TrimSpace(p))
		if err != nil || seen[abs] {
			continue
		}
		seen[abs] = true
		item := PointedTextFileDTO{Path: abs, Name: filepath.Base(abs)}
		if st, serr := os.Stat(abs); serr == nil && !st.IsDir() {
			item.Size = st.Size()
		}
		out = append(out, item)
	}
	return out
}

// ExportPointedText exporta CADA binário apontado ao lado dele, no formato
// pedido, com dedupe de conteúdo opcional (dentro do mesmo arquivo).
func (s *FF13Service) ExportPointedText(paths []string, format string, overwrite bool, dedupe bool) (dto.BatchResult, error) {
	if len(paths) == 0 {
		return dto.BatchResult{}, fmt.Errorf("nenhum binário selecionado")
	}
	format = strings.ToLower(strings.TrimSpace(format))
	ext, ok := ff13PointedFormatExt(format)
	if !ok {
		return dto.BatchResult{}, fmt.Errorf("formato %q inválido (esperado json, strings, csv, xlsx ou po)", format)
	}
	f, ok := formatters.Get(format)
	if !ok {
		return dto.BatchResult{}, fmt.Errorf("formatter %s não registrado", format)
	}
	om, ok := f.(formatters.OptionsMarshaler)
	if !ok {
		return dto.BatchResult{}, fmt.Errorf("formatter %s não serializa com opções", format)
	}
	env := s.Env()
	out := dto.BatchResult{Done: []string{}, Failed: []string{}, Skipped: []string{}}
	for _, input := range paths {
		out.Total++
		label := filepath.Base(input)
		coll, err := ff13PointedCollection(input, env.DefaultLanguage())
		if err != nil {
			out.Failed = append(out.Failed, label+": "+err.Error())
			continue
		}
		if dedupe {
			formatters.DedupeContentCollection(coll, env.DefaultLanguage(), env.TargetLanguage(), nil)
		}
		opts := ffxexport.ArtifactOptions(env, nil)
		opts.DisableDedup = !dedupe
		raw, err := om.MarshalOptions(coll, opts)
		if err != nil {
			out.Failed = append(out.Failed, label+": "+err.Error())
			continue
		}
		target := filepath.Join(filepath.Dir(input), strings.TrimSuffix(label, filepath.Ext(label))+ext)
		if _, serr := os.Stat(target); serr == nil && !overwrite {
			out.Failed = append(out.Failed, label+": destino já existe")
			continue
		}
		if err := os.WriteFile(target, raw, 0o644); err != nil {
			out.Failed = append(out.Failed, label+": "+err.Error())
			continue
		}
		out.Done = append(out.Done, target)
	}
	return out, nil
}

func ff13PointedFormatExt(format string) (string, bool) {
	switch format {
	case "json":
		return ".json", true
	case "strings":
		return ".strings", true
	case "csv":
		return ".csv", true
	case "xlsx":
		return ".xlsx", true
	case "po":
		return ".po", true
	default:
		return "", false
	}
}

func ff13PointedCollection(input, defaultLang string) (dto.Collection, error) {
	raw, err := os.ReadFile(input)
	if err != nil {
		return nil, fmt.Errorf("lendo binário: %w", err)
	}
	part := ff13PartFromPath(input)
	ext := strings.ToLower(filepath.Ext(input))
	if ext == ".wpd" || ext == ".bin" {
		if wf, werr := wpd.Read(raw); werr == nil {
			coll := dto.Collection{}
			for _, rec := range wf.Header.Records {
				if strings.ToLower(rec.Extension) != "ztr" {
					continue
				}
				if int(rec.Offset)+int(rec.Size) > len(wf.RawData) {
					continue
				}
				blob := wf.RawData[rec.Offset : rec.Offset+rec.Size]
				unit := rec.Name
				lang := defaultLang
				if base, l := core.ParseUnitFileName(unit + "." + rec.Extension); l != "" {
					unit, lang = base, l
				}
				entry, eerr := ff13PointedEntry(part, unit, lang, blob)
				if eerr != nil {
					continue
				}
				key := part + "/" + unit
				for i := 2; ; i++ {
					if _, exists := coll[key]; !exists {
						break
					}
					key = fmt.Sprintf("%s/%s#%d", part, unit, i)
				}
				coll[key] = entry
			}
			if len(coll) == 0 {
				return nil, fmt.Errorf("nenhum .ztr decodificável no container")
			}
			return coll, nil
		}
	}
	if ext == ".wpd" {
		return nil, fmt.Errorf("não é um container WPD válido")
	}
	base, lang := core.ParseUnitFileName(filepath.Base(input))
	if lang == "" {
		lang = defaultLang
	}
	unit := ff13UnitID(input, part, base)
	entry, err := ff13PointedEntry(part, unit, lang, raw)
	if err != nil {
		return nil, err
	}
	return dto.Collection{part + "/" + unit: entry}, nil
}

func ff13PointedEntry(part, unit, lang string, blob []byte) (dto.FileEntry, error) {
	zf, err := ztr.Read(blob)
	if err != nil {
		return dto.FileEntry{}, fmt.Errorf("ztr inválido: %w", err)
	}
	codec, err := core.TextCodecForLang(part, lang)
	if err != nil {
		return dto.FileEntry{}, err
	}
	texts, err := codec.DecodeLines(zf.Lines)
	if err != nil {
		return dto.FileEntry{}, err
	}
	rows := make([]dto.TextRow, 0, len(zf.IDs))
	for i, id := range zf.IDs {
		text := ""
		if i < len(texts) {
			text = texts[i]
		}
		rows = append(rows, dto.TextRow{
			Index:  i,
			Key:    id,
			Name:   id,
			Text:   map[string]string{lang: text},
			Hash:   hash.Texts(map[string]string{lang: text}),
			Source: text,
		})
	}
	return dto.FileEntry{
		Metadata: dto.Metadata{
			Key:      part + "/" + unit,
			ID:       unit,
			RowCount: len(rows),
			Files:    map[string]string{lang: unit + "_" + lang + ".ztr"},
		},
		Rows: rows,
	}, nil
}

func ff13PartFromPath(path string) string {
	lower := strings.ToLower(filepath.ToSlash(path))
	for _, p := range []string{"part1", "part2", "part3"} {
		if strings.Contains(lower, "/"+p+"/") || strings.HasPrefix(lower, p+"/") {
			return p
		}
	}
	return "part1"
}

func ff13UnitID(path, part, base string) string {
	slash := filepath.ToSlash(path)
	lower := strings.ToLower(slash)
	if i := strings.Index(lower, "/"+part+"/"); i >= 0 {
		rel := slash[i+len(part)+2:]
		rel = strings.TrimSuffix(rel, filepath.Ext(rel))
		if b, l := core.ParseUnitFileName(rel); l != "" {
			rel = b
		}
		return strings.TrimPrefix(rel, "/")
	}
	return base
}
