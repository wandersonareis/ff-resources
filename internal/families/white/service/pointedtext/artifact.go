package pointedtext

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"ffresources/internal/families/white/service/core"
	formatters "ffresources/internal/shared/artifact"
	_ "ffresources/internal/shared/artifact/csv"
	_ "ffresources/internal/shared/artifact/json"
	_ "ffresources/internal/shared/artifact/po"
	_ "ffresources/internal/shared/artifact/strings"
	_ "ffresources/internal/shared/artifact/xlsx"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/textkey"
)

// artifactRow é uma linha aplicável de um artefato (Target preenchido).
type artifactRow struct {
	ID       string
	Target   string
	Index    int
	Platform string
	GTK      *textkey.Key
}

// artifactUnit é uma entrada/unidade do artefato já normalizada para casar
// com o caminho interno do binário.
type artifactUnit struct {
	Key     string // chave original na Collection
	Unit    string
	Part    string
	Variant string
	Rows    []artifactRow
	Legacy  bool // nenhum row com chave gtk1
}

// artifactInfo é um artefato de texto já parseado.
type artifactInfo struct {
	Path          string
	Name          string
	Format        string
	Size          int64
	FormatVersion int
	SourceLang    string
	TargetLang    string
	Platform      string
	Units         []artifactUnit
	ModTime       time.Time
}

// readArtifactOptions é o perfil de leitura avulso do FF13: identidade por
// chave, sem ordenação posicional e sem exigir o idioma-fonte da config
// (artefatos de outra plataforma/idioma como PO JP→BR continuam legíveis; o
// import aplica o campo Target).
func readArtifactOptions() formatters.Options {
	return formatters.Options{
		SourceLang:         "us",
		TargetLang:         "br",
		TargetLanguageName: "pt-BR",
		Identity:           dto.IdentityKey,
		Ordered:            false,
		StrictSource:       false,
		App:                "ff13",
		Version:            "hd",
	}
}

// readArtifact lê UM artefato de texto (json/strings/csv/xlsx/po, v1–v4).
func readArtifact(path string) (*artifactInfo, error) {
	clean := strings.TrimSpace(path)
	if clean == "" {
		return nil, fmt.Errorf("texto não informado")
	}
	abs, err := filepath.Abs(clean)
	if err != nil {
		return nil, fmt.Errorf("caminho inválido: %w", err)
	}
	st, err := os.Stat(abs)
	if err != nil {
		return nil, fmt.Errorf("texto não encontrado: %w", err)
	}
	if st.IsDir() {
		return nil, fmt.Errorf("%s é uma pasta, não um arquivo de texto", clean)
	}
	format := artifactFormat(abs)
	if !isTextArtifactExt(abs) {
		return nil, fmt.Errorf("formato %q não suportado (use .json, .strings, .csv, .xlsx ou .po)", filepath.Ext(abs))
	}
	f, ok := formatters.Get(format)
	if !ok {
		return nil, fmt.Errorf("formatter %s não registrado", format)
	}
	raw, err := os.ReadFile(abs)
	if err != nil {
		return nil, fmt.Errorf("lendo texto: %w", err)
	}
	coll, info, err := formatters.UnmarshalInfo(f, raw, readArtifactOptions())
	if err != nil {
		return nil, fmt.Errorf("falha ao analisar %s: %w", format, err)
	}

	out := &artifactInfo{
		Path:          abs,
		Name:          filepath.Base(abs),
		Format:        format,
		Size:          st.Size(),
		FormatVersion: info.FormatVersion,
		SourceLang:    info.SourceLang,
		TargetLang:    info.TargetLang,
		Platform:      normalizePlatform(info.Platform),
		ModTime:       st.ModTime(),
	}
	if out.FormatVersion <= 0 {
		out.FormatVersion = 1
	}
	if out.SourceLang == "" {
		out.SourceLang = "us"
	}
	if out.TargetLang == "" {
		out.TargetLang = "br"
	}

	for _, key := range coll.SortedKeys() {
		entry := coll[key]
		unitID := strings.TrimSpace(entry.Metadata.ID)
		if unitID == "" {
			unitID = strings.TrimSpace(key)
		}
		entryPart, entryVariant := "", ""
		mk := strings.TrimSpace(filepath.ToSlash(entry.Metadata.Key))
		if mk != "" {
			canonical, prefix, declaredVariant := dto.VariantOfKey(mk)
			prefix = strings.ToLower(prefix)
			if _, p, ok := parsePartSegment(prefix); ok {
				entryPart = p
				entryVariant = strings.ToLower(declaredVariant)
				if _, after, cutOK := strings.Cut(canonical, "/"); cutOK && strings.TrimSpace(after) != "" {
					unitID = strings.TrimSpace(after)
				}
			}
		}
		if gtkPath, gtkPart, gtkVariant, gtkOK := rowGTKScope(entry.Rows); gtkOK {
			if gtkPath != "" {
				unitID = gtkPath
			}
			if gtkPart != "" {
				entryPart = strings.ToLower(gtkPart)
			}
			if gtkVariant != "" {
				entryVariant = strings.ToLower(gtkVariant)
			}
		}
		unitID = cleanUnit(unitID)
		if unitID == "" {
			continue
		}
		unit := artifactUnit{
			Key:     key,
			Unit:    unitID,
			Part:    entryPart,
			Variant: entryVariant,
			Legacy:  true,
		}
		for _, row := range entry.Rows {
			target := row.Target
			if target == "" {
				continue
			}
			id := strings.TrimSpace(core.TextNodeRowName(row))
			if id == "" {
				continue
			}
			ar := artifactRow{
				ID:     id,
				Target: target,
				Index:  row.Index,
			}
			if k, kerr := textkey.Parse(strings.TrimSpace(row.Key)); kerr == nil {
				ar.Platform = normalizePlatform(k.Platform)
				ar.GTK = &k
				unit.Legacy = false
			}
			unit.Rows = append(unit.Rows, ar)
		}
		out.Units = append(out.Units, unit)
	}
	return out, nil
}

// rowGTKScope devolve o escopo da PRIMEIRA row gtk1 da entrada
// (path, part, variante). ok=false em entrada legada.
func rowGTKScope(rows []dto.TextRow) (path, part, variant string, ok bool) {
	for _, row := range rows {
		k, err := textkey.Parse(strings.TrimSpace(row.Key))
		if err != nil {
			continue
		}
		return k.Path, k.Part, strings.ToLower(k.Variant), true
	}
	return "", "", "", false
}

func artifactInfoToDTO(a *artifactInfo, matchedBinaries, matchedUnits, matchedRows int, gtk []dto.PointedTextGtkInfo, compatible bool, reason string) dto.PointedTextImportText {
	if a == nil {
		return dto.PointedTextImportText{}
	}
	return dto.PointedTextImportText{
		Path:            a.Path,
		Name:            a.Name,
		Size:            a.Size,
		Format:          a.Format,
		FormatVersion:   a.FormatVersion,
		Compatible:      compatible,
		MatchedBinaries: matchedBinaries,
		MatchedUnits:    matchedUnits,
		MatchedRows:     matchedRows,
		Reason:          reason,
		Gtk:             gtk,
	}
}
