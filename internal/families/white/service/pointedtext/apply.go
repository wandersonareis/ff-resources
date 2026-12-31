package pointedtext

import (
	"fmt"
	"strings"

	"ffresources/internal/families/white/codecs/wpd"
	"ffresources/internal/families/white/codecs/ztr"
	"ffresources/internal/families/white/service/core"
	"ffresources/internal/shared/dto"
	"ffresources/internal/shared/pointedimport"
)

// Apply é o pedido de aplicação do import avulso: par único (aba Arquivo) ou
// pastas (aba Pasta, re-resolvida com a mesma regra do scan). Grava em
// imported/ ao lado de cada binário.
func Apply(req dto.PointedTextImportApplyRequest) (dto.BatchResult, error) {
	if strings.TrimSpace(req.Binary) != "" {
		return ApplyFile(req.Binary, req.Text)
	}
	if strings.TrimSpace(req.BinaryFolder) != "" {
		return ApplyFolder(req.BinaryFolder, req.TextFolder)
	}
	return emptyBatch(), fmt.Errorf("binário ou pasta de binários não informado")
}

func emptyBatch() dto.BatchResult {
	return dto.BatchResult{Done: []string{}, Failed: []string{}, Skipped: []string{}}
}

// ApplyFile aplica UM par (binário + texto; texto vazio tenta o sidecar ao
// lado do binário).
func ApplyFile(binaryPath, textPath string) (dto.BatchResult, error) {
	bin, err := decodeBinary(binaryPath)
	if err != nil {
		return emptyBatch(), err
	}
	tp := strings.TrimSpace(textPath)
	if tp == "" {
		auto, _ := findLocalTextForBinary(bin)
		tp = auto
	}
	if tp == "" {
		return emptyBatch(), fmt.Errorf("nenhum texto compatível ao lado do binário — selecione o arquivo de texto")
	}
	art, err := readArtifact(tp)
	if err != nil {
		return emptyBatch(), err
	}
	m := matchBinaryArtifact(bin, art)
	if !m.Compatible {
		return emptyBatch(), fmt.Errorf("%s: %s", art.Name, m.Reason)
	}
	outPath, err := applyResolved(bin, &m)
	if err != nil {
		return emptyBatch(), err
	}
	return dto.BatchResult{
		Done:    []string{outPath},
		Failed:  []string{},
		Skipped: []string{},
		Total:   1,
	}, nil
}

// ApplyFolder reescaneia a pasta (binários + textos) e aplica cada par
// escolhido, gravando em imported/ ao lado de cada binário.
func ApplyFolder(binaryFolder, textFolder string) (dto.BatchResult, error) {
	res, err := scanInternal(binaryFolder, textFolder)
	if err != nil {
		return emptyBatch(), err
	}
	out := emptyBatch()
	for _, sb := range res.binaries {
		c := res.chosen[sb.path]
		if c == nil {
			out.Skipped = append(out.Skipped, sb.name)
			continue
		}
		out.Total++
		bin, derr := decodeBinary(sb.path)
		if derr != nil {
			out.Failed = append(out.Failed, sb.name+": "+derr.Error())
			continue
		}
		m := c.match
		outPath, aerr := applyResolved(bin, &m)
		if aerr != nil {
			out.Failed = append(out.Failed, sb.name+": "+aerr.Error())
			continue
		}
		out.Done = append(out.Done, outPath)
	}
	if out.Total == 0 {
		return out, fmt.Errorf("nenhum par binário↔texto compatível para importar")
	}
	return out, nil
}

func applyResolved(bin *binaryInfo, m *matchResult) (string, error) {
	if bin == nil || m == nil || !m.Compatible || len(m.ByUnit) == 0 {
		return "", fmt.Errorf("nenhuma linha aplicável")
	}
	var out []byte
	changed := false
	if bin.Format == "ztr" && len(bin.Records) == 1 {
		rec := bin.Records[0]
		byKey := byKeyForUnit(m, rec.Unit)
		if len(byKey) == 0 {
			return "", fmt.Errorf("nenhuma linha aplicável a %s", rec.Unit)
		}
		blob, err := rebuildZtr(bin.Part, rec.Lang, rec.Blob, byKey)
		if err != nil {
			return "", err
		}
		out = blob
		changed = true
	} else {
		wf, err := wpd.Read(bin.Raw)
		if err != nil {
			return "", fmt.Errorf("container WPD inválido: %w", err)
		}
		parts := make([]wpd.Part, 0, len(wf.Header.Records))
		for _, rec := range wf.Header.Records {
			data, ok := wf.ExtractRecord(rec.Name, rec.Extension)
			if !ok {
				return "", fmt.Errorf("registro %s.%s não encontrado", rec.Name, rec.Extension)
			}
			if strings.EqualFold(strings.TrimSpace(rec.Extension), "ztr") {
				rbase, rlang := coreParseUnitFileName(rec.Name + "." + rec.Extension)
				if rlang == "" {
					rlang = bin.Locale
				}
				if byKey := byKeyForUnit(m, cleanUnit(rbase)); len(byKey) > 0 {
					blob, rerr := rebuildZtr(bin.Part, rlang, data, byKey)
					if rerr != nil {
						return "", rerr
					}
					data = blob
					changed = true
				}
			}
			parts = append(parts, wpd.Part{Name: rec.Name, Extension: rec.Extension, Data: data})
		}
		if !changed {
			return "", fmt.Errorf("nenhuma linha aplicável aos registros do container")
		}
		rebuilt, werr := wpd.WriteFromParts(parts)
		if werr != nil {
			return "", werr
		}
		out = rebuilt
	}
	if err := pointedimport.Write(bin.Path, out); err != nil {
		return "", err
	}
	return pointedimport.OutputPath(bin.Path), nil
}

func rebuildZtr(part, lang string, blob []byte, byKey map[string]string) ([]byte, error) {
	zf, err := ztr.Read(blob)
	if err != nil {
		return nil, fmt.Errorf("ztr inválido: %w", err)
	}
	codec, err := core.TextCodecForLang(part, lang)
	if err != nil {
		return nil, err
	}
	lines, err := core.ApplyTexts(codec, zf, byKey)
	if err != nil {
		return nil, err
	}
	out, err := core.WriteZtrFile(&ztr.File{IDs: zf.IDs, Lines: lines})
	if err != nil {
		return nil, err
	}
	check, err := ztr.Read(out)
	if err != nil {
		return nil, fmt.Errorf("saída ztr inválida: %w", err)
	}
	if len(check.IDs) != len(zf.IDs) {
		return nil, fmt.Errorf("saída ztr com %d ID(s), esperado %d", len(check.IDs), len(zf.IDs))
	}
	if _, err := codec.DecodeLines(check.Lines); err != nil {
		return nil, fmt.Errorf("saída ztr não decodifica: %w", err)
	}
	return out, nil
}

func byKeyForUnit(m *matchResult, unit string) map[string]string {
	if m == nil {
		return nil
	}
	uk := unitKey(unit)
	for k, v := range m.ByUnit {
		if unitKey(k) == uk {
			return v
		}
	}
	if len(m.ByUnit) == 1 {
		for _, v := range m.ByUnit {
			return v
		}
	}
	return nil
}
