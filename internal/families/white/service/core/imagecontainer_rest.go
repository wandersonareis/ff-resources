package core

import (
	"encoding/base64"
	"fmt"
	"strings"

	imgbcore "ffresources/internal/families/white/codecs/imgb/core"
	"ffresources/internal/families/white/codecs/wpd"
)

// ImageDataURL monta um data URL base64 para o frontend.
func ImageDataURL(mime string, b []byte) string {
	if len(b) == 0 {
		return ""
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(b)
}

// IsImageRecordExt diz se a extensão de um registro é de imagem.
func IsImageRecordExt(ext string) bool {
	switch strings.ToLower(ext) {
	case "txbh", "txb", "vtex":
		return true
	}
	return false
}

// IsContainerExt diz se a extensão é de um container de imagem.
func IsContainerExt(name string) bool {
	switch strings.ToLower(FilepathExt(name)) {
	case ".xgr", ".xfv", ".trb", ".bin", ".wpd", ".wdb", ".xwb", ".xwp", ".grs":
		return true
	}
	return false
}

// FilepathExt devolve a extensão em minúsculas (aceita "\" e "/").
func FilepathExt(name string) string {
	name = strings.ToLower(strings.ReplaceAll(name, "\\", "/"))
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[i:]
	}
	return ""
}

// ContainerKind detecta pelo magic (WPD ou TRB). A extensão serve de dica.
func ContainerKind(name string, raw []byte) string {
	if len(raw) >= 4 && string(raw[:4]) == "WPD\x00" {
		return "wpd"
	}
	if len(raw) >= 8 && string(raw[:8]) == "SEDBRES " {
		return "trb"
	}
	if len(raw) >= 4 && string(raw[:4]) == "SEDB" {
		return "trb"
	}
	if strings.EqualFold(FilepathExt(name), ".trb") {
		return "trb"
	}
	if IsContainerExt(name) {
		return "wpd"
	}
	return ""
}

// ImageRecordSection extrai o bloco de header (SectionHeader + GTEX) de um
// registro WPD/TRB.
func ImageRecordSection(kind string, raw []byte, entry string) ([]byte, error) {
	switch kind {
	case "wpd":
		f, err := wpd.Read(raw)
		if err != nil {
			return nil, err
		}
		name, ext := SplitImageRecordKey(entry)
		for _, r := range f.Header.Records {
			if !strings.EqualFold(r.Name, name) || !strings.EqualFold(r.Extension, ext) {
				continue
			}
			data, ok := f.ExtractRecord(r.Name, r.Extension)
			if !ok {
				return nil, fmt.Errorf("registro %s não extraído", entry)
			}
			return data, nil
		}
		return nil, fmt.Errorf("registro %s não encontrado", entry)
	case "trb":
		h, _, err := imgbcore.ParseTRB(raw)
		if err != nil {
			return nil, err
		}
		idx := -1
		fmt.Sscanf(strings.TrimPrefix(entry, "trb:"), "%d", &idx)
		if idx < 0 || idx >= len(h.Entries) {
			return nil, fmt.Errorf("entrada TRB %d inválida", idx)
		}
		return h.SectionData(raw, h.Entries[idx])
	}
	return nil, fmt.Errorf("container desconhecido")
}

// SplitImageRecordKey separa "rec:nome.ext" em (nome, ext).
func SplitImageRecordKey(key string) (name, ext string) {
	key = strings.TrimPrefix(key, "rec:")
	if i := strings.LastIndex(key, "."); i >= 0 {
		return key[:i], key[i+1:]
	}
	return key, ""
}
