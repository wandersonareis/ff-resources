package pointedtext

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ffresources/internal/shared/dto"
)

// Probe é a aba Arquivo: valida o binário apontado, procura o texto compatível
// ao lado dele (mesmo nome-base) e, quando há textPath (ou sidecar), valida o
// par. Erro fatal (binário inexistente/inválido) é preenchido em Errors.
func Probe(req dto.PointedTextImportProbeRequest) (dto.PointedTextImportProbe, error) {
	out := dto.PointedTextImportProbe{Warnings: []string{}, Errors: []string{}}
	bin, err := decodeBinary(req.Binary)
	if err != nil {
		out.Binary = dto.PointedTextImportBinary{
			Path: strings.TrimSpace(req.Binary),
			Name: filepath.Base(strings.TrimSpace(req.Binary)),
			Valid: false,
			Error: err.Error(),
		}
		out.Errors = append(out.Errors, err.Error())
		return out, err
	}
	out.Binary = binaryInfoToDTO(bin, "", nil, nil)

	auto, sideWarnings := findLocalTextForBinary(bin)
	out.Warnings = append(out.Warnings, sideWarnings...)
	out.AutoText = auto

	textPath := strings.TrimSpace(req.Text)
	if textPath == "" {
		textPath = auto
	}
	if textPath == "" {
		out.NeedsText = true
		return out, nil
	}

	art, err := readArtifact(textPath)
	if err != nil {
		rawPath := textPath
		if abs, aerr := filepath.Abs(textPath); aerr == nil {
			rawPath = abs
		}
		out.Text = &dto.PointedTextImportText{
			Path:       rawPath,
			Name:       filepath.Base(textPath),
			Compatible: false,
			Error:      err.Error(),
		}
		out.Errors = append(out.Errors, err.Error())
		return out, nil
	}

	m := matchBinaryArtifact(bin, art)
	txt := artifactInfoToDTO(art, 0, len(m.UnitKeys), m.Rows, m.Gtk, m.Compatible, m.Reason)
	if m.Compatible {
		txt.MatchedBinaries = 1
	}
	out.Text = &txt
	out.Binary = binaryInfoToDTO(bin, art.Path, art, &m)
	out.Gtk = m.Gtk
	if m.Compatible {
		out.Pair = &dto.PointedTextImportApplyPair{Binary: bin.Path, Text: art.Path}
		out.CompatibleBinaries = 1
		out.CompatibleTexts = 1
	} else {
		out.Warnings = append(out.Warnings, m.Reason)
	}
	return out, nil
}

// findLocalTextForBinary procura artefatos de texto ao lado do binário com o
// mesmo nome-base (<stem>.json/.strings/.csv/.xlsx/.po). Devolve o primeiro
// compatível (mtime mais novo vence) e avisos de candidatos inválidos.
func findLocalTextForBinary(b *binaryInfo) (string, []string) {
	dir := filepath.Dir(b.Path)
	stem := strings.TrimSuffix(b.Name, filepath.Ext(b.Name))
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", nil
	}
	type cand struct {
		path string
		mod  int64
	}
	var cands []cand
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !isTextArtifactExt(name) {
			continue
		}
		if !strings.EqualFold(strings.TrimSuffix(name, filepath.Ext(name)), stem) {
			continue
		}
		info, ierr := e.Info()
		var mod int64
		if ierr == nil {
			mod = info.ModTime().UnixNano()
		}
		cands = append(cands, cand{path: filepath.Join(dir, name), mod: mod})
	}
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].mod != cands[j].mod {
			return cands[i].mod > cands[j].mod
		}
		return strings.ToLower(cands[i].path) < strings.ToLower(cands[j].path)
	})
	var warnings []string
	for _, c := range cands {
		art, err := readArtifact(c.path)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("texto ao lado inválido (%s): %v", filepath.Base(c.path), err))
			continue
		}
		m := matchBinaryArtifact(b, art)
		if m.Compatible {
			return c.path, warnings
		}
		warnings = append(warnings, fmt.Sprintf("texto ao lado sem par (%s): %s", filepath.Base(c.path), m.Reason))
	}
	return "", warnings
}
