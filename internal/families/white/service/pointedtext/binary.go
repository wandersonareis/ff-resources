package pointedtext

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ffresources/internal/families/white/codecs/wpd"
	"ffresources/internal/families/white/codecs/ztr"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/shared/dto"
)

// binaryRecord é um registro .ztr de um binário apontado (o próprio arquivo
// .ztr ou um registro de container WPD).
type binaryRecord struct {
	Unit string
	Lang string
	Blob []byte
}

// binaryInfo é o binário apontado já decodificado/validado.
type binaryInfo struct {
	Path     string
	Name     string
	Size     int64
	Format   string // "ztr" | "wpd"
	Part     string
	Variant  string
	Platform string
	Locale   string
	Unit     string
	Records  []binaryRecord
	Raw      []byte
}

// decodeBinary valida e decodifica um binário apontado (sem alterar nada).
func decodeBinary(path string) (*binaryInfo, error) {
	clean := strings.TrimSpace(path)
	if clean == "" {
		return nil, fmt.Errorf("binário não informado")
	}
	abs, err := filepath.Abs(clean)
	if err != nil {
		return nil, fmt.Errorf("caminho inválido: %w", err)
	}
	st, err := os.Stat(abs)
	if err != nil {
		return nil, fmt.Errorf("binário não encontrado: %w", err)
	}
	if st.IsDir() {
		return nil, fmt.Errorf("%s é uma pasta, não um binário", clean)
	}
	ext := strings.ToLower(filepath.Ext(abs))
	if !textBinaryExts[ext] {
		return nil, fmt.Errorf("extensão %s não é de binário de texto (use .ztr, .wpd ou .bin)", ext)
	}
	raw, err := os.ReadFile(abs)
	if err != nil {
		return nil, fmt.Errorf("lendo binário: %w", err)
	}
	part, variant, platform, unit, locale := parseBinaryPath(abs)
	info := &binaryInfo{
		Path:     abs,
		Name:     filepath.Base(abs),
		Size:     st.Size(),
		Part:     part,
		Variant:  variant,
		Platform: platform,
		Locale:   locale,
		Unit:     unit,
		Raw:      raw,
	}

	if ext == ".wpd" || ext == ".bin" {
		if wf, werr := wpd.Read(raw); werr == nil {
			recs := make([]binaryRecord, 0, len(wf.Header.Records))
			for _, rec := range wf.Header.Records {
				if !strings.EqualFold(strings.TrimSpace(rec.Extension), "ztr") {
					continue
				}
				if int(rec.Offset)+int(rec.Size) > len(wf.RawData) {
					continue
				}
				blob := wf.RawData[rec.Offset : rec.Offset+rec.Size]
				rbase, rlang := coreParseUnitFileName(rec.Name + "." + rec.Extension)
				if rlang == "" {
					rlang = locale
				}
				if verr := validateZtr(part, rlang, blob); verr != nil {
					continue
				}
				recs = append(recs, binaryRecord{
					Unit: cleanUnit(rbase),
					Lang: rlang,
					Blob: blob,
				})
			}
			if len(recs) > 0 {
				info.Format = "wpd"
				info.Records = recs
				if len(recs) == 1 {
					info.Unit = recs[0].Unit
					info.Locale = recs[0].Lang
				}
				return info, nil
			}
			if ext == ".wpd" {
				return nil, fmt.Errorf("%s: container WPD sem registro .ztr decodificável", info.Name)
			}
		} else if ext == ".wpd" {
			return nil, fmt.Errorf("%s: não é um container WPD válido", info.Name)
		}
	}

	if err := validateZtr(part, locale, raw); err != nil {
		return nil, fmt.Errorf("%s: %w", info.Name, err)
	}
	info.Format = "ztr"
	info.Records = []binaryRecord{{Unit: unit, Lang: locale, Blob: raw}}
	return info, nil
}

func validateZtr(part, lang string, blob []byte) error {
	zf, err := ztr.Read(blob)
	if err != nil {
		return fmt.Errorf("ztr inválido: %w", err)
	}
	codec, err := core.TextCodecForLang(part, lang)
	if err != nil {
		return err
	}
	if _, err := codec.DecodeLines(zf.Lines); err != nil {
		return err
	}
	return nil
}

// binaryInfoToDTO converte o binário interno (com/sem pareamento) no DTO.
func binaryInfoToDTO(b *binaryInfo, textPath string, text *artifactInfo, m *matchResult) dto.PointedTextImportBinary {
	if b == nil {
		return dto.PointedTextImportBinary{}
	}
	out := dto.PointedTextImportBinary{
		Path:     b.Path,
		Name:     b.Name,
		Size:     b.Size,
		Format:   b.Format,
		Version:  b.Part,
		Platform: b.Platform,
		Part:     b.Part,
		Variant:  b.Variant,
		Locale:   b.Locale,
		Unit:     b.Unit,
		Valid:    true,
	}
	if text != nil && m != nil && m.Compatible {
		out.TextPath = text.Path
		out.TextName = text.Name
		out.TextFormat = text.Format
		out.FormatVersion = text.FormatVersion
		out.MatchedRows = m.Rows
		out.Gtk = m.Gtk
	}
	return out
}
