package formatters

import (
	"fmt"
	"os"

	"ffresources/internal/shared/dto"
)

type DocumentInfo struct {
	FormatVersion int
	SourceLang    string
	TargetLang    string
	// Platform é a plataforma de origem declarada (JSON v3); informativa.
	Platform string
	Declared bool
}

type OptionsInfoUnmarshaler interface {
	UnmarshalOptionsInfo(data []byte, opts Options) (dto.Collection, DocumentInfo, error)
}

func UnmarshalInfo(f Formatter, data []byte, opts Options) (dto.Collection, DocumentInfo, error) {
	if infoF, ok := f.(OptionsInfoUnmarshaler); ok {
		return infoF.UnmarshalOptionsInfo(data, opts)
	}
	if ou, ok := f.(OptionsUnmarshaler); ok {
		c, err := ou.UnmarshalOptions(data, opts)
		if err != nil {
			return nil, DocumentInfo{}, err
		}
		return c, DocumentInfo{}, nil
	}
	c, err := f.Unmarshal(data)
	if err != nil {
		return nil, DocumentInfo{}, err
	}
	return c, DocumentInfo{}, nil
}

func ReadInfo(f Formatter, path string, opts Options) (dto.Collection, DocumentInfo, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, DocumentInfo{}, fmt.Errorf("failed to load artifact %s: %w", path, err)
	}
	return UnmarshalInfo(f, data, opts)
}
